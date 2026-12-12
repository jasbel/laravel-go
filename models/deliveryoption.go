package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

// DeliveryOption es un punto o modalidad de entrega administrada desde el
// backoffice. Cuando City es nil, la opción aplica a todas las ciudades.
type DeliveryOption struct {
	ID          int64     `json:"id"`
	City        *string   `json:"city"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Position    int64     `json:"position"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AppliesTo reporta si esta opción puede elegirse para un pedido en city.
func (o *DeliveryOption) AppliesTo(city string) bool {
	return o.Active && (o.City == nil || *o.City == city)
}

// ActiveDeliveryOptions devuelve las opciones activas ordenadas con los puntos
// específicos de cada ciudad primero y las opciones generales después.
func ActiveDeliveryOptions(ctx context.Context) ([]DeliveryOption, error) {
	return model.Query[DeliveryOption]().
		WhereEq("active", true).
		OrderByRaw("CASE WHEN city IS NULL THEN 1 ELSE 0 END").
		OrderBy("position").
		OrderBy("id").
		Get(ctx)
}

// DeliveryOptionsForCity devuelve las opciones activas que aplican a city.
func DeliveryOptionsForCity(ctx context.Context, city string) ([]DeliveryOption, error) {
	all, err := ActiveDeliveryOptions(ctx)
	if err != nil {
		return nil, err
	}

	var matched []DeliveryOption
	for _, option := range all {
		if option.AppliesTo(city) {
			matched = append(matched, option)
		}
	}

	return matched, nil
}

// DefaultDeliveryOptions son las opciones iniciales de entrega de la tienda.
func DefaultDeliveryOptions() []DeliveryOption {
	str := func(value string) *string { return &value }

	return []DeliveryOption{
		{
			City:        str("Cochabamba"),
			Name:        "Entrega en El Correo",
			Description: str("Punto de entrega en el Correo de Cochabamba."),
			Position:    1,
			Active:      true,
		},
		{
			City:        str("Cochabamba"),
			Name:        "Edificio Torre Industrial",
			Description: str("En El Prado, frente al Hipermaxi."),
			Position:    2,
			Active:      true,
		},
		{
			City:        str("Cochabamba"),
			Name:        "Villa Pagador (casa)",
			Description: str("Retiro directo en casa en Villa Pagador."),
			Position:    3,
			Active:      true,
		},
		{
			City:        str("Cochabamba"),
			Name:        "Empresa de entrega y recojo (Mano a Mano u otra)",
			Description: str("Coordinamos entrega o recojo mediante empresa local como Mano a Mano."),
			Position:    4,
			Active:      true,
		},
		{
			City:        str("La Paz"),
			Name:        "Entrega personal en viaje",
			Description: str("Te entregamos en persona en nuestro próximo viaje a La Paz."),
			Position:    1,
			Active:      true,
		},
		{
			City:        str("Potosí"),
			Name:        "Entrega personal en viaje",
			Description: str("Te entregamos en persona en nuestro próximo viaje a Potosí."),
			Position:    1,
			Active:      true,
		},
		{
			City:        nil,
			Name:        "Envío por correo / encomienda",
			Description: str("Enviamos tu pedido por correo o encomienda y te pasamos los datos por WhatsApp."),
			Position:    90,
			Active:      true,
		},
	}
}
