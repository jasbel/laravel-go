package factories

import (
	"strconv"

	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

// Order makes a pending order with its secret token. Tests add its items through the checkout API.
var Order = factory.New(func(fake *factory.Faker) models.Order {
	_, hash := models.NewToken()
	phone := strconv.Itoa(fake.Number(60000000, 79999999))

	return models.Order{
		Kind:          models.OrderStore,
		CustomerName:  fake.Name(),
		CustomerPhone: &phone,
		CustomerEmail: fake.Email(),
		Currency:      "BOB",
		TokenHash:     hash,
		Total:         numeric.MustParse("149.00"),
	}
})

var OrderItem = factory.New(func(_ *factory.Faker) models.OrderItem {
	return models.OrderItem{ProductName: "Camisa de prueba", Size: "M", UnitPrice: numeric.MustParse("149.00"), Quantity: 1, Subtotal: numeric.MustParse("149.00")}
}).For("order", Order)

var Payment = factory.New(func(_ *factory.Faker) models.Payment {
	return models.Payment{Amount: numeric.MustParse("149.00"), Status: models.PaymentPending}
}).For("order", Order)

func Admin(_ *factory.Faker, user *models.User) {
	scope := models.AdminScopeAll
	user.IsAdmin = true
	user.AdminScope = &scope
}

func PerfumeAdmin(_ *factory.Faker, user *models.User) {
	scope := models.AdminScopePerfumes
	user.IsAdmin = true
	user.AdminScope = &scope
}

func Paid(_ *factory.Faker, order *models.Order) {
	now := order.CreatedAt
	order.Status = models.OrderPaid
	order.PaidAmount = order.Total
	order.PaidAt = &now
}

func Cancelled(_ *factory.Faker, order *models.Order) {
	now := order.CreatedAt
	order.Status = models.OrderCancelled
	order.CancelledAt = &now
}

// UnderReview queues a payment for a person, as a customer's receipt does.
func UnderReview(_ *factory.Faker, payment *models.Payment) {
	reason := "El cliente envió su comprobante."
	path := "vouchers/receipt.jpg"
	payment.Status = models.PaymentReview
	payment.ReviewReason = &reason
	payment.VoucherPath = &path
}
