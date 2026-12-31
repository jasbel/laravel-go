// Package salonstylists administra a quienes atienden en el salón: su
// porcentaje de comisión, su horario semanal y los ratos en que no están.
package salonstylists

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type StylistForm struct {
	Name                 string          `json:"name"`
	Phone                *string         `json:"phone"`
	Specialty            *string         `json:"specialty"`
	Color                string          `json:"color"`
	CommissionRate       numeric.Decimal `json:"commission_rate"`
	Active               bool            `json:"active"`
	AcceptsOnlineBooking bool            `json:"accepts_online_booking"`
}

func (f *StylistForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(120)).Label("el nombre"),
		rule.Field(&f.Phone, rules.MaxChars(30)).Label("el celular"),
		rule.Field(&f.Specialty, rules.MaxChars(120)).Label("la especialidad"),
		rule.Field(&f.Color, rules.Required, rules.MaxChars(16)).Label("el color"),
		rule.Field(&f.CommissionRate, rules.Required).Label("el porcentaje de comisión"),
	)
}

func (f *StylistForm) apply(stylist *models.SalonStylist) {
	stylist.Name = strings.TrimSpace(f.Name)
	stylist.Specialty = trimmed(f.Specialty)
	stylist.Color = strings.TrimSpace(f.Color)
	stylist.CommissionRate = models.Bolivianos(f.CommissionRate)
	stylist.Active = f.Active
	stylist.AcceptsOnlineBooking = f.AcceptsOnlineBooking

	if phone := trimmed(f.Phone); phone != nil {
		normalized := models.NormalizePhone(*phone)
		stylist.Phone = &normalized
	} else {
		stylist.Phone = nil
	}
}

func Index(r *web.Request) *web.Response {
	stylists, err := model.Query[models.SalonStylist]().
		With("hours", "services").
		OrderByDesc("active").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Los bloqueos que se muestran son los de aquí en adelante: los de la semana
	// pasada ya no cambian nada en la agenda.
	blocks, err := model.Query[models.SalonBlock]().
		Where("block_date", ">=", models.SalonToday(r)).
		With("stylist").
		OrderBy("block_date").
		OrderBy("start_min").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	salonServices, err := model.Query[models.SalonService]().
		WhereEq("active", true).
		OrderBy("sort_order").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Stylists/Index", inertia.Props{
		"services": salonServices,
		"stylists": stylists,
		"blocks":   blocks,
		"weekdays": models.SalonWeekdayNames,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StylistForm]()
	if err != nil {
		return web.Fail(err)
	}
	if message := checkRate(form.CommissionRate); message != "" {
		return web.Invalid("commission_rate", message)
	}

	var stylist models.SalonStylist
	form.apply(&stylist)
	if err := model.Create(r, &stylist); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Especialista agregada.")

	return web.RedirectRoute("salon.stylists.index")
}

func Update(r *web.Request) *web.Response {
	stylist, err := model.FromRoute[models.SalonStylist](r, "stylist")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StylistForm]()
	if err != nil {
		return web.Fail(err)
	}
	if message := checkRate(form.CommissionRate); message != "" {
		return web.Invalid("commission_rate", message)
	}

	form.apply(&stylist)
	if err := model.Save(r, &stylist); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Especialista actualizada.")

	return web.RedirectRoute("salon.stylists.index")
}

func Destroy(r *web.Request) *web.Response {
	stylist, err := model.FromRoute[models.SalonStylist](r, "stylist")
	if err != nil {
		return web.Fail(err)
	}

	// Una especialista con citas no se borra: su historial sostiene las comisiones y
	// los balances ya cerrados. Se apaga, y deja de aparecer en la agenda.
	booked, err := model.Query[models.SalonAppointment]().WhereEq("stylist_id", stylist.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if booked {
		return web.Invalid("name", "Esa especialista ya atendió citas, así que no se puede borrar. Desactívala para sacarla de la agenda.")
	}

	if err := model.Delete(r, &stylist); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Especialista eliminada.")

	return web.RedirectRoute("salon.stylists.index")
}

func checkRate(rate numeric.Decimal) string {
	if rate.Sign() < 0 || rate.Cmp(numeric.FromInt(100)) > 0 {
		return "El porcentaje de comisión debe estar entre 0 y 100."
	}

	return ""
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
