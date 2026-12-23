// Package shops es donde el administrador general da de alta las marcas con
// tienda propia: su nombre, su dominio y cómo se ve.
package shops

import (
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

type shopView struct {
	models.Shop
	LogoURL *string `json:"logo_url"`
}

func Index(r *web.Request) *web.Response {
	shops, err := model.Query[models.Shop]().WithCount("products").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	views := make([]shopView, 0, len(shops))
	for _, shop := range shops {
		view := shopView{Shop: shop}
		if shop.LogoPath != nil {
			url := services.Asset(r, *shop.LogoPath)
			view.LogoURL = &url
		}
		views = append(views, view)
	}

	return inertia.Render("Shops/Index", inertia.Props{"shops": views})
}

type ShopForm struct {
	Name        string      `json:"name"`
	Domain      string      `json:"domain"`
	Tagline     *string     `json:"tagline"`
	AccentColor *string     `json:"accent_color"`
	DarkColor   *string     `json:"dark_color"`
	Active      bool        `json:"active"`
	Logo        *web.Upload `json:"logo"`
}

func (f *ShopForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(60)).Label("el nombre"),
		rule.Field(&f.Domain, rules.Required, rules.MaxChars(120)).Label("el dominio"),
		rule.Field(&f.Tagline, rules.MaxChars(160)).Label("la frase"),
		rule.Field(&f.AccentColor, rules.MaxChars(7)).Label("el color de acento"),
		rule.Field(&f.DarkColor, rules.MaxChars(7)).Label("el color oscuro"),
		rule.Field(&f.Logo, rules.Image, rules.MaxKB(2048)).Label("el logo"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ShopForm]()
	if err != nil {
		return web.Fail(err)
	}

	shop := models.Shop{}
	if err := apply(r, form, &shop); err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &shop); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Marca «"+shop.Name+"» creada. Apunta "+shop.Domain+" a la vitrina en Cloudflare para abrirla.")

	return web.RedirectRoute("shops.index")
}

func Update(r *web.Request) *web.Response {
	shop, err := model.FromRoute[models.Shop](r, "shop")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ShopForm]()
	if err != nil {
		return web.Fail(err)
	}

	previousLogo := shop.LogoPath
	if err := apply(r, form, &shop); err != nil {
		return web.Fail(err)
	}
	if err := model.Save(r, &shop); err != nil {
		return web.Fail(err)
	}
	if form.Logo != nil && previousLogo != nil {
		storage.Use("public").Delete(r, *previousLogo)
	}

	inertia.Flash(r, "toast", "Marca «"+shop.Name+"» guardada.")

	return web.RedirectRoute("shops.index")
}

func Destroy(r *web.Request) *web.Response {
	shop, err := model.FromRoute[models.Shop](r, "shop")
	if err != nil {
		return web.Fail(err)
	}

	// Con productos, borrarla los dejaría huérfanos en la tienda general sin que
	// nadie lo decida: primero se pasan a otra marca, o se apaga.
	used, err := model.Query[models.Product]().WhereEq("shop_id", shop.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if used {
		return web.Invalid("name", "Esa marca tiene productos. Apágala para cerrar su tienda, o pasa sus productos a otra marca antes de borrarla.")
	}

	if err := model.Delete(r, &shop); err != nil {
		return web.Fail(err)
	}
	if shop.LogoPath != nil {
		storage.Use("public").Delete(r, *shop.LogoPath)
	}

	inertia.Flash(r, "toast", "Marca «"+shop.Name+"» eliminada.")

	return web.RedirectRoute("shops.index")
}

func apply(r *web.Request, form ShopForm, shop *models.Shop) error {
	domain := models.ShopDomain(form.Domain)
	if !models.IsShopDomain(domain) {
		return rules.Fail("domain", "Escribe el dominio de la tienda, como nasdix.asbel.dev.")
	}

	taken, err := model.Query[models.Shop]().WhereEq("domain", domain).WhereNe("id", shop.ID).Exists(r)
	if err != nil {
		return err
	}
	if taken {
		return rules.Fail("domain", "Ese dominio ya es de otra marca.")
	}

	for field, color := range map[string]*string{"accent_color": form.AccentColor, "dark_color": form.DarkColor} {
		if color != nil && *color != "" && !models.IsHexColor(*color) {
			return rules.Fail(field, "Elige un color.")
		}
	}

	shop.Name = strings.TrimSpace(form.Name)
	shop.Domain = domain
	shop.Tagline = optional(form.Tagline)
	shop.AccentColor = optional(form.AccentColor)
	shop.DarkColor = optional(form.DarkColor)
	shop.Active = form.Active

	if form.Logo != nil {
		path, err := form.Logo.Store(r, storage.Use("public"), "shops")
		if err != nil {
			return err
		}
		shop.LogoPath = &path
	}

	return nil
}

func optional(value *string) *string {
	if value == nil {
		return nil
	}
	if clean := strings.TrimSpace(*value); clean != "" {
		return &clean
	}

	return nil
}
