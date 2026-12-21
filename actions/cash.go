package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/rules"
)

// CashReport es lo que entró y salió de una caja en un día o rango: los abonos
// de los pedidos de su sección y lo que se anotó a mano, separando el efectivo
// del cajón de lo que fue al banco.
type CashReport struct {
	From string `json:"from"`
	To   string `json:"to"`

	// Abonos de pedidos verificados en el rango. Una caja de un negocio creado
	// a mano no tiene pedidos, así que aquí siempre queda en cero.
	OrderPayments     numeric.Decimal   `json:"order_payments"`
	OrderPaymentCount int64             `json:"order_payment_count"`
	PaymentsByKind    []SalonReportLine `json:"payments_by_kind"`

	ManualIn          numeric.Decimal   `json:"manual_in"`
	ManualOut         numeric.Decimal   `json:"manual_out"`
	IncomeByCategory  []SalonReportLine `json:"income_by_category"`
	ExpenseByCategory []SalonReportLine `json:"expense_by_category"`

	CashIn  numeric.Decimal `json:"cash_in"`
	BankIn  numeric.Decimal `json:"bank_in"`
	CashOut numeric.Decimal `json:"cash_out"`
	BankOut numeric.Decimal `json:"bank_out"`
	// NetFlow es todo lo que entró menos todo lo que salió, cajón y banco.
	NetFlow numeric.Decimal `json:"net_flow"`
}

var paymentKindLabels = map[string]string{
	"hand":                        "Efectivo en mano",
	"hand_bank":                   "Cobrado en mano a cuenta o QR",
	string(models.PaymentQR):      "QR en línea",
	string(models.PaymentVoucher): "Comprobante del cliente",
}

// CashRegisterReport arma el balance de una caja para un día o rango.
func CashRegisterReport(ctx context.Context, register models.CashRegister, from, to string) (CashReport, error) {
	report := CashReport{From: from, To: to}

	if register.Section != nil {
		kinds := map[string]*SalonReportLine{}
		err := eachSectionPayment(ctx, models.StoreSection(*register.Section), from, to, func(payment models.Payment, amount numeric.Decimal) {
			report.OrderPayments = report.OrderPayments.Add(amount)
			report.OrderPaymentCount++

			// Solo es efectivo lo que la tienda cobró en mano sin decir a qué
			// cuenta entró: todo lo demás ya está en el banco.
			kind := string(payment.Kind)
			if payment.Kind == models.PaymentManual {
				kind = "hand"
				if payment.PaymentMethodID != nil {
					kind = "hand_bank"
				}
			}
			if kind == "hand" {
				report.CashIn = report.CashIn.Add(amount)
			} else {
				report.BankIn = report.BankIn.Add(amount)
			}
			tally(kinds, kind, amount)
		})
		if err != nil {
			return report, err
		}
		report.PaymentsByKind = sortedLines(kinds, paymentKindLabels)
	}

	movements, err := model.Query[models.CashMovement]().
		WhereEq("cash_register_id", register.ID).
		WhereBetween("movement_date", from, to).
		Get(ctx)
	if err != nil {
		return report, err
	}

	income := map[string]*SalonReportLine{}
	expenses := map[string]*SalonReportLine{}
	for _, movement := range movements {
		if movement.Direction == models.CashIn {
			report.ManualIn = report.ManualIn.Add(movement.Amount)
			tally(income, movement.Category, movement.Amount)
			if movement.IsCash() {
				report.CashIn = report.CashIn.Add(movement.Amount)
			} else {
				report.BankIn = report.BankIn.Add(movement.Amount)
			}

			continue
		}

		report.ManualOut = report.ManualOut.Add(movement.Amount)
		tally(expenses, movement.Category, movement.Amount)
		if movement.IsCash() {
			report.CashOut = report.CashOut.Add(movement.Amount)
		} else {
			report.BankOut = report.BankOut.Add(movement.Amount)
		}
	}
	report.IncomeByCategory = sortedLines(income, models.CashCategoryLabels)
	report.ExpenseByCategory = sortedLines(expenses, models.CashCategoryLabels)

	report.OrderPayments = models.Bolivianos(report.OrderPayments)
	report.ManualIn = models.Bolivianos(report.ManualIn)
	report.ManualOut = models.Bolivianos(report.ManualOut)
	report.CashIn = models.Bolivianos(report.CashIn)
	report.BankIn = models.Bolivianos(report.BankIn)
	report.CashOut = models.Bolivianos(report.CashOut)
	report.BankOut = models.Bolivianos(report.BankOut)
	report.NetFlow = models.Bolivianos(report.CashIn.Add(report.BankIn).Sub(report.CashOut).Sub(report.BankOut))

	return report, nil
}

// eachSectionPayment recorre los abonos verificados del rango con la parte que
// le toca a la sección. Un pedido de la tienda puede mezclar ropa, juguetes y
// Bazar USA, y el abono es del pedido entero: se reparte en proporción a lo que
// cada sección vendió en él.
func eachSectionPayment(ctx context.Context, section models.StoreSection, from, to string, visit func(models.Payment, numeric.Decimal)) error {
	start, end, err := dayBounds(from, to)
	if err != nil {
		return err
	}

	payments, err := model.Query[models.Payment]().
		WhereEq("status", models.PaymentPaid).
		Where("paid_at", ">=", start).
		Where("paid_at", "<", end).
		With("order.items.product").
		Get(ctx)
	if err != nil {
		return err
	}

	for _, payment := range payments {
		if payment.Order == nil {
			continue
		}
		share := sectionShare(*payment.Order, section, payment.Amount)
		if share.Sign() == 0 {
			continue
		}
		visit(payment, share)
	}

	return nil
}

// sectionShare es cuánto de un abono le corresponde a la sección.
func sectionShare(order models.Order, section models.StoreSection, amount numeric.Decimal) numeric.Decimal {
	if order.Section == models.SectionPerfumes || section == models.SectionPerfumes {
		if order.Section == section {
			return amount
		}

		return numeric.Decimal{}
	}

	// Una deuda de antes del sistema o un pedido sin prendas es de la ropa, que
	// es la tienda de siempre.
	total := numeric.Decimal{}
	mine := numeric.Decimal{}
	for _, item := range order.Items {
		total = total.Add(item.Subtotal)
		if itemSection(item) == section {
			mine = mine.Add(item.Subtotal)
		}
	}
	if total.Sign() <= 0 {
		if section == models.SectionApparel {
			return amount
		}

		return numeric.Decimal{}
	}

	return amount.Mul(mine).Div(total, 6)
}

func itemSection(item models.OrderItem) models.StoreSection {
	if item.Product == nil || item.Product.Section == "" {
		return models.SectionApparel
	}

	return item.Product.Section
}

// dayBounds es el rango de instantes que cubren los días from..to en Bolivia,
// porque los abonos guardan el instante en que se pagaron y no el día.
func dayBounds(from, to string) (time.Time, time.Time, error) {
	start, err := time.ParseInLocation(time.DateOnly, from, models.SalonLocation())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	last, err := time.ParseInLocation(time.DateOnly, to, models.SalonLocation())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	return start.UTC(), last.AddDate(0, 0, 1).UTC(), nil
}

// CashCount es el arqueo de una caja: con cuánto abrió y cuánto contó al cerrar.
type CashCount struct {
	Day         string
	OpeningCash numeric.Decimal
	CountedCash numeric.Decimal
	Notes       *string
	ClosedBy    *models.User
}

// CloseCashDay cuenta el cajón del día y congela lo que entró y salió. Cerrar
// dos veces el mismo día rehace el cierre, para corregir un conteo mal hecho.
func CloseCashDay(ctx context.Context, register models.CashRegister, count CashCount) (models.CashClosure, error) {
	if !models.IsSalonDate(count.Day) {
		return models.CashClosure{}, rules.Fail("closure_date", "Escribe el día que estás cerrando.")
	}

	opening := models.Bolivianos(count.OpeningCash)
	if opening.Sign() < 0 {
		return models.CashClosure{}, rules.Fail("opening_cash", "El fondo inicial no puede ser negativo.")
	}
	counted := models.Bolivianos(count.CountedCash)
	if counted.Sign() < 0 {
		return models.CashClosure{}, rules.Fail("counted_cash", "Lo contado no puede ser negativo.")
	}

	report, err := CashRegisterReport(ctx, register, count.Day, count.Day)
	if err != nil {
		return models.CashClosure{}, err
	}

	expected := models.Bolivianos(opening.Add(report.CashIn).Sub(report.CashOut))

	now := date.Now(ctx)
	closure := models.CashClosure{
		CashRegisterID: register.ID,
		ClosureDate:    count.Day,
		OpeningCash:    opening,
		ExpectedCash:   expected,
		CountedCash:    counted,
		CashDifference: models.Bolivianos(counted.Sub(expected)),
		CashIn:         report.CashIn,
		BankIn:         report.BankIn,
		CashOut:        report.CashOut,
		BankOut:        report.BankOut,
		Notes:          trimOptional(count.Notes),
		ClosedAt:       &now,
	}
	if count.ClosedBy != nil {
		closure.ClosedByID = &count.ClosedBy.ID
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		_, err := model.Query[models.CashClosure]().
			WhereEq("cash_register_id", register.ID).
			WhereEq("closure_date", count.Day).
			Delete(ctx)
		if err != nil {
			return err
		}

		return model.Create(ctx, &closure)
	})
	if err != nil {
		return models.CashClosure{}, err
	}

	return closure, nil
}
