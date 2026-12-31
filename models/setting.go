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

const (
	salonNameKey               = "salon_name"
	salonAddressKey            = "salon_address"
	salonWhatsAppKey           = "salon_whatsapp"
	salonQRImagePathKey        = "salon_qr_image_path"
	salonQRBankKey             = "salon_qr_bank"
	salonQRHolderKey           = "salon_qr_holder"
	salonQRNoteKey             = "salon_qr_note"
	salonSlotStepMinutesKey    = "salon_slot_step_minutes"
	salonDepositHoldMinutesKey = "salon_deposit_hold_minutes"
	salonCommissionBaseKey     = "salon_commission_base"
	salonMinDepositKey         = "salon_min_deposit"
	salonModelCommissionKey    = "salon_model_commission"
	salonPayWeekStartKey       = "salon_pay_week_start"
	salonWhatsAppGroupKey      = "salon_whatsapp_group"
)

// La comisión de una especialista se puede calcular sobre lo que la clienta pagó
// realmente o sobre el precio de lista. Lo primero reparte la rebaja entre el
// salón y la especialista; lo segundo la paga entera el salón.
const (
	SalonCommissionNet   = "net"
	SalonCommissionGross = "gross"
)

var SalonCommissionBases = []string{SalonCommissionNet, SalonCommissionGross}

// SalonSettings es la configuración del salón de belleza: su identidad pública,
// el QR con el que cobra las señas y las dos reglas que mueven la agenda y la
// caja (cada cuánto se ofrecen horarios y cuánto espera una seña).
type SalonSettings struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	WhatsApp string `json:"whatsapp"`
	// QRImagePath es el QR bancario propio del salón, en el disco público. No es
	// el QR de la tienda de ropa: el salón cobra a su propia cuenta.
	QRImagePath        string `json:"qr_image_path"`
	QRBank             string `json:"qr_bank"`
	QRHolder           string `json:"qr_holder"`
	QRNote             string `json:"qr_note"`
	SlotStepMinutes    int64  `json:"slot_step_minutes"`
	DepositHoldMinutes int64  `json:"deposit_hold_minutes"`
	CommissionBase     string `json:"commission_base"`
	// MinDeposit es el anticipo más chico con el que se agenda una cita, aunque
	// sus servicios pidan menos o nada.
	MinDeposit numeric.Decimal `json:"min_deposit"`
	// ModelCommission es lo que gana la especialista por atender a una modelo.
	ModelCommission numeric.Decimal `json:"model_commission"`
	// PayWeekStart es el día en que empieza la semana de pago (0 domingo).
	PayWeekStart int64 `json:"pay_week_start"`
	// WhatsAppGroup es el enlace de invitación del grupo del equipo.
	WhatsAppGroup string `json:"whatsapp_group"`
}

func DefaultSalonSettings() SalonSettings {
	return SalonSettings{
		Name:               "Salón de Belleza",
		SlotStepMinutes:    30,
		DepositHoldMinutes: 60,
		CommissionBase:     SalonCommissionNet,
		MinDeposit:         numeric.FromInt(50),
		ModelCommission:    numeric.FromInt(40),
		PayWeekStart:       1,
	}
}

func LoadSalonSettings(ctx context.Context) (SalonSettings, error) {
	stored, err := model.Query[Setting]().Get(ctx)
	if err != nil {
		return SalonSettings{}, err
	}

	settings := DefaultSalonSettings()
	for _, setting := range stored {
		value := strings.TrimSpace(setting.Value)
		switch setting.Key {
		case salonNameKey:
			if value != "" {
				settings.Name = value
			}
		case salonAddressKey:
			settings.Address = value
		case salonWhatsAppKey:
			settings.WhatsApp = NormalizePhone(value)
		case salonQRImagePathKey:
			settings.QRImagePath = value
		case salonQRBankKey:
			settings.QRBank = value
		case salonQRHolderKey:
			settings.QRHolder = value
		case salonQRNoteKey:
			settings.QRNote = value
		case salonSlotStepMinutesKey:
			if step, err := strconv.ParseInt(value, 10, 64); err == nil && (step == 15 || step == 30) {
				settings.SlotStepMinutes = step
			}
		case salonDepositHoldMinutesKey:
			if hold, err := strconv.ParseInt(value, 10, 64); err == nil && hold > 0 {
				settings.DepositHoldMinutes = hold
			}
		case salonMinDepositKey:
			if amount, err := numeric.Parse(value); err == nil && amount.Sign() >= 0 {
				settings.MinDeposit = amount
			}
		case salonModelCommissionKey:
			if amount, err := numeric.Parse(value); err == nil && amount.Sign() >= 0 {
				settings.ModelCommission = amount
			}
		case salonPayWeekStartKey:
			if day, err := strconv.ParseInt(value, 10, 64); err == nil && day >= 0 && day <= 6 {
				settings.PayWeekStart = day
			}
		case salonWhatsAppGroupKey:
			settings.WhatsAppGroup = value
		case salonCommissionBaseKey:
			if value == SalonCommissionNet || value == SalonCommissionGross {
				settings.CommissionBase = value
			}
		}
	}

	return settings, nil
}

func SaveSalonSettings(ctx context.Context, settings SalonSettings) error {
	now := date.Now(ctx)
	defaults := DefaultSalonSettings()

	name := strings.TrimSpace(settings.Name)
	if name == "" {
		name = defaults.Name
	}
	if settings.SlotStepMinutes != 15 && settings.SlotStepMinutes != 30 {
		settings.SlotStepMinutes = defaults.SlotStepMinutes
	}
	if settings.DepositHoldMinutes <= 0 {
		settings.DepositHoldMinutes = defaults.DepositHoldMinutes
	}
	if settings.CommissionBase != SalonCommissionNet && settings.CommissionBase != SalonCommissionGross {
		settings.CommissionBase = defaults.CommissionBase
	}

	rows := []db.Values{
		{"key": salonNameKey, "value": name},
		{"key": salonAddressKey, "value": strings.TrimSpace(settings.Address)},
		{"key": salonWhatsAppKey, "value": NormalizePhone(settings.WhatsApp)},
		{"key": salonQRImagePathKey, "value": strings.TrimSpace(settings.QRImagePath)},
		{"key": salonQRBankKey, "value": strings.TrimSpace(settings.QRBank)},
		{"key": salonQRHolderKey, "value": strings.TrimSpace(settings.QRHolder)},
		{"key": salonQRNoteKey, "value": strings.TrimSpace(settings.QRNote)},
		{"key": salonSlotStepMinutesKey, "value": strconv.FormatInt(settings.SlotStepMinutes, 10)},
		{"key": salonDepositHoldMinutesKey, "value": strconv.FormatInt(settings.DepositHoldMinutes, 10)},
		{"key": salonCommissionBaseKey, "value": settings.CommissionBase},
		{"key": salonMinDepositKey, "value": Bolivianos(settings.MinDeposit).String()},
		{"key": salonModelCommissionKey, "value": Bolivianos(settings.ModelCommission).String()},
		{"key": salonPayWeekStartKey, "value": strconv.FormatInt(settings.PayWeekStart, 10)},
		{"key": salonWhatsAppGroupKey, "value": strings.TrimSpace(settings.WhatsAppGroup)},
	}
	for i := range rows {
		rows[i]["created_at"] = now
		rows[i]["updated_at"] = now
	}

	_, err := db.Table("settings").Upsert(ctx, rows, []string{"key"}, []string{"value", "updated_at"})

	return err
}

// Deposit es el anticipo con el que se agenda: la seña de cada servicio, nunca
// menos que el mínimo del salón, y nunca más que la cuenta entera.
func (s SalonSettings) Deposit(services []SalonService) numeric.Decimal {
	total, deposit := numeric.Decimal{}, numeric.Decimal{}
	for _, service := range services {
		total = total.Add(service.Price)
		deposit = deposit.Add(service.DepositAmount)
	}
	if deposit.Cmp(s.MinDeposit) < 0 {
		deposit = s.MinDeposit
	}
	if deposit.Cmp(total) > 0 {
		deposit = total
	}

	return Bolivianos(deposit)
}

// DepositHold es cuánto tiempo una reserva sin pagar mantiene su horario.
func (s SalonSettings) DepositHold() time.Duration {
	if s.DepositHoldMinutes <= 0 {
		return time.Hour
	}

	return time.Duration(s.DepositHoldMinutes) * time.Minute
}

// SlotStep es cada cuántos minutos la vitrina ofrece un horario libre.
func (s SalonSettings) SlotStep() int64 {
	if s.SlotStepMinutes != 15 && s.SlotStepMinutes != 30 {
		return 30
	}

	return s.SlotStepMinutes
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
