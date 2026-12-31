// Package salonsettings administra la configuración del salón de belleza: su
// identidad pública, el QR propio con el que cobra las señas y las reglas de la
// agenda y de las comisiones.
package salonsettings

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
	"app/services"
)

type SettingsForm struct {
	Name               string          `json:"name"`
	Address            string          `json:"address"`
	WhatsApp           string          `json:"whatsapp"`
	QRBank             string          `json:"qr_bank"`
	QRHolder           string          `json:"qr_holder"`
	QRNote             string          `json:"qr_note"`
	SlotStepMinutes    int64           `json:"slot_step_minutes"`
	DepositHoldMinutes int64           `json:"deposit_hold_minutes"`
	CommissionBase     string          `json:"commission_base"`
	MinDeposit         numeric.Decimal `json:"min_deposit"`
	QRImage            *web.Upload     `json:"qr_image"`
	ModelCommission    numeric.Decimal `json:"model_commission"`
	PayWeekStart       int64           `json:"pay_week_start"`
	WhatsAppGroup      string          `json:"whatsapp_group"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(80)).Label("el nombre del salón"),
		rule.Field(&f.Address, rules.MaxChars(200)).Label("la dirección"),
		rule.Field(&f.WhatsApp, rules.MaxChars(20)).Label("el WhatsApp"),
		rule.Field(&f.QRBank, rules.MaxChars(100)).Label("el banco del QR"),
		rule.Field(&f.QRHolder, rules.MaxChars(150)).Label("el titular del QR"),
		rule.Field(&f.QRNote, rules.MaxChars(200)).Label("la nota del QR"),
		rule.Field(&f.SlotStepMinutes, rules.Required, rules.OneOf[int64](15, 30)).Label("el paso de la agenda").Invalid("La agenda ofrece horarios cada 15 o cada 30 minutos."),
		rule.Field(&f.DepositHoldMinutes, rules.Required, rules.Between(10, 1440)).Label("la espera de la seña"),
		rule.Field(&f.CommissionBase, rules.Required, rules.OneOf(models.SalonCommissionBases...)).Label("la base de la comisión"),
		rule.Field(&f.PayWeekStart, rules.Between(0, 6)).Label("el día de pago"),
		rule.Field(&f.WhatsAppGroup, rules.MaxChars(200)).Label("el enlace del grupo"),
		rule.Field(&f.QRImage, rules.Image, rules.MaxKB(4096)).Label("la imagen del QR"),
	)
}

func Index(r *web.Request) *web.Response {
	settings, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	var qrURL *string
	if settings.QRImagePath != "" {
		url := services.Asset(r, settings.QRImagePath)
		qrURL = &url
	}

	return inertia.Render("Salon/Settings/Index", inertia.Props{
		"settings":        settings,
		"qrUrl":           qrURL,
		"commissionBases": models.SalonCommissionBases,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	current, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	if form.MinDeposit.Sign() < 0 {
		return web.Invalid("min_deposit", "El anticipo mínimo no puede ser negativo.")
	}

	if form.ModelCommission.Sign() < 0 {
		return web.Invalid("model_commission", "El pago por modelo no puede ser negativo.")
	}
	group := strings.TrimSpace(form.WhatsAppGroup)
	if group != "" && !strings.HasPrefix(group, "https://chat.whatsapp.com/") {
		return web.Invalid("whatsapp_group", "Pega el enlace de invitación del grupo: empieza con https://chat.whatsapp.com/")
	}

	whatsapp := models.NormalizePhone(form.WhatsApp)
	if form.WhatsApp != "" && len(whatsapp) != 8 {
		return web.Invalid("whatsapp", "Escribe un número de WhatsApp válido de 8 dígitos (por ejemplo 70712345).")
	}

	settings := models.SalonSettings{
		Name:               form.Name,
		Address:            form.Address,
		WhatsApp:           whatsapp,
		QRImagePath:        current.QRImagePath,
		QRBank:             form.QRBank,
		QRHolder:           form.QRHolder,
		QRNote:             form.QRNote,
		SlotStepMinutes:    form.SlotStepMinutes,
		DepositHoldMinutes: form.DepositHoldMinutes,
		CommissionBase:     form.CommissionBase,
		MinDeposit:         form.MinDeposit,
		ModelCommission:    form.ModelCommission,
		PayWeekStart:       form.PayWeekStart,
		WhatsAppGroup:      group,
	}

	// El QR del salón lo ve la clienta en su celular para pagar la seña, así que
	// vive en el disco público.
	if form.QRImage != nil {
		path, err := form.QRImage.Store(r, storage.Use("public"), "salon")
		if err != nil {
			return web.Fail(err)
		}
		settings.QRImagePath = path
	}

	if err := models.SaveSalonSettings(r, settings); err != nil {
		if form.QRImage != nil {
			storage.Use("public").Delete(r, settings.QRImagePath)
		}

		return web.Fail(err)
	}
	if form.QRImage != nil && current.QRImagePath != "" {
		storage.Use("public").Delete(r, current.QRImagePath)
	}

	inertia.Flash(r, "toast", "Ajustes del salón guardados.")

	return web.RedirectRoute("salon.settings.index")
}
