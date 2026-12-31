// Package salonappointments es la agenda del salón desde el panel: el día de
// trabajo, la carga rápida de una cita del mostrador y las acciones de un toque
// (confirmar, cancelar, anotar que no llegó).
package salonappointments

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/backoffice"
	"app/models"
	"app/rules"
	"app/services"
)

// Filters es el día que la agenda muestra y la especialista por la que filtra.
type Filters struct {
	Date      string `json:"date"`
	StylistID int64  `json:"stylist_id"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Max(10)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	day := filters.Date
	if !models.IsSalonDate(day) {
		day = models.SalonToday(r)
	}

	query := model.Query[models.SalonAppointment]().
		WhereEq("appointment_date", day).
		With("stylist", "items", "client").
		OrderBy("start_min")
	appointments, err := query.With("outing.stylists.stylist").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	// Quien sale a domicilio también ve la cita que encabeza otra.
	if filters.StylistID > 0 {
		appointments = slices.DeleteFunc(appointments, func(appointment models.SalonAppointment) bool {
			return appointment.StylistID != filters.StylistID &&
				(appointment.Outing == nil || !appointment.Outing.Includes(filters.StylistID))
		})
	}

	outings, err := actions.SalonOutingsOn(r, day)
	if err != nil {
		return web.Fail(err)
	}
	blocks, err := model.Query[models.SalonBlock]().WhereEq("block_date", day).With("stylist").OrderBy("start_min").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	stylists, err := model.Query[models.SalonStylist]().WhereEq("active", true).With("services").OrderBy("name").Get(r)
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

	settings, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	clients, err := models.SalonClientBook(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Agenda/Index", backoffice.SalonProps(r, inertia.Props{
		"clients":      clients,
		"outings":      outings,
		"blocks":       blocks,
		"date":         day,
		"stylistId":    filters.StylistID,
		"appointments": appointments,
		"stylists":     stylists,
		"services":     salonServices,
		"settings":     settings,
		"sources":      models.SalonSources,
		"methods":      models.SalonPaymentMethods,
		"storefront":   services.From(r).StorefrontURL,
	}))
}

// ManualBooking es la cita que el salón carga a mano: la que llegó por WhatsApp
// o la clienta que entró sin aviso.
type ManualBooking struct {
	Services  []int64 `json:"services"`
	StylistID int64   `json:"stylist_id"`
	Date      string  `json:"date"`
	Start     string  `json:"start"`
	Name      string  `json:"name"`
	Phone     string  `json:"phone"`
	Source    string  `json:"source"`
	Notes     *string `json:"notes"`
	// El anticipo que la cajera cobró al agendar.
	DepositAmount numeric.Decimal `json:"deposit_amount"`
	DepositMethod string          `json:"deposit_method"`
	DepositNote   *string         `json:"deposit_note"`
	// NoDeposit agenda sin anticipo, para la clienta que no lo va a pagar.
	NoDeposit bool `json:"no_deposit"`
	// Servicio a domicilio: a dónde, quiénes van, el viaje y lo que dura.
	AtHome        bool    `json:"at_home"`
	Address       string  `json:"address"`
	Team          []int64 `json:"team"`
	TravelMinutes int64   `json:"travel_minutes"`
	Duration      string  `json:"duration"`
}

func (f *ManualBooking) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Services, rules.Required).Label("los servicios"),
		rule.Field(&f.StylistID, rule.When(f.StylistID > 0, model.Exists[models.SalonStylist]())).Label("la especialista"),
		rule.Field(&f.Date, rules.Required, rules.MaxChars(10)).Label("el día"),
		rule.Field(&f.Start, rules.Required, rules.MaxChars(5)).Label("la hora"),
		rule.Field(&f.Name, rules.Required, rules.MaxChars(150)).Label("el nombre de la clienta"),
		rule.Field(&f.Phone, rules.Required, rules.Phone).Label("el WhatsApp"),
		rule.Field(&f.Source, rules.Required, rules.OneOf(models.SalonSources...)).Label("el origen"),
		rule.Field(&f.Notes, rules.MaxChars(400)).Label("la nota"),
		rule.Field(&f.DepositNote, rules.MaxChars(200)).Label("la referencia del anticipo"),
		rule.Field(&f.Address, rules.MaxChars(255)).Label("la dirección"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ManualBooking]()
	if err != nil {
		return web.Fail(err)
	}

	start, ok := models.SalonMinutes(form.Start)
	if !ok {
		return web.Invalid("start", "Escribe la hora de la cita, como 09:30.")
	}

	var home *actions.SalonHomeService
	if form.AtHome {
		minutes, ok := actions.SalonDurationMinutes(form.Duration)
		if !ok {
			return web.Invalid("duration", "Escribe cuánto dura, como 3:00.")
		}
		if form.TravelMinutes < 0 || form.TravelMinutes > 480 {
			return web.Invalid("travel_minutes", "El viaje va de 0 a 480 minutos.")
		}
		home = &actions.SalonHomeService{
			Address:       form.Address,
			Team:          form.Team,
			TravelMinutes: form.TravelMinutes,
			Minutes:       minutes,
		}
	}

	appointment, _, err := actions.BookSalonAppointment(r, actions.SalonBooking{
		Home:       home,
		ServiceIDs: form.Services,
		StylistID:  form.StylistID,
		Date:       form.Date,
		StartMin:   start,
		Name:       form.Name,
		Phone:      form.Phone,
		Source:     form.Source,
		Notes:      form.Notes,
		Manual:     true,
		NoDeposit:  form.NoDeposit,
		Deposit: &actions.SalonCheckoutPayment{
			Amount: form.DepositAmount,
			Method: form.DepositMethod,
			Note:   form.DepositNote,
		},
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cita "+appointment.Code+" agendada.")

	return web.Redirect("/salon/agenda?date=" + appointment.AppointmentDate)
}

func Show(r *web.Request) *web.Response {
	appointment, err := model.Query[models.SalonAppointment]().
		With("stylist", "client", "items.stylist", "items.service", "payments.created_by", "outing.stylists.stylist").
		FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}

	stylists, err := model.Query[models.SalonStylist]().WhereEq("active", true).With("services").OrderBy("name").Get(r)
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

	settings, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	corrections, err := model.Query[models.AuditLog]().
		WhereEq("subject_type", models.AuditSubjectSalonAppointment).
		WhereEq("subject_id", appointment.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Lo que impide corregir se le dice a quien mira, en vez de esconder el botón
	// sin explicación.
	correction := ""
	if appointment.Status == models.SalonCompleted {
		if err := actions.CheckSalonCorrection(r, models.CurrentUser(r), appointment); err != nil {
			correction = err.Error()
		}
	}

	shelf, err := models.SalonShelf(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	used, err := model.Query[models.SalonStockMovement]().
		WhereEq("appointment_id", appointment.ID).
		WhereIn("kind", []string{models.SalonStockUse, models.SalonStockSale}).
		With("product").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if models.CurrentUser(r).IsSalonCashier() {
		for i := range used {
			used[i].UnitCost = numeric.Decimal{}
		}
	}

	serviceUses, err := models.SalonServiceUses(r)
	if err != nil {
		return web.Fail(err)
	}

	refunds, err := model.Query[models.SalonRefund]().
		WhereEq("appointment_id", appointment.ID).
		With("created_by").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var booking *models.SalonPackageBooking
	if appointment.PackageBookingID != nil {
		found, err := model.Find[models.SalonPackageBooking](r, *appointment.PackageBookingID)
		if err != nil {
			return web.Fail(err)
		}
		booking = &found
	}

	return inertia.Render("Salon/Appointments/Show", backoffice.SalonProps(r, inertia.Props{
		"packageBooking":  booking,
		"serviceUses":     serviceUses,
		"refunds":         refunds,
		"refundMethods":   models.SalonOutflowMethods,
		"products":        shelf,
		"used":            used,
		"corrections":     corrections,
		"correctionBlock": correction,
		"appointment":     appointment,
		"stylists":        stylists,
		"services":        salonServices,
		"settings":        settings,
		"discountReasons": models.SalonDiscountReasons,
		"methods":         models.SalonPaymentMethods,
		"today":           models.SalonToday(r),
	}))
}

// StatusChange es la acción de un toque que la agenda aplica a una cita.
type StatusChange struct {
	Status string `json:"status"`
}

func (f *StatusChange) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rules.Required, rules.OneOf("confirmed", "no_show", "cancelled")).Label("el estado"),
	)
}

func Update(r *web.Request) *web.Response {
	appointment, err := model.FromRoute[models.SalonAppointment](r, "appointment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StatusChange]()
	if err != nil {
		return web.Fail(err)
	}

	var message string
	switch models.SalonAppointmentStatus(form.Status) {
	case models.SalonConfirmed:
		err, message = actions.ConfirmSalonAppointment(r, &appointment), "Cita confirmada."
	case models.SalonNoShow:
		err, message = actions.MarkSalonNoShow(r, &appointment), "Anotado: la clienta no llegó."
	case models.SalonCancelled:
		err, message = actions.CancelSalonAppointment(r, &appointment), "Cita cancelada y horario liberado."
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", message)

	return web.Back()
}
