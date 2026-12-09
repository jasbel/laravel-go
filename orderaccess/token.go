package orderaccess

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/customerauth"
	"app/models"
)

// Token lets through only the requests that carry the secret token of the order
// in the route, in the X-Order-Token header or in the query string, and the
// customer whose account placed that order.
type Token struct{}

func (Token) Handle(r *web.Request, next web.Next) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	token := r.Header.Get("X-Order-Token")
	if token == "" {
		token = r.URL.Query().Get("token")
	}
	if !order.TokenMatches(token) {
		// Their account is as good as the secret link, so «Mis pedidos» opens an
		// order without carrying the token around.
		user, err := customerauth.User(r)
		if err != nil {
			return web.Fail(err)
		}
		if !order.BelongsTo(user) {
			return web.Abortf(http.StatusForbidden, "El enlace de este pedido no es válido.")
		}
	}

	return next(r)
}
