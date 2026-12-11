package actions

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// Customer is who an order is for. The phone is what identifies them; Email is
// empty for the many customers who don't have one, and UserID, CI and City are
// empty for the visitors who buy without an account, which the store allows.
type Customer struct {
	Name   string
	Phone  string
	Email  string
	UserID *int64
	CI     *string
	City   *string
}

// Line is one size of a product and how many the customer wants.
type Line struct {
	VariantID int64
	Quantity  int64
}

// PlaceOrder reserves the stock, records the order with its prices, and returns
// the order with the secret token its customer needs to see and pay it.
func PlaceOrder(ctx context.Context, customer Customer, lines []Line) (models.Order, string, error) {
	token, tokenHash := models.NewToken()
	// The phone is stored as its eight digits so that looking an order up by it
	// doesn't depend on how the customer typed it that day.
	phone := models.NormalizePhone(customer.Phone)
	order := models.Order{
		Status:        models.OrderPending,
		UserID:        customer.UserID,
		CustomerName:  customer.Name,
		CustomerEmail: customer.Email,
		CustomerPhone: &phone,
		CustomerCI:    customer.CI,
		CustomerCity:  customer.City,
		Currency:      "BOB",
		TokenHash:     tokenHash,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		items, err := reserve(ctx, lines)
		if err != nil {
			return err
		}

		for _, item := range items {
			order.Total = order.Total.Add(item.Subtotal)
		}

		if err := model.Create(ctx, &order); err != nil {
			return err
		}

		return model.CreateManyRelated(ctx, &order, "items", items)
	})
	if err != nil {
		return models.Order{}, "", err
	}

	notifyOrderPlaced(ctx, &order, token)

	return order, token, nil
}

// ReissueToken hands the customer a new secret token for an order whose link
// they lost. Only the hash of the old one was ever stored, so there is nothing
// to resend: the order gets a new key, and the previous link stops working.
func ReissueToken(ctx context.Context, order *models.Order) (string, error) {
	token, hash := models.NewToken()
	if err := model.Update(ctx, order, db.Values{"token_hash": hash}); err != nil {
		return "", err
	}

	return token, nil
}

// CancelOrder gives the reserved stock back once an order will never be paid.
func CancelOrder(ctx context.Context, order *models.Order) error {
	if !order.IsPending() {
		return web.Errorf(http.StatusConflict, "El pedido %s ya no espera un pago.", order.Code())
	}

	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		payments, err := model.Related[models.Payment](order, "payments").WhereEq("status", models.PaymentPending).Get(ctx)
		if err != nil {
			return err
		}
		for i := range payments {
			payments[i].Status = models.PaymentExpired
			if err := model.Save(ctx, &payments[i]); err != nil {
				return err
			}
		}

		items, err := model.Related[models.OrderItem](order, "items").WhereNotNull("variant_id").Get(ctx)
		if err != nil {
			return err
		}
		for _, item := range items {
			_, err := model.Query[models.ProductVariant]().
				WhereEq("id", *item.VariantID).
				Update(ctx, db.Values{"stock": db.Raw("stock + ?", item.Quantity)})
			if err != nil {
				return err
			}
		}

		order.Status = models.OrderCancelled
		order.CancelledAt = &now

		return model.Save(ctx, order)
	})
}

// reserve takes the stock of every line away, or reports which lines can't be served.
// It merges lines that ask for the same size.
func reserve(ctx context.Context, lines []Line) ([]models.OrderItem, error) {
	items := []models.OrderItem{}
	firstOf := map[int64]int{}
	var invalid validation.Errors

	for i, line := range lines {
		field := fmt.Sprintf("items.%d.quantity", i)

		variant, err := model.Find[models.ProductVariant](ctx, line.VariantID)
		if db.IsNotFound(err) {
			invalid.Add(fmt.Sprintf("items.%d.variant_id", i), "Ese producto ya no está disponible.")
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("loading variant %d: %w", line.VariantID, err)
		}

		product, err := model.Find[models.Product](ctx, variant.ProductID)
		if err != nil {
			return nil, fmt.Errorf("loading product %d: %w", variant.ProductID, err)
		}
		if !product.Active {
			invalid.Add(field, fmt.Sprintf("%s ya no está disponible.", product.Name))
			continue
		}

		reserved, err := model.Query[models.ProductVariant]().
			WhereEq("id", variant.ID).
			WhereRaw("stock >= ?", line.Quantity).
			Update(ctx, db.Values{"stock": db.Raw("stock - ?", line.Quantity)})
		if err != nil {
			return nil, fmt.Errorf("reserving stock of variant %d: %w", variant.ID, err)
		}
		if reserved == 0 {
			invalid.Add(field, fmt.Sprintf("Solo quedan %d unidades de %s talla %s.", variant.Stock, product.Name, variant.Size))
			continue
		}

		if j, ok := firstOf[variant.ID]; ok {
			items[j].Quantity += line.Quantity
			items[j].Subtotal = product.Price.Mul(numeric.FromInt(items[j].Quantity))
			continue
		}

		firstOf[variant.ID] = len(items)
		items = append(items, models.OrderItem{
			ProductID:   &product.ID,
			VariantID:   &variant.ID,
			ProductName: product.Name,
			Size:        variant.Size,
			UnitPrice:   product.Price,
			Quantity:    line.Quantity,
			Subtotal:    product.Price.Mul(numeric.FromInt(line.Quantity)),
		})
	}

	if len(invalid) > 0 {
		return nil, &web.InputError{Fields: invalid}
	}

	return items, nil
}
