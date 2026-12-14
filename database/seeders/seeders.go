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
	{Name: "perfumes", Run: perfumes},
	{Name: "toys", Run: toys},
	{Name: "bazar", Run: bazar},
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

// prices deja los precios sugeridos con los que la tienda carga: la prenda
// infantil y la juvenil.
func prices(ctx context.Context) error {
	exists, err := model.Query[models.PriceRule]().Exists(ctx)
	if err != nil || exists {
		return err
	}

	return model.InsertMany(ctx, models.DefaultPriceRules())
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
		{Size: "0", Stock: 12},
		{Size: "2", Stock: 24},
		{Size: "4", Stock: 24},
		{Size: "6", Stock: 24},
		{Size: "8", Stock: 12},
		{Size: "10", Stock: 12},
		{Size: "12", Stock: 12},
	})
}

// perfumes carga categorías iniciales, algunos perfumes de ejemplo de Yanbal y
// la cuenta de prueba de perfumería (perfumes@hilo.test / password).
func perfumes(ctx context.Context) error {
	exists, err := model.Query[models.User]().WhereEq("email", "perfumes@hilo.test").Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		scope := models.AdminScopePerfumes
		if _, err := factories.User.Create(ctx, func(user *models.User) {
			user.Name = "Perfumería"
			user.Email = "perfumes@hilo.test"
			user.IsAdmin = true
			user.AdminScope = &scope
		}); err != nil {
			return err
		}
	}

	hasCategories, err := model.Query[models.Category]().Scope(models.PerfumeCategories).Exists(ctx)
	if err != nil || hasCategories {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		women, err := newPerfumeCategory(ctx, "Perfumes Mujer")
		if err != nil {
			return err
		}
		men, err := newPerfumeCategory(ctx, "Perfumes Hombre")
		if err != nil {
			return err
		}
		if _, err := newPerfumeCategory(ctx, "Perfumes Unisex"); err != nil {
			return err
		}
		if _, err := newPerfumeCategory(ctx, "Sets y Regalos"); err != nil {
			return err
		}

		for _, item := range []struct {
			category      models.Category
			name          string
			brand         string
			gender        string
			fragranceType string
			volume        string
			catalogPrice  string
			price         string
			costPrice     string
			minPrice      string
			stock         int64
		}{
			{women, "Ccori Rosé", "Yanbal", "mujer", "Eau de Parfum", "50 ml", "320.00", "255.00", "165.00", "220.00", 4},
			{women, "Temptation Mujer", "Yanbal", "mujer", "Eau de Parfum", "50 ml", "290.00", "230.00", "150.00", "200.00", 3},
			{men, "Ohm", "Yanbal", "hombre", "Eau de Parfum", "100 ml", "350.00", "280.00", "180.00", "240.00", 5},
			{men, "Solo", "Yanbal", "hombre", "Eau de Parfum", "75 ml", "310.00", "245.00", "160.00", "210.00", 2},
		} {
			catPrice := numeric.MustParse(item.catalogPrice)
			cost := numeric.MustParse(item.costPrice)
			minP := numeric.MustParse(item.minPrice)
			p := models.Product{
				Section:           models.SectionPerfumes,
				CategoryID:        item.category.ID,
				Name:              item.name,
				Brand:             &item.brand,
				Gender:            &item.gender,
				FragranceType:     &item.fragranceType,
				Volume:            &item.volume,
				CatalogPrice:      &catPrice,
				Price:             numeric.MustParse(item.price),
				CostPrice:         &cost,
				MinPrice:          &minP,
				AutoApproveOffers: true,
				Active:            true,
				OnOrder:           true,
			}
			if err := model.Create(ctx, &p); err != nil {
				return err
			}
			if err := model.CreateManyRelated(ctx, &p, "variants", []models.ProductVariant{{Size: item.volume, Stock: item.stock}}); err != nil {
				return err
			}
		}

		return nil
	})
}

func newPerfumeCategory(ctx context.Context, name string) (models.Category, error) {
	category := models.Category{Section: models.SectionPerfumes, Name: name}

	return category, model.Create(ctx, &category)
}

// toys carga categorías iniciales y ejemplos de juguetes diminutos cuando la
// sección todavía está vacía.
func toys(ctx context.Context) error {
	hasCategories, err := model.Query[models.Category]().Scope(models.ToyCategories).Exists(ctx)
	if err != nil || hasCategories {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		minis, err := newToyCategory(ctx, "Miniaturas")
		if err != nil {
			return err
		}
		vehicles, err := newToyCategory(ctx, "Vehículos a escala")
		if err != nil {
			return err
		}

		for _, item := range []struct {
			category models.Category
			name     string
			price    string
			variants []models.ProductVariant
		}{
			{
				minis,
				"Casita de madera en miniatura",
				"45.00",
				[]models.ProductVariant{{Size: models.SingleVariantSize, Stock: 6}},
			},
			{
				vehicles,
				"Auto clásico escala 1:64",
				"35.00",
				[]models.ProductVariant{
					{Size: "Rojo", Stock: 4},
					{Size: "Azul", Stock: 3},
				},
			},
		} {
			p := models.Product{
				Section:    models.SectionToys,
				CategoryID: item.category.ID,
				Name:       item.name,
				Price:      numeric.MustParse(item.price),
				Active:     true,
			}
			if err := model.Create(ctx, &p); err != nil {
				return err
			}
			if err := model.CreateManyRelated(ctx, &p, "variants", item.variants); err != nil {
				return err
			}
		}

		return nil
	})
}

func newToyCategory(ctx context.Context, name string) (models.Category, error) {
	category := models.Category{Section: models.SectionToys, Name: name}

	return category, model.Create(ctx, &category)
}

// bazar carga categorías iniciales y productos de ejemplo para Bazar USA
// cuando la sección todavía está vacía.
func bazar(ctx context.Context) error {
	hasCategories, err := model.Query[models.Category]().Scope(models.BazarCategories).Exists(ctx)
	if err != nil || hasCategories {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		home, err := newBazarCategory(ctx, "Hogar y Cocina")
		if err != nil {
			return err
		}
		tech, err := newBazarCategory(ctx, "Tecnología")
		if err != nil {
			return err
		}
		if _, err := newBazarCategory(ctx, "Belleza y Cuidado"); err != nil {
			return err
		}
		if _, err := newBazarCategory(ctx, "Varios"); err != nil {
			return err
		}

		for _, item := range []struct {
			category  models.Category
			name      string
			condition string
			price     string
			variants  []models.ProductVariant
		}{
			{
				home,
				"Termo térmico acero inoxidable 900 ml",
				models.ConditionNew,
				"120.00",
				[]models.ProductVariant{{Size: models.SingleVariantSize, Stock: 3}},
			},
			{
				tech,
				"Audífonos Bluetooth con estuche de carga",
				models.ConditionOpenBox,
				"150.00",
				[]models.ProductVariant{{Size: models.SingleVariantSize, Stock: 1}},
			},
		} {
			cond := item.condition
			p := models.Product{
				Section:    models.SectionBazar,
				CategoryID: item.category.ID,
				Name:       item.name,
				Condition:  &cond,
				Price:      numeric.MustParse(item.price),
				Active:     true,
			}
			if err := model.Create(ctx, &p); err != nil {
				return err
			}
			if err := model.CreateManyRelated(ctx, &p, "variants", item.variants); err != nil {
				return err
			}
		}

		return nil
	})
}

func newBazarCategory(ctx context.Context, name string) (models.Category, error) {
	category := models.Category{Section: models.SectionBazar, Name: name}

	return category, model.Create(ctx, &category)
}
