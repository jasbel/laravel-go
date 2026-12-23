package models

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

// A product is a draft while an administrator is still filling it in from their
// phone, and published once it may reach the storefront.
const (
	ProductDraft     = "draft"
	ProductPublished = "published"

	// SingleVariantSize es la etiqueta interna para productos que se venden por
	// unidad sin tallas ni variantes nombradas (por ejemplo juguetes diminutos).
	SingleVariantSize = "Único"
)

type Product struct {
	ID                int64            `json:"id"`
	Section           StoreSection     `json:"section" db:",default"`
	CategoryID        int64            `json:"category_id"`
	ShopID            *int64           `json:"shop_id"`
	Name              string           `json:"name"`
	Slug              string           `json:"slug"`
	Brand             *string          `json:"brand"`
	Gender            *string          `json:"gender"`
	FragranceType     *string          `json:"fragrance_type"`
	Volume            *string          `json:"volume"`
	Condition         *string          `json:"condition"`
	Description       *string          `json:"description"`
	CatalogPrice      *numeric.Decimal `json:"catalog_price"`
	Price             numeric.Decimal  `json:"price"`
	CostPrice         *numeric.Decimal `json:"cost_price"`
	MinPrice          *numeric.Decimal `json:"min_price"`
	AutoApproveOffers bool             `json:"auto_approve_offers" db:",default"`
	DozenPrice        numeric.Decimal  `json:"dozen_price" db:",default"`
	Active            bool             `json:"active" db:"is_active"`
	OnOrder           bool             `json:"on_order" db:",default"`
	Status            string           `json:"status" db:",default"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`

	Category *Category        `json:"category,omitzero" model:"belongs_to"`
	Shop     *Shop            `json:"shop,omitzero" model:"belongs_to"`
	Variants []ProductVariant `json:"variants,omitzero" model:"has_many"`
	Images   []ProductImage   `json:"images,omitzero" model:"has_many"`
}

func (p *Product) Creating(ctx context.Context) error {
	if p.Slug != "" {
		return nil
	}

	slug, err := availableSlug[Product](ctx, slugify(p.Name))
	if err != nil {
		return err
	}
	p.Slug = slug

	return nil
}

func (p *Product) IsDraft() bool {
	return p.Status == ProductDraft
}

// SellsByDozen reporta si el producto tiene un precio de mayoreo, que es lo
// que habilita la compra por paquetes a los clientes con cuenta.
func (p *Product) SellsByDozen() bool {
	return !p.SellsByUnit() && p.Section != SectionPerfumes && p.DozenPrice.Sign() > 0
}

// ProductSlug returns the slug a product named name may use.
func ProductSlug(ctx context.Context, name string) (string, error) {
	return availableSlug[Product](ctx, slugify(name))
}

// Cover is the image shown in listings: the one saved first, or nil when the product has none.
func (p *Product) Cover() *ProductImage {
	var cover *ProductImage
	for i := range p.Images {
		if cover == nil || p.Images[i].Position < cover.Position {
			cover = &p.Images[i]
		}
	}

	return cover
}

// Stock is the number of units left over every size.
func (p *Product) Stock() int64 {
	var total int64
	for _, variant := range p.Variants {
		total += variant.Stock
	}

	return total
}

// Sizes lists the sizes that still have stock, in the order the variants were saved.
func (p *Product) Sizes() []string {
	sizes := []string{}
	for _, variant := range p.Variants {
		if variant.Stock > 0 {
			sizes = append(sizes, variant.Size)
		}
	}

	return sizes
}

// OnSale narrows a query to the products the storefront may show.
func OnSale(q *model.Builder[Product]) *model.Builder[Product] {
	return q.WhereEq("status", ProductPublished).WhereEq("is_active", true)
}

func Apparel(q *model.Builder[Product]) *model.Builder[Product] {
	return q.WhereEq("section", SectionApparel)
}

func Toys(q *model.Builder[Product]) *model.Builder[Product] {
	return q.WhereEq("section", SectionToys)
}

func Bazar(q *model.Builder[Product]) *model.Builder[Product] {
	return q.WhereEq("section", SectionBazar)
}

func MainStore(q *model.Builder[Product]) *model.Builder[Product] {
	return q.WhereIn("section", []any{SectionApparel, SectionToys, SectionBazar})
}

func Perfumes(q *model.Builder[Product]) *model.Builder[Product] {
	return q.WhereEq("section", SectionPerfumes)
}

// Showcase es lo que comparte el escaparate de la tienda: la ropa junto a la
// perfumería, para que «Todo» y el buscador encuentren a las dos. Cada
// producto abre después en su propia página, con sus reglas de entrega y pago.
func Showcase(q *model.Builder[Product]) *model.Builder[Product] {
	return q.WhereIn("section", []any{SectionApparel, SectionPerfumes})
}

func (p *Product) IsToy() bool {
	return p.Section == SectionToys
}

func (p *Product) IsBazar() bool {
	return p.Section == SectionBazar
}

// SellsByUnit reporta si la sección del producto vende únicamente por unidad
// (juguetes diminutos y Bazar USA), sin tallas de ropa ni precios por docena.
func (p *Product) SellsByUnit() bool {
	return p.Section == SectionToys || p.Section == SectionBazar
}

func (p *Product) IsPerfume() bool {
	return p.Section == SectionPerfumes
}

// HasNamedVariants reporta si el producto ofrece varias opciones o una variante
// explícita que el cliente deba ver; un producto de unidad única con una sola
// variante "Único" se vende directo sin selector.
func (p *Product) HasNamedVariants() bool {
	if !p.SellsByUnit() {
		return true
	}
	if len(p.Variants) == 0 {
		return false
	}
	if len(p.Variants) == 1 && p.Variants[0].Size == SingleVariantSize {
		return false
	}

	return true
}

// VisibleSizes devuelve las tallas o variantes con stock que conviene mostrar
// en una tarjeta. En juguetes de unidad única devuelve vacío para no pintar
// «Único» como si fuera una talla.
func (p *Product) VisibleSizes() []string {
	if !p.HasNamedVariants() {
		return []string{}
	}

	return p.Sizes()
}

func (p *Product) Presentation() string {
	if p.Volume != nil && *p.Volume != "" {
		return *p.Volume
	}
	if len(p.Variants) > 0 && p.Variants[0].Size != "" {
		return p.Variants[0].Size
	}

	return "Único"
}

func (p *Product) DefaultVariant() *ProductVariant {
	if len(p.Variants) == 0 {
		return nil
	}

	return &p.Variants[0]
}

// WithGallery loads what every product page shows: its category, its sizes in
// the order they were saved, and its images in order.
func WithGallery(q *model.Builder[Product]) *model.Builder[Product] {
	return q.
		With("category", "shop").
		WithQuery("variants", func(q *model.Builder[ProductVariant]) *model.Builder[ProductVariant] {
			return q.OrderBy("id")
		}).
		WithQuery("images", ImagesInOrder)
}

// ImagesInOrder sorts a product's images, for nested eager loads such as "items.product.images".
func ImagesInOrder(q *model.Builder[ProductImage]) *model.Builder[ProductImage] {
	return q.OrderBy("position")
}

type ProductVariant struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"product_id"`
	Size      string    `json:"size"`
	Stock     int64     `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProductImage struct {
	ID        int64  `json:"id"`
	ProductID int64  `json:"product_id"`
	Path      string `json:"path"`
	Position  int64  `json:"position"`
}

// The words the capture screen offers as chips, in the order it shows them: a
// noun to start the name with, then the details that follow it.
var PresetKinds = []string{"base", "tela", "manga", "corte", "color"}

// A ProductPreset is one of those words. A preset without a category shows up
// for every category.
type ProductPreset struct {
	ID         int64  `json:"id"`
	CategoryID *int64 `json:"category_id"`
	Kind       string `json:"kind"`
	Value      string `json:"value"`
	Position   int64  `json:"position"`
}

// PresetsInOrder sorts presets the way the capture screen lays out its chips.
func PresetsInOrder(q *model.Builder[ProductPreset]) *model.Builder[ProductPreset] {
	return q.OrderBy("kind").OrderBy("position").OrderBy("id")
}

// A ProductSuggestion is what the vision model read in a product's photo. It is
// kept so a second tap on the suggest button costs nothing.
type ProductSuggestion struct {
	ID          int64     `json:"id"`
	ProductID   int64     `json:"product_id"`
	ImagePath   string    `json:"image_path"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Color       string    `json:"color"`
	CategoryID  *int64    `json:"category_id"`
	CreatedAt   time.Time `json:"created_at"`
}
