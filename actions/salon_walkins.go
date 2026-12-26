package actions

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/rules"
)

// SalonWalkIn es la clienta que la cajera anota al terminar de atenderla, lo que
// antes iba al cuaderno: quién vino, qué se hizo, con quién y cómo pagó.
type SalonWalkIn struct {
	Name string
	// Phone es opcional: con él la visita se suma a la ficha de la clienta; sin
	// él la atención queda suelta, como la de una clienta de paso.
	Phone          string
	Source         string
	Items          []SalonCheckoutItem
	Payments       []SalonCheckoutPayment
	Discount       numeric.Decimal
	DiscountReason string
	Notes          *string
	Uses           []SalonProductUse
	Sales          []SalonProductSale
}

// RegisterSalonWalkIn guarda una atención ya hecha y cobrada. Por debajo es una
// cita de hoy que termina ahora, así las comisiones, el balance y la ficha de la
// clienta la cuentan igual que a una reservada.
func RegisterSalonWalkIn(ctx context.Context, walkIn SalonWalkIn) (models.SalonAppointment, error) {
	name := strings.TrimSpace(walkIn.Name)
	if name == "" {
		return models.SalonAppointment{}, rules.Fail("name", "Escribe el nombre de la clienta.")
	}

	phone := models.NormalizePhone(walkIn.Phone)
	if phone != "" && len(phone) != 8 {
		return models.SalonAppointment{}, rules.Fail("phone", "Escribe un celular de ocho dígitos, como 70712345, o déjalo vacío.")
	}

	if len(walkIn.Items) == 0 {
		return models.SalonAppointment{}, rules.Fail("items", "Elige al menos un servicio.")
	}

	ids := make([]int64, len(walkIn.Items))
	for i, item := range walkIn.Items {
		if item.ServiceID <= 0 || item.StylistID <= 0 {
			return models.SalonAppointment{}, rules.Fail("items", "Elige el servicio y quién lo hizo en cada línea.")
		}
		ids[i] = item.ServiceID
	}
	services, err := model.Query[models.SalonService]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return models.SalonAppointment{}, err
	}
	minutes := map[int64]int64{}
	for _, service := range services {
		minutes[service.ID] = service.DurationMinutes
	}
	var duration int64
	for _, item := range walkIn.Items {
		duration += minutes[item.ServiceID]
	}

	now := date.Now(ctx)
	end := models.SalonMinuteOfDay(now)
	start := max(end-duration, 0)

	_, tokenHash := models.NewToken()
	appointment := models.SalonAppointment{
		Code:            tokenHash[:16],
		TokenHash:       tokenHash,
		ClientName:      name,
		ClientPhone:     phone,
		StylistID:       walkIn.Items[0].StylistID,
		AppointmentDate: models.SalonDate(now),
		StartMin:        start,
		EndMin:          end,
		Status:          models.SalonInProgress,
		Source:          walkIn.Source,
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if phone != "" {
			client, err := salonClientFor(ctx, name, phone, walkIn.Source)
			if err != nil {
				return err
			}
			appointment.ClientID = &client.ID

			if client.VisitsCount > 0 && !isSalonCampaign(walkIn.Source) {
				appointment.Source = models.SalonSourceRepeat
			}
		}

		if err := model.Create(ctx, &appointment); err != nil {
			return err
		}
		if err := model.Update(ctx, &appointment, db.Values{"code": models.NewSalonCode(appointment.ID)}); err != nil {
			return err
		}

		return CheckoutSalonAppointment(ctx, &appointment, SalonCheckout{
			Items:          walkIn.Items,
			Payments:       walkIn.Payments,
			Discount:       walkIn.Discount,
			DiscountReason: walkIn.DiscountReason,
			Notes:          walkIn.Notes,
			Uses:           walkIn.Uses,
			Sales:          walkIn.Sales,
		})
	})
	if err != nil {
		return models.SalonAppointment{}, err
	}

	return appointment, nil
}
