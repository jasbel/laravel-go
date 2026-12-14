package actions

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/rules"
)

// Debt es lo que un cliente le debe a la tienda, sumando sus pedidos con saldo.
// El teléfono es quien identifica al cliente: casi ninguno tiene correo, y
// muchos compran sin cuenta.
type Debt struct {
	Phone         string          `json:"phone"`
	Name          string          `json:"name"`
	City          *string         `json:"city"`
	UserID        *int64          `json:"user_id"`
	Orders        int             `json:"orders"`
	Total         numeric.Decimal `json:"total"`
	Paid          numeric.Decimal `json:"paid"`
	Balance       numeric.Decimal `json:"balance"`
	LastOrderAt   time.Time       `json:"last_order_at"`
	LastPaymentAt *time.Time      `json:"last_payment_at"`
}

// Debts es el registro de lo que le deben a la tienda: un cliente por fila, del
// que más debe al que menos. La tienda vende a unas decenas de clientes, así
// que los pedidos con saldo se suman aquí y no en el motor.
func Debts(ctx context.Context) ([]Debt, error) {
	owing, err := OrdersWithDebt().With("payments").Get(ctx)
	if err != nil {
		return nil, err
	}

	at := map[string]int{}
	debts := []Debt{}
	for i := range owing {
		order := &owing[i]
		phone := ""
		if order.CustomerPhone != nil {
			phone = *order.CustomerPhone
		}

		if _, known := at[phone]; !known {
			at[phone] = len(debts)
			debts = append(debts, Debt{Phone: phone})
		}
		debt := &debts[at[phone]]

		debt.Orders++
		debt.Total = debt.Total.Add(order.Total)
		debt.Paid = debt.Paid.Add(order.PaidAmount)
		debt.Balance = debt.Balance.Add(order.Balance())

		// El nombre, la ciudad y la cuenta salen del pedido más reciente, que es
		// como la tienda conoce al cliente hoy.
		if order.CreatedAt.After(debt.LastOrderAt) {
			debt.LastOrderAt = order.CreatedAt
			debt.Name = order.CustomerName
			debt.City = order.CustomerCity
			debt.UserID = order.UserID
		}

		for _, payment := range order.Payments {
			if payment.Status != models.PaymentPaid || payment.PaidAt == nil {
				continue
			}
			if debt.LastPaymentAt == nil || payment.PaidAt.After(*debt.LastPaymentAt) {
				debt.LastPaymentAt = payment.PaidAt
			}
		}
	}

	// Primero quien más debe, que es por donde se empieza a cobrar.
	sort.SliceStable(debts, func(i, j int) bool {
		return debts[i].Balance.Cmp(debts[j].Balance) > 0
	})

	return debts, nil
}

// OrdersWithDebt son los pedidos de la tienda principal que todavía tienen
// algo por cobrar.
func OrdersWithDebt() *model.Builder[models.Order] {
	return model.Query[models.Order]().
		Scope(models.MainStoreOrders).
		WhereNe("status", models.OrderCancelled).
		WhereRaw("total > paid_amount").
		Latest("created_at")
}

// RecordDebt carga una deuda que el cliente ya traía de antes del sistema. Es
// un pedido sin prendas y ya entregado: lo único que le queda es cobrarse, así
// que se abona y se cuenta como cualquier otra deuda. Devuelve el token con el
// que el cliente puede abrirla y abonarla desde la vitrina.
func RecordDebt(ctx context.Context, customer Customer, amount numeric.Decimal, note *string) (models.Order, string, error) {
	total := models.Bolivianos(amount)
	if total.Sign() <= 0 {
		return models.Order{}, "", rules.Fail("amount", "Escribe cuánto te debe el cliente.")
	}

	now := date.Now(ctx)
	phone := models.NormalizePhone(customer.Phone)
	token, hash := models.NewToken()
	order := models.Order{
		Status:        models.OrderPending,
		Kind:          models.OrderCarryover,
		UserID:        customer.UserID,
		CustomerName:  customer.Name,
		CustomerEmail: customer.Email,
		CustomerPhone: &phone,
		CustomerCity:  customer.City,
		DeliveryNote:  note,
		Total:         total,
		Currency:      "BOB",
		TokenHash:     hash,
		DeliveredAt:   &now,
	}
	if err := model.Create(ctx, &order); err != nil {
		return models.Order{}, "", err
	}

	return order, token, nil
}
