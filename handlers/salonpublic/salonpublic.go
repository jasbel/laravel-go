// Package salonpublic publica lo que la página de reservas del salón necesita
// leer: su configuración, los servicios y los horarios libres de un día.
package salonpublic

import (
	"strconv"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/storefront"
)

// bookingDays es hasta cuántos días adelante la página deja reservar. Más allá de
// un mes el horario del salón ya no es confiable.
const bookingDays = 30

func Config(r *web.Request) *web.Response {
	settings, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	services, err := model.Query[models.SalonService]().
		WhereEq("active", true).
		WhereEq("public", true).
		OrderBy("sort_order").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	stylists, err := model.Query[models.SalonStylist]().
		WhereEq("active", true).
		WhereEq("accepts_online_booking", true).
		With("services").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	packages, err := model.Query[models.SalonPackage]().
		WhereEq("active", true).
		WhereEq("public", true).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	config := storefront.SalonConfig{
		Name:            settings.Name,
		Address:         settings.Address,
		WhatsApp:        models.WhatsAppLink(settings.WhatsApp),
		SlotStepMinutes: settings.SlotStep(),
		BookingDays:     bookingDays,
		MinDeposit:      settings.MinDeposit,
		Services:        make([]storefront.SalonServiceCard, 0, len(services)),
		Stylists:        make([]storefront.SalonStylistCard, 0, len(stylists)),
		Packages:        make([]storefront.SalonPackageCard, 0, len(packages)),
	}
	for _, pack := range packages {
		config.Packages = append(config.Packages, storefront.NewSalonPackage(r, pack))
	}
	for _, service := range services {
		config.Services = append(config.Services, storefront.NewSalonService(r, service))
	}
	for _, stylist := range stylists {
		config.Stylists = append(config.Stylists, storefront.NewSalonStylist(stylist))
	}

	return web.JSON(config)
}

// SlotQuery es lo que la página pregunta: qué día, qué servicios y con quién.
type SlotQuery struct {
	Date string `json:"date"`
	// Services llega como una lista separada por comas, que es lo que cabe en una
	// dirección: «3,7».
	Services  string `json:"services"`
	StylistID int64  `json:"stylist_id"`
}

func (q *SlotQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Date, rule.Required, rule.Max(10)),
		rule.Field(&q.Services, rule.Required, rule.Max(200)),
	)
}

func Availability(r *web.Request) *web.Response {
	query, err := r.Query[SlotQuery]()
	if err != nil {
		return web.Fail(err)
	}

	var ids []int64
	for _, part := range strings.Split(query.Services, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err == nil && id > 0 {
			ids = append(ids, id)
		}
	}

	available, err := actions.SalonAvailableSlots(r, actions.SalonSlotRequest{
		Date:       query.Date,
		ServiceIDs: ids,
		StylistID:  query.StylistID,
	})
	if err != nil {
		return web.Fail(err)
	}

	// Los servicios vuelven en su forma pública: la respuesta del motor trae el
	// costo de insumo y el porcentaje de comisión, que no salen de la casa.
	cards := make([]storefront.SalonServiceCard, 0, len(available.Services))
	for _, service := range available.Services {
		cards = append(cards, storefront.NewSalonService(r, service))
	}

	return web.JSON(map[string]any{
		"date":             available.Date,
		"total_duration":   available.TotalDuration,
		"subtotal":         available.Subtotal,
		"deposit_required": available.DepositRequired,
		"services":         cards,
		"slots":            available.Slots,
	})
}
