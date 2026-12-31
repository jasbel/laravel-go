package actions

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/rules"
)

// bookingLeadMinutes es cuánto falta como mínimo para un horario de hoy: nadie
// reserva por internet un turno que empieza en cinco minutos.
const bookingLeadMinutes = 15

// SalonSlot es un horario libre: a qué hora empieza, a qué hora termina y qué
// especialista lo atendería.
type SalonSlot struct {
	StartMin  int64  `json:"start_min"`
	EndMin    int64  `json:"end_min"`
	StylistID int64  `json:"stylist_id"`
	Start     string `json:"start"`
	End       string `json:"end"`
}

// SalonAvailability es la respuesta del motor de disponibilidad para un día: los
// servicios pedidos, cuánto duran juntos, qué seña piden y los horarios libres.
type SalonAvailability struct {
	Date            string                `json:"date"`
	TotalDuration   int64                 `json:"total_duration"`
	Subtotal        numeric.Decimal       `json:"subtotal"`
	DepositRequired numeric.Decimal       `json:"deposit_required"`
	Services        []models.SalonService `json:"services"`
	Slots           []SalonSlot           `json:"slots"`
}

// SalonSlotRequest es lo que la vitrina pregunta: qué quiere hacerse, con quién
// y qué día.
type SalonSlotRequest struct {
	Date       string
	ServiceIDs []int64
	// StylistID en cero significa «cualquiera disponible».
	StylistID int64
	// Exclude es la cita que no debe estorbarse a sí misma al reagendarla.
	Exclude int64
}

// interval es un rato ocupado de la agenda, en minutos desde la medianoche.
type interval struct {
	start int64
	end   int64
}

// SalonAvailableSlots arma los horarios libres de un día para los servicios
// pedidos. Cuando no se eligió especialista, cada horario viene con la que lo
// atendería: la que tiene menos citas ese día, para repartir la carga parejo.
func SalonAvailableSlots(ctx context.Context, req SalonSlotRequest) (SalonAvailability, error) {
	if !models.IsSalonDate(req.Date) {
		return SalonAvailability{}, rules.Fail("date", "Elige un día válido.")
	}

	services, err := salonServices(ctx, req.ServiceIDs)
	if err != nil {
		return SalonAvailability{}, err
	}

	availability := SalonAvailability{Date: req.Date, Services: services, Slots: []SalonSlot{}}
	for _, service := range services {
		availability.TotalDuration += service.DurationMinutes
		availability.Subtotal = availability.Subtotal.Add(service.Price)
	}
	availability.Subtotal = models.Bolivianos(availability.Subtotal)

	settings, err := models.LoadSalonSettings(ctx)
	if err != nil {
		return SalonAvailability{}, err
	}
	availability.DepositRequired = settings.Deposit(services)

	stylists, err := salonCandidates(ctx, req.StylistID, req.ServiceIDs)
	if err != nil {
		return SalonAvailability{}, err
	}
	if len(stylists) == 0 {
		return availability, nil
	}

	weekday := models.SalonWeekday(req.Date)
	hours, err := salonHoursByStylist(ctx, weekday)
	if err != nil {
		return SalonAvailability{}, err
	}

	blocks, err := salonBlocks(ctx, req.Date)
	if err != nil {
		return SalonAvailability{}, err
	}

	booked, err := salonBookedIntervals(ctx, req.Date, req.Exclude)
	if err != nil {
		return SalonAvailability{}, err
	}

	outings, err := SalonOutingsOn(ctx, req.Date)
	if err != nil {
		return SalonAvailability{}, err
	}
	for _, outing := range outings {
		if outing.AppointmentID != nil && *outing.AppointmentID == req.Exclude {
			continue
		}
		for _, member := range outing.Stylists {
			booked[member.StylistID] = append(booked[member.StylistID], interval{outing.FromMin, outing.ToMin})
		}
	}

	// Un horario de hoy ya no se ofrece si está por empezar; uno de un día que ya
	// pasó no se ofrece nunca.
	earliest := int64(0)
	today := models.SalonToday(ctx)
	switch {
	case req.Date < today:
		return availability, nil
	case req.Date == today:
		earliest = models.SalonMinuteOfDay(date.Now(ctx)) + bookingLeadMinutes
	}

	// Al ofrecer «cualquiera disponible», la especialista con menos citas ese día va
	// primero, así su horario es el que se toma cuando dos están libres.
	sort.SliceStable(stylists, func(i, j int) bool {
		return len(booked[stylists[i].ID]) < len(booked[stylists[j].ID])
	})

	starts := map[int64]int64{}
	for _, stylist := range stylists {
		shift, working := hours[stylist.ID]
		if !working {
			continue
		}

		busy := append(salonBreaks(shift), booked[stylist.ID]...)
		for _, block := range blocks {
			if block.StylistID == nil || *block.StylistID == stylist.ID {
				busy = append(busy, salonBlockInterval(block, shift))
			}
		}

		for _, start := range salonFreeStarts(shift, busy, settings.SlotStep(), availability.TotalDuration, earliest) {
			if _, taken := starts[start]; !taken {
				starts[start] = stylist.ID
			}
		}
	}

	for start, stylistID := range starts {
		end := start + availability.TotalDuration
		availability.Slots = append(availability.Slots, SalonSlot{
			StartMin:  start,
			EndMin:    end,
			StylistID: stylistID,
			Start:     models.SalonClock(start),
			End:       models.SalonClock(end),
		})
	}
	sort.Slice(availability.Slots, func(i, j int) bool {
		return availability.Slots[i].StartMin < availability.Slots[j].StartMin
	})

	return availability, nil
}

// SalonSlotIsFree reporta si el rato sigue libre para esa especialista. Es la
// comprobación que se repite dentro de la transacción al agendar.
func SalonSlotIsFree(ctx context.Context, stylistID int64, day string, start, end, exclude int64) (bool, error) {
	problem, err := SalonSlotProblem(ctx, stylistID, day, start, end, exclude)

	return problem == "", err
}

// SalonSlotProblem dice por qué una especialista no puede tomar ese rato, como se
// lo explica la cajera a la clienta, o vacío si está libre.
func SalonSlotProblem(ctx context.Context, stylistID int64, day string, start, end, exclude int64) (string, error) {
	return salonSlotProblem(ctx, stylistID, day, start, end, salonOwner{appointment: exclude})
}

func salonSlotProblem(ctx context.Context, stylistID int64, day string, start, end int64, own salonOwner) (string, error) {
	stylist, err := model.Find[models.SalonStylist](ctx, stylistID)
	if err != nil {
		return "", err
	}

	// Lo que se hace dentro de su propia salida a domicilio no depende del turno
	// del salón.
	away := false
	if own.booking > 0 {
		outings, err := SalonOutingsOn(ctx, day)
		if err != nil {
			return "", err
		}
		away = slices.ContainsFunc(outings, func(outing models.SalonOuting) bool {
			return own.owns(outing) && outing.Includes(stylistID) && outing.FromMin <= start && end <= outing.ToMin
		})
	}

	if !away {
		weekday := models.SalonWeekday(day)
		shift, err := model.Query[models.SalonStylistHours]().
			WhereEq("stylist_id", stylistID).
			WhereEq("weekday", weekday).
			WhereEq("active", true).
			First(ctx)
		if db.IsNotFound(err) {
			return fmt.Sprintf("%s no atiende los %s.", stylist.Name, strings.ToLower(salonWeekdayName(weekday))), nil
		}
		if err != nil {
			return "", err
		}
		if start < shift.StartMin || end > shift.EndMin {
			return fmt.Sprintf("La cita va de %s a %s y %s atiende de %s a %s.",
				models.SalonClock(start), models.SalonClock(end), stylist.Name,
				models.SalonClock(shift.StartMin), models.SalonClock(shift.EndMin)), nil
		}
		for _, rest := range salonBreaks(shift) {
			if start < rest.end && rest.start < end {
				return fmt.Sprintf("%s almuerza de %s a %s.", stylist.Name, models.SalonClock(rest.start), models.SalonClock(rest.end)), nil
			}
		}
	}

	return salonBusyProblem(ctx, stylist, day, start, end, own)
}

func salonWeekdayName(weekday int64) string {
	if weekday < 0 || int(weekday) >= len(models.SalonWeekdayNames) {
		return "ese día"
	}

	return models.SalonWeekdayNames[weekday]
}

// salonServices lee los servicios pedidos en el orden en que llegaron, sin
// repetirlos, y rechaza los que ya no se ofrecen.
func salonServices(ctx context.Context, ids []int64) ([]models.SalonService, error) {
	if len(ids) == 0 {
		return nil, rules.Fail("services", "Elige al menos un servicio.")
	}

	found, err := model.Query[models.SalonService]().
		WhereIn("id", ids).
		WhereEq("active", true).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	byID := map[int64]models.SalonService{}
	for _, service := range found {
		byID[service.ID] = service
	}

	var services []models.SalonService
	seen := map[int64]bool{}
	for _, id := range ids {
		service, ok := byID[id]
		if !ok {
			return nil, rules.Fail("services", "Uno de los servicios elegidos ya no está disponible.")
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		services = append(services, service)
	}

	return services, nil
}

// salonCandidates son las especialistas que pueden atender: la elegida, o todas las
// que aceptan reservas por internet; siempre solo las que hacen todo lo pedido.
func salonCandidates(ctx context.Context, stylistID int64, serviceIDs []int64) ([]models.SalonStylist, error) {
	query := model.Query[models.SalonStylist]().WhereEq("active", true).With("services")
	if stylistID > 0 {
		query = query.WhereEq("id", stylistID)
	} else {
		query = query.WhereEq("accepts_online_booking", true)
	}

	stylists, err := query.OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(stylists, func(stylist models.SalonStylist) bool {
		return !salonDoesAll(stylist, serviceIDs)
	}), nil
}

func salonHoursByStylist(ctx context.Context, weekday int64) (map[int64]models.SalonStylistHours, error) {
	shifts, err := model.Query[models.SalonStylistHours]().
		WhereEq("weekday", weekday).
		WhereEq("active", true).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	hours := make(map[int64]models.SalonStylistHours, len(shifts))
	for _, shift := range shifts {
		hours[shift.StylistID] = shift
	}

	return hours, nil
}

func salonBlocks(ctx context.Context, day string) ([]models.SalonBlock, error) {
	return model.Query[models.SalonBlock]().WhereEq("block_date", day).Get(ctx)
}

// salonBookedIntervals son los ratos que las citas vivas ya tienen tomados ese
// día, por especialista.
func salonBookedIntervals(ctx context.Context, day string, exclude int64) (map[int64][]interval, error) {
	query := model.Query[models.SalonAppointment]().
		Scope(models.SalonBusy).
		WhereEq("appointment_date", day)
	if exclude > 0 {
		query = query.WhereNe("id", exclude)
	}

	appointments, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	booked := map[int64][]interval{}
	for _, appointment := range appointments {
		booked[appointment.StylistID] = append(booked[appointment.StylistID], interval{appointment.StartMin, appointment.EndMin})
	}

	return booked, nil
}

func salonBreaks(shift models.SalonStylistHours) []interval {
	if !shift.HasBreak() {
		return nil
	}

	return []interval{{*shift.BreakStartMin, *shift.BreakEndMin}}
}

// salonBlockInterval traduce un bloqueo al rato que tapa. Uno de día completo
// tapa todo el turno.
func salonBlockInterval(block models.SalonBlock, shift models.SalonStylistHours) interval {
	if block.IsWholeDay() {
		return interval{shift.StartMin, shift.EndMin}
	}

	return interval{*block.StartMin, *block.EndMin}
}

// salonFreeStarts recorre el turno en pasos y devuelve las horas de inicio donde
// la atención entera cabe sin pisar nada ocupado.
func salonFreeStarts(shift models.SalonStylistHours, busy []interval, step, duration, earliest int64) []int64 {
	if duration <= 0 || step <= 0 {
		return nil
	}

	var starts []int64
	for start := shift.StartMin; start+duration <= shift.EndMin; start += step {
		if start < earliest {
			continue
		}

		free := true
		for _, taken := range busy {
			if start < taken.end && taken.start < start+duration {
				free = false

				break
			}
		}
		if free {
			starts = append(starts, start)
		}
	}

	return starts
}
