package storefront

import (
	"context"

	"app/models"
	"app/services"
)

// Shop es lo que la vitrina necesita para vestirse con una marca: el nombre, la
// frase, el logo y sus dos colores.
type Shop struct {
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Domain      string  `json:"domain"`
	Tagline     *string `json:"tagline"`
	Logo        *string `json:"logo"`
	AccentColor *string `json:"accent_color"`
	DarkColor   *string `json:"dark_color"`
}

func NewShop(ctx context.Context, shop models.Shop) Shop {
	view := Shop{
		Name:        shop.Name,
		Slug:        shop.Slug,
		Domain:      shop.Domain,
		Tagline:     shop.Tagline,
		AccentColor: shop.AccentColor,
		DarkColor:   shop.DarkColor,
	}
	if shop.LogoPath != nil {
		url := services.Asset(ctx, *shop.LogoPath)
		view.Logo = &url
	}

	return view
}
