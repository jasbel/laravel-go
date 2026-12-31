package actions

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// SalonPackageOrder es la reserva de un paquete: para quién, cuándo es el evento
// y cuántas acompañantes van.
type SalonPackageOrder struct {
	PackageID  int64
	Name       string
	Phone      string
	EventDate  string
	Source     string
	Companions int64
	Notes      *string
}

// BookSalonPackage reserva un paquete y reparte su precio entre los servicios de
// cada persona. Las líneas quedan copiadas: cambiar el catálogo no las toca.
func BookSalonPackage(ctx context.Context, order SalonPackageOrder) (models.SalonPackageBooking, error) {
	var booking models.SalonPackageBooking

	name := strings.TrimSpace(order.Name)
	if name == "" {
		return booking, rules.Fail("name", "Escribe el nombre de la clienta.")
	}
	phone := models.NormalizePhone(order.Phone)
	if len(phone) != 8 {
		return booking, rules.Fail("phone", "Escribe un WhatsApp de ocho dígitos, como 70712345.")
	}
	if !models.IsSalonDate(order.EventDate) {
		return booking, rules.Fail("event_date", "Elige el día del evento.")
	}
	if order.Companions < 0 || order.Companions > 20 {
		return booking, rules.Fail("companions", "Las acompañantes van de 0 a 20.")
	}

	pack, err := model.Query[models.SalonPackage]().With("services.service").Find(ctx, order.PackageID)
	if db.IsNotFound(err) || (err == nil && !pack.Active) {
		return booking, rules.Fail("package_id", "Elige un paquete del catálogo.")
	}
	if err != nil {
		return booking, err
	}

	lines, err := salonPersonLines(pack, models.SalonBride, false, pack.BasePrice)
	if err != nil {
		return booking, err
	}
	for i := int64(1); i <= order.Companions; i++ {
		more, err := salonPersonLines(pack, salonCompanion(i), true, pack.PersonPrice)
		if err != nil {
			return booking, err
		}
		lines = append(lines, more...)
	}

	booking = models.SalonPackageBooking{
		PackageID:   &pack.ID,
		PackageName: pack.Name,
		ClientName:  name,
		ClientPhone: phone,
		EventDate:   order.EventDate,
		Source:      order.Source,
		Companions:  order.Companions,
		BasePrice:   pack.BasePrice,
		PersonPrice: pack.PersonPrice,
		Total:       salonLinesTotal(lines),
		Status:      models.SalonPackageBooked,
		Notes:       trimOptional(order.Notes),
		CreatedByID: salonActor(ctx),
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		client, err := salonClientFor(ctx, name, phone, order.Source)
		if err != nil {
			return err
		}
		booking.ClientID = &client.ID
		if err := model.Create(ctx, &booking); err != nil {
			return err
		}
		for i := range lines {
			lines[i].BookingID = booking.ID
		}

		return model.InsertMany(ctx, lines)
	})

	return booking, err
}

func salonCompanion(number int64) string {
	return fmt.Sprintf("Acompañante %d", number)
}

// salonPersonLines reparte el precio de una persona entre sus servicios según el
// precio normal de cada uno. El redondeo cae en la última línea.
func salonPersonLines(pack models.SalonPackage, person string, companion bool, price numeric.Decimal) ([]models.SalonPackageLine, error) {
	included := []models.SalonService{}
	normal := numeric.Decimal{}
	for _, entry := range pack.Services {
		if entry.ForCompanion == companion && entry.Service != nil {
			included = append(included, *entry.Service)
			normal = normal.Add(entry.Service.Price)
		}
	}
	if len(included) == 0 || normal.Sign() <= 0 {
		return nil, rules.Fail("companions", "El paquete no tiene servicios para "+strings.ToLower(person)+".")
	}

	lines := make([]models.SalonPackageLine, len(included))
	assigned := numeric.Decimal{}
	for i, service := range included {
		share := models.Bolivianos(price.Sub(assigned))
		if i < len(included)-1 {
			share = models.Bolivianos(price.Mul(service.Price).Div(normal, 4))
		}
		assigned = assigned.Add(share)
		lines[i] = models.SalonPackageLine{
			Person:      person,
			ServiceID:   &service.ID,
			ServiceName: service.Name,
			Price:       share,
		}
	}

	return lines, nil
}

func salonLinesTotal(lines []models.SalonPackageLine) numeric.Decimal {
	total := numeric.Decimal{}
	for _, line := range lines {
		total = total.Add(line.Price)
	}

	return models.Bolivianos(total)
}

func checkSalonPackageOpen(booking models.SalonPackageBooking) error {
	if booking.Status == models.SalonPackageCancelled {
		return web.Errorf(http.StatusConflict, "La reserva %s está cancelada.", booking.Code())
	}

	return nil
}

// AddSalonPackageCompanion suma una persona al paquete, al precio que se acordó
// al reservar.
func AddSalonPackageCompanion(ctx context.Context, booking *models.SalonPackageBooking) error {
	if err := checkSalonPackageOpen(*booking); err != nil {
		return err
	}
	if booking.PackageID == nil {
		return rules.Fail("companions", "El paquete ya no está en el catálogo: agrega sus servicios como extras.")
	}
	pack, err := model.Query[models.SalonPackage]().With("services.service").Find(ctx, *booking.PackageID)
	if err != nil {
		return err
	}
	lines, err := model.Query[models.SalonPackageLine]().WhereEq("booking_id", booking.ID).Get(ctx)
	if err != nil {
		return err
	}
	taken := map[string]bool{}
	for _, line := range lines {
		taken[line.Person] = true
	}
	number := int64(1)
	for taken[salonCompanion(number)] {
		number++
	}
	added, err := salonPersonLines(pack, salonCompanion(number), true, booking.PersonPrice)
	if err != nil {
		return err
	}
	for i := range added {
		added[i].BookingID = booking.ID
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.InsertMany(ctx, added); err != nil {
			return err
		}

		return refreshSalonPackage(ctx, booking)
	})
}

// AddSalonPackageExtra suma a una persona un servicio fuera del paquete, a su
// precio normal.
func AddSalonPackageExtra(ctx context.Context, booking *models.SalonPackageBooking, person string, serviceID int64) error {
	if err := checkSalonPackageOpen(*booking); err != nil {
		return err
	}
	known, err := model.Query[models.SalonPackageLine]().WhereEq("booking_id", booking.ID).WhereEq("person", person).Exists(ctx)
	if err != nil {
		return err
	}
	if !known {
		return rules.Fail("person", "Elige para quién es el extra.")
	}
	service, err := model.Find[models.SalonService](ctx, serviceID)
	if db.IsNotFound(err) {
		return rules.Fail("service_id", "Elige el servicio.")
	}
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &models.SalonPackageLine{
			BookingID:   booking.ID,
			Person:      person,
			ServiceID:   &service.ID,
			ServiceName: service.Name,
			Price:       service.Price,
			IsExtra:     true,
		}); err != nil {
			return err
		}

		return refreshSalonPackage(ctx, booking)
	})
}

// RemoveSalonPackageLine quita un extra, o a una acompañante entera, mientras no
// tenga cita.
func RemoveSalonPackageLine(ctx context.Context, booking *models.SalonPackageBooking, line models.SalonPackageLine) error {
	if err := checkSalonPackageOpen(*booking); err != nil {
		return err
	}
	if !line.IsExtra && line.Person == models.SalonBride {
		return rules.Fail("line", "Lo que incluye el paquete de la novia no se quita.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		query := model.Query[models.SalonPackageLine]().WhereEq("booking_id", booking.ID)
		if line.IsExtra {
			query = query.WhereEq("id", line.ID)
		} else {
			query = query.WhereEq("person", line.Person)
		}
		doomed, err := query.Get(ctx)
		if err != nil {
			return err
		}
		ids := make([]int64, len(doomed))
		for i, item := range doomed {
			ids[i] = item.ID
			taken, err := salonLineTaken(ctx, item)
			if err != nil {
				return err
			}
			if taken {
				return rules.Fail("line", "Ya tiene cita: cancélala antes de quitarlo.")
			}
		}
		if _, err := model.Query[models.SalonPackageLine]().WhereIn("id", ids).Delete(ctx); err != nil {
			return err
		}
		if err := refreshSalonPackage(ctx, booking); err != nil {
			return err
		}
		if booking.Total.Cmp(booking.PaidAmount) < 0 {
			return rules.Fail("line", "Ya pagó más de lo que quedaría el paquete.")
		}

		return nil
	})
}

// refreshSalonPackage recalcula el total y las acompañantes desde las líneas.
func refreshSalonPackage(ctx context.Context, booking *models.SalonPackageBooking) error {
	lines, err := model.Query[models.SalonPackageLine]().WhereEq("booking_id", booking.ID).Get(ctx)
	if err != nil {
		return err
	}
	people := map[string]bool{}
	for _, line := range lines {
		if line.Person != models.SalonBride {
			people[line.Person] = true
		}
	}

	return model.Update(ctx, booking, db.Values{"total": salonLinesTotal(lines), "companions": int64(len(people))})
}

// salonLineTaken reporta si la línea tiene una cita que sigue en pie; una cita
// cancelada o a la que no llegó la deja otra vez por agendar.
func salonLineTaken(ctx context.Context, line models.SalonPackageLine) (bool, error) {
	if line.AppointmentID == nil {
		return false, nil
	}

	return model.Query[models.SalonAppointment]().
		Scope(models.SalonBusy).
		WhereEq("id", *line.AppointmentID).
		Exists(ctx)
}

// SalonPackageSession agenda algunas líneas de una persona en un rato.
type SalonPackageSession struct {
	LineIDs   []int64
	StylistID int64
	Date      string
	StartMin  int64
	// Commissions cambia el monto fijo de una línea para esta reserva.
	Commissions map[int64]numeric.Decimal
	Notes       *string
}

// ScheduleSalonPackageSession crea la cita de una sesión del paquete. No pide
// anticipo: la plata se cobra por el paquete.
func ScheduleSalonPackageSession(ctx context.Context, booking *models.SalonPackageBooking, session SalonPackageSession) (models.SalonAppointment, error) {
	var appointment models.SalonAppointment
	if err := checkSalonPackageOpen(*booking); err != nil {
		return appointment, err
	}
	if !models.IsSalonDate(session.Date) || session.Date < models.SalonToday(ctx) {
		return appointment, rules.Fail("date", "Elige hoy o un día que venga.")
	}
	if len(session.LineIDs) == 0 {
		return appointment, rules.Fail("lines", "Marca qué se va a hacer en esta sesión.")
	}

	stylist, err := model.Find[models.SalonStylist](ctx, session.StylistID)
	if db.IsNotFound(err) || (err == nil && !stylist.Active) {
		return appointment, rules.Fail("stylist_id", "Elige la especialista.")
	}
	if err != nil {
		return appointment, err
	}

	_, tokenHash := models.NewToken()

	err = db.Transaction(ctx, func(ctx context.Context) error {
		lines, err := model.Query[models.SalonPackageLine]().
			WhereEq("booking_id", booking.ID).
			WhereIn("id", session.LineIDs).
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return err
		}
		if len(lines) != len(session.LineIDs) {
			return rules.Fail("lines", "Alguno de los servicios ya no está en la reserva.")
		}

		var minutes int64
		items := make([]models.SalonAppointmentItem, len(lines))
		for i, line := range lines {
			if line.Person != lines[0].Person {
				return rules.Fail("lines", "Cada sesión es de una sola persona.")
			}
			taken, err := salonLineTaken(ctx, line)
			if err != nil {
				return err
			}
			if taken {
				return rules.Fail("lines", line.ServiceName+" ya tiene cita.")
			}
			if line.ServiceID == nil {
				return rules.Fail("lines", line.ServiceName+" ya no está en el catálogo.")
			}
			service, err := model.Find[models.SalonService](ctx, *line.ServiceID)
			if err != nil {
				return err
			}

			if err := checkSalonSkills(ctx, "stylist_id", stylist.ID, []int64{service.ID}); err != nil {
				return err
			}

			var override *numeric.Decimal
			if amount, ok := session.Commissions[line.ID]; ok {
				if amount.Sign() < 0 || amount.Cmp(line.Price) > 0 {
					return rules.Fail("commissions", "La comisión fija tiene que estar entre 0 y la parte del servicio.")
				}
				override = &amount
			}
			rate, fixed, err := salonSessionCommission(ctx, booking.PackageID, service, stylist, line.Price, override)
			if err != nil {
				return err
			}

			minutes += service.DurationMinutes
			items[i] = models.SalonAppointmentItem{
				ServiceID:       &service.ID,
				StylistID:       stylist.ID,
				ServiceName:     service.Name,
				DurationMinutes: service.DurationMinutes,
				ListPrice:       line.Price,
				NetPrice:        line.Price,
				MaterialCost:    service.MaterialCost,
				CommissionRate:  rate,
				CommissionFixed: fixed,
				LineGroup:       int64(i + 1),
			}
		}

		end := session.StartMin + minutes
		problem, err := salonSlotProblem(ctx, stylist.ID, session.Date, session.StartMin, end, salonOwner{booking: booking.ID})
		if err != nil {
			return err
		}
		if problem != "" {
			return rules.Fail("start", problem)
		}

		total := salonLinesTotal(lines)
		person := lines[0].Person
		appointment = models.SalonAppointment{
			Code:             tokenHash[:16],
			TokenHash:        tokenHash,
			ClientID:         booking.ClientID,
			ClientName:       booking.ClientName,
			ClientPhone:      booking.ClientPhone,
			StylistID:        stylist.ID,
			AppointmentDate:  session.Date,
			StartMin:         session.StartMin,
			EndMin:           end,
			Status:           models.SalonConfirmed,
			Source:           booking.Source,
			Subtotal:         total,
			Total:            total,
			Notes:            trimOptional(session.Notes),
			PackageBookingID: &booking.ID,
			PersonLabel:      &person,
		}
		now := date.Now(ctx)
		appointment.SeenAt = &now
		if err := model.Create(ctx, &appointment); err != nil {
			return err
		}
		if err := model.Update(ctx, &appointment, db.Values{"code": models.NewSalonCode(appointment.ID)}); err != nil {
			return err
		}
		for i := range items {
			items[i].AppointmentID = appointment.ID
		}
		if err := model.InsertMany(ctx, items); err != nil {
			return err
		}

		_, err = model.Query[models.SalonPackageLine]().
			WhereIn("id", session.LineIDs).
			Update(ctx, db.Values{"appointment_id": appointment.ID})

		return err
	})

	return appointment, err
}

// salonSessionCommission decide cómo gana la especialista en una sesión: el
// monto escrito en la reserva, el que propone el paquete para ella, o en
// proporción a la parte del precio.
func salonSessionCommission(ctx context.Context, packageID *int64, service models.SalonService, stylist models.SalonStylist, share numeric.Decimal, override *numeric.Decimal) (numeric.Decimal, *numeric.Decimal, error) {
	if override != nil {
		amount := models.Bolivianos(*override)

		return numeric.Decimal{}, &amount, nil
	}
	if packageID != nil {
		proposed, err := model.Query[models.SalonPackageCommission]().
			WhereEq("package_id", *packageID).
			WhereEq("service_id", service.ID).
			WhereEq("stylist_id", stylist.ID).
			First(ctx)
		if err == nil {
			return numeric.Decimal{}, &proposed.Amount, nil
		}
		if !db.IsNotFound(err) {
			return numeric.Decimal{}, nil, err
		}
	}
	terms, err := model.Query[models.SalonStylistService]().
		WhereEq("stylist_id", stylist.ID).
		WhereEq("service_id", service.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return numeric.Decimal{}, nil, err
	}
	// Lo acordado con ella manda sobre lo que paga el servicio.
	rate, fixed := terms.CommissionRate, terms.CommissionAmount
	if rate == nil && fixed == nil {
		rate, fixed = service.DefaultCommissionRate, service.DefaultCommissionAmount
	}
	// Un monto fijo paga, en paquete, la misma proporción que la parte del precio.
	if fixed != nil && service.Price.Sign() > 0 {
		amount := models.Bolivianos(fixed.Mul(share).Div(service.Price, 4))

		return numeric.Decimal{}, &amount, nil
	}
	if rate != nil {
		return *rate, nil, nil
	}

	return stylist.CommissionRate, nil, nil
}

// repriceSalonSession vuelve a calcular la comisión de una sesión cuando pasa a
// otra especialista, porque el monto propuesto es de cada una.
func repriceSalonSession(ctx context.Context, appointment *models.SalonAppointment, stylistID int64) error {
	booking, err := model.Find[models.SalonPackageBooking](ctx, *appointment.PackageBookingID)
	if err != nil {
		return err
	}
	stylist, err := model.Find[models.SalonStylist](ctx, stylistID)
	if err != nil {
		return err
	}
	items, err := model.Query[models.SalonAppointmentItem]().WhereEq("appointment_id", appointment.ID).Get(ctx)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.ServiceID == nil {
			continue
		}
		service, err := model.Find[models.SalonService](ctx, *item.ServiceID)
		if err != nil {
			return err
		}
		rate, fixed, err := salonSessionCommission(ctx, booking.PackageID, service, stylist, item.ListPrice, nil)
		if err != nil {
			return err
		}
		values := db.Values{"commission_rate": rate, "commission_fixed": nil}
		if fixed != nil {
			values["commission_fixed"] = *fixed
		}
		if _, err := model.Query[models.SalonAppointmentItem]().WhereEq("id", item.ID).Update(ctx, values); err != nil {
			return err
		}
	}

	return nil
}

// SalonSessionDone es lo que se anota al terminar una sesión: el producto gastado
// y quién asistió en cada línea.
type SalonSessionDone struct {
	Uses []SalonProductUse
	// Assistants va por el id de la línea de la principal.
	Assistants map[int64][]SalonAssistant
}

// CompleteSalonPackageSession da por hecha una sesión y congela las comisiones,
// sin pedir pago.
func CompleteSalonPackageSession(ctx context.Context, appointment *models.SalonAppointment, done SalonSessionDone) error {
	if appointment.PackageBookingID == nil {
		return web.Errorf(http.StatusConflict, "La cita %s no es de un paquete.", appointment.Code)
	}
	if !appointment.IsOpen() {
		return web.Errorf(http.StatusConflict, "La cita %s ya no está abierta.", appointment.Code)
	}
	today := models.SalonToday(ctx)
	if appointment.AppointmentDate > today {
		return web.Errorf(http.StatusConflict, "La cita %s es del %s: todavía no se puede dar por hecha.", appointment.Code, appointment.AppointmentDate)
	}

	settings, err := models.LoadSalonSettings(ctx)
	if err != nil {
		return err
	}
	current, err := model.Query[models.SalonAppointmentItem]().WhereEq("appointment_id", appointment.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	chosen := make([]SalonCheckoutItem, 0, len(current))
	for _, item := range current {
		if item.ServiceID == nil {
			return rules.Fail("items", item.ServiceName+" ya no está en el catálogo.")
		}
		line := SalonCheckoutItem{
			ServiceID:        *item.ServiceID,
			StylistID:        item.StylistID,
			Price:            &item.ListPrice,
			CommissionAmount: item.CommissionFixed,
			Assistants:       done.Assistants[item.ID],
		}
		if item.CommissionFixed == nil {
			line.CommissionRate = &item.CommissionRate
		}
		chosen = append(chosen, line)
	}
	items, total, err := salonCheckoutLines(ctx, appointment.ID, chosen, settings)
	if err != nil {
		return err
	}
	priceSalonCommissions(items, settings.CommissionBase)

	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.SalonAppointmentItem]().WhereEq("appointment_id", appointment.ID).Delete(ctx); err != nil {
			return err
		}
		if err := model.InsertMany(ctx, items); err != nil {
			return err
		}
		if err := useSalonProducts(ctx, appointment.ID, today, done.Uses, items); err != nil {
			return err
		}

		return model.Update(ctx, appointment, db.Values{
			"status":       models.SalonCompleted,
			"completed_at": now,
			"subtotal":     total,
			"total":        total,
		})
	})
}

// ReopenSalonPackageSession deshace una sesión marcada por error: devuelve el
// producto al estante y quita las asistentes. Con la comisión ya pagada no se
// puede.
func ReopenSalonPackageSession(ctx context.Context, appointment *models.SalonAppointment) error {
	if appointment.PackageBookingID == nil || appointment.Status != models.SalonCompleted {
		return web.Errorf(http.StatusConflict, "Solo se reabre una sesión de paquete ya hecha.")
	}
	items, err := model.Query[models.SalonAppointmentItem]().WhereEq("appointment_id", appointment.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.PayoutID != nil {
			return web.Errorf(http.StatusConflict, "La comisión de esta sesión ya se pagó, así que no se reabre.")
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := useSalonProducts(ctx, appointment.ID, models.SalonToday(ctx), nil, nil); err != nil {
			return err
		}
		for _, item := range items {
			query := model.Query[models.SalonAppointmentItem]().WhereEq("id", item.ID)
			if item.IsAssistant {
				if _, err := query.Delete(ctx); err != nil {
					return err
				}

				continue
			}
			// La parte de las asistentes vuelve a la principal.
			price := item.ListPrice
			for _, other := range items {
				if other.IsAssistant && other.LineGroup == item.LineGroup {
					price = price.Add(other.ListPrice)
				}
			}
			if _, err := query.Update(ctx, db.Values{"list_price": price, "net_price": price, "commission_amount": numeric.Decimal{}}); err != nil {
				return err
			}
		}
		if _, err := model.Query[models.SalonCashClosure]().
			WhereEq("closure_date", appointment.AppointmentDate).
			Update(ctx, db.Values{"stale_at": date.Now(ctx)}); err != nil {
			return err
		}

		return model.Update(ctx, appointment, db.Values{"status": models.SalonConfirmed, "completed_at": nil})
	})
}

// SalonPackageMoney es un pago o una devolución de un paquete.
type SalonPackageMoney struct {
	Amount numeric.Decimal
	Method string
	Note   *string
}

// PaySalonPackage anota un pago libre del paquete en la caja de hoy.
func PaySalonPackage(ctx context.Context, booking *models.SalonPackageBooking, payment SalonPackageMoney) error {
	if err := checkSalonPackageOpen(*booking); err != nil {
		return err
	}
	amount := models.Bolivianos(payment.Amount)
	if amount.Sign() <= 0 {
		return rules.Fail("amount", "El pago tiene que ser mayor a cero.")
	}
	if !isSalonMethod(payment.Method) {
		return rules.Fail("method", "Elige cómo pagó la clienta.")
	}

	return moveSalonPackageMoney(ctx, booking, amount, payment, false)
}

// RefundSalonPackage devuelve plata de un paquete cancelado.
func RefundSalonPackage(ctx context.Context, booking *models.SalonPackageBooking, refund SalonPackageMoney) error {
	if booking.Status != models.SalonPackageCancelled {
		return web.Errorf(http.StatusConflict, "Solo se devuelve plata de una reserva cancelada.")
	}
	amount := models.Bolivianos(refund.Amount)
	if amount.Sign() <= 0 {
		return rules.Fail("amount", "Escribe cuánto se le devuelve.")
	}
	if !isSalonOutflow(refund.Method) {
		return rules.Fail("method", "Elige cómo se le devolvió.")
	}
	if refund.Note == nil || utf8.RuneCountInString(strings.TrimSpace(*refund.Note)) < 5 {
		return rules.Fail("note", "Escribe por qué se le devuelve.")
	}

	return moveSalonPackageMoney(ctx, booking, amount, refund, true)
}

func moveSalonPackageMoney(ctx context.Context, booking *models.SalonPackageBooking, amount numeric.Decimal, money SalonPackageMoney, refund bool) error {
	today := models.SalonToday(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		// Se relee dentro de la transacción para no cobrar ni devolver dos veces.
		fresh, err := model.Query[models.SalonPackageBooking]().WhereEq("id", booking.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		values := db.Values{}
		if refund {
			if amount.Cmp(fresh.Refundable()) > 0 {
				return rules.Fail("amount", "Solo quedan "+models.Bolivianos(fresh.Refundable()).String()+" Bs por devolver.")
			}
			values["refunded_amount"] = models.Bolivianos(fresh.RefundedAmount.Add(amount))
		} else {
			if amount.Cmp(fresh.Balance()) > 0 {
				return rules.Fail("amount", "Al paquete le faltan "+models.Bolivianos(fresh.Balance()).String()+" Bs.")
			}
			values["paid_amount"] = models.Bolivianos(fresh.PaidAmount.Add(amount))
		}

		if err := model.Create(ctx, &models.SalonPackagePayment{
			BookingID:   booking.ID,
			Amount:      amount,
			Method:      money.Method,
			IsRefund:    refund,
			Note:        trimOptional(money.Note),
			PaidDate:    today,
			CreatedByID: salonActor(ctx),
		}); err != nil {
			return err
		}
		if _, err := model.Query[models.SalonCashClosure]().
			WhereEq("closure_date", today).
			Update(ctx, db.Values{"stale_at": date.Now(ctx)}); err != nil {
			return err
		}

		return model.Update(ctx, booking, values)
	})
}

// CancelSalonPackage cancela la reserva y libera sus citas abiertas. Las ya
// hechas quedan: esa especialista trabajó.
func CancelSalonPackage(ctx context.Context, booking *models.SalonPackageBooking) error {
	if err := checkSalonPackageOpen(*booking); err != nil {
		return err
	}
	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		open := []models.SalonAppointmentStatus{models.SalonPending, models.SalonConfirmed, models.SalonInProgress}
		if _, err := model.Query[models.SalonAppointment]().
			WhereEq("package_booking_id", booking.ID).
			WhereIn("status", open).
			Update(ctx, db.Values{"status": models.SalonCancelled, "cancelled_at": now, "stylist_notified_at": nil}); err != nil {
			return err
		}

		return model.Update(ctx, booking, db.Values{"status": models.SalonPackageCancelled})
	})
}
