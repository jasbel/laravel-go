package actions

import (
	"context"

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

	for _, appointment := range completed {
		inRange := withinSalonRange(appointment.AppointmentDate, from, to)
		for _, item := range appointment.Items {
			row, ok := byStylist[item.StylistID]
			if !ok {
				continue
			}

			row.EarnedTotal = row.EarnedTotal.Add(item.CommissionAmount)
			if item.PayoutID == nil {
				row.Unsettled = row.Unsettled.Add(item.CommissionAmount)
			}
			if inRange {
				row.Services++
				row.Sold = row.Sold.Add(item.NetPrice)
				row.Earned = row.Earned.Add(item.CommissionAmount)
			}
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

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &payout); err != nil {
			return err
		}
		if payout.Kind != models.SalonPayoutCommission {
			return nil
		}

		return settleSalonItems(ctx, &payout)
	})
	if err != nil {
		return models.SalonPayout{}, err
	}

	return payout, nil
}

// settleSalonItems marca como liquidadas las líneas más viejas de la especialista
// hasta cubrir el monto pagado. La traza es aproximada a propósito: el saldo
// real sale de los totales, y esto solo dice qué servicios quedaron cubiertos.
func settleSalonItems(ctx context.Context, payout *models.SalonPayout) error {
	completed := model.Query[models.SalonAppointment]().
		WhereEq("status", models.SalonCompleted).
		Select("id")

	items, err := model.Query[models.SalonAppointmentItem]().
		WhereEq("stylist_id", payout.StylistID).
		WhereNull("payout_id").
		WhereIn("appointment_id", completed).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	covered := numeric.Decimal{}
	var ids []int64
	for _, item := range items {
		if covered.Add(item.CommissionAmount).Cmp(payout.Amount) > 0 {
			break
		}
		covered = covered.Add(item.CommissionAmount)
		ids = append(ids, item.ID)
	}
	if len(ids) == 0 {
		return nil
	}

	_, err = model.Query[models.SalonAppointmentItem]().
		WhereIn("id", ids).
		Update(ctx, db.Values{"payout_id": payout.ID})

	return err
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
