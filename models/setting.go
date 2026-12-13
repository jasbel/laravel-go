package models

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

// Setting es un ajuste que la tienda cambia desde el panel y que no es una
// lista, guardado como texto para que agregar uno no pida una migración.
type Setting struct {
	ID        int64     `json:"id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// minDepositPercent es la clave del anticipo mínimo.
const minDepositPercent = "min_deposit_percent"

// StoreSettings son los ajustes de cobranza de la tienda.
type StoreSettings struct {
	// MinDepositPercent es qué porcentaje del total tiene que cubrir el primer
	// abono de un pedido para reservarlo. Cero no pide anticipo.
	MinDepositPercent int64 `json:"min_deposit_percent"`
}

func Settings(ctx context.Context) (StoreSettings, error) {
	stored, err := model.Query[Setting]().Get(ctx)
	if err != nil {
		return StoreSettings{}, err
	}

	settings := StoreSettings{}
	for _, setting := range stored {
		if setting.Key == minDepositPercent {
			settings.MinDepositPercent, _ = strconv.ParseInt(setting.Value, 10, 64)
		}
	}

	return settings, nil
}

func SaveSettings(ctx context.Context, settings StoreSettings) error {
	now := date.Now(ctx)
	_, err := db.Table("settings").Upsert(
		ctx,
		[]db.Values{{
			"key":        minDepositPercent,
			"value":      strconv.FormatInt(settings.MinDepositPercent, 10),
			"created_at": now,
			"updated_at": now,
		}},
		[]string{"key"},
		[]string{"value", "updated_at"},
	)

	return err
}

// MinimumInstallment es el abono más chico que la tienda acepta ahora mismo
// para un pedido: el anticipo que pide para reservarlo, mientras nadie haya
// pagado nada. Las deudas de antes del sistema y los perfumes se cobran aparte.
func MinimumInstallment(ctx context.Context, order *Order) (numeric.Decimal, error) {
	if order.IsCarryover() || order.IsPerfumeOrder() || order.PaidAmount.Sign() > 0 {
		return numeric.Decimal{}, nil
	}

	settings, err := Settings(ctx)
	if err != nil {
		return numeric.Decimal{}, err
	}

	return settings.MinimumDeposit(order.Total), nil
}

const (
	perfumesWhatsAppKey       = "perfumes_whatsapp"
	perfumesSellerNameKey     = "perfumes_seller_name"
	perfumesAllowedCitiesKey  = "perfumes_allowed_cities"
	perfumesAllowOnDelivery   = "perfumes_allow_on_delivery"
	perfumesAgreementHoursKey = "perfumes_agreement_hours"
)

// PerfumeSettings reúne la configuración propia de la sección de perfumería:
// su WhatsApp, las ciudades donde entrega en persona (por ahora Cochabamba),
// si acepta pago contra entrega y cuánto duran los acuerdos de rebaja.
type PerfumeSettings struct {
	SellerName      string   `json:"seller_name"`
	WhatsApp        string   `json:"whatsapp"`
	AllowedCities   []string `json:"allowed_cities"`
	AllowOnDelivery bool     `json:"allow_on_delivery"`
	AgreementHours  int64    `json:"agreement_hours"`
}

func DefaultPerfumeSettings() PerfumeSettings {
	return PerfumeSettings{
		SellerName:      "Perfumería",
		WhatsApp:        "",
		AllowedCities:   []string{"Cochabamba"},
		AllowOnDelivery: true,
		AgreementHours:  48,
	}
}

func LoadPerfumeSettings(ctx context.Context) (PerfumeSettings, error) {
	stored, err := model.Query[Setting]().Get(ctx)
	if err != nil {
		return PerfumeSettings{}, err
	}

	settings := DefaultPerfumeSettings()
	for _, setting := range stored {
		switch setting.Key {
		case perfumesSellerNameKey:
			if clean := strings.TrimSpace(setting.Value); clean != "" {
				settings.SellerName = clean
			}
		case perfumesWhatsAppKey:
			settings.WhatsApp = NormalizePhone(setting.Value)
		case perfumesAllowedCitiesKey:
			var cities []string
			for _, part := range strings.Split(setting.Value, ",") {
				if city := strings.TrimSpace(part); city != "" {
					cities = append(cities, city)
				}
			}
			if len(cities) > 0 {
				settings.AllowedCities = cities
			}
		case perfumesAllowOnDelivery:
			settings.AllowOnDelivery = setting.Value != "false" && setting.Value != "0"
		case perfumesAgreementHoursKey:
			if hours, err := strconv.ParseInt(setting.Value, 10, 64); err == nil && hours > 0 {
				settings.AgreementHours = hours
			}
		}
	}

	return settings, nil
}

func SavePerfumeSettings(ctx context.Context, settings PerfumeSettings) error {
	now := date.Now(ctx)
	cities := settings.AllowedCities
	if len(cities) == 0 {
		cities = []string{"Cochabamba"}
	}
	hours := settings.AgreementHours
	if hours <= 0 {
		hours = 48
	}
	sellerName := strings.TrimSpace(settings.SellerName)
	if sellerName == "" {
		sellerName = "Perfumería"
	}

	allowCOD := "false"
	if settings.AllowOnDelivery {
		allowCOD = "true"
	}

	rows := []db.Values{
		{"key": perfumesSellerNameKey, "value": sellerName, "created_at": now, "updated_at": now},
		{"key": perfumesWhatsAppKey, "value": NormalizePhone(settings.WhatsApp), "created_at": now, "updated_at": now},
		{"key": perfumesAllowedCitiesKey, "value": strings.Join(cities, ","), "created_at": now, "updated_at": now},
		{"key": perfumesAllowOnDelivery, "value": allowCOD, "created_at": now, "updated_at": now},
		{"key": perfumesAgreementHoursKey, "value": strconv.FormatInt(hours, 10), "created_at": now, "updated_at": now},
	}

	_, err := db.Table("settings").Upsert(
		ctx,
		rows,
		[]string{"key"},
		[]string{"value", "updated_at"},
	)

	return err
}

func (s PerfumeSettings) AllowsCity(city string) bool {
	for _, allowed := range s.AllowedCities {
		if allowed == city {
			return true
		}
	}

	return false
}

func (s PerfumeSettings) AgreementDuration() time.Duration {
	if s.AgreementHours <= 0 {
		return 48 * time.Hour
	}

	return time.Duration(s.AgreementHours) * time.Hour
}

// MinimumDeposit es el anticipo que la tienda pide para reservar un pedido de
// total. Cero cuando no pide ninguno.
func (s StoreSettings) MinimumDeposit(total numeric.Decimal) numeric.Decimal {
	if s.MinDepositPercent <= 0 {
		return numeric.Decimal{}
	}

	minimum := Bolivianos(total.Mul(numeric.New(s.MinDepositPercent, 2)))
	if minimum.Cmp(total) > 0 {
		return total
	}

	return minimum
}
