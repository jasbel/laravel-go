// Package salonstylisthours guarda el horario semanal de una especialista: a qué
// hora entra y sale cada día, y cuándo almuerza.
package salonstylisthours

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// Day es el horario de un día de la semana tal como llega de la pantalla: las
// horas vienen del reloj del navegador, en «HH:MM». Un día apagado viaja igual,
// para que desmarcar el domingo lo borre de la agenda.
type Day struct {
	Weekday    int64  `json:"weekday"`
	Active     bool   `json:"active"`
	Start      string `json:"start_min"`
	End        string `json:"end_min"`
	BreakStart string `json:"break_start_min"`
	BreakEnd   string `json:"break_end_min"`
}

type HoursForm struct {
	Days []Day `json:"days"`
}

func (f *HoursForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Days, rules.Required).Label("el horario"),
	)
}

// shift traduce un día de la pantalla al turno que guarda la base, o explica qué
// está mal. Son reglas entre campos, así que no caben en Rules.
func (d Day) shift(stylistID int64) (models.SalonStylistHours, string) {
	if d.Weekday < 0 || d.Weekday > 6 {
		return models.SalonStylistHours{}, "Hay un día de la semana que no existe."
	}
	name := models.SalonWeekdayNames[d.Weekday]

	start, ok := models.SalonMinutes(d.Start)
	if !ok {
		return models.SalonStylistHours{}, "Escribe la hora de entrada de " + name + "."
	}
	end, ok := models.SalonMinutes(d.End)
	if !ok {
		return models.SalonStylistHours{}, "Escribe la hora de salida de " + name + "."
	}
	if end <= start {
		return models.SalonStylistHours{}, "La hora de salida de " + name + " debe ser posterior a la de entrada."
	}

	shift := models.SalonStylistHours{
		StylistID: stylistID,
		Weekday:   d.Weekday,
		StartMin:  start,
		EndMin:    end,
		Active:    true,
	}

	if d.BreakStart == "" && d.BreakEnd == "" {
		return shift, ""
	}

	breakStart, startOK := models.SalonMinutes(d.BreakStart)
	breakEnd, endOK := models.SalonMinutes(d.BreakEnd)
	if !startOK || !endOK {
		return models.SalonStylistHours{}, "El descanso de " + name + " necesita hora de inicio y de fin."
	}
	if breakEnd <= breakStart {
		return models.SalonStylistHours{}, "El descanso de " + name + " debe terminar después de empezar."
	}
	if breakStart < start || breakEnd > end {
		return models.SalonStylistHours{}, "El descanso de " + name + " debe caer dentro del turno."
	}
	shift.BreakStartMin = &breakStart
	shift.BreakEndMin = &breakEnd

	return shift, ""
}

func Update(r *web.Request) *web.Response {
	stylist, err := model.FromRoute[models.SalonStylist](r, "stylist")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[HoursForm]()
	if err != nil {
		return web.Fail(err)
	}

	var shifts []models.SalonStylistHours
	seen := map[int64]bool{}
	for _, day := range form.Days {
		if !day.Active {
			continue
		}
		shift, problem := day.shift(stylist.ID)
		if problem != "" {
			return web.Invalid("days", problem)
		}
		if seen[shift.Weekday] {
			return web.Invalid("days", "Un mismo día está cargado dos veces.")
		}
		seen[shift.Weekday] = true
		shifts = append(shifts, shift)
	}

	// El horario se guarda entero de una vez: se borra el anterior y se escribe
	// el nuevo, para que un día apagado desaparezca en lugar de quedar colgado.
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.SalonStylistHours]().WhereEq("stylist_id", stylist.ID).Delete(ctx); err != nil {
			return err
		}
		if len(shifts) == 0 {
			return nil
		}

		return model.InsertMany(ctx, shifts)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Horario de "+stylist.Name+" guardado.")

	return web.RedirectRoute("salon.stylists.index")
}
