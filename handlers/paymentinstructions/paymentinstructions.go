// Package paymentinstructions le dice a la vitrina a dónde puede pagar un
// cliente por su cuenta: el QR simple de la tienda y sus cuentas bancarias.
package paymentinstructions

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/storefront"
)

func Index(r *web.Request) *web.Response {
	methods, err := model.Query[models.PaymentMethod]().WhereEq("active", true).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	instructions := make([]storefront.PaymentInstruction, len(methods))
	for i, method := range methods {
		instructions[i] = storefront.NewPaymentInstruction(r, method)
	}

	return web.JSON(map[string]any{"methods": instructions})
}
