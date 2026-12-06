package models

import (
	"context"
	"time"
)

type Category struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Products      []Product `json:"products,omitzero" model:"has_many"`
	ProductsCount *int      `json:"products_count,omitzero" model:"count"`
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
