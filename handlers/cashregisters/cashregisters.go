// Package cashregisters es donde el administrador general decide qué negocios
// llevan caja: prende o apaga la de cada sección y crea negocios nuevos que solo
// llevan caja.
package cashregisters

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

func Index(r *web.Request) *web.Response {
	registers, err := model.Query[models.CashRegister]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Cash/Registers/Index", inertia.Props{
		"registers": registers,
	})
}

type RegisterForm struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

func (f *RegisterForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(60)).Label("el nombre"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}

	register := models.CashRegister{Name: strings.TrimSpace(form.Name), Enabled: true}
	if err := model.Create(r, &register); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Caja de «"+register.Name+"» creada.")

	return web.RedirectRoute("cashregisters.index")
}

func Update(r *web.Request) *web.Response {
	register, err := model.FromRoute[models.CashRegister](r, "register")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Las cajas de las secciones llevan el nombre de su sección: solo se
	// prenden o apagan.
	if register.IsCustom() {
		register.Name = strings.TrimSpace(form.Name)
	}
	register.Enabled = form.Enabled
	if err := model.Save(r, &register); err != nil {
		return web.Fail(err)
	}

	state := "apagada"
	if register.Enabled {
		state = "prendida"
	}
	inertia.Flash(r, "toast", "Caja de «"+register.Name+"» "+state+".")

	return web.RedirectRoute("cashregisters.index")
}

func Destroy(r *web.Request) *web.Response {
	register, err := model.FromRoute[models.CashRegister](r, "register")
	if err != nil {
		return web.Fail(err)
	}

	if !register.IsCustom() {
		return web.Invalid("name", "La caja de una sección no se borra: apágala si ese negocio no la usa.")
	}

	// Lo anotado y los cierres son la historia del negocio: borrar la caja se
	// los llevaría, así que con historia solo se apaga.
	used, err := model.Query[models.CashMovement]().WhereEq("cash_register_id", register.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !used {
		used, err = model.Query[models.CashClosure]().WhereEq("cash_register_id", register.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	if used {
		return web.Invalid("name", "Esa caja ya tiene movimientos o cierres. Apágala para sacarla del panel sin perder su historia.")
	}

	if err := model.Delete(r, &register); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Caja de «"+register.Name+"» eliminada.")

	return web.RedirectRoute("cashregisters.index")
}
