// Package salonimports sube en lote las clientas, los servicios, las
// especialistas y los productos del salón desde una planilla de Excel o CSV: primero
// muestra qué haría con cada fila y guarda solo cuando la dueña confirma.
package salonimports

import (
	"io"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

func Index(r *web.Request) *web.Response {
	return inertia.Render("Salon/Imports/Index", inertia.Props{
		"kinds":   actions.SalonImportKinds,
		"labels":  actions.SalonImportLabels,
		"columns": actions.SalonImportColumns,
	})
}

type ImportForm struct {
	Kind    string      `json:"kind"`
	File    *web.Upload `json:"file"`
	Confirm bool        `json:"confirm"`
}

func (f *ImportForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rules.Required, rules.OneOf(actions.SalonImportKinds...)).Label("qué vas a importar"),
		rule.Field(&f.File, rules.Required, rules.MaxKB(2048)).Label("el archivo"),
	)
}

// Store arma la vista previa del archivo, o lo guarda si viene confirmado. El
// resultado vuelve a la página como dato de un solo uso.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ImportForm]()
	if err != nil {
		return web.Fail(err)
	}

	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return web.Fail(err)
	}

	result, err := actions.ImportSalonSheet(r, actions.SalonImport{
		Kind:      form.Kind,
		File:      form.File.Name,
		Data:      data,
		Save:      form.Confirm,
		By:        models.CurrentUser(r),
		IP:        r.IP(),
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "import", result)
	if result.Saved {
		inertia.Flash(r, "toast", "Importación guardada.")
	}

	return web.Back()
}
