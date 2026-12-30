package bankpayments

import (
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Date string `json:"date"`
}

// Index muestra los QR que el banco cobró en un día, cruzados con los pedidos.
// Solo mira: acreditar lo que falte es la conciliación, que se pide aparte.
func Index(r *web.Request) *web.Response {
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	day, err := time.ParseInLocation(time.DateOnly, filters.Date, models.SalonLocation())
	if err != nil {
		day = date.Now(r).In(models.SalonLocation())
	}

	failure := ""
	receipts, err := actions.BankReceipts(r, day)
	if err != nil {
		slog.ErrorContext(r, "Listando los QR pagados.", "error", err)
		failure, receipts = "El banco no respondió la lista. Intenta de nuevo en un momento.", []actions.BankReceipt{}
	}

	for _, receipt := range receipts {
		if receipt.Payment != nil {
			receipt.Payment.QRPayload = nil
		}
	}

	return inertia.Render("Bank/Payments", inertia.Props{
		"receipts": receipts,
		"totals":   actions.BankTotals(receipts),
		"date":     day.Format(time.DateOnly),
		"failure":  failure,
	})
}
