package actions

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/rules"
)

// SalonOutingsOn son las salidas a domicilio en pie de un día, con su equipo.
func SalonOutingsOn(ctx context.Context, day string) ([]models.SalonOuting, error) {
	outings, err := model.Query[models.SalonOuting]().
		WhereEq("outing_date", day).
		With("stylists.stylist", "appointment", "package_booking").
		OrderBy("from_min").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(outings, func(outing models.SalonOuting) bool { return !outing.Active() }), nil
}

// SalonTeamOuting es la salida que se quiere armar.
type SalonTeamOuting struct {
	Date    string
	FromMin int64
	ToMin   int64
	Address string
	Team    []int64
}

// salonOwner es la cita o el paquete que no estorba a su propia salida.
type salonOwner struct {
	appointment int64
	booking     int64
}

func (o salonOwner) owns(outing models.SalonOuting) bool {
	if o.appointment > 0 && outing.AppointmentID != nil && *outing.AppointmentID == o.appointment {
		return true
	}

	return o.booking > 0 && outing.PackageBookingID != nil && *outing.PackageBookingID == o.booking
}

// salonBusyProblem dice qué tiene tomado ese rato una especialista: un bloqueo,
// una salida a domicilio u otra cita. No mira su turno.
func salonBusyProblem(ctx context.Context, stylist models.SalonStylist, day string, start, end int64, own salonOwner) (string, error) {
	blocks, err := salonBlocks(ctx, day)
	if err != nil {
		return "", err
	}
	for _, block := range blocks {
		if block.StylistID != nil && *block.StylistID != stylist.ID {
			continue
		}
		if block.Covers(start, end) {
			reason := "Ese rato está bloqueado en la agenda"
			if block.Reason != nil && *block.Reason != "" {
				reason = "Ese rato está bloqueado: " + *block.Reason
			}

			return reason + ".", nil
		}
	}

	outings, err := SalonOutingsOn(ctx, day)
	if err != nil {
		return "", err
	}
	for _, outing := range outings {
		if own.owns(outing) || !outing.Includes(stylist.ID) || start >= outing.ToMin || outing.FromMin >= end {
			continue
		}

		return fmt.Sprintf("%s está en un servicio a domicilio de %s a %s.",
			stylist.Name, models.SalonClock(outing.FromMin), models.SalonClock(outing.ToMin)), nil
	}

	query := model.Query[models.SalonAppointment]().
		Scope(models.SalonBusy).
		WhereEq("appointment_date", day).
		WhereEq("stylist_id", stylist.ID).
		WhereLt("start_min", end).
		WhereGt("end_min", start).
		OrderBy("start_min")
	if own.appointment > 0 {
		query = query.WhereNe("id", own.appointment)
	}
	clashes, err := query.Get(ctx)
	if err != nil {
		return "", err
	}
	for _, clash := range clashes {
		// Las sesiones del mismo paquete son justamente lo que se va a hacer allá.
		if own.booking > 0 && clash.PackageBookingID != nil && *clash.PackageBookingID == own.booking {
			continue
		}

		return fmt.Sprintf("%s ya tiene a %s de %s a %s. Elige otra hora u otra especialista.",
			stylist.Name, clash.ClientName, clash.StartsAt(), clash.EndsAt()), nil
	}

	return "", nil
}

// checkSalonTeam exige que todo el equipo esté libre. No mira turnos: una salida
// puede empezar antes de abrir o caer en un día libre que ella aceptó.
func checkSalonTeam(ctx context.Context, outing SalonTeamOuting, own salonOwner) error {
	if strings.TrimSpace(outing.Address) == "" {
		return rules.Fail("address", "Escribe a dónde van.")
	}
	if len(outing.Team) == 0 {
		return rules.Fail("team", "Marca quiénes van.")
	}
	if outing.FromMin < 0 || outing.ToMin > 24*60 || outing.ToMin <= outing.FromMin {
		return rules.Fail("start", "La salida y el regreso tienen que caer en el mismo día.")
	}

	for _, id := range outing.Team {
		stylist, err := model.Find[models.SalonStylist](ctx, id)
		if db.IsNotFound(err) || (err == nil && !stylist.Active) {
			return rules.Fail("team", "Una de las especialistas ya no está activa.")
		}
		if err != nil {
			return err
		}
		problem, err := salonBusyProblem(ctx, stylist, outing.Date, outing.FromMin, outing.ToMin, own)
		if err != nil {
			return err
		}
		if problem != "" {
			return rules.Fail("team", problem)
		}
	}

	return nil
}

func createSalonOuting(ctx context.Context, outing models.SalonOuting, team []int64) error {
	if err := model.Create(ctx, &outing); err != nil {
		return err
	}
	members := make([]models.SalonOutingStylist, len(team))
	for i, id := range team {
		members[i] = models.SalonOutingStylist{OutingID: outing.ID, StylistID: id}
	}

	return model.InsertMany(ctx, members)
}

// ScheduleSalonPackageOuting reserva al equipo que irá a domicilio a atender un
// paquete. Sus sesiones se agendan aparte, dentro de ese rato.
func ScheduleSalonPackageOuting(ctx context.Context, booking *models.SalonPackageBooking, outing SalonTeamOuting) error {
	if err := checkSalonPackageOpen(*booking); err != nil {
		return err
	}
	if !models.IsSalonDate(outing.Date) || outing.Date < models.SalonToday(ctx) {
		return rules.Fail("date", "Elige hoy o un día que venga.")
	}
	team := distinctIDs(outing.Team)
	outing.Team = team

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := checkSalonTeam(ctx, outing, salonOwner{booking: booking.ID}); err != nil {
			return err
		}

		return createSalonOuting(ctx, models.SalonOuting{
			OutingDate:       outing.Date,
			FromMin:          outing.FromMin,
			ToMin:            outing.ToMin,
			Address:          strings.TrimSpace(outing.Address),
			PackageBookingID: &booking.ID,
		}, team)
	})
}

// SalonDurationMinutes lee «3:00», «0:90» o «90» como minutos; vacío es cero.
func SalonDurationMinutes(written string) (int64, bool) {
	written = strings.TrimSpace(written)
	if written == "" {
		return 0, true
	}
	hours, minutes, found := strings.Cut(written, ":")
	if !found {
		hours, minutes = "0", written
	}
	h, errHours := strconv.ParseInt(hours, 10, 64)
	m, errMinutes := strconv.ParseInt(minutes, 10, 64)
	total := h*60 + m
	if errHours != nil || errMinutes != nil || h < 0 || m < 0 || total > 24*60 {
		return 0, false
	}

	return total, true
}

func distinctIDs(ids []int64) []int64 {
	var distinct []int64
	for _, id := range ids {
		if id > 0 && !slices.Contains(distinct, id) {
			distinct = append(distinct, id)
		}
	}

	return distinct
}
