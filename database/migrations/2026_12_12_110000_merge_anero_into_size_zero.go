package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// mergeAneroIntoSizeZero junta la talla «Añero» con la «0»: era la misma prenda
// con dos nombres, y los productos cargados antes traían las dos. Lo que había
// en una pasa a la otra. Los pedidos que aún esperan pago pasan a apuntar a la
// talla 0, porque al cancelarse devuelven el stock a la variante de su línea.
func mergeAneroIntoSizeZero(ctx context.Context) error {
	older, err := model.Query[models.ProductVariant]().WhereEq("size", "Añero").OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	for i := range older {
		if err := joinSizeZero(ctx, &older[i]); err != nil {
			return err
		}
	}

	return nil
}

func joinSizeZero(ctx context.Context, anero *models.ProductVariant) error {
	zero, err := model.Query[models.ProductVariant]().
		WhereEq("product_id", anero.ProductID).
		WhereEq("size", "0").
		First(ctx)

	if db.IsNotFound(err) {
		anero.Size = "0"

		return model.Save(ctx, anero)
	}
	if err != nil {
		return err
	}

	items, err := model.Query[models.OrderItem]().
		WhereEq("variant_id", anero.ID).
		With("order").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	for _, item := range items {
		if item.Order == nil || !item.Order.IsPending() {
			continue
		}

		if _, err := model.Query[models.OrderItem]().
			WhereEq("id", item.ID).
			Update(ctx, db.Values{"variant_id": zero.ID, "size": "0"}); err != nil {
			return err
		}
	}

	zero.Stock += anero.Stock
	if err := model.Save(ctx, &zero); err != nil {
		return err
	}

	return model.Delete(ctx, anero)
}
