package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"

	"app/models"
)

// Size is one of the sizes an administrator stocked a product with.
type Size struct {
	Name  string
	Stock int64
}

// ProductDetails is everything the capture screen gathered about a draft.
type ProductDetails struct {
	Name       string
	CategoryID int64
	// ShopID es la marca con tienda propia que lo vende; nil es la tienda general.
	ShopID      *int64
	Condition   *string
	Description *string
	Price       numeric.Decimal
	DozenPrice  numeric.Decimal
	Active      bool
	OnOrder     bool
	Sizes       []Size
}

// PublishProduct fills a draft with the details an administrator gathered on
// their phone and puts it in the storefront.
func PublishProduct(ctx context.Context, product *models.Product, details ProductDetails) error {
	slug, err := models.ProductSlug(ctx, details.Name)
	if err != nil {
		return fmt.Errorf("publishing product %d: %w", product.ID, err)
	}

	variants := make([]models.ProductVariant, len(details.Sizes))
	for i, size := range details.Sizes {
		variants[i] = models.ProductVariant{Size: size.Name, Stock: size.Stock}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		product.Name = details.Name
		product.Slug = slug
		product.CategoryID = details.CategoryID
		product.ShopID = details.ShopID
		product.Condition = details.Condition
		product.Description = details.Description
		product.Price = details.Price.Round(2)
		product.DozenPrice = details.DozenPrice.Round(2)
		product.Active = details.Active
		product.OnOrder = details.OnOrder
		product.Status = models.ProductPublished

		if err := model.Save(ctx, product); err != nil {
			return err
		}

		return model.CreateManyRelated(ctx, product, "variants", variants)
	})
}

// PruneDrafts deletes the drafts nobody finished, along with their photos, and
// reports how many it deleted.
func PruneDrafts(ctx context.Context, olderThan time.Duration) (int, error) {
	stale, err := model.Query[models.Product]().
		WhereEq("status", models.ProductDraft).
		Where("updated_at", "<", date.Now(ctx).Add(-olderThan)).
		With("images").
		Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("looking for stale drafts: %w", err)
	}

	for i, draft := range stale {
		if err := model.Delete(ctx, &draft); err != nil {
			return i, fmt.Errorf("deleting draft %d: %w", draft.ID, err)
		}
		for _, image := range draft.Images {
			storage.Use("public").Delete(ctx, image.Path)
		}
	}

	return len(stale), nil
}
