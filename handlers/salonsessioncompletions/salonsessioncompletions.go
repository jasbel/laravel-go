// Package salonsessioncompletions da por hechas las sesiones de paquete.
package salonsessioncompletions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/saloncheckouts"
	"app/models"
)

type CompletionForm struct {
	Uses []saloncheckouts.Use `json:"uses"`
	// Lines trae, por línea de la sesión, quién asistió.
	Lines []Line `json:"lines"`
}

type Line struct {
	ItemID     int64                      `json:"item_id"`
	Assistants []saloncheckouts.Assistant `json:"assistants"`
}

func Store(r *web.Request) *web.Response {
	appointment, err := model.FromRoute[models.SalonAppointment](r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CompletionForm]()
	if err != nil {
		return web.Fail(err)
	}

	assistants := map[int64][]actions.SalonAssistant{}
	for _, line := range form.Lines {
		for _, assistant := range line.Assistants {
			assistants[line.ItemID] = append(assistants[line.ItemID], actions.SalonAssistant{
				StylistID:        assistant.StylistID,
				Amount:           assistant.Amount,
				CommissionRate:   assistant.CommissionRate,
				CommissionAmount: assistant.CommissionAmount,
			})
		}
	}

	if models.CurrentUser(r).IsSalonCashier() {
		for _, helpers := range assistants {
			for i := range helpers {
				helpers[i].CommissionRate, helpers[i].CommissionAmount = nil, nil
			}
		}
	}

	err = actions.CompleteSalonPackageSession(r, &appointment, actions.SalonSessionDone{
		Uses:       saloncheckouts.ProductUses(form.Uses),
		Assistants: assistants,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sesión marcada como hecha.")

	return web.Back()
}
