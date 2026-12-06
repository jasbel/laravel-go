package models

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type Product struct {
	ID          int64           `json:"id"`
	CategoryID  int64           `json:"category_id"`
	Name        string          `json:"name"`
	Slug        string          `json:"slug"`
	Description *string         `json:"description"`
	Price       numeric.Decimal `json:"price"`
	Active      bool            `json:"active" db:"is_active"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Category *Category        `json:"category,omitzero" model:"belongs_to"`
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

// WithGallery loads what every product page shows: its category, its sizes in
// the order they were saved, and its images in order.
func WithGallery(q *model.Builder[Product]) *model.Builder[Product] {
	return q.
		With("category").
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

func (i ProductImage) URL() string {
	return "/storage/" + i.Path
}
