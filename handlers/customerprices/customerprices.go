// Package customerprices guarda lo que cada cliente mayorista paga por una
// docena: unos pagan al contado y otros tardan, así que el precio se acuerda
// cliente por cliente.
package customerprices

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type PriceForm struct {
	UserID     int64           `json:"user_id"`
	ProductID  int64           `json:"product_id"`
	DozenPrice numeric.Decimal `json:"dozen_price"`
}

func (f *PriceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rules.Required, rule.Message(model.Exists[models.User](), "Elige un cliente.")).
			Label("el cliente").
			Invalid("Elige un cliente."),
		rule.Field(&f.ProductID, rules.Required, rule.Message(model.Exists[models.Product](), "Elige un producto.")).
			Label("el producto").
			Invalid("Elige un producto."),
		rule.Field(&f.DozenPrice, rules.Required, rules.AtLeast(1)).Label("el precio por docena").Invalid("Escribe un precio válido, por ejemplo 500.00."),
	)
}

// AgreedPrice es lo único que cambia al editar un precio ya acordado: el
// cliente y el producto son los de la fila.
type AgreedPrice struct {
	DozenPrice numeric.Decimal `json:"dozen_price"`
}

func (f *AgreedPrice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DozenPrice, rules.Required, rules.AtLeast(1)).Label("el precio por docena").Invalid("Escribe un precio válido, por ejemplo 500.00."),
	)
}

func Index(r *web.Request) *web.Response {
	prices, err := model.Query[models.CustomerPrice]().With("user", "product").OrderBy("user_id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	customers, err := model.Query[models.User]().WhereEq("is_admin", false).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Un precio acordado solo sirve sobre un producto que se vende por mayor,
	// así que el formulario ofrece esos y nada más.
	products, err := model.Query[models.Product]().
		Scope(models.Apparel).
		Scope(models.OnSale).
		Where("dozen_price", ">", 0).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CustomerPrices/Index", inertia.Props{
		"prices":    prices,
		"customers": customers,
		"products":  products,
	})
}

// Store acuerda un precio, o cambia el que ese cliente ya tenía en ese
// producto, para que guardar dos veces no falle por el índice único.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PriceForm]()
	if err != nil {
		return web.Fail(err)
	}

	agreed, err := model.Query[models.CustomerPrice]().
		WhereEq("user_id", form.UserID).
		WhereEq("product_id", form.ProductID).
		Limit(1).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if len(agreed) > 0 {
		price := agreed[0]
		price.DozenPrice = form.DozenPrice.Round(2)
		if err := model.Save(r, &price); err != nil {
			return web.Fail(err)
		}
	} else {
		price := models.CustomerPrice{
			UserID:     form.UserID,
			ProductID:  form.ProductID,
			DozenPrice: form.DozenPrice.Round(2),
		}
		if err := model.Create(r, &price); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Precio del cliente guardado.")

	return web.RedirectRoute("customerprices.index")
}

func Update(r *web.Request) *web.Response {
	price, err := model.FromRoute[models.CustomerPrice](r, "customerprice")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AgreedPrice]()
	if err != nil {
		return web.Fail(err)
	}

	price.DozenPrice = form.DozenPrice.Round(2)
	if err := model.Save(r, &price); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Precio del cliente actualizado.")

	return web.RedirectRoute("customerprices.index")
}

func Destroy(r *web.Request) *web.Response {
	price, err := model.FromRoute[models.CustomerPrice](r, "customerprice")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &price); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "El cliente vuelve al precio del producto.")

	return web.RedirectRoute("customerprices.index")
}
