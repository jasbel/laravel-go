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
	Name                 string
	Phone                string
	Email                string
	UserID               *int64
	CI                   *string
	City                 *string
	DeliveryOptionID     *int64
	DeliveryOptionName   *string
	DeliveryOptionDetail *string
	DeliveryNote         *string
}

// Line is one size of a product and how many the customer wants.
type Line struct {
	VariantID int64
	Quantity  int64
}

// Pack es un paquete surtido: el cliente reparte sus unidades entre las tallas
// de un producto y paga el precio del paquete, no la suma de las unidades. El
// precio no viaja aquí; se resuelve con la cuenta del comprador, porque cada
// cliente tiene el suyo.
type Pack struct {
	ProductID int64
	Units     int64
	Sizes     []Line
}

// Basket es lo que el cliente lleva: unidades sueltas y paquetes surtidos.
type Basket struct {
	Lines []Line
	Packs []Pack
	// Shop es la marca en cuya tienda se compra, que solo vende lo suyo. Nil es
	// la tienda general, que vende todo.
	Shop *models.Shop
}

// PlaceOrder reserves the stock, records the order with its prices, and returns
// the order with the secret token its customer needs to see and pay it.
func PlaceOrder(ctx context.Context, customer Customer, basket Basket) (models.Order, string, error) {
	token, tokenHash := models.NewToken()
	// The phone is stored as its eight digits so that looking an order up by it
	// doesn't depend on how the customer typed it that day.
	phone := models.NormalizePhone(customer.Phone)
	order := models.Order{
		Section:              models.SectionApparel,
		Status:               models.OrderPending,
		Kind:                 models.OrderStore,
		PaymentMode:          models.PaymentModePrepaid,
		UserID:               customer.UserID,
		CustomerName:         customer.Name,
		CustomerEmail:        customer.Email,
		CustomerPhone:        &phone,
		CustomerCI:           customer.CI,
		CustomerCity:         customer.City,
		DeliveryOptionID:     customer.DeliveryOptionID,
		DeliveryOptionName:   customer.DeliveryOptionName,
		DeliveryOptionDetail: customer.DeliveryOptionDetail,
		DeliveryNote:         customer.DeliveryNote,
		Currency:             "BOB",
		TokenHash:            tokenHash,
	}
	if basket.Shop != nil {
		order.ShopID = &basket.Shop.ID
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		items, err := reserve(ctx, basket.Lines, basket.Shop)
		if err != nil {
			return err
		}

		packed, err := reservePacks(ctx, basket.Packs, customer.UserID, basket.Shop)
		if err != nil {
			return err
		}
		items = append(items, packed...)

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
	notifyOrderReceived(ctx, &order)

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

// MarkDelivered anota que el pedido llegó a las manos del cliente. Se entrega
// en persona, en el viaje, y los clientes de la tienda pagan por partes: un
// pedido se puede entregar con saldo, y la deuda sigue viva después.
func MarkDelivered(ctx context.Context, order *models.Order) error {
	if order.Status == models.OrderCancelled {
		return web.Errorf(http.StatusConflict, "El pedido %s está cancelado, así que no hay nada que entregar.", order.Code())
	}
	if order.IsDelivered() {
		return web.Errorf(http.StatusConflict, "El pedido %s ya estaba entregado.", order.Code())
	}

	now := date.Now(ctx)
	order.DeliveredAt = &now

	return model.Save(ctx, order)
}

// UndoDelivery devuelve el pedido a la lista de los que faltan entregar, para
// la entrega que alguien marcó por error.
func UndoDelivery(ctx context.Context, order *models.Order) error {
	if !order.IsDelivered() {
		return web.Errorf(http.StatusConflict, "El pedido %s no estaba entregado.", order.Code())
	}

	order.DeliveredAt = nil

	return model.Save(ctx, order)
}

// CancelOrder gives the reserved stock back once an order will never be paid.
func CancelOrder(ctx context.Context, order *models.Order) error {
	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		// Un cobro pudo entrar desde que se leyó el pedido.
		if err := model.Refresh(ctx, order); err != nil {
			return err
		}
		if !order.IsPending() {
			return web.Errorf(http.StatusConflict, "El pedido %s ya no espera un pago.", order.Code())
		}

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

		if err := model.Save(ctx, order); err != nil {
			return err
		}

		return db.AfterCommit(ctx, func(ctx context.Context) error {
			_, err := annulQRs(ctx, order.ID)

			return err
		})
	})
}

// reserve takes the stock of every line away, or reports which lines can't be served.
// It merges lines that ask for the same size.
func reserve(ctx context.Context, lines []Line, shop *models.Shop) ([]models.OrderItem, error) {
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
		if !product.Active || product.IsPerfume() || !shop.Sells(product) {
			invalid.Add(field, fmt.Sprintf("%s ya no está disponible.", product.Name))
			continue
		}

		reserved, err := takeStock(ctx, variant.ID, line.Quantity)
		if err != nil {
			return nil, err
		}
		if !reserved {
			if product.SellsByUnit() {
				if variant.Size == models.SingleVariantSize {
					invalid.Add(field, fmt.Sprintf("Solo quedan %d unidades de %s.", variant.Stock, product.Name))
				} else {
					invalid.Add(field, fmt.Sprintf("Solo quedan %d unidades de %s (%s).", variant.Stock, product.Name, variant.Size))
				}
			} else {
				invalid.Add(field, fmt.Sprintf("Solo quedan %d unidades de %s talla %s.", variant.Stock, product.Name, variant.Size))
			}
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

// reservePacks takes the stock of every size a surtido pack is made of and
// prices the pack with what its buyer pays for a dozen, leaving one item per
// size so cancelling an order gives each size its own stock back.
func reservePacks(ctx context.Context, packs []Pack, userID *int64, shop *models.Shop) ([]models.OrderItem, error) {
	items := []models.OrderItem{}
	var invalid validation.Errors

	for i, pack := range packs {
		field := fmt.Sprintf("packs.%d.units", i)

		if !models.IsPack(pack.Units) {
			invalid.Add(field, "Ese paquete no existe.")
			continue
		}
		if userID == nil {
			invalid.Add(field, "Ingresa a tu cuenta para comprar por paquete.")
			continue
		}

		product, err := model.Find[models.Product](ctx, pack.ProductID)
		if db.IsNotFound(err) {
			invalid.Add(fmt.Sprintf("packs.%d.product_id", i), "Ese producto ya no está disponible.")
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("loading product %d: %w", pack.ProductID, err)
		}
		if !product.Active || !product.SellsByDozen() || !shop.Sells(product) {
			invalid.Add(field, fmt.Sprintf("%s ya no se vende por paquete.", product.Name))
			continue
		}

		sizes, err := packSizes(ctx, &product, pack)
		if err != nil {
			return nil, err
		}
		if sizes == nil {
			invalid.Add(field, fmt.Sprintf("Reparte las %d unidades entre las tallas de %s.", pack.Units, product.Name))
			continue
		}

		dozen, err := models.DozenPriceFor(ctx, &product, userID)
		if err != nil {
			return nil, fmt.Errorf("reading the dozen price of product %d: %w", product.ID, err)
		}

		short := false
		for _, size := range sizes {
			reserved, err := takeStock(ctx, size.variant.ID, size.quantity)
			if err != nil {
				return nil, err
			}
			if !reserved {
				invalid.Add(field, fmt.Sprintf("Solo quedan %d unidades de %s talla %s.", size.variant.Stock, product.Name, size.variant.Size))
				short = true
			}
		}
		if short {
			continue
		}

		price := models.PackPrice(dozen, pack.Units)
		unit := price.Div(numeric.FromInt(pack.Units), 2)
		quantities := make([]int64, len(sizes))
		for j, size := range sizes {
			quantities[j] = size.quantity
		}

		units := pack.Units
		for j, share := range models.SplitPackPrice(price, quantities) {
			items = append(items, models.OrderItem{
				ProductID:   &product.ID,
				VariantID:   &sizes[j].variant.ID,
				ProductName: product.Name,
				Size:        sizes[j].variant.Size,
				UnitPrice:   unit,
				Quantity:    sizes[j].quantity,
				Subtotal:    share,
				PackUnits:   &units,
			})
		}
	}

	if len(invalid) > 0 {
		return nil, &web.InputError{Fields: invalid}
	}

	return items, nil
}

// packSize is one size of a pack, with the variant it was asked for.
type packSize struct {
	variant  models.ProductVariant
	quantity int64
}

// packSizes reads the sizes a pack was split into, merging the repeated ones.
// It returns nil when the split doesn't add up to the pack: a surtido has to
// be complete, or the customer would pay a dozen for eleven shirts.
func packSizes(ctx context.Context, product *models.Product, pack Pack) ([]packSize, error) {
	sizes := []packSize{}
	at := map[int64]int{}
	var total int64

	for _, line := range pack.Sizes {
		if line.Quantity <= 0 {
			return nil, nil
		}

		if j, ok := at[line.VariantID]; ok {
			sizes[j].quantity += line.Quantity
			total += line.Quantity

			continue
		}

		variant, err := model.Find[models.ProductVariant](ctx, line.VariantID)
		if db.IsNotFound(err) {
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("loading variant %d: %w", line.VariantID, err)
		}
		if variant.ProductID != product.ID {
			return nil, nil
		}

		at[line.VariantID] = len(sizes)
		sizes = append(sizes, packSize{variant: variant, quantity: line.Quantity})
		total += line.Quantity
	}

	if total != pack.Units {
		return nil, nil
	}

	return sizes, nil
}

// takeStock reserves quantity units of a variant, and reports false when the
// variant no longer has them.
func takeStock(ctx context.Context, variantID, quantity int64) (bool, error) {
	reserved, err := model.Query[models.ProductVariant]().
		WhereEq("id", variantID).
		WhereRaw("stock >= ?", quantity).
		Update(ctx, db.Values{"stock": db.Raw("stock - ?", quantity)})
	if err != nil {
		return false, fmt.Errorf("reserving stock of variant %d: %w", variantID, err)
	}

	return reserved > 0, nil
}
