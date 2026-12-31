package actions

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// SalonReschedule es a dónde se mueve una cita, y quién la mueve.
type SalonReschedule struct {
	Date     string
	StartMin int64
	// StylistID en cero la deja con la misma especialista.
	StylistID int64

	By        *models.User
	IP        string
	UserAgent string
}

type salonSchedule struct {
	Date    string `json:"date"`
	Start   string `json:"start"`
	Stylist string `json:"stylist"`
}

// RescheduleSalonAppointment mueve una cita abierta a otro día, hora o
// especialista. El anticipo se queda con ella.
func RescheduleSalonAppointment(ctx context.Context, appointment *models.SalonAppointment, move SalonReschedule) error {
	if !appointment.IsOpen() {
		return web.Errorf(http.StatusConflict, "La cita %s ya no está abierta.", appointment.Code)
	}
	if !models.IsSalonDate(move.Date) || move.Date < models.SalonToday(ctx) {
		return rules.Fail("date", "Elige hoy o un día que venga.")
	}

	stylistID := move.StylistID
	if stylistID <= 0 {
		stylistID = appointment.StylistID
	}
	end := move.StartMin + appointment.EndMin - appointment.StartMin
	if move.Date == appointment.AppointmentDate && move.StartMin == appointment.StartMin && stylistID == appointment.StylistID {
		return rules.Fail("start", "La cita ya está en ese horario.")
	}

	stylists, err := salonStylistNames(ctx)
	if err != nil {
		return err
	}
	before := salonSchedule{appointment.AppointmentDate, models.SalonClock(appointment.StartMin), stylists[appointment.StylistID]}
	previous := appointment.StylistID

	return db.Transaction(ctx, func(ctx context.Context) error {
		moved, err := moveSalonOuting(ctx, appointment, move, stylistID)
		if err != nil {
			return err
		}
		if !moved {
			own := salonOwner{appointment: appointment.ID}
			if appointment.PackageBookingID != nil {
				own.booking = *appointment.PackageBookingID
			}
			problem, err := salonSlotProblem(ctx, stylistID, move.Date, move.StartMin, end, own)
			if err != nil {
				return err
			}
			if problem != "" {
				return rules.Fail("start", problem)
			}
		}

		if stylistID != previous {
			items, err := model.Query[models.SalonAppointmentItem]().
				WhereEq("appointment_id", appointment.ID).
				WhereEq("stylist_id", previous).
				Get(ctx)
			if err != nil {
				return err
			}
			var moved []int64
			for _, item := range items {
				if item.ServiceID != nil && !item.IsAssistant {
					moved = append(moved, *item.ServiceID)
				}
			}
			if err := checkSalonSkills(ctx, "stylist_id", stylistID, moved); err != nil {
				return err
			}

			if _, err := model.Query[models.SalonAppointmentItem]().
				WhereEq("appointment_id", appointment.ID).
				WhereEq("stylist_id", previous).
				Update(ctx, db.Values{"stylist_id": stylistID}); err != nil {
				return err
			}
			if appointment.PackageBookingID != nil {
				if err := repriceSalonSession(ctx, appointment, stylistID); err != nil {
					return err
				}
			}
		}
		values := db.Values{
			"appointment_date": move.Date,
			"start_min":        move.StartMin,
			"end_min":          end,
			"stylist_id":       stylistID,
			// Lo recordado y lo avisado era del horario anterior.
			"reminder_sent_at":    nil,
			"stylist_notified_at": nil,
		}
		switch {
		case appointment.MovedFromStylistID != nil && *appointment.MovedFromStylistID == stylistID:
			values["moved_from_stylist_id"] = nil
		case stylistID != previous && appointment.StylistNotifiedAt != nil:
			values["moved_from_stylist_id"] = previous
		}
		if err := model.Update(ctx, appointment, values); err != nil {
			return err
		}

		return recordAudit(ctx, auditEntry{
			Action:       models.AuditSalonReschedule,
			SubjectType:  models.AuditSubjectSalonAppointment,
			SubjectID:    appointment.ID,
			SubjectLabel: appointment.Code + " · " + appointment.ClientName,
			Reason:       "Cita reagendada",
			Before:       before,
			After:        salonSchedule{move.Date, models.SalonClock(move.StartMin), stylists[stylistID]},
			By:           move.By,
			IP:           move.IP,
			UserAgent:    move.UserAgent,
		})
	})
}

// moveSalonOuting lleva la salida a domicilio junto con su cita, comprobando que
// todo el equipo esté libre. Reporta false si la cita no es a domicilio.
func moveSalonOuting(ctx context.Context, appointment *models.SalonAppointment, move SalonReschedule, stylistID int64) (bool, error) {
	outing, err := model.Query[models.SalonOuting]().
		WhereEq("appointment_id", appointment.ID).
		With("stylists").
		First(ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	var team []int64
	for _, member := range outing.Stylists {
		id := member.StylistID
		if id == appointment.StylistID && !outing.Includes(stylistID) {
			id = stylistID
			if err := model.Update(ctx, &member, db.Values{"stylist_id": id}); err != nil {
				return false, err
			}
		}
		team = append(team, id)
	}
	if !slices.Contains(team, stylistID) {
		return false, rules.Fail("stylist_id", "Elige a una de las que van.")
	}

	shift := move.StartMin - appointment.StartMin
	moved := SalonTeamOuting{
		Date:    move.Date,
		FromMin: outing.FromMin + shift,
		ToMin:   outing.ToMin + shift,
		Address: outing.Address,
		Team:    team,
	}
	if err := checkSalonTeam(ctx, moved, salonOwner{appointment: appointment.ID}); err != nil {
		// La pantalla de reagendar muestra el choque junto a la hora.
		var invalid *web.InputError
		if errors.As(err, &invalid) && len(invalid.Fields.Messages("team")) > 0 {
			return false, rules.Fail("start", invalid.Fields.Messages("team")[0])
		}

		return false, err
	}

	return true, model.Update(ctx, &outing, db.Values{"outing_date": moved.Date, "from_min": moved.FromMin, "to_min": moved.ToMin})
}
