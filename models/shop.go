package models

import (
	"context"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Shop es una marca con tienda propia: su dominio muestra solo sus productos,
// mientras la tienda general los muestra todos junto a los demás.
type Shop struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Domain      string    `json:"domain"`
	Tagline     *string   `json:"tagline"`
	LogoPath    *string   `json:"logo_path"`
	AccentColor *string   `json:"accent_color"`
	DarkColor   *string   `json:"dark_color"`
	Active      bool      `json:"active" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	ProductsCount *int      `json:"products_count,omitzero" model:"count"`
	Products      []Product `json:"products,omitzero" model:"has_many"`
}

func (s *Shop) Creating(ctx context.Context) error {
	if s.Slug != "" {
		return nil
	}

	slug, err := availableSlug[Shop](ctx, slugify(s.Name))
	if err != nil {
		return err
	}
	s.Slug = slug

	return nil
}

// ShopDomain deja un dominio como se guarda: sin protocolo, ruta ni puerto y en
// minúsculas, para que «https://Nasdix.asbel.dev/» y «nasdix.asbel.dev» sean el
// mismo.
func ShopDomain(raw string) string {
	domain := strings.ToLower(strings.TrimSpace(raw))
	domain = strings.TrimPrefix(domain, "https://")
	domain = strings.TrimPrefix(domain, "http://")
	if i := strings.IndexAny(domain, "/?#"); i >= 0 {
		domain = domain[:i]
	}
	if i := strings.LastIndex(domain, ":"); i >= 0 {
		domain = domain[:i]
	}

	return domain
}

var shopDomainPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

func IsShopDomain(domain string) bool {
	return len(domain) <= 120 && shopDomainPattern.MatchString(domain)
}

var hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func IsHexColor(color string) bool {
	return hexColorPattern.MatchString(color)
}

// ShopFor encuentra la marca que atiende un dominio o se llama por su slug. Nil
// es la tienda general: un dominio que no es de ninguna marca, o una marca
// apagada, muestra todo.
func ShopFor(ctx context.Context, hostOrSlug string) (*Shop, error) {
	key := ShopDomain(hostOrSlug)
	if key == "" {
		return nil, nil
	}

	shop, err := model.Query[Shop]().
		WhereEq("active", true).
		WhereGroup(func(q *model.Builder[Shop]) *model.Builder[Shop] {
			return q.WhereEq("domain", key).OrWhereEq("slug", key)
		}).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &shop, nil
}

// InShop deja en la consulta solo los productos de una marca.
func InShop(shop *Shop) func(*model.Builder[Product]) *model.Builder[Product] {
	return func(q *model.Builder[Product]) *model.Builder[Product] {
		if shop == nil {
			return q
		}

		return q.WhereEq("shop_id", shop.ID)
	}
}

// Sells reporta si la marca puede vender el producto. La tienda general (nil)
// vende todo.
func (s *Shop) Sells(product Product) bool {
	return s == nil || (product.ShopID != nil && *product.ShopID == s.ID)
}
