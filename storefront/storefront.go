// Package storefront shapes the JSON that the public store reads. It leaves out
// what only the backoffice should see, like the hash of an order's token.
package storefront

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"go.laravel.com/numeric"

	"app/models"
	"app/services"
)

type Category struct {
	ID            int64               `json:"id"`
	Section       models.StoreSection `json:"section"`
	Name          string              `json:"name"`
	Slug          string              `json:"slug"`
	ProductsCount *int                `json:"products_count,omitempty"`
}

func NewCategory(category models.Category) Category {
	section := category.Section
	if section == "" {
		section = models.SectionApparel
	}

	return Category{ID: category.ID, Section: section, Name: category.Name, Slug: category.Slug, ProductsCount: category.ProductsCount}
}

type Image struct {
	ID  int64  `json:"id"`
	URL string `json:"url"`
}

type Variant struct {
	ID    int64  `json:"id"`
	Size  string `json:"size"`
	Stock int64  `json:"stock"`
}

// ProductCard is a product as the catalog lists it.
type ProductCard struct {
	ID        int64               `json:"id"`
	Section   models.StoreSection `json:"section"`
	Condition *string             `json:"condition,omitempty"`
	Brand     *string             `json:"brand,omitempty"`
	Slug      string              `json:"slug"`
	Name      string              `json:"name"`
	// CatalogPrice es el precio de referencia que se muestra tachado. Solo
	// viaja cuando es mayor al que se ofrece.
	CatalogPrice *numeric.Decimal `json:"catalog_price,omitempty"`
	Price        numeric.Decimal  `json:"price"`
	Image        *string          `json:"image"`
	Category     Category         `json:"category"`
	InStock      bool             `json:"in_stock"`
	OnOrder      bool             `json:"on_order"`
	Sizes        []string         `json:"sizes"`
	// Shop es la marca con tienda propia del producto. La tienda general la
	// muestra para que se sepa de quién es; nil es un producto de la tienda.
	Shop *ShopBadge `json:"shop"`
}

// ShopBadge es lo que una tarjeta dice de la marca del producto.
type ShopBadge struct {
	Name   string `json:"name"`
	Slug   string `json:"slug"`
	Domain string `json:"domain"`
}

// Pack es una de las formas de comprar al por mayor, con el precio que paga el
// cliente que está mirando: el acordado con él, o el del producto.
type Pack struct {
	Units int64           `json:"units"`
	Label string          `json:"label"`
	Price numeric.Decimal `json:"price"`
}

// Product is a product with everything its own page shows.
type Product struct {
	ProductCard
	Description *string   `json:"description"`
	Images      []Image   `json:"images"`
	Variants    []Variant `json:"variants"`
	// Packs llega vacío para quien no tiene cuenta: el mayoreo se ofrece solo a
	// los clientes que entraron con la suya.
	Packs []Pack `json:"packs"`
}

func NewProductCard(ctx context.Context, product models.Product) ProductCard {
	section := product.Section
	if section == "" {
		section = models.SectionApparel
	}
	card := ProductCard{
		ID:        product.ID,
		Section:   section,
		Condition: product.Condition,
		Brand:     product.Brand,
		Slug:      product.Slug,
		Name:      product.Name,
		Price:     money(product.Price),
		Image:     imageURL(ctx, product.Cover()),
		InStock:   product.Stock() > 0,
		OnOrder:   product.OnOrder,
		Sizes:     product.VisibleSizes(),
	}
	if product.CatalogPrice != nil && product.CatalogPrice.Cmp(product.Price) > 0 {
		reference := money(*product.CatalogPrice)
		card.CatalogPrice = &reference
	}
	if product.Category != nil {
		card.Category = NewCategory(*product.Category)
	}
	if product.Shop != nil {
		card.Shop = &ShopBadge{Name: product.Shop.Name, Slug: product.Shop.Slug, Domain: product.Shop.Domain}
	}

	return card
}

// NewProduct arma la página de un producto. dozen es el precio de docena que
// paga quien la está mirando, y cero cuando el producto no se vende por mayor
// o lo mira alguien sin cuenta.
func NewProduct(ctx context.Context, product models.Product, dozen numeric.Decimal) Product {
	page := Product{
		ProductCard: NewProductCard(ctx, product),
		Description: product.Description,
		Images:      []Image{},
		Variants:    []Variant{},
	}
	for _, image := range product.Images {
		page.Images = append(page.Images, Image{ID: image.ID, URL: services.Asset(ctx, image.Path)})
	}
	for _, variant := range product.Variants {
		page.Variants = append(page.Variants, Variant{ID: variant.ID, Size: variant.Size, Stock: variant.Stock})
	}
	page.Packs = NewPacks(dozen)

	return page
}

// NewPacks son las formas de comprar por mayor que dan un precio de docena, de
// la más chica a la docena entera. Un precio en cero no da ninguna.
func NewPacks(dozen numeric.Decimal) []Pack {
	packs := []Pack{}
	if dozen.Sign() <= 0 {
		return packs
	}

	for _, units := range models.PackUnits {
		packs = append(packs, Pack{
			Units: units,
			Label: models.PackLabel(units),
			Price: money(models.PackPrice(dozen, units)),
		})
	}

	return packs
}

// PaymentInstruction es una forma de pagar que la tienda atiende a mano: la
// imagen de un QR que el cliente escanea, o los datos de una cuenta que copia
// en la app de su banco. Nada de esto es secreto, así que la vitrina lo muestra
// sin que nadie haya entrado a su cuenta.
type PaymentInstruction struct {
	ID          int64                    `json:"id"`
	Kind        models.PaymentMethodKind `json:"kind"`
	Label       string                   `json:"label"`
	Bank        string                   `json:"bank"`
	Holder      string                   `json:"holder"`
	Document    *string                  `json:"document"`
	Account     *string                  `json:"account"`
	AccountKind *string                  `json:"account_kind"`
	ImageURL    *string                  `json:"image_url"`
	Note        *string                  `json:"note"`
}

func NewPaymentInstruction(ctx context.Context, method models.PaymentMethod) PaymentInstruction {
	instruction := PaymentInstruction{
		ID:          method.ID,
		Kind:        method.Kind,
		Label:       method.Label(),
		Bank:        method.Bank,
		Holder:      method.Holder,
		Document:    method.Document,
		Account:     method.Account,
		AccountKind: method.AccountKind,
		Note:        method.Note,
	}
	if method.ImagePath != nil {
		url := services.Asset(ctx, *method.ImagePath)
		instruction.ImageURL = &url
	}

	return instruction
}

// DeliveryOption es una opción fija de entrega que la tienda ofrece en el
// checkout. Cuando City es nil, aplica a todas las ciudades.
type DeliveryOption struct {
	ID          int64   `json:"id"`
	City        *string `json:"city"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func NewDeliveryOption(option models.DeliveryOption) DeliveryOption {
	return DeliveryOption{
		ID:          option.ID,
		City:        option.City,
		Name:        option.Name,
		Description: option.Description,
	}
}

type Customer struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	City  string `json:"city"`
	Email string `json:"email"`
}

type Item struct {
	ProductName string              `json:"product_name"`
	Section     models.StoreSection `json:"section"`
	Kind        string              `json:"kind"`
	Size        string              `json:"size"`
	UnitPrice   numeric.Decimal     `json:"unit_price"`
	Quantity    int64               `json:"quantity"`
	Subtotal    numeric.Decimal     `json:"subtotal"`
	Image       *string             `json:"image"`
	// PackUnits dice de qué paquete salió la línea, para que el pedido se lea
	// como la docena surtida que el cliente compró.
	PackUnits *int64 `json:"pack_units"`
}

// Payment is the one the customer should act on: the open one, or the last one once it closed.
type Payment struct {
	ID     int64                `json:"id"`
	Status models.PaymentStatus `json:"status"`
	Kind   models.PaymentKind   `json:"kind"`
	// Amount es el abono de este pago, que puede ser una parte del pedido.
	Amount          numeric.Decimal `json:"amount"`
	QRPayload       *string         `json:"qr_payload"`
	ExpiresAt       *time.Time      `json:"expires_at"`
	PaidAt          *time.Time      `json:"paid_at"`
	VoucherURL      *string         `json:"voucher_url"`
	Note            *string         `json:"note"`
	ReviewReason    *string         `json:"review_reason"`
	RejectionReason *string         `json:"rejection_reason"`
}

type Order struct {
	ID          int64               `json:"id"`
	Code        string              `json:"code"`
	Section     models.StoreSection `json:"section"`
	Status      models.OrderStatus  `json:"status"`
	Kind        models.OrderKind    `json:"kind"`
	PaymentMode models.PaymentMode  `json:"payment_mode"`
	Total       numeric.Decimal     `json:"total"`
	// OriginalTotal y DiscountAmount muestran cuánto se rebajó cuando hubo acuerdo.
	OriginalTotal  *numeric.Decimal `json:"original_total,omitempty"`
	DiscountAmount numeric.Decimal  `json:"discount_amount"`
	AgreementNote  *string          `json:"agreement_note,omitempty"`
	Currency       string           `json:"currency"`
	// Paid es lo que el cliente ya abonó, y Balance lo que todavía debe: la
	// tienda cobra por partes.
	Paid    numeric.Decimal `json:"paid"`
	Balance numeric.Decimal `json:"balance"`
	// MinPayment es el abono más chico que la tienda acepta ahora, que es el
	// anticipo que pide para reservar un pedido que nadie pagó todavía.
	MinPayment           numeric.Decimal `json:"min_payment"`
	Customer             Customer        `json:"customer"`
	Items                []Item          `json:"items"`
	Payment              *Payment        `json:"payment"`
	Payments             []Payment       `json:"payments"`
	CanRequestQR         bool            `json:"can_request_qr"`
	CanUploadVoucher     bool            `json:"can_upload_voucher"`
	PlacedAt             time.Time       `json:"placed_at"`
	DeliveryOptionName   *string         `json:"delivery_option_name"`
	DeliveryOptionDetail *string         `json:"delivery_option_detail"`
	// DeliveryNote es una aclaración u horario opcional que el cliente dejó para la entrega.
	DeliveryNote *string `json:"delivery_note"`
	// DeliveredAt le dice al cliente que su pedido ya está en sus manos, que es
	// lo último que le pasa: la entrega es en persona y la marca la tienda.
	DeliveredAt *time.Time `json:"delivered_at"`
	// SectionWhatsApp indica el WhatsApp de la sección cuando difiere del principal (ej. perfumería).
	SectionWhatsApp *string `json:"section_whatsapp,omitempty"`
}

// NewOrder needs the order with its items (and their products) and its payments loaded.
func NewOrder(ctx context.Context, order models.Order) Order {
	customer := Customer{Name: order.CustomerName, Email: order.CustomerEmail}
	if order.CustomerPhone != nil {
		customer.Phone = *order.CustomerPhone
	}
	if order.CustomerCity != nil {
		customer.City = *order.CustomerCity
	}

	section := order.Section
	if section == "" {
		section = models.SectionApparel
	}
	paymentMode := order.PaymentMode
	if paymentMode == "" {
		paymentMode = models.PaymentModePrepaid
	}

	page := Order{
		ID:                   order.ID,
		Code:                 order.Code(),
		Section:              section,
		Status:               order.Status,
		Kind:                 order.Kind,
		PaymentMode:          paymentMode,
		Total:                money(order.Total),
		DiscountAmount:       money(order.DiscountAmount),
		AgreementNote:        order.AgreementNote,
		Paid:                 money(order.PaidAmount),
		Balance:              money(order.Balance()),
		Customer:             customer,
		Currency:             order.Currency,
		Items:                []Item{},
		Payments:             []Payment{},
		PlacedAt:             order.CreatedAt,
		DeliveryOptionName:   order.DeliveryOptionName,
		DeliveryOptionDetail: order.DeliveryOptionDetail,
		DeliveryNote:         order.DeliveryNote,
		DeliveredAt:          order.DeliveredAt,
	}
	if order.OriginalTotal != nil && order.OriginalTotal.Sign() > 0 {
		orig := money(*order.OriginalTotal)
		page.OriginalTotal = &orig
	}
	if order.IsPerfumeOrder() {
		if settings, err := models.LoadPerfumeSettings(ctx); err == nil && settings.WhatsApp != "" {
			wa := settings.WhatsApp
			page.SectionWhatsApp = &wa
		}
	}

	for _, item := range order.Items {
		var image *string
		kind := ""
		itemSection := models.SectionApparel
		if item.Product != nil {
			image = imageURL(ctx, item.Product.Cover())
			if item.Product.Category != nil {
				kind = item.Product.Category.Slug
			}
			if item.Product.Section != "" {
				itemSection = item.Product.Section
			}
		}
		page.Items = append(page.Items, Item{
			ProductName: item.ProductName,
			Section:     itemSection,
			Kind:        kind,
			Size:        item.Size,
			UnitPrice:   money(item.UnitPrice),
			Quantity:    item.Quantity,
			Subtotal:    money(item.Subtotal),
			Image:       image,
			PackUnits:   item.PackUnits,
		})
	}

	if payment := latestPayment(order); payment != nil {
		view := NewPayment(*payment)
		page.Payment = &view
	}

	// El histórico de abonos, del último al primero: es lo que le dice al
	// cliente cuánto lleva pagado y cuándo.
	for i := len(order.Payments) - 1; i >= 0; i-- {
		page.Payments = append(page.Payments, NewPayment(order.Payments[i]))
	}

	open := order.OpenPayment()
	waitingForCustomer := open == nil || open.Status == models.PaymentPending
	// Sin adquirente no hay QR automático que pedir, así que la vitrina no lo
	// ofrece: mientras el banco no habilite el cobro, se paga a mano.
	page.CanRequestQR = order.HasDebt() && waitingForCustomer && services.From(ctx).QR != nil
	page.CanUploadVoucher = order.HasDebt() && waitingForCustomer
	page.MinPayment = money(minimumPayment(ctx, order))

	return page
}

// minimumPayment es el anticipo que la tienda pide para reservar este pedido.
// Un fallo al leer el ajuste no puede voltear la página de pago: sin mínimo, el
// cliente abona lo que quiera y la acción lo vuelve a revisar al cobrar.
func minimumPayment(ctx context.Context, order models.Order) numeric.Decimal {
	minimum, err := models.MinimumInstallment(ctx, &order)
	if err != nil {
		slog.ErrorContext(ctx, "The minimum deposit could not be read.", "order_id", order.ID, "error", err)

		return numeric.Decimal{}
	}

	return minimum
}

func NewPayment(payment models.Payment) Payment {
	view := Payment{
		ID:              payment.ID,
		Status:          payment.Status,
		Kind:            payment.Kind,
		Amount:          money(payment.Amount),
		QRPayload:       payment.QRPayload,
		ExpiresAt:       payment.ExpiresAt,
		PaidAt:          payment.PaidAt,
		Note:            payment.VoucherNote,
		ReviewReason:    payment.ReviewReason,
		RejectionReason: payment.RejectionReason,
	}
	if payment.HasVoucher() {
		url := "/api/orders/" + strconv.FormatInt(payment.OrderID, 10) + "/voucher"
		view.VoucherURL = &url
	}

	return view
}

func money(amount numeric.Decimal) numeric.Decimal {
	return models.Bolivianos(amount)
}

func imageURL(ctx context.Context, image *models.ProductImage) *string {
	if image == nil {
		return nil
	}
	url := services.Asset(ctx, image.Path)

	return &url
}
