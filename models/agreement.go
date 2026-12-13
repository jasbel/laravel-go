package models

import (
	"crypto/rand"
	"strings"
	"time"

	"go.laravel.com/numeric"
)

type AgreementSource string

const (
	SourceCustomerRequest AgreementSource = "customer_request"
	SourceSellerOffer     AgreementSource = "seller_offer"
	SourceOrderAdjustment AgreementSource = "order_adjustment"
)

type AgreementStatus string

const (
	AgreementPending   AgreementStatus = "pending"
	AgreementApproved  AgreementStatus = "approved"
	AgreementCountered AgreementStatus = "countered"
	AgreementRejected  AgreementStatus = "rejected"
	AgreementRedeemed  AgreementStatus = "redeemed"
	AgreementExpired   AgreementStatus = "expired"
	AgreementCancelled AgreementStatus = "cancelled"
)

// PriceAgreement representa una rebaja acordada (o en negociación) para
// perfumes: puede nacer de una propuesta web del cliente, de un enlace creado
// por la vendedora tras negociar por WhatsApp, o de un ajuste en un pedido.
type PriceAgreement struct {
	ID              int64            `json:"id"`
	Code            string           `json:"code"`
	Token           *string          `json:"token"`
	Section         StoreSection     `json:"section" db:",default"`
	Source          AgreementSource  `json:"source"`
	Status          AgreementStatus  `json:"status"`
	AutoApproved    bool             `json:"auto_approved" db:",default"`
	UserID          *int64           `json:"user_id"`
	CustomerName    *string          `json:"customer_name"`
	CustomerPhone   *string          `json:"customer_phone"`
	OriginalTotal   numeric.Decimal  `json:"original_total"`
	ProposedTotal   *numeric.Decimal `json:"proposed_total"`
	AgreedTotal     *numeric.Decimal `json:"agreed_total"`
	CostTotal       *numeric.Decimal `json:"cost_total"`
	CustomerNote    *string          `json:"customer_note"`
	SellerNote      *string          `json:"seller_note"`
	ReviewedByID    *int64           `json:"reviewed_by_id"`
	ReviewedAt      *time.Time       `json:"reviewed_at"`
	ExpiresAt       *time.Time       `json:"expires_at"`
	RedeemedOrderID *int64           `json:"redeemed_order_id"`
	RedeemedAt      *time.Time       `json:"redeemed_at"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`

	User          *User                `json:"user,omitzero" model:"belongs_to"`
	ReviewedBy    *User                `json:"reviewed_by,omitzero" model:"belongs_to"`
	RedeemedOrder *Order               `json:"redeemed_order,omitzero" model:"belongs_to"`
	Items         []PriceAgreementItem `json:"items,omitzero" model:"has_many"`
}

type PriceAgreementItem struct {
	ID               int64            `json:"id"`
	PriceAgreementID int64            `json:"price_agreement_id"`
	ProductID        int64            `json:"product_id"`
	VariantID        *int64           `json:"variant_id"`
	ProductName      string           `json:"product_name"`
	Presentation     string           `json:"presentation"`
	Quantity         int64            `json:"quantity"`
	RegularUnitPrice numeric.Decimal  `json:"regular_unit_price"`
	AgreedUnitPrice  numeric.Decimal  `json:"agreed_unit_price"`
	CostUnitPrice    *numeric.Decimal `json:"cost_unit_price"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
}

func (a *PriceAgreement) IsExpiredAt(now time.Time) bool {
	return a.ExpiresAt != nil && now.After(*a.ExpiresAt)
}

func (a *PriceAgreement) IsRedeemable(now time.Time) bool {
	if a.Status != AgreementApproved && a.Status != AgreementCountered {
		return false
	}
	if a.RedeemedOrderID != nil {
		return false
	}

	return !a.IsExpiredAt(now)
}

func (a *PriceAgreement) EffectiveTotal() numeric.Decimal {
	if a.AgreedTotal != nil {
		return Bolivianos(*a.AgreedTotal)
	}
	if a.ProposedTotal != nil {
		return Bolivianos(*a.ProposedTotal)
	}

	return Bolivianos(a.OriginalTotal)
}

func (a *PriceAgreement) Discount() numeric.Decimal {
	diff := a.OriginalTotal.Sub(a.EffectiveTotal())
	if diff.Sign() < 0 {
		return numeric.Decimal{}
	}

	return Bolivianos(diff)
}

// NewAgreementCode genera un código corto legible para dictar o enviar por
// WhatsApp (ej. AC-7K4M9P), evitando caracteres ambiguos como 0/O y 1/I.
func NewAgreementCode() string {
	const alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	raw := make([]byte, 6)
	_, _ = rand.Read(raw)

	var b strings.Builder
	b.WriteString("AC-")
	for _, v := range raw {
		b.WriteByte(alphabet[int(v)%len(alphabet)])
	}

	return b.String()
}

func NewAgreementToken() string {
	return rand.Text()
}
