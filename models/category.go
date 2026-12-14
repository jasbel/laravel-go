package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

type Category struct {
	ID        int64        `json:"id"`
	Section   StoreSection `json:"section" db:",default"`
	Name      string       `json:"name"`
	Slug      string       `json:"slug"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`

	Products      []Product `json:"products,omitzero" model:"has_many"`
	ProductsCount *int      `json:"products_count,omitzero" model:"count"`
}

func ApparelCategories(q *model.Builder[Category]) *model.Builder[Category] {
	return q.WhereEq("section", SectionApparel)
}

func ToyCategories(q *model.Builder[Category]) *model.Builder[Category] {
	return q.WhereEq("section", SectionToys)
}

func BazarCategories(q *model.Builder[Category]) *model.Builder[Category] {
	return q.WhereEq("section", SectionBazar)
}

func MainStoreCategories(q *model.Builder[Category]) *model.Builder[Category] {
	return q.WhereIn("section", []any{SectionApparel, SectionToys, SectionBazar})
}

func PerfumeCategories(q *model.Builder[Category]) *model.Builder[Category] {
	return q.WhereEq("section", SectionPerfumes)
}

func (c *Category) IsToy() bool {
	return c.Section == SectionToys
}

func (c *Category) IsBazar() bool {
	return c.Section == SectionBazar
}

func (c *Category) Creating(ctx context.Context) error {
	if c.Slug != "" {
		return nil
	}

	slug, err := availableSlug[Category](ctx, slugify(c.Name))
	if err != nil {
		return err
	}
	c.Slug = slug

	return nil
}
