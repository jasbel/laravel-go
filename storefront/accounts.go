package storefront

import (
	"time"

	"go.laravel.com/numeric"

	"app/models"
)

// Account is the customer as their own pages see them: never the password, and
// never whether the user may also enter the backoffice.
type Account struct {
	Name     string  `json:"name"`
	LastName *string `json:"last_name"`
	Email    string  `json:"email"`
	Verified bool    `json:"verified"`
	Phone    *string `json:"phone"`
	City     *string `json:"city"`
	CI       *string `json:"ci"`
}

func NewAccount(user models.User) Account {
	return Account{
		Name:     user.Name,
		LastName: user.LastName,
		Email:    user.Email,
		Verified: user.IsVerified(),
		Phone:    user.Phone,
		City:     user.City,
		CI:       user.CI,
	}
}

// Session is what a browser keeps after it registers or signs in: the account
// it may show right away, and the bearer token for every later call.
type Session struct {
	Account Account `json:"account"`
	Token   string  `json:"token"`
}

func NewSession(user models.User, token string) Session {
	return Session{Account: NewAccount(user), Token: token}
}

// OrderCard is an order as «Mis pedidos» lists it, without the products and
// their images that only the order's own page shows.
type OrderCard struct {
	ID       int64              `json:"id"`
	Code     string             `json:"code"`
	Status   models.OrderStatus `json:"status"`
	Total    numeric.Decimal    `json:"total"`
	Currency string             `json:"currency"`
	Units    int64              `json:"units"`
	Payment  *Payment           `json:"payment"`
	PlacedAt time.Time          `json:"placed_at"`
}

// NewOrderCard needs the order with its items and its payments loaded.
func NewOrderCard(order models.Order) OrderCard {
	card := OrderCard{
		ID:       order.ID,
		Code:     order.Code(),
		Status:   order.Status,
		Total:    money(order.Total),
		Currency: order.Currency,
		PlacedAt: order.CreatedAt,
	}

	for _, item := range order.Items {
		card.Units += item.Quantity
	}

	if payment := latestPayment(order); payment != nil {
		view := NewPayment(*payment)
		card.Payment = &view
	}

	return card
}

// latestPayment is the open payment of an order, or the last one it closed with.
func latestPayment(order models.Order) *models.Payment {
	if open := order.OpenPayment(); open != nil {
		return open
	}

	var latest *models.Payment
	for i := range order.Payments {
		if latest == nil || order.Payments[i].ID > latest.ID {
			latest = &order.Payments[i]
		}
	}

	return latest
}
