package actions

import (
	"cmp"
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/rules"
)

// SalonCommissionRow es lo que una especialista ganó y lo que se le debe. El saldo
// es histórico a propósito: comisiones de siempre menos pagos de siempre, para
// que un adelanto de la semana pasada siga descontándose.
type SalonCommissionRow struct {
	Stylist models.SalonStylist `json:"stylist"`
	// Servicios y lo facturado dentro del rango consultado.
	Services int64           `json:"services"`
	Sold     numeric.Decimal `json:"sold"`
	Earned   numeric.Decimal `json:"earned"`
	// Paid es lo pagado dentro del rango (liquidaciones y adelantos).
	Paid numeric.Decimal `json:"paid"`
	// EarnedTotal y PaidTotal son los totales históricos, y Balance su resta:
	// lo que el salón todavía le debe.
	EarnedTotal numeric.Decimal `json:"earned_total"`
	PaidTotal   numeric.Decimal `json:"paid_total"`
	Balance     numeric.Decimal `json:"balance"`
	// Unsettled son las comisiones de citas cobradas que ningún pago marcó aún.
	Unsettled numeric.Decimal `json:"unsettled"`
	// Ventas de productos y atenciones a modelos del rango; lo que ganó por
	// ellas ya está dentro de Earned.
	ProductSales numeric.Decimal `json:"product_sales"`
	SaleEarned   numeric.Decimal `json:"sale_earned"`
	Models       int64           `json:"models"`
	// Previous, Earned y Advances explican lo que toca pagar al cerrar el rango:
	// pendiente anterior + ganado - adelantos = Due.
	Previous numeric.Decimal `json:"previous"`
	Advances numeric.Decimal `json:"advances"`
	Due      numeric.Decimal `json:"due"`
}

// SalonCommissions arma el estado de cuenta de cada especialista para un rango.
func SalonCommissions(ctx context.Context, from, to string) ([]SalonCommissionRow, error) {
	stylists, err := model.Query[models.SalonStylist]().OrderByDesc("active").OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	// Solo las citas cobradas generan comisión: una cita agendada todavía no
	// le debe nada a nadie.
	completed, err := model.Query[models.SalonAppointment]().
		WhereEq("status", models.SalonCompleted).
		With("items").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	payouts, err := model.Query[models.SalonPayout]().Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]SalonCommissionRow, 0, len(stylists))
	byStylist := map[int64]*SalonCommissionRow{}
	for i := range stylists {
		rows = append(rows, SalonCommissionRow{Stylist: stylists[i]})
	}
	for i := range rows {
		byStylist[rows[i].Stylist.ID] = &rows[i]
	}

	// earnedToDate es lo ganado hasta el fin del rango: lo posterior no se paga
	// todavía.
	earnedToDate := map[int64]numeric.Decimal{}

	for _, appointment := range completed {
		inRange := withinSalonRange(appointment.AppointmentDate, from, to)
		for _, item := range appointment.Items {
			row, ok := byStylist[item.StylistID]
			if !ok {
				continue
			}

			row.EarnedTotal = row.EarnedTotal.Add(item.CommissionAmount)
			if appointment.AppointmentDate <= to {
				earnedToDate[item.StylistID] = earnedToDate[item.StylistID].Add(item.CommissionAmount)
			}
			if item.PayoutID == nil {
				row.Unsettled = row.Unsettled.Add(item.CommissionAmount)
			}
			if inRange {
				row.Services++
				if item.IsModel {
					row.Models++
				}
				row.Sold = row.Sold.Add(item.NetPrice)
				row.Earned = row.Earned.Add(item.CommissionAmount)
			}
		}
	}

	sales, err := salonSellerMovements(ctx)
	if err != nil {
		return nil, err
	}
	for _, sale := range sales {
		row, ok := byStylist[*sale.StylistID]
		if !ok {
			continue
		}

		row.EarnedTotal = row.EarnedTotal.Add(sale.CommissionAmount)
		if sale.MovementDate <= to {
			earnedToDate[*sale.StylistID] = earnedToDate[*sale.StylistID].Add(sale.CommissionAmount)
		}
		if sale.PayoutID == nil {
			row.Unsettled = row.Unsettled.Add(sale.CommissionAmount)
		}
		if withinSalonRange(sale.MovementDate, from, to) {
			row.ProductSales = row.ProductSales.Add(sale.Amount)
			row.SaleEarned = row.SaleEarned.Add(sale.CommissionAmount)
			row.Earned = row.Earned.Add(sale.CommissionAmount)
		}
	}

	for _, payout := range payouts {
		row, ok := byStylist[payout.StylistID]
		if !ok {
			continue
		}

		row.PaidTotal = row.PaidTotal.Add(payout.Amount)
		if withinSalonRange(payout.PayoutDate, from, to) {
			row.Paid = row.Paid.Add(payout.Amount)
			if payout.Kind == models.SalonPayoutAdvance {
				row.Advances = row.Advances.Add(payout.Amount)
			}
		}
	}

	for i := range rows {
		rows[i].Sold = models.Bolivianos(rows[i].Sold)
		rows[i].Earned = models.Bolivianos(rows[i].Earned)
		rows[i].Paid = models.Bolivianos(rows[i].Paid)
		rows[i].EarnedTotal = models.Bolivianos(rows[i].EarnedTotal)
		rows[i].PaidTotal = models.Bolivianos(rows[i].PaidTotal)
		rows[i].Unsettled = models.Bolivianos(rows[i].Unsettled)
		rows[i].Balance = models.Bolivianos(rows[i].EarnedTotal.Sub(rows[i].PaidTotal))
		rows[i].ProductSales = models.Bolivianos(rows[i].ProductSales)
		rows[i].SaleEarned = models.Bolivianos(rows[i].SaleEarned)
		rows[i].Advances = models.Bolivianos(rows[i].Advances)

		due := models.Bolivianos(earnedToDate[rows[i].Stylist.ID].Sub(rows[i].PaidTotal))
		rows[i].Previous = models.Bolivianos(due.Sub(rows[i].Earned).Add(rows[i].Advances))
		if due.Sign() > 0 {
			rows[i].Due = due
		}
	}

	return rows, nil
}

// SalonPayoutRequest es una liquidación o un adelanto a una especialista.
type SalonPayoutRequest struct {
	StylistID  int64
	Kind       string
	Amount     numeric.Decimal
	Method     string
	PeriodFrom string
	PeriodTo   string
	Note       *string
	CreatedBy  *models.User
}

// PaySalonCommissions registra la plata entregada a una especialista. Cuando es la
// liquidación de un período, además marca las líneas que cubre, para que se
// pueda rastrear qué se pagó con qué.
func PaySalonCommissions(ctx context.Context, request SalonPayoutRequest) (models.SalonPayout, error) {
	amount := models.Bolivianos(request.Amount)
	if amount.Sign() <= 0 {
		return models.SalonPayout{}, rules.Fail("amount", "El monto tiene que ser mayor a cero.")
	}
	if request.Kind != models.SalonPayoutCommission && request.Kind != models.SalonPayoutAdvance {
		return models.SalonPayout{}, rules.Fail("kind", "Elige si es una liquidación o un adelanto.")
	}
	if !isSalonOutflow(request.Method) {
		return models.SalonPayout{}, rules.Fail("method", "Elige cómo le pagaste.")
	}

	stylist, err := model.Find[models.SalonStylist](ctx, request.StylistID)
	if err != nil {
		return models.SalonPayout{}, err
	}

	payout := models.SalonPayout{
		StylistID:  stylist.ID,
		PayoutDate: models.SalonToday(ctx),
		Kind:       request.Kind,
		Amount:     amount,
		Method:     request.Method,
		Note:       trimOptional(request.Note),
	}
	if models.IsSalonDate(request.PeriodFrom) {
		payout.PeriodFrom = &request.PeriodFrom
	}
	if models.IsSalonDate(request.PeriodTo) {
		payout.PeriodTo = &request.PeriodTo
	}
	if request.CreatedBy != nil {
		payout.CreatedByID = &request.CreatedBy.ID
	}

	// Lo debido se mide antes de anotar este pago.
	var due numeric.Decimal
	if payout.Kind == models.SalonPayoutCommission && payout.PeriodTo != nil {
		due, err = salonDue(ctx, stylist.ID, *payout.PeriodTo)
		if err != nil {
			return models.SalonPayout{}, err
		}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &payout); err != nil {
			return err
		}
		if payout.Kind != models.SalonPayoutCommission {
			return nil
		}

		return settleSalonItems(ctx, &payout, due)
	})
	if err != nil {
		return models.SalonPayout{}, err
	}

	return payout, nil
}

// salonSellerMovements son las ventas de productos que pagan comisión a alguien.
// Las de una atención solo existen cuando ya se cobró.
func salonSellerMovements(ctx context.Context) ([]models.SalonStockMovement, error) {
	return model.Query[models.SalonStockMovement]().
		WhereEq("kind", models.SalonStockSale).
		WhereNotNull("stylist_id").
		Get(ctx)
}

// salonEarning es una comisión todavía sin liquidar: de una línea de servicio o
// de una venta.
type salonEarning struct {
	day    string
	id     int64
	sale   bool
	amount numeric.Decimal
}

// settleSalonItems marca como liquidado lo que el pago cubre. Si paga todo lo que
// se le debía hasta el fin del período, todo queda liquidado aunque un adelanto
// haya cubierto parte; si no, se marca de lo más viejo a lo más nuevo. La traza
// es aproximada a propósito: el saldo real sale de los totales.
func settleSalonItems(ctx context.Context, payout *models.SalonPayout, due numeric.Decimal) error {
	until := ""
	if payout.PeriodTo != nil {
		until = *payout.PeriodTo
	}

	earnings, err := salonUnsettled(ctx, payout.StylistID, until)
	if err != nil {
		return err
	}

	whole := until != "" && payout.Amount.Cmp(due) >= 0
	covered := numeric.Decimal{}
	var items, sales []int64
	for _, earning := range earnings {
		covered = covered.Add(earning.amount)
		if !whole && covered.Cmp(payout.Amount) > 0 {
			break
		}
		if earning.sale {
			sales = append(sales, earning.id)
		} else {
			items = append(items, earning.id)
		}
	}

	if len(items) > 0 {
		if _, err := model.Query[models.SalonAppointmentItem]().
			WhereIn("id", items).
			Update(ctx, db.Values{"payout_id": payout.ID}); err != nil {
			return err
		}
	}
	if len(sales) > 0 {
		if _, err := model.Query[models.SalonStockMovement]().
			WhereIn("id", sales).
			Update(ctx, db.Values{"payout_id": payout.ID}); err != nil {
			return err
		}
	}

	return nil
}

// salonUnsettled son las comisiones sin liquidar de una especialista hasta una
// fecha (todas si va vacía), de la más vieja a la más nueva.
func salonUnsettled(ctx context.Context, stylistID int64, until string) ([]salonEarning, error) {
	completed := model.Query[models.SalonAppointment]().
		WhereEq("status", models.SalonCompleted)
	if until != "" {
		completed = completed.WhereLe("appointment_date", until)
	}
	appointments, err := completed.With("items").Get(ctx)
	if err != nil {
		return nil, err
	}

	var earnings []salonEarning
	for _, appointment := range appointments {
		for _, item := range appointment.Items {
			if item.StylistID == stylistID && item.PayoutID == nil {
				earnings = append(earnings, salonEarning{day: appointment.AppointmentDate, id: item.ID, amount: item.CommissionAmount})
			}
		}
	}

	sales, err := salonSellerMovements(ctx)
	if err != nil {
		return nil, err
	}
	for _, sale := range sales {
		if *sale.StylistID == stylistID && sale.PayoutID == nil && (until == "" || sale.MovementDate <= until) {
			earnings = append(earnings, salonEarning{day: sale.MovementDate, id: sale.ID, sale: true, amount: sale.CommissionAmount})
		}
	}

	slices.SortStableFunc(earnings, func(a, b salonEarning) int {
		return cmp.Or(cmp.Compare(a.day, b.day), cmp.Compare(a.id, b.id))
	})

	return earnings, nil
}

// salonDue es lo que se le debe a una especialista al cierre de una fecha.
func salonDue(ctx context.Context, stylistID int64, until string) (numeric.Decimal, error) {
	rows, err := SalonCommissions(ctx, until, until)
	if err != nil {
		return numeric.Decimal{}, err
	}
	for _, row := range rows {
		if row.Stylist.ID == stylistID {
			return row.Due, nil
		}
	}

	return numeric.Decimal{}, nil
}

// withinSalonRange reporta si una fecha del salón cae en el rango, con los dos
// extremos incluidos. Las fechas son YYYY-MM-DD, así que se comparan como texto.
func withinSalonRange(day, from, to string) bool {
	return day >= from && day <= to
}

func isSalonOutflow(method string) bool {
	for _, allowed := range models.SalonOutflowMethods {
		if method == allowed {
			return true
		}
	}

	return false
}
