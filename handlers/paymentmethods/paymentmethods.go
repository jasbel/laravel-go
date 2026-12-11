// Package paymentmethods administra, desde el backoffice, las formas de pago
// que la tienda atiende a mano: el QR simple que sube una vez y las cuentas
// bancarias que el cliente copia en la app de su banco.
package paymentmethods

import (
	"context"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
	"app/services"
)

type MethodForm struct {
	Kind        models.PaymentMethodKind `json:"kind"`
	Bank        string                   `json:"bank"`
	Holder      string                   `json:"holder"`
	Document    *string                  `json:"document"`
	Account     *string                  `json:"account"`
	AccountKind *string                  `json:"account_kind"`
	Note        *string                  `json:"note"`
	Active      bool                     `json:"active"`
	Image       *web.Upload              `json:"image"`
}

func (f *MethodForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rules.Required, rules.OneOf(models.PaymentMethodQR, models.PaymentMethodBank)).Label("el tipo"),
		rule.Field(&f.Bank, rules.Required, rules.MaxChars(100)).Label("el banco"),
		rule.Field(&f.Holder, rules.Required, rules.MaxChars(150)).Label("el titular"),
		rule.Field(&f.Document, rules.MaxChars(30)).Label("el NIT o CI"),
		rule.Field(&f.Account, rules.MaxChars(40)).Label("el número de cuenta"),
		rule.Field(&f.AccountKind, rules.MaxChars(40)).Label("el tipo de cuenta"),
		rule.Field(&f.Note, rules.MaxChars(200)).Label("la nota"),
		rule.Field(&f.Image, rules.Image, rules.MaxKB(4096)).Label("la imagen del QR"),
	)
}

// missing dice qué le falta al formulario según el tipo que eligió la tienda:
// un QR sin imagen no se puede escanear, y una cuenta sin número no recibe
// nada. Son reglas de un campo que depende de otro, así que viven aquí y no en
// Rules, que no corre sobre un campo vacío.
func (f *MethodForm) missing(current *models.PaymentMethod) (string, string) {
	if f.Kind == models.PaymentMethodQR && f.Image == nil && (current == nil || current.ImagePath == nil) {
		return "image", "Debes subir la imagen del QR."
	}
	if f.Kind == models.PaymentMethodBank && trimmed(f.Account) == nil {
		return "account", "Debes completar el número de la cuenta bancaria."
	}

	return "", ""
}

// apply pasa el formulario a la forma de pago, sin tocar su imagen.
func (f *MethodForm) apply(method *models.PaymentMethod) {
	method.Kind = f.Kind
	method.Bank = strings.TrimSpace(f.Bank)
	method.Holder = strings.TrimSpace(f.Holder)
	method.Document = trimmed(f.Document)
	method.Account = trimmed(f.Account)
	method.AccountKind = trimmed(f.AccountKind)
	method.Note = trimmed(f.Note)
	method.Active = f.Active

	// Un QR se mira, no se copia: el número de cuenta solo cuenta para una
	// cuenta bancaria.
	if method.Kind == models.PaymentMethodQR {
		method.Account = nil
		method.AccountKind = nil
	}
}

// view es la forma de pago como la lee la pantalla, con la URL de su QR.
type view struct {
	models.PaymentMethod
	ImageURL *string `json:"image_url"`
}

func Index(r *web.Request) *web.Response {
	methods, err := model.Query[models.PaymentMethod]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	listed := make([]view, len(methods))
	for i, method := range methods {
		listed[i] = view{PaymentMethod: method, ImageURL: imageURL(r, method)}
	}

	return inertia.Render("PaymentMethods/Index", inertia.Props{
		"methods":      listed,
		"accountKinds": models.AccountKinds,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MethodForm]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := form.missing(nil); field != "" {
		return web.Invalid(field, message)
	}

	var method models.PaymentMethod
	form.apply(&method)
	if form.Image != nil {
		path, err := form.Image.Store(r, storage.Use("public"), "payment-methods")
		if err != nil {
			return web.Fail(err)
		}
		method.ImagePath = &path
	}

	if err := model.Create(r, &method); err != nil {
		discard(r, method.ImagePath)

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Forma de pago creada.")

	return web.RedirectRoute("paymentmethods.index")
}

func Update(r *web.Request) *web.Response {
	method, err := model.FromRoute[models.PaymentMethod](r, "paymentmethod")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MethodForm]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := form.missing(&method); field != "" {
		return web.Invalid(field, message)
	}

	replaced := method.ImagePath
	form.apply(&method)

	if form.Image != nil {
		path, err := form.Image.Store(r, storage.Use("public"), "payment-methods")
		if err != nil {
			return web.Fail(err)
		}
		method.ImagePath = &path
	}

	if err := model.Save(r, &method); err != nil {
		if form.Image != nil {
			discard(r, method.ImagePath)
		}

		return web.Fail(err)
	}
	if form.Image != nil {
		discard(r, replaced)
	}

	inertia.Flash(r, "toast", "Forma de pago actualizada.")

	return web.RedirectRoute("paymentmethods.index")
}

func Destroy(r *web.Request) *web.Response {
	method, err := model.FromRoute[models.PaymentMethod](r, "paymentmethod")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &method); err != nil {
		return web.Fail(err)
	}
	discard(r, method.ImagePath)

	inertia.Flash(r, "toast", "Forma de pago eliminada.")

	return web.RedirectRoute("paymentmethods.index")
}

func imageURL(ctx context.Context, method models.PaymentMethod) *string {
	if method.ImagePath == nil {
		return nil
	}
	url := services.Asset(ctx, *method.ImagePath)

	return &url
}

func discard(ctx context.Context, path *string) {
	if path != nil {
		storage.Use("public").Delete(ctx, *path)
	}
}

func trimmed(value *string) *string {
	if value == nil {
		return nil
	}
	if clean := strings.TrimSpace(*value); clean != "" {
		return &clean
	}

	return nil
}
