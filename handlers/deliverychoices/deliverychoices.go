// Package deliverychoices publica las opciones activas de entrega para que la
// vitrina muestre en el checkout y en /entregas exactamente lo que el backoffice administra.
package deliverychoices

import (
	"go.laravel.com/web"

	"app/models"
	"app/storefront"
)

type Filters struct {
	City string `json:"city"`
}

func Index(r *web.Request) *web.Response {
	filters := Filters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	var (
		options []models.DeliveryOption
		err     error
	)
	if filters.City != "" {
		options, err = models.DeliveryOptionsForCity(r, filters.City)
	} else {
		options, err = models.ActiveDeliveryOptions(r)
	}
	if err != nil {
		return web.Fail(err)
	}

	listed := make([]storefront.DeliveryOption, len(options))
	for i, option := range options {
		listed[i] = storefront.NewDeliveryOption(option)
	}

	return web.JSON(map[string]any{"options": listed})
}
