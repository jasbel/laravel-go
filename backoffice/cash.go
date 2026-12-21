package backoffice

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Owner deja pasar solo al administrador general, que es quien prende o apaga
// los módulos de cada negocio.
type Owner struct{}

func (Owner) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageEverything()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Till guarda la entrada a una caja: tiene que estar prendida y ser de un
// negocio que el usuario administra. Con Section mira la caja de esa sección;
// sin ella, la caja de la ruta.
type Till struct {
	Section models.StoreSection
}

func (t Till) Handle(r *web.Request, next web.Next) *web.Response {
	var register models.CashRegister
	var err error
	if t.Section != "" {
		register, err = model.Query[models.CashRegister]().WhereEq("section", t.Section).First(r)
	} else {
		register, err = model.FromRoute[models.CashRegister](r, "register")
	}
	if err != nil {
		return web.Fail(err)
	}

	// Una caja apagada no existe para el panel, igual que una ruta que no hay.
	if !register.Enabled {
		return web.Abort(http.StatusNotFound)
	}
	if !models.CurrentUser(r).CanUseCashRegister(register) {
		return web.Fail(auth.Deny("No tienes permiso para abrir esta caja."))
	}

	return next(r)
}
