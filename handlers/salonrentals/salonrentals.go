// Package salonrentals lleva los alquileres del salón.
package salonrentals

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/services"
)

type RentalForm struct {
	Name       string   `json:"name"`
	Phone      string   `json:"phone"`
	PickupDate string   `json:"pickup_date"`
	DueDate    string   `json:"due_date"`
	Lines      []Choice `json:"lines"`
	Notes      *string  `json:"notes"`
}

// Choice es una pieza elegida; sin precio va el del catálogo.
type Choice struct {
	ItemID   int64            `json:"item_id"`
	Quantity int64            `json:"quantity"`
	Price    *numeric.Decimal `json:"price"`
}

func (f *RentalForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(150)).Label("el nombre de la clienta"),
		rule.Field(&f.Phone, rules.Required, rules.Phone).Label("el WhatsApp"),
		rule.Field(&f.PickupDate, rules.Required, rules.MaxChars(10)).Label("el día de entrega"),
		rule.Field(&f.DueDate, rules.Required, rules.MaxChars(10)).Label("el día de devolución"),
		rule.Field(&f.Notes, rules.MaxChars(400)).Label("la nota"),
	)
}

// row es un alquiler en la lista, con su código, lo que falta y si está atrasado.
type row struct {
	models.SalonRental
	Code    string `json:"code"`
	Balance string `json:"balance"`
	Late    bool   `json:"late"`
}

func listed(rental models.SalonRental, today string) row {
	return row{
		SalonRental: rental,
		Code:        rental.Code(),
		Balance:     models.Bolivianos(rental.Balance()).String(),
		Late:        rental.Late(today),
	}
}

func Index(r *web.Request) *web.Response {
	today := models.SalonToday(r)

	// Lo abierto va entero; de lo cerrado alcanza con lo último.
	open, err := model.Query[models.SalonRental]().
		WhereIn("status", []string{models.SalonRentalReserved, models.SalonRentalDelivered}).
		With("lines").
		OrderBy("due_date").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	closed, err := model.Query[models.SalonRental]().
		WhereIn("status", []string{models.SalonRentalReturned, models.SalonRentalCancelled}).
		With("lines").
		OrderByDesc("id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rentals := make([]row, 0, len(open)+len(closed))
	for _, rental := range append(open, closed...) {
		rentals = append(rentals, listed(rental, today))
	}

	stored, err := model.Query[models.SalonRentalItem]().WhereEq("active", true).OrderBy("category").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	clients, err := models.SalonClientBook(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Rentals/Index", inertia.Props{
		"rentals": rentals,
		"items":   Items(r, stored),
		"clients": clients,
		"today":   today,
	})
}

// ItemView es una pieza como la leen las pantallas, con la dirección de su foto.
type ItemView struct {
	models.SalonRentalItem
	ImageURL *string `json:"image_url"`
}

// Items arma las piezas con sus fotos.
func Items(r *web.Request, stored []models.SalonRentalItem) []ItemView {
	views := make([]ItemView, len(stored))
	for i, item := range stored {
		views[i] = ItemView{SalonRentalItem: item}
		if item.ImagePath != nil {
			url := services.Asset(r, *item.ImagePath)
			views[i].ImageURL = &url
		}
	}

	return views
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RentalForm]()
	if err != nil {
		return web.Fail(err)
	}
	choices := make([]actions.SalonRentalChoice, len(form.Lines))
	for i, line := range form.Lines {
		choices[i] = actions.SalonRentalChoice{ItemID: line.ItemID, Quantity: line.Quantity, Price: line.Price}
	}
	rental, err := actions.ReserveSalonRental(r, actions.SalonRentalOrder{
		Name:   form.Name,
		Phone:  form.Phone,
		Pickup: form.PickupDate,
		Due:    form.DueDate,
		Lines:  choices,
		Notes:  form.Notes,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Alquiler "+rental.Code()+" reservado.")

	return web.RedirectRoute("salon.rentals.show", "rental", rental.ID)
}

func Show(r *web.Request) *web.Response {
	rental, err := model.Query[models.SalonRental]().
		With("lines", "payments.created_by").
		FromRoute(r, "rental")
	if err != nil {
		return web.Fail(err)
	}

	// La garantía sugerida sale del catálogo, por cada unidad que lleva.
	deposit := numeric.Decimal{}
	for _, line := range rental.Lines {
		if line.ItemID == nil {
			continue
		}
		item, err := model.Find[models.SalonRentalItem](r, *line.ItemID)
		if err != nil {
			return web.Fail(err)
		}
		deposit = deposit.Add(item.Deposit.Mul(numeric.FromInt(line.Quantity)))
	}

	return inertia.Render("Salon/Rentals/Show", inertia.Props{
		"rental":           listed(rental, models.SalonToday(r)),
		"suggestedDeposit": models.Bolivianos(deposit),
		"methods":          models.SalonPaymentMethods,
		"refundMethods":    models.SalonOutflowMethods,
	})
}
