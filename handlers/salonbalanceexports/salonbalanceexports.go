// Package salonbalanceexports descarga las atenciones del balance del salón como
// una planilla, para que la dueña la abra en Excel o la pase a su contadora.
package salonbalanceexports

import (
	"encoding/csv"
	"fmt"
	"strings"

	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/salonbalance"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	query, err := r.Query[salonbalance.Filters]()
	if err != nil {
		return web.Fail(err)
	}

	from, to := models.SalonRange(r, query.From, query.To)
	attendances, err := actions.SalonAttendances(r, from, to)
	if err != nil {
		return web.Fail(err)
	}

	// Excel en español separa las columnas con punto y coma y los decimales con
	// coma; sin la marca BOM tampoco reconoce los acentos del UTF-8.
	var export strings.Builder
	export.WriteString("\uFEFF")
	rows := csv.NewWriter(&export)
	rows.Comma = ';'

	rows.Write([]string{
		"Fecha", "Hora", "Código", "Clienta", "Celular", "Servicios", "Especialistas",
		"Subtotal (Bs)", "Descuento (Bs)", "Motivo del descuento", "Total (Bs)",
		"Pagado (Bs)", "Saldo (Bs)", "Pagos", "Comisión (Bs)", "Origen", "Campaña", "Correcciones",
	})
	var subtotal, discount, total, paid, balance, commission numeric.Decimal
	for _, a := range attendances {
		rows.Write([]string{
			a.Date, a.Time, a.Code, a.ClientName, a.ClientPhone, a.Services, a.Specialists,
			amount(a.Subtotal), amount(a.Discount), a.DiscountReason, amount(a.Total),
			amount(a.Paid), amount(a.Balance), a.Payments, amount(a.Commission), a.Source, a.Campaign,
			fmt.Sprint(a.Corrections),
		})
		subtotal = subtotal.Add(a.Subtotal)
		discount = discount.Add(a.Discount)
		total = total.Add(a.Total)
		paid = paid.Add(a.Paid)
		balance = balance.Add(a.Balance)
		commission = commission.Add(a.Commission)
	}
	rows.Write([]string{
		"Total", "", fmt.Sprintf("%d atenciones", len(attendances)), "", "", "", "",
		amount(subtotal), amount(discount), "", amount(total),
		amount(paid), amount(balance), "", amount(commission), "", "", "",
	})
	rows.Flush()
	if err := rows.Error(); err != nil {
		return web.Fail(err)
	}

	return web.Attachment(fmt.Sprintf("salon-atenciones-%s-al-%s.csv", from, to), strings.NewReader(export.String()))
}

func amount(value numeric.Decimal) string {
	return strings.Replace(models.Bolivianos(value).String(), ".", ",", 1)
}
