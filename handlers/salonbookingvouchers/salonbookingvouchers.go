// Package salonbookingvouchers recibe la captura del comprobante con que la
// clienta pagó la seña de su cita desde la página del salón.
package salonbookingvouchers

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

type VoucherForm struct {
	Voucher *web.Upload `json:"voucher"`
	Note    *string     `json:"note"`
}

func (f *VoucherForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Voucher, rules.Required, rules.Image, rules.MaxKB(5120)).Label("el comprobante"),
		rule.Field(&f.Note, rules.MaxChars(200)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	appointment, err := actions.FindSalonAppointment(r, r.PathValue("code"))
	if err != nil {
		return web.Fail(err)
	}

	token := r.Header.Get("X-Appointment-Token")
	if token == "" {
		token = r.URL.Query().Get("token")
	}
	if !appointment.TokenMatches(token) {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[VoucherForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.AttachSalonDeposit(r, &appointment, form.Voucher, form.Note); err != nil {
		return web.Fail(err)
	}

	settings, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	updated, err := actions.FindSalonAppointment(r, appointment.Code)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(storefront.NewSalonAppointment(r, &updated, settings))
}
