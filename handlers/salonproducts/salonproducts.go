// Package salonproducts es el inventario del salón: qué tintes hay, cuánto queda
// de cada uno y qué pasó con su stock.
package salonproducts

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/backoffice"
	"app/models"
	"app/rules"
	"app/services"
)

// UsageRange es el período del consumo por especialista que mira la dueña.
type UsageRange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (q *UsageRange) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.From, rule.Max(10)),
		rule.Field(&q.To, rule.Max(10)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	products, err := model.Query[models.SalonProduct]().
		OrderByDesc("active").
		OrderBy("brand").
		OrderBy("shade").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	value := numeric.Decimal{}
	photos := map[int64]string{}
	for i, product := range products {
		if product.ImagePath != nil {
			photos[product.ID] = services.Asset(r, *product.ImagePath)
		}
		value = value.Add(product.Stock.Mul(product.UnitCost()))
		if user.IsSalonCashier() {
			products[i] = product.WithoutCosts()
		}
	}

	props := inertia.Props{
		"products":   products,
		"photos":     photos,
		"categories": models.SalonProductCategories,
		"units":      models.SalonProductUnits,
		"methods":    models.SalonOutflowMethods,
		"cashier":    user.IsSalonCashier(),
	}
	if !user.IsSalonCashier() {
		props["stockValue"] = models.Bolivianos(value)

		query, err := r.Query[UsageRange]()
		if err != nil {
			return web.Fail(err)
		}
		from, to := models.SalonRange(r, query.From, query.To)
		usage, err := actions.SalonProductUsage(r, from, to)
		if err != nil {
			return web.Fail(err)
		}
		props["usage"], props["from"], props["to"] = usage, from, to
	}

	return inertia.Render("Salon/Products/Index", backoffice.SalonProps(r, props))
}

func Show(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.SalonProduct](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	movements, err := model.Query[models.SalonStockMovement]().
		WhereEq("product_id", product.ID).
		With("appointment", "created_by", "stylist").
		OrderByDesc("id").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	cashier := models.CurrentUser(r).IsSalonCashier()
	if cashier {
		product = product.WithoutCosts()
		for i := range movements {
			movements[i].UnitCost = numeric.Decimal{}
		}
	}

	var photo *string
	if product.ImagePath != nil {
		url := services.Asset(r, *product.ImagePath)
		photo = &url
	}

	return inertia.Render("Salon/Products/Show", backoffice.SalonProps(r, inertia.Props{
		"photo":     photo,
		"product":   product,
		"movements": movements,
		"methods":   models.SalonOutflowMethods,
		"kinds":     models.SalonStockKindLabels,
		"cashier":   cashier,
	}))
}

type ProductForm struct {
	Category     string          `json:"category"`
	Brand        string          `json:"brand"`
	Line         *string         `json:"line"`
	Shade        *string         `json:"shade"`
	Name         string          `json:"name"`
	Unit         string          `json:"unit"`
	PackageSize  numeric.Decimal `json:"package_size"`
	PackageCost  numeric.Decimal `json:"package_cost"`
	PackagePrice numeric.Decimal `json:"package_price"`
	Sellable     bool            `json:"sellable"`
	MinStock     numeric.Decimal `json:"min_stock"`
	Stock        numeric.Decimal `json:"stock"`
	Active       bool            `json:"active"`
	// CommissionKind vacío es un producto que no paga comisión por venderlo.
	CommissionKind  string          `json:"commission_kind"`
	CommissionValue numeric.Decimal `json:"commission_value"`
	Image           *web.Upload     `json:"image"`
}

func (f *ProductForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rules.Required, rules.OneOf(models.SalonProductCategories...)).Label("la categoría"),
		rule.Field(&f.Brand, rules.Required, rules.MaxChars(60)).Label("la marca"),
		rule.Field(&f.Line, rules.MaxChars(60)).Label("la línea"),
		rule.Field(&f.Shade, rules.MaxChars(20)).Label("el tono"),
		rule.Field(&f.Name, rules.Required, rules.MaxChars(120)).Label("el nombre"),
		rule.Field(&f.Unit, rules.Required, rules.OneOf(models.SalonProductUnits...)).Label("la unidad"),
		rule.Field(&f.CommissionKind, rules.OneOf(models.SalonSalePercent, models.SalonSaleAmount)).Label("la comisión por venta"),
		rule.Field(&f.Image, rules.Image, rules.MaxKB(4096)).Label("la foto del producto"),
	)
}

func (f *ProductForm) check() (string, string) {
	if f.PackageSize.Sign() <= 0 {
		return "package_size", "Escribe cuánto trae un envase, como 60 g un tubo."
	}
	if f.PackageCost.Sign() < 0 || f.PackagePrice.Sign() < 0 || f.MinStock.Sign() < 0 {
		return "package_cost", "Los montos no pueden ser negativos."
	}
	if f.CommissionValue.Sign() < 0 {
		return "commission_value", "La comisión no puede ser negativa."
	}
	if f.CommissionKind == models.SalonSalePercent && f.CommissionValue.Cmp(numeric.FromInt(100)) > 0 {
		return "commission_value", "El porcentaje de comisión debe estar entre 0 y 100."
	}

	return "", ""
}

func (f *ProductForm) apply(product *models.SalonProduct) {
	product.Category = f.Category
	product.Brand = strings.TrimSpace(f.Brand)
	product.Line = trimmed(f.Line)
	product.Shade = trimmed(f.Shade)
	product.Name = strings.TrimSpace(f.Name)
	product.Unit = f.Unit
	product.PackageSize = models.Bolivianos(f.PackageSize)
	product.PackageCost = models.Bolivianos(f.PackageCost)
	product.PackagePrice = models.Bolivianos(f.PackagePrice)
	product.Sellable = f.Sellable
	product.MinStock = models.Bolivianos(f.MinStock)
	product.Active = f.Active
	product.CommissionKind, product.CommissionValue = nil, numeric.Decimal{}
	if f.CommissionKind != "" {
		product.CommissionKind = &f.CommissionKind
		product.CommissionValue = models.Bolivianos(f.CommissionValue)
	}
}

// Store da de alta un producto. Lo que ya hay en el estante se escribe en
// envases y el stock nace en la unidad en que se gasta.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := form.check(); field != "" {
		return web.Invalid(field, message)
	}
	if form.Stock.Sign() < 0 {
		return web.Invalid("stock", "Lo que hay no puede ser negativo.")
	}

	product := models.SalonProduct{}
	form.apply(&product)
	product.Stock = models.Bolivianos(form.Stock.Mul(product.PackageSize))
	if form.Image != nil {
		path, err := form.Image.Store(r, storage.Use("public"), "salon/products")
		if err != nil {
			return web.Fail(err)
		}
		product.ImagePath = &path
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &product); err != nil {
			return err
		}
		if product.Stock.Sign() <= 0 {
			return nil
		}

		// Lo que ya había en el estante queda como primer renglón del historial.
		note := "Stock inicial"
		movement := models.SalonStockMovement{
			ProductID:    product.ID,
			MovementDate: models.SalonToday(ctx),
			Kind:         models.SalonStockAdjust,
			Quantity:     product.Stock,
			UnitCost:     product.UnitCost(),
			Note:         &note,
		}
		if user := models.CurrentUser(ctx); user != nil {
			movement.CreatedByID = &user.ID
		}

		return model.Create(ctx, &movement)
	})
	if err != nil {
		if product.ImagePath != nil {
			storage.Use("public").Delete(r, *product.ImagePath)
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", product.Label()+" agregado al inventario.")

	return web.RedirectRoute("salon.products.index")
}

// Update cambia los datos del producto. El stock no se toca acá: cambia con una
// entrada o con un conteo, que dejan su rastro.
func Update(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.SalonProduct](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := form.check(); field != "" {
		return web.Invalid(field, message)
	}

	replaced := product.ImagePath
	form.apply(&product)
	if form.Image != nil {
		path, err := form.Image.Store(r, storage.Use("public"), "salon/products")
		if err != nil {
			return web.Fail(err)
		}
		product.ImagePath = &path
	}
	if err := model.Save(r, &product); err != nil {
		if form.Image != nil {
			storage.Use("public").Delete(r, *product.ImagePath)
		}

		return web.Fail(err)
	}
	if form.Image != nil && replaced != nil {
		storage.Use("public").Delete(r, *replaced)
	}

	inertia.Flash(r, "toast", product.Label()+" actualizado.")

	return web.Back()
}

func trimmed(value *string) *string {
	if value == nil {
		return nil
	}
	text := strings.TrimSpace(*value)
	if text == "" {
		return nil
	}

	return &text
}
