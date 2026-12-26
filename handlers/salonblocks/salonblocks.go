// Package salonblocks guarda los ratos en que no se atiende: el día libre de
// una especialista, una capacitación o el cierre de todo el salón.
package salonblocks

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type BlockForm struct {
	// StylistID en cero cierra todo el salón ese rato.
	StylistID int64  `json:"stylist_id"`
	BlockDate string `json:"block_date"`
	WholeDay  bool   `json:"whole_day"`
	// Las horas llegan del reloj del navegador, en «HH:MM».
	Start  string  `json:"start_min"`
	End    string  `json:"end_min"`
	Reason *string `json:"reason"`
}

func (f *BlockForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BlockDate, rules.Required, rules.MaxChars(10)).Label("la fecha"),
		rule.Field(&f.StylistID, model.Exists[models.SalonStylist]()).Label("la especialista"),
		rule.Field(&f.Reason, rules.MaxChars(200)).Label("el motivo"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[BlockForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !models.IsSalonDate(form.BlockDate) {
		return web.Invalid("block_date", "Elige un día válido.")
	}

	block := models.SalonBlock{BlockDate: form.BlockDate, Reason: trimmed(form.Reason)}
	if form.StylistID > 0 {
		block.StylistID = &form.StylistID
	}

	if !form.WholeDay {
		start, startOK := models.SalonMinutes(form.Start)
		end, endOK := models.SalonMinutes(form.End)
		if !startOK || !endOK {
			return web.Invalid("start_min", "Escribe desde y hasta qué hora no se atiende, o marca el día completo.")
		}
		if end <= start {
			return web.Invalid("end_min", "La hora de fin debe ser posterior a la de inicio.")
		}
		block.StartMin = &start
		block.EndMin = &end
	}

	if err := model.Create(r, &block); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Bloqueo guardado.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	block, err := model.FromRoute[models.SalonBlock](r, "block")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &block); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Bloqueo quitado.")

	return web.Back()
}

func trimmed(value *string) *string {
	if value == nil {
		return nil
	}
	if clean := strings.TrimSpace(*value); clean != "" {
		return &clean
	}

	return nil
}
