// Package salonbookings atiende las reservas que llegan de la página del salón:
// el enlace que el salón pone en su bio de TikTok y Facebook. Nadie necesita
// cuenta ni contraseña, solo su nombre y su WhatsApp.
package salonbookings

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/storefront"
)

type BookingForm struct {
	Services  []int64 `json:"services"`
	StylistID int64   `json:"stylist_id"`
	Date      string  `json:"date"`
	// Start llega como el reloj que la clienta tocó: «09:30».
	Start string  `json:"start"`
	Name  string  `json:"name"`
	Phone string  `json:"phone"`
	Notes *string `json:"notes"`
	// Source y Campaign son el rastro del anuncio: la página los guarda del
	// utm_source y utm_campaign con que llegó la visita.
	Source   string  `json:"source"`
	Campaign *string `json:"campaign"`
}

func (f *BookingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Services, rules.Required).Label("los servicios"),
		rule.Field(&f.Date, rules.Required, rules.MaxChars(10)).Label("el día"),
		rule.Field(&f.Start, rules.Required, rules.MaxChars(5)).Label("la hora"),
		rule.Field(&f.Name, rules.Required, rules.MaxChars(150)).Label("tu nombre"),
		rule.Field(&f.Phone, rules.Required, rules.Phone).Label("tu WhatsApp"),
		rule.Field(&f.Notes, rules.MaxChars(400)).Label("la nota"),
		rule.Field(&f.Source, rules.OneOf(models.SalonSources...)).Label("el origen"),
		rule.Field(&f.Campaign, rules.MaxChars(100)).Label("la campaña"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[BookingForm]()
	if err != nil {
		return web.Fail(err)
	}

	start, ok := models.SalonMinutes(form.Start)
	if !ok {
		return web.Invalid("start", "Elige un horario de la lista.")
	}

	source := form.Source
	if source == "" {
		source = models.SalonSourceOther
	}

	appointment, token, err := actions.BookSalonAppointment(r, actions.SalonBooking{
		ServiceIDs: form.Services,
		StylistID:  form.StylistID,
		Date:       form.Date,
		StartMin:   start,
		Name:       form.Name,
		Phone:      form.Phone,
		Source:     source,
		Campaign:   form.Campaign,
		Notes:      form.Notes,
	})
	if err != nil {
		return web.Fail(err)
	}

	settings, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	full, err := actions.FindSalonAppointment(r, appointment.Code)
	if err != nil {
		return web.Fail(err)
	}

	// El token viaja una sola vez: es la llave del enlace con el que la clienta
	// vuelve a su cita, y de él solo queda guardado el hash.
	return web.Created(map[string]any{
		"appointment": storefront.NewSalonAppointment(r, &full, settings),
		"token":       token,
	})
}

func Show(r *web.Request) *web.Response {
	appointment, err := actions.FindSalonAppointment(r, r.PathValue("code"))
	if err != nil {
		return web.Fail(err)
	}

	// Sin la llave correcta la cita no existe: no se confirma ni se niega que ese
	// código exista, para que nadie recorra los códigos a ver qué encuentra.
	if !appointment.TokenMatches(token(r)) {
		return web.Abort(http.StatusNotFound)
	}

	settings, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(storefront.NewSalonAppointment(r, &appointment, settings))
}

// token es la llave del enlace de la cita, por la cabecera o por la dirección.
func token(r *web.Request) string {
	if header := r.Header.Get("X-Appointment-Token"); header != "" {
		return header
	}

	return r.URL.Query().Get("token")
}
