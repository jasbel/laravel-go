package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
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
	{Name: "salon", Run: salon},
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

// bazar carga las categorías iniciales de Bazar USA cuando la sección todavía
// está vacía. No crea productos: cada artículo es único y lo carga la vendedora.
func bazar(ctx context.Context) error {
	hasCategories, err := model.Query[models.Category]().Scope(models.BazarCategories).Exists(ctx)
	if err != nil || hasCategories {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, name := range []string{"Hogar y Cocina", "Tecnología", "Belleza y Cuidado", "Varios"} {
			if _, err := newBazarCategory(ctx, name); err != nil {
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

// salon leaves the salon ready for a demonstration: team, catalog, clients of
// the week, today's agenda and the books of the previous days, all through the
// real actions so the numbers match what the panel shows.
func salon(ctx context.Context) error {
	seeded, err := model.Query[models.SalonStylist]().Exists(ctx)
	if err != nil || seeded {
		return err
	}

	settings, err := models.LoadSalonSettings(ctx)
	if err != nil {
		return err
	}
	settings.Name = "Salón Estilo"
	settings.Address = "Av. Ayacucho 123, entre Sucre y Ballivián"
	settings.WhatsApp = "70712345"
	if err := models.SaveSalonSettings(ctx, settings); err != nil {
		return err
	}

	rosa, err := newSalonStylist(ctx, "Rosa Quispe", "Color y mechas", "70711101", "45.00")
	if err != nil {
		return err
	}
	elena, err := newSalonStylist(ctx, "Elena Mamani", "Cortes y peinados", "70711102", "35.00")
	if err != nil {
		return err
	}
	marta, err := newSalonStylist(ctx, "Marta Rojas", "Uñas y cejas", "70711103", "40.00")
	if err != nil {
		return err
	}

	haircut, err := newSalonService(ctx, "Corte mujer", "Cabello", 60, "80.00", "20.00", "0", nil)
	if err != nil {
		return err
	}
	menCut, err := newSalonService(ctx, "Corte hombre", "Cabello", 30, "40.00", "10.00", "0", nil)
	if err != nil {
		return err
	}
	dye, err := newSalonService(ctx, "Tinte completo", "Cabello", 150, "250.00", "50.00", "60.00", nil)
	if err != nil {
		return err
	}
	if _, err := newSalonService(ctx, "Mechas balayage", "Cabello", 210, "450.00", "100.00", "120.00", nil); err != nil {
		return err
	}
	manicura, err := newSalonService(ctx, "Manicura", "Uñas", 45, "60.00", "0", "10.00", nil)
	if err != nil {
		return err
	}
	if _, err := newSalonService(ctx, "Pedicura", "Uñas", 60, "70.00", "0", "15.00", nil); err != nil {
		return err
	}
	if _, err := newSalonService(ctx, "Perfilado de cejas", "Cejas y Pestañas", 20, "30.00", "0", "0", nil); err != nil {
		return err
	}
	ampollaRate := numeric.MustParse("30.00")
	if _, err := newSalonService(ctx, "Ampolla hidratante", "Tratamientos", 30, "40.00", "0", "15.00", &ampollaRate); err != nil {
		return err
	}

	today := models.SalonToday(ctx)
	yesterday := models.SalonDate(date.Now(ctx).AddDate(0, 0, -1))
	earlier := models.SalonDate(date.Now(ctx).AddDate(0, 0, -3))

	// The week that passed: paid-out appointments with their mixed payments and
	// a discount with its reason, so the balance has something to tell.
	if err := seedSalonDone(ctx, earlier, rosa.ID, dye.ID, "Vera Flores", "70711111", models.SalonSourceTikTok, "promo-verano", "qr", "0", ""); err != nil {
		return err
	}
	if err := seedSalonDone(ctx, earlier, marta.ID, manicura.ID, "Lucía Paz", "70711112", models.SalonSourceFacebook, "", "cash", "0", ""); err != nil {
		return err
	}
	if err := seedSalonDone(ctx, yesterday, elena.ID, haircut.ID, "Carmen Suárez", "70711113", models.SalonSourceWhatsApp, "", "cash", "10.00", "Clienta fija"); err != nil {
		return err
	}

	// One no-show: the schedule freed up, but the client's file remembers it.
	missed, _, err := actions.BookSalonAppointment(ctx, actions.SalonBooking{
		ServiceIDs: []int64{menCut.ID},
		StylistID:  elena.ID,
		Date:       yesterday,
		StartMin:   17 * 60,
		Name:       "Julia Vargas",
		Phone:      "70711114",
		Source:     models.SalonSourceWhatsApp,
		Manual:     true,
		Deposit:    seedSalonDeposit(ctx, menCut.ID),
	})
	if err != nil {
		return err
	}
	if err := actions.MarkSalonNoShow(ctx, &missed); err != nil {
		return err
	}

	// Today: the working agenda.
	if _, _, err := actions.BookSalonAppointment(ctx, actions.SalonBooking{
		ServiceIDs: []int64{dye.ID},
		StylistID:  rosa.ID,
		Date:       today,
		StartMin:   9 * 60,
		Name:       "Vera Flores",
		Phone:      "70711111",
		Source:     models.SalonSourceRepeat,
		Manual:     true,
		Deposit:    seedSalonDeposit(ctx, dye.ID),
	}); err != nil {
		return err
	}
	if _, _, err := actions.BookSalonAppointment(ctx, actions.SalonBooking{
		ServiceIDs: []int64{haircut.ID},
		StylistID:  elena.ID,
		Date:       today,
		StartMin:   16 * 60,
		Name:       "Ana Bautista",
		Phone:      "70711115",
		Source:     models.SalonSourceTikTok,
		Campaign:   strPtr("promo-verano"),
		Manual:     true,
		Deposit:    seedSalonDeposit(ctx, haircut.ID),
	}); err != nil {
		return err
	}

	// The dye shelf, counted in grams: one tone already below its minimum.
	for _, dye := range []struct{ shade, name, grams string }{
		{"5.0", "Castaño claro", "180"},
		{"6.1", "Rubio oscuro ceniza", "150"},
		{"7.1", "Rubio ceniza", "40"},
		{"9.0", "Rubio muy claro", "240"},
	} {
		shade := dye.shade
		line := "Royal"
		if err := model.Create(ctx, &models.SalonProduct{
			Category:     models.SalonProductDyes,
			Brand:        "Igora",
			Line:         &line,
			Shade:        &shade,
			Name:         dye.name,
			Unit:         models.SalonUnitGram,
			PackageSize:  numeric.MustParse("60"),
			PackageCost:  numeric.MustParse("45.00"),
			PackagePrice: numeric.MustParse("70.00"),
			Sellable:     true,
			Stock:        numeric.MustParse(dye.grams),
			MinStock:     numeric.MustParse("60"),
			Active:       true,
		}); err != nil {
			return err
		}
	}

	// Money that left: supplies, the TikTok campaign, and a payout to Marta.
	if err := model.Create(ctx, &models.SalonExpense{
		ExpenseDate: earlier,
		Category:    models.SalonExpenseAds,
		Description: "Campaña TikTok de la semana",
		Amount:      numeric.MustParse("200.00"),
		Method:      models.SalonQR,
	}); err != nil {
		return err
	}
	if err := model.Create(ctx, &models.SalonExpense{
		ExpenseDate: yesterday,
		Category:    models.SalonExpenseSupplies,
		Description: "Ampollas, peróxido y guantes",
		Amount:      numeric.MustParse("180.00"),
		Method:      models.SalonCash,
	}); err != nil {
		return err
	}
	if err := model.Create(ctx, &models.SalonExpense{
		ExpenseDate: today,
		Category:    models.SalonExpenseSupplies,
		Description: "Esmaltado semipermanente",
		Amount:      numeric.MustParse("95.00"),
		Method:      models.SalonCash,
	}); err != nil {
		return err
	}
	if _, err := actions.PaySalonCommissions(ctx, actions.SalonPayoutRequest{
		StylistID: marta.ID,
		Kind:      models.SalonPayoutCommission,
		Amount:    numeric.MustParse("24.00"),
		Method:    models.SalonCash,
		Note:      strPtr("Liquidación de la semana"),
	}); err != nil {
		return err
	}

	// Yesterday's register closed to the peso: counted exactly what it should have had.
	report, err := actions.SalonFinanceReport(ctx, yesterday, yesterday)
	if err != nil {
		return err
	}
	opening := numeric.MustParse("200.00")
	_, err = actions.CloseSalonDay(ctx, actions.SalonCashCount{
		Day:         yesterday,
		OpeningCash: opening,
		CountedCash: models.Bolivianos(opening.Add(report.CashIn).Sub(report.CashOut)),
	})
	if err != nil {
		return err
	}

	return nil
}

func newSalonStylist(ctx context.Context, name, specialty, phone, rate string) (models.SalonStylist, error) {
	stylist, err := factories.SalonStylist.Create(ctx, func(s *models.SalonStylist) {
		s.Name = name
		s.Specialty = &specialty
		s.Phone = &phone
		s.CommissionRate = numeric.MustParse(rate)
	})
	if err != nil {
		return models.SalonStylist{}, err
	}

	// Toda la semana de 09:00 a 19:00, con una hora de almuerzo. El salón demo
	// abre también el domingo porque las citas de ejemplo caen hoy, ayer y hace
	// tres días, sea el día que sea.
	hours := make([]models.SalonStylistHours, 0, 7)
	for weekday := int64(0); weekday <= 6; weekday++ {
		breakStart, breakEnd := int64(13*60), int64(14*60)
		hours = append(hours, models.SalonStylistHours{
			StylistID:     stylist.ID,
			Weekday:       weekday,
			StartMin:      9 * 60,
			EndMin:        19 * 60,
			BreakStartMin: &breakStart,
			BreakEndMin:   &breakEnd,
			Active:        true,
		})
	}
	if err := model.InsertMany(ctx, hours); err != nil {
		return models.SalonStylist{}, err
	}

	return stylist, nil
}

func newSalonService(ctx context.Context, name, category string, minutes int64, price, deposit, cost string, rate *numeric.Decimal) (models.SalonService, error) {
	service := models.SalonService{
		Name:                  name,
		Category:              category,
		DurationMinutes:       minutes,
		Price:                 numeric.MustParse(price),
		DepositAmount:         numeric.MustParse(deposit),
		MaterialCost:          numeric.MustParse(cost),
		DefaultCommissionRate: rate,
		Active:                true,
		Public:                true,
	}

	return service, model.Create(ctx, &service)
}

// seedSalonDone books, charges and closes an appointment of the past.
func seedSalonDone(ctx context.Context, day string, stylistID, serviceID int64, name, phone, source, campaign, method, discount, reason string) error {
	service, err := model.Find[models.SalonService](ctx, serviceID)
	if err != nil {
		return err
	}

	booked, _, err := actions.BookSalonAppointment(ctx, actions.SalonBooking{
		ServiceIDs: []int64{service.ID},
		StylistID:  stylistID,
		Date:       day,
		StartMin:   10 * 60,
		Name:       name,
		Phone:      phone,
		Source:     source,
		Campaign:   strPtr(campaign),
		Manual:     true,
		Deposit:    seedSalonDeposit(ctx, service.ID),
	})
	if err != nil {
		return err
	}

	checkout := actions.SalonCheckout{
		Items: []actions.SalonCheckoutItem{{ServiceID: service.ID, StylistID: stylistID}},
	}
	if rest := service.Price.Sub(numeric.MustParse(discount)).Sub(booked.PaidAmount); rest.Sign() > 0 {
		checkout.Payments = []actions.SalonCheckoutPayment{{Amount: rest, Method: method}}
	}
	if discount != "0" {
		checkout.Discount = numeric.MustParse(discount)
		checkout.DiscountReason = reason
	}

	return actions.CheckoutSalonAppointment(ctx, &booked, checkout)
}

// seedSalonDeposit is the minimum deposit of a service, paid by QR as the front
// desk takes it when booking by hand.
func seedSalonDeposit(ctx context.Context, serviceID int64) *actions.SalonCheckoutPayment {
	service, err := model.Find[models.SalonService](ctx, serviceID)
	if err != nil {
		panic(err)
	}
	settings, err := models.LoadSalonSettings(ctx)
	if err != nil {
		panic(err)
	}

	return &actions.SalonCheckoutPayment{Amount: settings.Deposit([]models.SalonService{service}), Method: models.SalonQR}
}

func strPtr(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}
