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
	{Name: "prices", Run: prices},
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
			dozen    string
		}{
			{shirts, "Camisa Nasdix celeste", "70.00", "500.00"},
			{shirts, "Camisa Nasdix a cuadros", "70.00", "500.00"},
			{shirts, "Camisa de lino blanco", "85.00", "0"},
			{polos, "Polera básica negra", "55.00", "380.00"},
			{polos, "Polera gráfica Andes", "60.00", "0"},
			{polos, "Polera cuello V blanco", "55.00", "380.00"},
		} {
			if err := newProduct(ctx, product.category, product.name, product.price, product.dozen); err != nil {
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

// prices deja los precios sugeridos con los que la tienda carga de verdad: la
// camisa infantil de la 2 a la 8, y la juvenil que cuesta algo más.
func prices(ctx context.Context) error {
	exists, err := model.Query[models.PriceRule]().Exists(ctx)
	if err != nil || exists {
		return err
	}

	shirts, err := model.Query[models.Category]().WhereEq("name", "Camisas").First(ctx)
	if err != nil {
		return err
	}

	nasdix := "Nasdix"
	infant, juvenile := "2", "8"
	teenFrom, teenTo := "10", "14"

	return model.InsertMany(ctx, []models.PriceRule{
		{
			CategoryID: &shirts.ID,
			Keyword:    &nasdix,
			FromSize:   &infant,
			ToSize:     &juvenile,
			UnitPrice:  numeric.MustParse("70.00"),
			DozenPrice: numeric.MustParse("500.00"),
		},
		{
			CategoryID: &shirts.ID,
			FromSize:   &teenFrom,
			ToSize:     &teenTo,
			UnitPrice:  numeric.MustParse("85.00"),
			DozenPrice: numeric.MustParse("620.00"),
		},
	})
}

func newCategory(ctx context.Context, name string) (models.Category, error) {
	category := models.Category{Name: name}

	return category, model.Create(ctx, &category)
}

// newProduct carga el producto con stock en docenas, que es como la tienda compra.
func newProduct(ctx context.Context, category models.Category, name, price, dozen string) error {
	product := models.Product{
		CategoryID: category.ID,
		Name:       name,
		Price:      numeric.MustParse(price),
		DozenPrice: numeric.MustParse(dozen),
		Active:     true,
	}
	if err := model.Create(ctx, &product); err != nil {
		return err
	}

	return model.CreateManyRelated(ctx, &product, "variants", []models.ProductVariant{
		{Size: "Añero", Stock: 12},
		{Size: "0", Stock: 12},
		{Size: "2", Stock: 24},
		{Size: "4", Stock: 24},
		{Size: "6", Stock: 24},
		{Size: "8", Stock: 12},
		{Size: "10", Stock: 12},
		{Size: "12", Stock: 12},
	})
}
