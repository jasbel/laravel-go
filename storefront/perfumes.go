package storefront

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/services"
)

// PerfumeCard es la tarjeta pública de un perfume. Nunca expone costo ni precio mínimo.
type PerfumeCard struct {
	ID               int64            `json:"id"`
	Slug             string           `json:"slug"`
	Name             string           `json:"name"`
	Brand            *string          `json:"brand"`
	Gender           *string          `json:"gender"`
	FragranceType    *string          `json:"fragrance_type"`
	Volume           string           `json:"volume"`
	CatalogPrice     *numeric.Decimal `json:"catalog_price"`
	Price            numeric.Decimal  `json:"price"`
	Image            *string          `json:"image"`
	Category         Category         `json:"category"`
	InStock          bool             `json:"in_stock"`
	OnOrder          bool             `json:"on_order"`
	Stock            int64            `json:"stock"`
	DefaultVariantID *int64           `json:"default_variant_id"`
	CanNegotiate     bool             `json:"can_negotiate"`
}

// Perfume es la ficha pública completa de un perfume en la vitrina.
type Perfume struct {
	PerfumeCard
	Description *string   `json:"description"`
	Images      []Image   `json:"images"`
	Variants    []Variant `json:"variants"`
}

// PerfumeConfig publica las reglas visibles de la sección de perfumería
// (ciudades permitidas, entrega personal, WhatsApp propio y pago contra entrega).
type PerfumeConfig struct {
	SellerName      string           `json:"seller_name"`
	WhatsApp        string           `json:"whatsapp"`
	AllowedCities   []string         `json:"allowed_cities"`
	AllowOnDelivery bool             `json:"allow_on_delivery"`
	DeliveryOptions []DeliveryOption `json:"delivery_options"`
	Brands          []string         `json:"brands"`
	Genders         []string         `json:"genders"`
}

type AgreementItemView struct {
	ProductID        int64           `json:"product_id"`
	VariantID        *int64          `json:"variant_id"`
	Slug             string          `json:"slug"`
	ProductName      string          `json:"product_name"`
	Presentation     string          `json:"presentation"`
	Image            *string         `json:"image"`
	Quantity         int64           `json:"quantity"`
	RegularUnitPrice numeric.Decimal `json:"regular_unit_price"`
	AgreedUnitPrice  numeric.Decimal `json:"agreed_unit_price"`
	Subtotal         numeric.Decimal `json:"subtotal"`
}

// AgreementView es lo que el cliente ve al abrir su enlace o ingresar su código
// de rebaja acordada. Nunca expone el costo ni el margen de ganancia.
type AgreementView struct {
	Code           string                 `json:"code"`
	Token          *string                `json:"token,omitempty"`
	Status         models.AgreementStatus `json:"status"`
	Source         models.AgreementSource `json:"source"`
	AutoApproved   bool                   `json:"auto_approved"`
	Redeemable     bool                   `json:"redeemable"`
	CustomerName   *string                `json:"customer_name"`
	OriginalTotal  numeric.Decimal        `json:"original_total"`
	ProposedTotal  *numeric.Decimal       `json:"proposed_total,omitempty"`
	AgreedTotal    *numeric.Decimal       `json:"agreed_total,omitempty"`
	DiscountAmount numeric.Decimal        `json:"discount_amount"`
	SellerNote     *string                `json:"seller_note,omitempty"`
	ExpiresAt      *time.Time             `json:"expires_at,omitempty"`
	Items          []AgreementItemView    `json:"items"`
}

func NewPerfumeCard(ctx context.Context, product models.Product) PerfumeCard {
	card := PerfumeCard{
		ID:            product.ID,
		Slug:          product.Slug,
		Name:          product.Name,
		Brand:         product.Brand,
		Gender:        product.Gender,
		FragranceType: product.FragranceType,
		Volume:        product.Presentation(),
		Price:         money(product.Price),
		Image:         imageURL(ctx, product.Cover()),
		InStock:       product.Stock() > 0,
		OnOrder:       product.OnOrder,
		Stock:         product.Stock(),
		CanNegotiate:  true,
	}
	if product.CatalogPrice != nil && product.CatalogPrice.Cmp(product.Price) > 0 {
		cp := money(*product.CatalogPrice)
		card.CatalogPrice = &cp
	}
	if product.Category != nil {
		card.Category = NewCategory(*product.Category)
	}
	if v := product.DefaultVariant(); v != nil {
		id := v.ID
		card.DefaultVariantID = &id
	}

	return card
}

func NewPerfume(ctx context.Context, product models.Product) Perfume {
	page := Perfume{
		PerfumeCard: NewPerfumeCard(ctx, product),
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

	return page
}

func NewAgreementView(ctx context.Context, agreement models.PriceAgreement) AgreementView {
	now := date.Now(ctx)
	redeemable := agreement.IsRedeemable(now)

	view := AgreementView{
		Code:           agreement.Code,
		Status:         agreement.Status,
		Source:         agreement.Source,
		AutoApproved:   agreement.AutoApproved,
		Redeemable:     redeemable,
		CustomerName:   agreement.CustomerName,
		OriginalTotal:  money(agreement.OriginalTotal),
		DiscountAmount: money(agreement.Discount()),
		SellerNote:     agreement.SellerNote,
		ExpiresAt:      agreement.ExpiresAt,
		Items:          []AgreementItemView{},
	}
	if redeemable && agreement.Token != nil {
		tok := *agreement.Token
		view.Token = &tok
	}
	if agreement.ProposedTotal != nil {
		p := money(*agreement.ProposedTotal)
		view.ProposedTotal = &p
	}
	if agreement.AgreedTotal != nil {
		a := money(*agreement.AgreedTotal)
		view.AgreedTotal = &a
	}

	for _, item := range agreement.Items {
		slug := ""
		var image *string
		if item.Product != nil {
			slug = item.Product.Slug
			image = imageURL(ctx, item.Product.Cover())
		}
		subtotal := money(item.AgreedUnitPrice.Mul(numeric.FromInt(item.Quantity)))
		view.Items = append(view.Items, AgreementItemView{
			ProductID:        item.ProductID,
			VariantID:        item.VariantID,
			Slug:             slug,
			ProductName:      item.ProductName,
			Presentation:     item.Presentation,
			Image:            image,
			Quantity:         item.Quantity,
			RegularUnitPrice: money(item.RegularUnitPrice),
			AgreedUnitPrice:  money(item.AgreedUnitPrice),
			Subtotal:         subtotal,
		})
	}

	return view
}
