package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
	"app/rules"
)

// salonStylistsByID son todas las especialistas con la lista de lo que hacen.
func salonStylistsByID(ctx context.Context) (map[int64]models.SalonStylist, error) {
	stylists, err := model.Query[models.SalonStylist]().With("services").Get(ctx)
	if err != nil {
		return nil, err
	}

	byID := make(map[int64]models.SalonStylist, len(stylists))
	for _, stylist := range stylists {
		byID[stylist.ID] = stylist
	}

	return byID, nil
}

func salonDoesAll(stylist models.SalonStylist, serviceIDs []int64) bool {
	for _, id := range serviceIDs {
		if !stylist.Does(id) {
			return false
		}
	}

	return true
}

// checkSalonSkills rechaza en el campo dado a una especialista que no hace alguno
// de los servicios.
func checkSalonSkills(ctx context.Context, field string, stylistID int64, serviceIDs []int64) error {
	stylist, err := model.Query[models.SalonStylist]().With("services").Find(ctx, stylistID)
	if err != nil {
		return err
	}
	for _, id := range serviceIDs {
		if stylist.Does(id) {
			continue
		}
		service, err := model.Find[models.SalonService](ctx, id)
		if err != nil {
			return err
		}

		return rules.Fail(field, fmt.Sprintf("%s no hace %s.", stylist.Name, service.Name))
	}

	return nil
}

// checkSalonLineSkills revisa quién hace cada línea al cobrar. Lo que la cita ya
// tenía anotado pasa, aunque la lista haya cambiado después de agendar.
func checkSalonLineSkills(ctx context.Context, appointmentID int64, chosen []SalonCheckoutItem) error {
	booked, err := model.Query[models.SalonAppointmentItem]().WhereEq("appointment_id", appointmentID).Get(ctx)
	if err != nil {
		return err
	}
	kept := map[[2]int64]bool{}
	for _, item := range booked {
		if item.ServiceID != nil {
			kept[[2]int64{item.StylistID, *item.ServiceID}] = true
		}
	}

	stylists, err := salonStylistsByID(ctx)
	if err != nil {
		return err
	}
	for _, line := range chosen {
		stylist, ok := stylists[line.StylistID]
		if !ok || stylist.Does(line.ServiceID) || kept[[2]int64{line.StylistID, line.ServiceID}] {
			continue
		}
		service, err := model.Find[models.SalonService](ctx, line.ServiceID)
		if err != nil {
			return err
		}

		return rules.Fail("items", fmt.Sprintf("%s no hace %s.", stylist.Name, service.Name))
	}

	return nil
}
