// Package salonstylistservices guarda qué servicios hace una especialista y
// cuánto gana por cada uno.
package salonstylistservices

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Terms es un servicio de la lista. Sin porcentaje ni monto gana lo habitual.
type Terms struct {
	ServiceID        int64            `json:"service_id"`
	CommissionRate   *numeric.Decimal `json:"commission_rate"`
	CommissionAmount *numeric.Decimal `json:"commission_amount"`
}

type ServicesForm struct {
	// Services vacío es «hace todo».
	Services []Terms `json:"services"`
}

func (f *ServicesForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Services, rule.Max(500)),
	)
}

// problem explica qué está mal en una línea, o vacío si está bien.
func (t Terms) problem(service models.SalonService) string {
	if t.CommissionRate != nil && t.CommissionAmount != nil {
		return service.Name + ": pon porcentaje o monto fijo, no los dos."
	}
	if rate := t.CommissionRate; rate != nil && (rate.Sign() < 0 || rate.Cmp(numeric.FromInt(100)) > 0) {
		return service.Name + ": el porcentaje debe estar entre 0 y 100."
	}
	if amount := t.CommissionAmount; amount != nil && (amount.Sign() < 0 || amount.Cmp(service.Price) > 0) {
		return service.Name + ": el monto fijo debe estar entre 0 y el precio."
	}

	return ""
}

func Update(r *web.Request) *web.Response {
	stylist, err := model.FromRoute[models.SalonStylist](r, "stylist")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ServicesForm]()
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]models.SalonStylistService, 0, len(form.Services))
	seen := map[int64]bool{}
	for _, terms := range form.Services {
		service, err := model.Find[models.SalonService](r, terms.ServiceID)
		if db.IsNotFound(err) {
			return web.Invalid("services", "Uno de los servicios ya no existe.")
		}
		if err != nil {
			return web.Fail(err)
		}
		if message := terms.problem(service); message != "" {
			return web.Invalid("services", message)
		}
		if seen[service.ID] {
			return web.Invalid("services", service.Name+" está anotado dos veces.")
		}
		seen[service.ID] = true
		rows = append(rows, models.SalonStylistService{
			StylistID:        stylist.ID,
			ServiceID:        service.ID,
			CommissionRate:   terms.CommissionRate,
			CommissionAmount: terms.CommissionAmount,
		})
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.SalonStylistService]().WhereEq("stylist_id", stylist.ID).Delete(ctx); err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}

		return model.InsertMany(ctx, rows)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Servicios de "+stylist.Name+" guardados.")

	return web.RedirectRoute("salon.stylists.index")
}
