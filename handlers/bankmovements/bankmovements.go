package bankmovements

import (
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/acquirer"
	"app/models"
	"app/services"
)

type Filters struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Index muestra el extracto de la cuenta que recibe los cobros por QR.
func Index(r *web.Request) *web.Response {
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	today := date.Now(r).In(models.SalonLocation())
	to := day(filters.To, today)
	from := day(filters.From, to.AddDate(0, 0, -6))

	var account *acquirer.Account
	failure := ""
	statement, ok := services.From(r).QR.(acquirer.Statement)
	switch {
	case !ok:
		failure = "El banco configurado no ofrece movimientos (el sandbox no tiene cuenta)."
	default:
		found, err := statement.Movements(r, from, to)
		if err != nil {
			slog.ErrorContext(r, "Consultando movimientos.", "error", err)
			failure = "El banco no respondió los movimientos. Intenta de nuevo en un momento."
		} else {
			account = &found
		}
	}

	return inertia.Render("Bank/Movements", inertia.Props{
		"account": account,
		"from":    from.Format(time.DateOnly),
		"to":      to.Format(time.DateOnly),
		"failure": failure,
	})
}

func day(value string, fallback time.Time) time.Time {
	parsed, err := time.ParseInLocation(time.DateOnly, value, models.SalonLocation())
	if err != nil {
		return fallback
	}

	return parsed
}
