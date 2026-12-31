package actions

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// SalonBooking es lo que una clienta pide: qué quiere hacerse, con quién, qué
// día y a qué hora, más de dónde llegó (el anuncio de TikTok o Facebook).
type SalonBooking struct {
	ServiceIDs []int64
	// StylistID en cero deja que el salón asigne a la especialista libre con menos
	// citas ese día.
	StylistID int64
	Date      string
	StartMin  int64
	Name      string
	Phone     string
	Source    string
	Campaign  *string
	Notes     *string
	// Manual distingue la carga del mostrador: la cajera cobra el anticipo en el
	// momento, así que la cita nace confirmada en vez de esperar un comprobante.
	Manual bool
	// Deposit es el anticipo que la cajera cobró al agendar a mano.
	Deposit *SalonCheckoutPayment
	// NoDeposit es la casilla del panel para agendar sin anticipo.
	NoDeposit bool
	// Home marca un servicio a domicilio. Solo se agenda desde el panel.
	Home *SalonHomeService
}

// SalonHomeService es lo que cambia cuando el salón va a la clienta.
type SalonHomeService struct {
	Address string
	// Team son las que van; la primera encabeza la cita.
	Team []int64
	// TravelMinutes es el viaje de ida; el de vuelta se cuenta igual.
	TravelMinutes int64
	// Minutes es cuánto dura la atención con todas trabajando a la vez. En cero es
	// la suma de los servicios.
	Minutes int64
}

// BookSalonAppointment agenda una cita. Comprueba el horario y escribe la cita
// dentro de una misma transacción, porque entre que la clienta eligió su turno y
// tocó confirmar pudo tomarlo otra.
func BookSalonAppointment(ctx context.Context, booking SalonBooking) (models.SalonAppointment, string, error) {
	if !models.IsSalonDate(booking.Date) {
		return models.SalonAppointment{}, "", rules.Fail("date", "Elige un día válido.")
	}

	name := strings.TrimSpace(booking.Name)
	if name == "" {
		return models.SalonAppointment{}, "", rules.Fail("name", "Escribe tu nombre.")
	}

	phone := models.NormalizePhone(booking.Phone)
	if len(phone) != 8 {
		return models.SalonAppointment{}, "", rules.Fail("phone", "Escribe un WhatsApp de ocho dígitos, como 70712345.")
	}

	services, err := salonServices(ctx, booking.ServiceIDs)
	if err != nil {
		return models.SalonAppointment{}, "", err
	}

	settings, err := models.LoadSalonSettings(ctx)
	if err != nil {
		return models.SalonAppointment{}, "", err
	}

	var duration int64
	subtotal := numeric.Decimal{}
	for _, service := range services {
		duration += service.DurationMinutes
		subtotal = subtotal.Add(service.Price)
	}
	subtotal = models.Bolivianos(subtotal)

	var home SalonHomeService
	if booking.Home != nil && booking.Manual {
		home = *booking.Home
		home.Address = strings.TrimSpace(home.Address)
		home.Team = distinctIDs(home.Team)
		if len(home.Team) == 0 {
			return models.SalonAppointment{}, "", rules.Fail("team", "Marca quiénes van.")
		}
		if home.Minutes > 0 {
			duration = home.Minutes
		}
		booking.StylistID = home.Team[0]
	}
	atHome := len(home.Team) > 0
	deposit := settings.Deposit(services)
	if booking.Manual && booking.NoDeposit {
		deposit = numeric.Decimal{}
	}

	// Toda cita se agenda con anticipo: la de la vitrina espera su comprobante y
	// la del mostrador lo cobra en el acto.
	var paidDeposit numeric.Decimal
	if booking.Manual && deposit.Sign() > 0 {
		if booking.Deposit == nil || booking.Deposit.Amount.Sign() <= 0 {
			return models.SalonAppointment{}, "", rules.Fail("deposit_amount", "Cobra el anticipo para agendar: mínimo "+deposit.String()+" Bs.")
		}
		paidDeposit = models.Bolivianos(booking.Deposit.Amount)
		if paidDeposit.Cmp(deposit) < 0 {
			return models.SalonAppointment{}, "", rules.Fail("deposit_amount", "El anticipo mínimo de esta cita es "+deposit.String()+" Bs.")
		}
		if paidDeposit.Cmp(subtotal) > 0 {
			return models.SalonAppointment{}, "", rules.Fail("deposit_amount", "El anticipo no puede pasar del total de la cita.")
		}
		if !isSalonMethod(booking.Deposit.Method) {
			return models.SalonAppointment{}, "", rules.Fail("deposit_method", "Elige cómo pagó el anticipo.")
		}
	}

	token, tokenHash := models.NewToken()
	now := date.Now(ctx)
	appointment := models.SalonAppointment{
		// El código definitivo es CIT-000123, que sale del id, y el id solo se
		// conoce después de insertar. La columna es única y no acepta vacío, así
		// que la fila nace con un trozo del hash del token, que es único por
		// construcción, y se renombra en la misma transacción.
		Code:            tokenHash[:16],
		TokenHash:       tokenHash,
		ClientName:      name,
		ClientPhone:     phone,
		AppointmentDate: booking.Date,
		StartMin:        booking.StartMin,
		EndMin:          booking.StartMin + duration,
		Source:          booking.Source,
		Campaign:        trimOptional(booking.Campaign),
		Subtotal:        subtotal,
		Total:           subtotal,
		Notes:           trimOptional(booking.Notes),
	}

	appointment.DepositRequired = deposit
	// Lo que se agenda desde el panel ya lo vio quien lo anotó.
	if booking.Manual {
		appointment.SeenAt = &now
	}
	switch {
	case booking.Manual && booking.NoDeposit:
		appointment.Status = models.SalonConfirmed
	case deposit.Sign() <= 0:
		appointment.Status = models.SalonPending
	case booking.Manual:
		appointment.Status = models.SalonConfirmed
		appointment.PaidAmount = paidDeposit
	default:
		expires := now.Add(settings.DepositHold())
		appointment.Status = models.SalonPendingDeposit
		appointment.DepositExpires = &expires
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		client, err := salonClientFor(ctx, name, phone, booking.Source)
		if err != nil {
			return err
		}
		appointment.ClientID = &client.ID

		// Una clienta que ya vino y no llega por una campaña es una clienta fija:
		// el balance por origen tiene que poder separarlas de las nuevas.
		if client.VisitsCount > 0 && !isSalonCampaign(booking.Source) {
			appointment.Source = models.SalonSourceRepeat
		}

		stylistID, err := salonStylistFor(ctx, booking, appointment.StartMin, appointment.EndMin)
		if err != nil {
			return err
		}
		appointment.StylistID = stylistID

		performers := make([]int64, len(services))
		outing := SalonTeamOuting{
			Date:    booking.Date,
			FromMin: appointment.StartMin - home.TravelMinutes,
			ToMin:   appointment.EndMin + home.TravelMinutes,
			Address: home.Address,
			Team:    home.Team,
		}
		if atHome {
			if err := checkSalonTeam(ctx, outing, salonOwner{}); err != nil {
				return err
			}
			if performers, err = salonTeamPerformers(ctx, home.Team, services); err != nil {
				return err
			}
		} else {
			if err := checkSalonSkills(ctx, "stylist_id", stylistID, booking.ServiceIDs); err != nil {
				return err
			}

			problem, err := SalonSlotProblem(ctx, stylistID, booking.Date, appointment.StartMin, appointment.EndMin, 0)
			if err != nil {
				return err
			}
			// En el mostrador la cajera necesita saber qué choca para ofrecer otra
			// hora; a la clienta de la vitrina le basta con elegir otro turno.
			if problem != "" && booking.Manual {
				return rules.Fail("start", problem)
			}
			if problem != "" {
				return web.Errorf(http.StatusConflict, "Ese horario se acaba de ocupar. Elige otro, por favor.")
			}
			for i := range performers {
				performers[i] = stylistID
			}
		}

		if err := model.Create(ctx, &appointment); err != nil {
			return err
		}
		// El código se escribe antes de tocar el campo: model.Update compara el
		// valor con lo que el modelo ya tiene y se salta la consulta si son iguales.
		if err := model.Update(ctx, &appointment, db.Values{"code": models.NewSalonCode(appointment.ID)}); err != nil {
			return err
		}

		items := make([]models.SalonAppointmentItem, len(services))
		for i, service := range services {
			items[i] = models.SalonAppointmentItem{
				AppointmentID:   appointment.ID,
				ServiceID:       &service.ID,
				StylistID:       performers[i],
				ServiceName:     service.Name,
				DurationMinutes: service.DurationMinutes,
				ListPrice:       service.Price,
				NetPrice:        service.Price,
				MaterialCost:    service.MaterialCost,
			}
		}

		if err := model.InsertMany(ctx, items); err != nil {
			return err
		}
		if atHome {
			if err := createSalonOuting(ctx, models.SalonOuting{
				OutingDate:    outing.Date,
				FromMin:       outing.FromMin,
				ToMin:         outing.ToMin,
				Address:       outing.Address,
				AppointmentID: &appointment.ID,
			}, outing.Team); err != nil {
				return err
			}
		}

		if paidDeposit.Sign() <= 0 {
			return nil
		}

		payment := models.SalonPayment{
			AppointmentID: appointment.ID,
			Amount:        paidDeposit,
			Method:        booking.Deposit.Method,
			IsDeposit:     true,
			Status:        models.SalonPaymentPaid,
			ReferenceNote: trimOptional(booking.Deposit.Note),
			PaidDate:      models.SalonDate(now),
			PaidAt:        &now,
			CreatedByID:   salonActor(ctx),
		}

		return model.Create(ctx, &payment)
	})
	if err != nil {
		return models.SalonAppointment{}, "", err
	}

	return appointment, token, nil
}

// AttachSalonDeposit guarda el comprobante de la seña que la clienta subió desde
// la página de su cita. Queda en revisión hasta que el salón lo mire, y mientras
// tanto la cita deja de vencer.
func AttachSalonDeposit(ctx context.Context, appointment *models.SalonAppointment, voucher *web.Upload, note *string) (models.SalonPayment, error) {
	if appointment.Status != models.SalonPendingDeposit {
		return models.SalonPayment{}, web.Errorf(http.StatusConflict, "Esta cita ya no está esperando una seña.")
	}

	open, err := model.Query[models.SalonPayment]().
		WhereEq("appointment_id", appointment.ID).
		WhereIn("status", []models.SalonPaymentStatus{models.SalonPaymentReview, models.SalonPaymentPaid}).
		Exists(ctx)
	if err != nil {
		return models.SalonPayment{}, err
	}
	if open {
		return models.SalonPayment{}, web.Errorf(http.StatusConflict, "Ya recibimos un comprobante de esta cita. Estamos revisándolo.")
	}

	// El comprobante lleva datos del banco de la clienta, así que vive en el
	// disco privado y solo sale por una ruta del panel.
	path, err := voucher.Store(ctx, storage.Use("local"), "salon/vouchers")
	if err != nil {
		return models.SalonPayment{}, err
	}

	payment := models.SalonPayment{
		AppointmentID: appointment.ID,
		Amount:        appointment.DepositRequired,
		Method:        models.SalonQR,
		IsDeposit:     true,
		Status:        models.SalonPaymentReview,
		VoucherPath:   &path,
		ReferenceNote: trimOptional(note),
		PaidDate:      models.SalonToday(ctx),
	}
	if err := model.Create(ctx, &payment); err != nil {
		storage.Use("local").Delete(ctx, path)

		return models.SalonPayment{}, err
	}

	return payment, nil
}

// VerifySalonPayment da por buena la plata de un pago: la suma a lo cobrado de la
// cita y, si estaba esperando la seña, la deja confirmada.
func VerifySalonPayment(ctx context.Context, payment *models.SalonPayment, reviewer *models.User) error {
	if payment.Status == models.SalonPaymentPaid {
		return web.Errorf(http.StatusConflict, "Ese pago ya estaba verificado.")
	}

	appointment, err := model.Find[models.SalonAppointment](ctx, payment.AppointmentID)
	if err != nil {
		return err
	}

	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		payment.Status = models.SalonPaymentPaid
		payment.PaidAt = &now
		payment.PaidDate = models.SalonDate(now)
		payment.RejectionNote = nil
		if reviewer != nil {
			payment.ReviewedByID = &reviewer.ID
		}
		if err := model.Save(ctx, payment); err != nil {
			return err
		}

		paid, err := salonPaidAmount(ctx, appointment.ID)
		if err != nil {
			return err
		}

		values := db.Values{"paid_amount": paid}
		if appointment.Status == models.SalonPendingDeposit || appointment.Status == models.SalonPending {
			values["status"] = models.SalonConfirmed
			values["deposit_expires_at"] = nil
		}

		return model.Update(ctx, &appointment, values)
	})
}

// RejectSalonPayment descarta un comprobante que no corresponde, y devuelve la
// cita a esperar su seña con un plazo nuevo.
func RejectSalonPayment(ctx context.Context, payment *models.SalonPayment, reason string, reviewer *models.User) error {
	if payment.Status == models.SalonPaymentPaid {
		return web.Errorf(http.StatusConflict, "Ese pago ya estaba verificado, así que no se puede rechazar.")
	}

	appointment, err := model.Find[models.SalonAppointment](ctx, payment.AppointmentID)
	if err != nil {
		return err
	}

	settings, err := models.LoadSalonSettings(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	clean := strings.TrimSpace(reason)

	return db.Transaction(ctx, func(ctx context.Context) error {
		payment.Status = models.SalonPaymentRejected
		payment.RejectionNote = &clean
		if reviewer != nil {
			payment.ReviewedByID = &reviewer.ID
		}
		if err := model.Save(ctx, payment); err != nil {
			return err
		}

		if appointment.Status != models.SalonPendingDeposit {
			return nil
		}

		expires := now.Add(settings.DepositHold())

		return model.Update(ctx, &appointment, db.Values{"deposit_expires_at": expires})
	})
}

// ExpireSalonDeposits libera los horarios de las reservas cuya seña nunca llegó.
// Corre cada cinco minutos desde el programador.
func ExpireSalonDeposits(ctx context.Context) error {
	now := date.Now(ctx)

	// Una cita con comprobante en revisión o ya pagado no vence: la clienta
	// cumplió, y lo que falta es que alguien lo mire.
	settled := model.Query[models.SalonPayment]().
		WhereIn("status", []models.SalonPaymentStatus{models.SalonPaymentReview, models.SalonPaymentPaid}).
		Select("appointment_id")

	_, err := model.Query[models.SalonAppointment]().
		WhereEq("status", models.SalonPendingDeposit).
		WhereNotNull("deposit_expires_at").
		WhereLt("deposit_expires_at", now).
		WhereNotIn("id", settled).
		Update(ctx, db.Values{"status": models.SalonExpired, "deposit_expires_at": nil})

	return err
}

// CancelSalonAppointment libera el horario de una cita que ya no va.
func CancelSalonAppointment(ctx context.Context, appointment *models.SalonAppointment) error {
	if !appointment.IsOpen() {
		return web.Errorf(http.StatusConflict, "La cita %s ya no está abierta.", appointment.Code)
	}

	now := date.Now(ctx)

	values := db.Values{
		"status":             models.SalonCancelled,
		"cancelled_at":       now,
		"deposit_expires_at": nil,
		// La especialista tiene que enterarse de que ya no va.
		"stylist_notified_at": nil,
	}
	// Salvo que nunca fuera firme: de esa no supo nada.
	if appointment.Status == models.SalonPendingDeposit {
		values["stylist_notified_at"] = now
	}

	return model.Update(ctx, appointment, values)
}

// MarkSalonNoShow anota que la clienta no llegó. Libera el horario y le suma un
// plantón a su ficha, que es lo que la dueña mira antes de pedirle seña.
func MarkSalonNoShow(ctx context.Context, appointment *models.SalonAppointment) error {
	if !appointment.IsOpen() {
		return web.Errorf(http.StatusConflict, "La cita %s ya no está abierta.", appointment.Code)
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, appointment, db.Values{
			"status":             models.SalonNoShow,
			"deposit_expires_at": nil,
		}); err != nil {
			return err
		}
		if appointment.ClientID == nil {
			return nil
		}

		client, err := model.Find[models.SalonClient](ctx, *appointment.ClientID)
		if err != nil {
			return err
		}

		return model.Update(ctx, &client, db.Values{"no_shows_count": client.NoShowsCount + 1})
	})
}

// ConfirmSalonAppointment es el visto bueno del salón a una cita que ya tiene su
// anticipo, después de hablar con la clienta por WhatsApp.
func ConfirmSalonAppointment(ctx context.Context, appointment *models.SalonAppointment) error {
	if appointment.Status != models.SalonPending && appointment.Status != models.SalonPendingDeposit {
		return web.Errorf(http.StatusConflict, "La cita %s ya estaba confirmada.", appointment.Code)
	}

	// Toda cita se confirma con su anticipo pagado: el botón no puede saltarse
	// la seña que la vitrina o el mostrador pidieron.
	paid, err := salonPaidAmount(ctx, appointment.ID)
	if err != nil {
		return err
	}
	if paid.Cmp(appointment.DepositRequired) < 0 {
		return rules.Fail("status", fmt.Sprintf("Falta el anticipo de %s Bs: regístralo en la ficha de la cita %s y se confirma sola.",
			models.Bolivianos(appointment.DepositRequired.Sub(paid)).String(), appointment.Code))
	}

	return model.Update(ctx, appointment, db.Values{
		"status":             models.SalonConfirmed,
		"deposit_expires_at": nil,
	})
}

// FindSalonAppointment busca una cita por su código, como la copió la clienta.
func FindSalonAppointment(ctx context.Context, code string) (models.SalonAppointment, error) {
	id := models.SalonAppointmentID(code)
	if id == 0 {
		return models.SalonAppointment{}, &db.NotFoundError{Table: "salon_appointments"}
	}

	return model.Query[models.SalonAppointment]().
		With("stylist", "items", "payments").
		Find(ctx, id)
}

// salonClientFor encuentra a la clienta por su celular o la crea. Es lo que arma
// sola la base de clientas fijas.
func salonClientFor(ctx context.Context, name, phone, source string) (models.SalonClient, error) {
	client, err := model.Query[models.SalonClient]().WhereEq("phone", phone).First(ctx)
	if err == nil {
		// El nombre se refresca: la clienta pudo haber reservado antes con un
		// apodo y ahora escribir su nombre completo.
		if client.Name != name {
			if err := model.Update(ctx, &client, db.Values{"name": name}); err != nil {
				return models.SalonClient{}, err
			}
		}

		return client, nil
	}
	if !db.IsNotFound(err) {
		return models.SalonClient{}, err
	}

	client = models.SalonClient{Name: name, Phone: phone, FirstSource: source}

	return client, model.Create(ctx, &client)
}

// salonStylistFor resuelve con quién va la cita: la elegida, o la que esté libre
// en ese rato con menos citas ese día.
func salonStylistFor(ctx context.Context, booking SalonBooking, start, end int64) (int64, error) {
	if booking.StylistID > 0 {
		return booking.StylistID, nil
	}
	if booking.Manual {
		return salonFreeStylist(ctx, booking, start, end)
	}

	available, err := SalonAvailableSlots(ctx, SalonSlotRequest{
		Date:       booking.Date,
		ServiceIDs: booking.ServiceIDs,
		StylistID:  0,
	})
	if err != nil {
		return 0, err
	}
	for _, slot := range available.Slots {
		if slot.StartMin == start && slot.EndMin == end {
			return slot.StylistID, nil
		}
	}

	return 0, web.Errorf(http.StatusConflict, "Ese horario se acaba de ocupar. Elige otro, por favor.")
}

// salonTeamPerformers reparte los servicios entre las que van: cada uno a la
// primera del equipo que lo hace.
func salonTeamPerformers(ctx context.Context, team []int64, services []models.SalonService) ([]int64, error) {
	stylists, err := model.Query[models.SalonStylist]().WhereIn("id", team).With("services").Get(ctx)
	if err != nil {
		return nil, err
	}

	performers := make([]int64, len(services))
	for i, service := range services {
		for _, id := range team {
			if slices.ContainsFunc(stylists, func(stylist models.SalonStylist) bool {
				return stylist.ID == id && salonDoesAll(stylist, []int64{service.ID})
			}) {
				performers[i] = id

				break
			}
		}
		if performers[i] == 0 {
			return nil, rules.Fail("team", "Ninguna de las que van hace "+service.Name+".")
		}
	}

	return performers, nil
}

// salonFreeStylist elige para el mostrador a la especialista libre en ese rato:
// entre las que pueden, la que tiene menos citas ese día. La hora la escribió la
// cajera, así que no tiene por qué caer en el paso de la vitrina.
func salonFreeStylist(ctx context.Context, booking SalonBooking, start, end int64) (int64, error) {
	day := booking.Date
	stylists, err := model.Query[models.SalonStylist]().WhereEq("active", true).With("services").OrderBy("name").Get(ctx)
	if err != nil {
		return 0, err
	}

	load := map[int64]int{}
	booked, err := model.Query[models.SalonAppointment]().
		Scope(models.SalonBusy).
		WhereEq("appointment_date", day).
		Get(ctx)
	if err != nil {
		return 0, err
	}
	for _, appointment := range booked {
		load[appointment.StylistID]++
	}

	chosen := int64(0)
	for _, stylist := range stylists {
		if !salonDoesAll(stylist, booking.ServiceIDs) {
			continue
		}
		problem, err := SalonSlotProblem(ctx, stylist.ID, day, start, end, 0)
		if err != nil {
			return 0, err
		}
		if problem == "" && (chosen == 0 || load[stylist.ID] < load[chosen]) {
			chosen = stylist.ID
		}
	}
	if chosen == 0 {
		return 0, rules.Fail("start", fmt.Sprintf("Ninguna especialista está libre de %s a %s. Elige otra hora.",
			models.SalonClock(start), models.SalonClock(end)))
	}

	return chosen, nil
}

// salonPaidAmount es lo cobrado de una cita: la suma de sus pagos verificados.
func salonPaidAmount(ctx context.Context, appointmentID int64) (numeric.Decimal, error) {
	paid, err := model.Query[models.SalonPayment]().
		WhereEq("appointment_id", appointmentID).
		WhereEq("status", models.SalonPaymentPaid).
		Sum[numeric.Decimal](ctx, "amount")
	if err != nil {
		return numeric.Decimal{}, err
	}

	return models.Bolivianos(paid), nil
}

// isSalonCampaign reporta si el origen viene de un anuncio: esos no se reescriben
// como «clienta fija», porque son los que miden la plata puesta en publicidad.
func isSalonCampaign(source string) bool {
	switch source {
	case models.SalonSourceTikTok, models.SalonSourceFacebook, models.SalonSourceInstagram:
		return true
	default:
		return false
	}
}
