package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "admin", Run: admin},
	{Name: "catalog", Run: catalog},
	{Name: "presets", Run: presets},
}

// admin creates the first user of the backoffice, whose password is "password".
func admin(ctx context.Context) error {
	exists, err := model.Query[models.User]().WhereEq("email", "admin@hilo.test").Exists(ctx)
	if err != nil || exists {
		return err
	}

	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Admin"
		user.Email = "admin@hilo.test"
		user.IsAdmin = true
	})

	return err
}

func catalog(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		shirts, err := newCategory(ctx, "Camisas")
		if err != nil {
			return err
		}
		polos, err := newCategory(ctx, "Poleras")
		if err != nil {
			return err
		}

		for _, product := range []struct {
			category models.Category
			name     string
			price    string
		}{
			{shirts, "Camisa Oxford azul", "249.00"},
			{shirts, "Camisa de lino blanco", "229.00"},
			{shirts, "Camisa de cuadros tierra", "199.00"},
			{polos, "Polera básica negra", "119.00"},
			{polos, "Polera gráfica Andes", "149.00"},
			{polos, "Polera cuello V blanco", "129.00"},
		} {
			if err := newProduct(ctx, product.category, product.name, product.price); err != nil {
				return err
			}
		}

		return nil
	})
}

// presets fills the chips the capture screen offers, so naming a product from a
// phone is mostly tapping.
func presets(ctx context.Context) error {
	exists, err := model.Query[models.ProductPreset]().Exists(ctx)
	if err != nil || exists {
		return err
	}

	var chips []models.ProductPreset
	for _, group := range []struct {
		kind   string
		values []string
	}{
		{"base", []string{"Camisa", "Polera", "Chompa", "Casaca", "Pantalón", "Vestido", "Falda", "Short"}},
		{"tela", []string{"de algodón", "de lino", "de jean", "de gabardina", "de piqué", "de polar"}},
		{"manga", []string{"manga corta", "manga larga", "sin mangas"}},
		{"corte", []string{"clásica", "slim fit", "holgada", "oversize"}},
		{"color", []string{"blanca", "negra", "azul", "celeste", "gris", "beige", "verde", "roja", "tierra"}},
	} {
		for i, value := range group.values {
			chips = append(chips, models.ProductPreset{Kind: group.kind, Value: value, Position: int64(i)})
		}
	}

	return model.InsertMany(ctx, chips)
}

func newCategory(ctx context.Context, name string) (models.Category, error) {
	category := models.Category{Name: name}

	return category, model.Create(ctx, &category)
}

func newProduct(ctx context.Context, category models.Category, name string, price string) error {
	product := models.Product{CategoryID: category.ID, Name: name, Price: numeric.MustParse(price), Active: true}
	if err := model.Create(ctx, &product); err != nil {
		return err
	}

	return model.CreateManyRelated(ctx, &product, "variants", []models.ProductVariant{
		{Size: "S", Stock: 8},
		{Size: "M", Stock: 12},
		{Size: "L", Stock: 10},
		{Size: "XL", Stock: 5},
	})
}
