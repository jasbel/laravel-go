package backoffice

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Admin keeps the backoffice to administrators.
type Admin struct{}

func (Admin) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageStore()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
