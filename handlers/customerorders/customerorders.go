// Package customerorders lists the orders of the customer who asks for them,
// so «Mis pedidos» survives a change of browser.
package customerorders

import (
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/storefront"
)

func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()

	orders, err := model.Query[models.Order]().
		WhereEq("user_id", user.ID).
		With("items", "payments").
		Latest("created_at").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	cards := make([]storefront.OrderCard, len(orders))
	owing := 0
	balance := numeric.Decimal{}
	for i, order := range orders {
		cards[i] = storefront.NewOrderCard(order)
		if order.HasDebt() {
			owing++
			balance = balance.Add(order.Balance())
		}
	}

	// La deuda total es lo primero que el cliente quiere saber al entrar a sus
	// pedidos: paga por partes, así que casi siempre debe algo.
	return web.JSON(map[string]any{
		"orders": cards,
		"debt":   map[string]any{"balance": models.Bolivianos(balance), "orders": owing},
	})
}
