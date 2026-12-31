package actions

import (
	"context"
	"sort"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/rules"
)

// SalonReportLine es una línea de desglose: su etiqueta, cuántas veces salió y
// cuánto suma.
type SalonReportLine struct {
	Label  string          `json:"label"`
	Count  int64           `json:"count"`
	Amount numeric.Decimal `json:"amount"`
}

// SalonReport es la contabilidad del salón para un día o rango: lo que vendió,
// lo que entró a la caja, lo que salió y lo que le debe a sus especialistas.
type SalonReport struct {
	From string `json:"from"`
	To   string `json:"to"`

	// Ingresos comerciales: las citas atendidas del rango, aunque la plata haya
	// entrado otro día.
	GrossSales        numeric.Decimal   `json:"gross_sales"`
	TotalDiscounts    numeric.Decimal   `json:"total_discounts"`
	NetSales          numeric.Decimal   `json:"net_sales"`
	DiscountsByReason []SalonReportLine `json:"discounts_by_reason"`
	Completed         int64             `json:"completed"`
	// CounterSales son las ventas de productos sin atención; suman a las ventas.
	CounterSales int64 `json:"counter_sales"`

	// Productos: lo vendido del estante (en atenciones y en mostrador) y lo que
	// costó lo que salió, vendido o gastado en servicios. Los costos no restan a
	// la utilidad: la compra de mercadería ya entró como gasto de insumos.
	ProductSales numeric.Decimal `json:"product_sales"`
	SoldCost     numeric.Decimal `json:"sold_cost"`
	DyeCost      numeric.Decimal `json:"dye_cost"`

	// Flujo de caja real: pagos verificados con fecha contable en el rango.
	CashIn     numeric.Decimal `json:"cash_in"`
	QRIn       numeric.Decimal `json:"qr_in"`
	TransferIn numeric.Decimal `json:"transfer_in"`
	CardIn     numeric.Decimal `json:"card_in"`
	BankIn     numeric.Decimal `json:"bank_in"`

	// Egresos reales del rango: gastos del salón y plata entregada a las
	// especialistas, separando la que salió del efectivo de la que salió del banco.
	OperatingExpenses  numeric.Decimal   `json:"operating_expenses"`
	ExpensesByCategory []SalonReportLine `json:"expenses_by_category"`
	StylistPayouts     numeric.Decimal   `json:"stylist_payouts"`
	CashOut            numeric.Decimal   `json:"cash_out"`
	BankOut            numeric.Decimal   `json:"bank_out"`

	// Anticipos devueltos en el rango (ya sumados a las salidas) y lo que el salón
	// se quedó de citas canceladas o plantones del rango.
	Refunds numeric.Decimal `json:"refunds"`
	// Alquileres entregados en el rango (ya sumados a las ventas), la garantía que
	// entró y se devolvió (no es venta) y lo que se retuvo de ella.
	Rentals          numeric.Decimal `json:"rentals"`
	DepositsIn       numeric.Decimal `json:"deposits_in"`
	DepositsOut      numeric.Decimal `json:"deposits_out"`
	RetainedRentals  numeric.Decimal `json:"retained_rentals"`
	RetainedDeposits numeric.Decimal `json:"retained_deposits"`
	// Cobrado por cada persona, para que cada cajera cuadre lo suyo.
	ByCashier []SalonReportLine `json:"by_cashier"`

	// Comisiones devengadas del rango: lo que las especialistas ganaron, se les
	// haya pagado o no. Es gasto del día aunque la plata salga después.
	CommissionsGenerated numeric.Decimal   `json:"commissions_generated"`
	CommissionsByStylist []SalonReportLine `json:"commissions_by_stylist"`

	// Utilidad neta contable: lo cobrado menos los gastos menos lo devengado.
	NetProfit numeric.Decimal `json:"net_profit"`

	// Rendimiento por origen y campaña: la dueña invierte en TikTok y Facebook
	// y quiere saber si volvió.
	Sources   []SalonReportLine `json:"sources"`
	Campaigns []SalonReportLine `json:"campaigns"`
}

// SalonFinanceReport arma el balance de un día o rango. Las sumas son en Go a
// propósito: el volumen de un salón es chico y las consultas quedan simples.
func SalonFinanceReport(ctx context.Context, from, to string) (SalonReport, error) {
	report := SalonReport{From: from, To: to}

	// Lo comercial mira el día de la atención; el arqueo de caja mira el día en
	// que la plata entró. Son dos preguntas distintas.
	completed, err := model.Query[models.SalonAppointment]().
		WhereEq("status", models.SalonCompleted).
		WhereBetween("appointment_date", from, to).
		With("items").
		OrderBy("appointment_date").
		OrderBy("start_min").
		Get(ctx)
	if err != nil {
		return report, err
	}

	discounts := map[string]*SalonReportLine{}
	commissions := map[string]*SalonReportLine{}
	sources := map[string]*SalonReportLine{}
	campaigns := map[string]*SalonReportLine{}
	report.Completed = int64(len(completed))
	for _, appointment := range completed {
		report.GrossSales = report.GrossSales.Add(appointment.Subtotal)
		report.TotalDiscounts = report.TotalDiscounts.Add(appointment.DiscountAmount)
		report.NetSales = report.NetSales.Add(appointment.Total)
		if appointment.DiscountAmount.Sign() > 0 {
			reason := "Sin motivo"
			if appointment.DiscountReason != nil {
				reason = *appointment.DiscountReason
			}
			tally(discounts, reason, appointment.DiscountAmount)
		}

		tally(sources, models.SalonSourceLabels[appointment.Source], appointment.Total)
		if appointment.Campaign != nil && *appointment.Campaign != "" {
			tally(campaigns, *appointment.Campaign, appointment.Total)
		}

		for _, item := range appointment.Items {
			report.CommissionsGenerated = report.CommissionsGenerated.Add(item.CommissionAmount)
			if item.CommissionAmount.Sign() > 0 {
				stylist, err := model.Find[models.SalonStylist](ctx, item.StylistID)
				if err != nil {
					return report, err
				}
				tally(commissions, stylist.Name, item.CommissionAmount)
			}
		}
	}

	counter, err := model.Query[models.SalonSale]().
		WhereBetween("sale_date", from, to).
		Get(ctx)
	if err != nil {
		return report, err
	}
	report.CounterSales = int64(len(counter))
	for _, sale := range counter {
		report.GrossSales = report.GrossSales.Add(sale.Total)
		report.NetSales = report.NetSales.Add(sale.Total)
	}

	movements, err := model.Query[models.SalonStockMovement]().
		WhereIn("kind", []string{models.SalonStockSale, models.SalonStockUse}).
		WhereBetween("movement_date", from, to).
		Get(ctx)
	if err != nil {
		return report, err
	}
	for _, movement := range movements {
		if movement.Kind == models.SalonStockSale {
			report.ProductSales = report.ProductSales.Add(movement.Amount)
			report.SoldCost = report.SoldCost.Add(movement.Cost())
		} else {
			report.DyeCost = report.DyeCost.Add(movement.Cost())
		}
	}

	salePayments, err := model.Query[models.SalonSalePayment]().
		WhereBetween("paid_date", from, to).
		Get(ctx)
	if err != nil {
		return report, err
	}

	payments, err := model.Query[models.SalonPayment]().
		WhereEq("status", models.SalonPaymentPaid).
		WhereBetween("paid_date", from, to).
		Get(ctx)
	if err != nil {
		return report, err
	}
	for _, payment := range payments {
		switch payment.Method {
		case models.SalonCash:
			report.CashIn = report.CashIn.Add(payment.Amount)
		case models.SalonQR:
			report.QRIn = report.QRIn.Add(payment.Amount)
		case models.SalonTransfer:
			report.TransferIn = report.TransferIn.Add(payment.Amount)
		case models.SalonCard:
			report.CardIn = report.CardIn.Add(payment.Amount)
		}
	}
	for _, payment := range salePayments {
		switch payment.Method {
		case models.SalonCash:
			report.CashIn = report.CashIn.Add(payment.Amount)
		case models.SalonQR:
			report.QRIn = report.QRIn.Add(payment.Amount)
		case models.SalonTransfer:
			report.TransferIn = report.TransferIn.Add(payment.Amount)
		case models.SalonCard:
			report.CardIn = report.CardIn.Add(payment.Amount)
		}
	}
	packagePayments, err := model.Query[models.SalonPackagePayment]().
		WhereBetween("paid_date", from, to).
		Get(ctx)
	if err != nil {
		return report, err
	}
	for _, payment := range packagePayments {
		if payment.IsRefund {
			continue
		}
		switch payment.Method {
		case models.SalonCash:
			report.CashIn = report.CashIn.Add(payment.Amount)
		case models.SalonQR:
			report.QRIn = report.QRIn.Add(payment.Amount)
		case models.SalonTransfer:
			report.TransferIn = report.TransferIn.Add(payment.Amount)
		case models.SalonCard:
			report.CardIn = report.CardIn.Add(payment.Amount)
		}
	}
	rentalPayments, err := addSalonRentals(ctx, &report, from, to)
	if err != nil {
		return report, err
	}
	report.BankIn = report.QRIn.Add(report.TransferIn).Add(report.CardIn)

	expenses, err := model.Query[models.SalonExpense]().
		WhereBetween("expense_date", from, to).
		OrderByDesc("expense_date").
		Get(ctx)
	if err != nil {
		return report, err
	}
	expenseTotals := map[string]*SalonReportLine{}
	for _, expense := range expenses {
		report.OperatingExpenses = report.OperatingExpenses.Add(expense.Amount)
		tally(expenseTotals, expense.Category, expense.Amount)
		if expense.Method == models.SalonCash {
			report.CashOut = report.CashOut.Add(expense.Amount)
		} else {
			report.BankOut = report.BankOut.Add(expense.Amount)
		}
	}

	payouts, err := model.Query[models.SalonPayout]().
		WhereBetween("payout_date", from, to).
		With("stylist").
		Get(ctx)
	if err != nil {
		return report, err
	}
	for _, payout := range payouts {
		report.StylistPayouts = report.StylistPayouts.Add(payout.Amount)
		if payout.Method == models.SalonCash {
			report.CashOut = report.CashOut.Add(payout.Amount)
		} else {
			report.BankOut = report.BankOut.Add(payout.Amount)
		}
	}

	refunds, err := model.Query[models.SalonRefund]().WhereBetween("refund_date", from, to).Get(ctx)
	if err != nil {
		return report, err
	}
	for _, refund := range refunds {
		report.Refunds = report.Refunds.Add(refund.Amount)
		if refund.Method == models.SalonCash {
			report.CashOut = report.CashOut.Add(refund.Amount)
		} else {
			report.BankOut = report.BankOut.Add(refund.Amount)
		}
	}

	dropped, err := model.Query[models.SalonAppointment]().
		WhereIn("status", []models.SalonAppointmentStatus{models.SalonCancelled, models.SalonNoShow}).
		WhereBetween("appointment_date", from, to).
		Get(ctx)
	if err != nil {
		return report, err
	}
	for _, appointment := range dropped {
		report.RetainedDeposits = report.RetainedDeposits.Add(appointment.Refundable())
	}

	for _, payment := range packagePayments {
		if !payment.IsRefund {
			continue
		}
		report.Refunds = report.Refunds.Add(payment.Amount)
		if payment.Method == models.SalonCash {
			report.CashOut = report.CashOut.Add(payment.Amount)
		} else {
			report.BankOut = report.BankOut.Add(payment.Amount)
		}
	}
	retained, err := salonRetainedPackages(ctx, from, to)
	if err != nil {
		return report, err
	}
	report.RetainedDeposits = report.RetainedDeposits.Add(retained)
	for _, payment := range rentalPayments {
		if payment.Incoming() {
			continue
		}
		if payment.Kind == models.SalonRentalRefund {
			report.Refunds = report.Refunds.Add(payment.Amount)
		} else {
			report.DepositsOut = report.DepositsOut.Add(payment.Amount)
		}
		if payment.Method == models.SalonCash {
			report.CashOut = report.CashOut.Add(payment.Amount)
		} else {
			report.BankOut = report.BankOut.Add(payment.Amount)
		}
	}

	sellers, err := model.Query[models.SalonStockMovement]().
		WhereEq("kind", models.SalonStockSale).
		WhereNotNull("stylist_id").
		WhereBetween("movement_date", from, to).
		With("stylist").
		Get(ctx)
	if err != nil {
		return report, err
	}
	for _, sale := range sellers {
		report.CommissionsGenerated = report.CommissionsGenerated.Add(sale.CommissionAmount)
		if sale.CommissionAmount.Sign() > 0 && sale.Stylist != nil {
			tally(commissions, sale.Stylist.Name, sale.CommissionAmount)
		}
	}

	report.ByCashier, err = salonCollectedBy(ctx, payments, salePayments, packagePayments, rentalPayments)
	if err != nil {
		return report, err
	}

	report.DiscountsByReason = sortedLines(discounts, nil)
	report.ExpensesByCategory = sortedLines(expenseTotals, models.SalonExpenseLabels)
	report.CommissionsByStylist = sortedLines(commissions, nil)
	report.Sources = sortedLines(sources, nil)
	report.Campaigns = sortedLines(campaigns, nil)

	report.NetProfit = models.Bolivianos(report.NetSales.Add(report.RetainedRentals).Sub(report.OperatingExpenses).Sub(report.CommissionsGenerated))

	report.GrossSales = models.Bolivianos(report.GrossSales)
	report.TotalDiscounts = models.Bolivianos(report.TotalDiscounts)
	report.NetSales = models.Bolivianos(report.NetSales)
	report.CashIn = models.Bolivianos(report.CashIn)
	report.QRIn = models.Bolivianos(report.QRIn)
	report.TransferIn = models.Bolivianos(report.TransferIn)
	report.CardIn = models.Bolivianos(report.CardIn)
	report.BankIn = models.Bolivianos(report.BankIn)
	report.OperatingExpenses = models.Bolivianos(report.OperatingExpenses)
	report.StylistPayouts = models.Bolivianos(report.StylistPayouts)
	report.CashOut = models.Bolivianos(report.CashOut)
	report.BankOut = models.Bolivianos(report.BankOut)
	report.CommissionsGenerated = models.Bolivianos(report.CommissionsGenerated)
	report.ProductSales = models.Bolivianos(report.ProductSales)
	report.SoldCost = models.Bolivianos(report.SoldCost)
	report.DyeCost = models.Bolivianos(report.DyeCost)
	report.Refunds = models.Bolivianos(report.Refunds)
	report.Rentals = models.Bolivianos(report.Rentals)
	report.DepositsIn = models.Bolivianos(report.DepositsIn)
	report.DepositsOut = models.Bolivianos(report.DepositsOut)
	report.RetainedRentals = models.Bolivianos(report.RetainedRentals)
	report.RetainedDeposits = models.Bolivianos(report.RetainedDeposits)

	return report, nil
}

// addSalonRentals suma al balance lo que los alquileres vendieron, retuvieron y
// metieron en la caja, y devuelve sus movimientos de plata del rango.
func addSalonRentals(ctx context.Context, report *SalonReport, from, to string) ([]models.SalonRentalPayment, error) {
	delivered, err := model.Query[models.SalonRental]().WhereBetween("delivered_date", from, to).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, rental := range delivered {
		report.Rentals = report.Rentals.Add(rental.Total)
		report.GrossSales = report.GrossSales.Add(rental.Total)
		report.NetSales = report.NetSales.Add(rental.Total)
	}

	returned, err := model.Query[models.SalonRental]().WhereBetween("returned_date", from, to).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, rental := range returned {
		report.RetainedRentals = report.RetainedRentals.Add(rental.RetainedAmount)
	}

	cancelled, err := model.Query[models.SalonRental]().
		WhereEq("status", models.SalonRentalCancelled).
		WhereBetween("pickup_date", from, to).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, rental := range cancelled {
		report.RetainedDeposits = report.RetainedDeposits.Add(rental.Refundable())
	}

	payments, err := model.Query[models.SalonRentalPayment]().WhereBetween("paid_date", from, to).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, payment := range payments {
		if !payment.Incoming() {
			continue
		}
		if payment.Kind == models.SalonRentalDepositIn {
			report.DepositsIn = report.DepositsIn.Add(payment.Amount)
		}
		switch payment.Method {
		case models.SalonCash:
			report.CashIn = report.CashIn.Add(payment.Amount)
		case models.SalonQR:
			report.QRIn = report.QRIn.Add(payment.Amount)
		case models.SalonTransfer:
			report.TransferIn = report.TransferIn.Add(payment.Amount)
		case models.SalonCard:
			report.CardIn = report.CardIn.Add(payment.Amount)
		}
	}

	return payments, nil
}

// salonRetainedPackages es lo que el salón se quedó de paquetes cancelados con
// evento en el rango: lo pagado, menos lo devuelto y las sesiones que sí se
// hicieron (que ya cuentan como venta).
func salonRetainedPackages(ctx context.Context, from, to string) (numeric.Decimal, error) {
	total := numeric.Decimal{}
	cancelled, err := model.Query[models.SalonPackageBooking]().
		WhereEq("status", models.SalonPackageCancelled).
		WhereBetween("event_date", from, to).
		Get(ctx)
	if err != nil {
		return total, err
	}
	for _, booking := range cancelled {
		served, err := model.Query[models.SalonAppointment]().
			WhereEq("package_booking_id", booking.ID).
			WhereEq("status", models.SalonCompleted).
			Sum[numeric.Decimal](ctx, "total")
		if err != nil {
			return total, err
		}
		if left := booking.Refundable().Sub(served); left.Sign() > 0 {
			total = total.Add(left)
		}
	}

	return total, nil
}

// salonCollectedBy reparte lo que entró según quién lo cobró. Un comprobante QR
// cuenta para quien lo verificó.
func salonCollectedBy(ctx context.Context, payments []models.SalonPayment, salePayments []models.SalonSalePayment, packagePayments []models.SalonPackagePayment, rentalPayments []models.SalonRentalPayment) ([]SalonReportLine, error) {
	users, err := model.Query[models.User]().WhereEq("is_admin", true).Get(ctx)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, user := range users {
		names[user.ID] = user.FullName()
	}
	name := func(id *int64) string {
		if id != nil && names[*id] != "" {
			return names[*id]
		}

		return "Sin registrar"
	}

	lines := map[string]*SalonReportLine{}
	for _, payment := range payments {
		by := payment.CreatedByID
		if by == nil {
			by = payment.ReviewedByID
		}
		tally(lines, name(by), payment.Amount)
	}

	ids := make([]int64, len(salePayments))
	for i, payment := range salePayments {
		ids[i] = payment.SaleID
	}
	sales, err := model.Query[models.SalonSale]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	sellers := map[int64]*int64{}
	for _, sale := range sales {
		sellers[sale.ID] = sale.CreatedByID
	}
	for _, payment := range salePayments {
		tally(lines, name(sellers[payment.SaleID]), payment.Amount)
	}
	for _, payment := range packagePayments {
		if !payment.IsRefund {
			tally(lines, name(payment.CreatedByID), payment.Amount)
		}
	}
	for _, payment := range rentalPayments {
		if payment.Incoming() {
			tally(lines, name(payment.CreatedByID), payment.Amount)
		}
	}

	return sortedLines(lines, nil), nil
}

// ForCashier deja del balance lo que la cajera necesita para arquear: lo que
// entró y salió de la caja. Las comisiones, la utilidad y el rendimiento de las
// campañas son de la dueña.
func (r SalonReport) ForCashier() SalonReport {
	r.CommissionsGenerated = numeric.Decimal{}
	r.CommissionsByStylist = nil
	r.NetProfit = numeric.Decimal{}
	r.Sources = nil
	r.Campaigns = nil
	r.SoldCost = numeric.Decimal{}
	r.DyeCost = numeric.Decimal{}

	return r
}

// SalonCashCount es el arqueo: con cuánto abrió la caja y cuánto contó al
// cerrar.
type SalonCashCount struct {
	Day         string
	OpeningCash numeric.Decimal
	CountedCash numeric.Decimal
	Notes       *string
	ClosedBy    *models.User
}

// CloseSalonDay cuenta la caja del día y congela su contabilidad. Cerrar dos
// veces el mismo día rehace el cierre: la dueña que contó mal lo corrige y
// vuelve a cerrar.
func CloseSalonDay(ctx context.Context, count SalonCashCount) (models.SalonCashClosure, error) {
	if !models.IsSalonDate(count.Day) {
		return models.SalonCashClosure{}, rules.Fail("closure_date", "Escribe el día que estás cerrando.")
	}

	report, err := SalonFinanceReport(ctx, count.Day, count.Day)
	if err != nil {
		return models.SalonCashClosure{}, err
	}

	opening := models.Bolivianos(count.OpeningCash)
	if opening.Sign() < 0 {
		return models.SalonCashClosure{}, rules.Fail("opening_cash", "El fondo inicial no puede ser negativo.")
	}
	counted := models.Bolivianos(count.CountedCash)
	if counted.Sign() < 0 {
		return models.SalonCashClosure{}, rules.Fail("counted_cash", "Lo contado no puede ser negativo.")
	}

	// Lo que la caja debía tener: el fondo, más lo que entró en efectivo, menos
	// lo que salió del cajón.
	expected := models.Bolivianos(opening.Add(report.CashIn).Sub(report.CashOut))

	now := date.Now(ctx)
	closure := models.SalonCashClosure{
		ClosureDate:          count.Day,
		OpeningCash:          opening,
		ExpectedCash:         expected,
		CountedCash:          counted,
		CashDifference:       models.Bolivianos(counted.Sub(expected)),
		GrossSales:           report.GrossSales,
		TotalDiscounts:       report.TotalDiscounts,
		NetSales:             report.NetSales,
		CashIn:               report.CashIn,
		BankIn:               report.BankIn,
		CashOut:              report.CashOut,
		BankOut:              report.BankOut,
		CommissionsGenerated: report.CommissionsGenerated,
		NetProfit:            report.NetProfit,
		Notes:                trimOptional(count.Notes),
		ClosedAt:             &now,
	}
	if count.ClosedBy != nil {
		closure.ClosedByID = &count.ClosedBy.ID
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		_, err := model.Query[models.SalonCashClosure]().
			WhereEq("closure_date", count.Day).
			Delete(ctx)
		if err != nil {
			return err
		}

		return model.Create(ctx, &closure)
	})
	if err != nil {
		return models.SalonCashClosure{}, err
	}

	return closure, nil
}

// tally suma un monto a su línea del desglose, creándola si es la primera vez.
func tally(lines map[string]*SalonReportLine, label string, amount numeric.Decimal) {
	line, ok := lines[label]
	if !ok {
		line = &SalonReportLine{Label: label}
		lines[label] = line
	}

	line.Count++
	line.Amount = line.Amount.Add(amount)
}

// sortedLines deja el desglose listo para la pantalla: montos redondeados y
// ordenados de mayor a menor.
func sortedLines(lines map[string]*SalonReportLine, labels map[string]string) []SalonReportLine {
	out := make([]SalonReportLine, 0, len(lines))
	for label, line := range lines {
		if name, ok := labels[label]; ok {
			line.Label = name
		}
		line.Amount = models.Bolivianos(line.Amount)
		out = append(out, *line)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Amount.Cmp(out[j].Amount) != 0 {
			return out[i].Amount.Cmp(out[j].Amount) > 0
		}

		return out[i].Label < out[j].Label
	})

	return out
}
