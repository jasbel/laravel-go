// Package perfumeproducts administra el inventario de perfumería (Yanbal y
// otras marcas), incluyendo precio de catálogo, precio ofrecido, costo privado
// y precio piso para auto-aprobación de rebajas.
package perfumeproducts

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type PerfumeForm struct {
	Name              string           `json:"name"`
	Slug              string           `json:"slug"`
	CategoryID        int64            `json:"category_id"`
	Brand             string           `json:"brand"`
	Gender            *string          `json:"gender"`
	FragranceType     *string          `json:"fragrance_type"`
	Volume            string           `json:"volume"`
	Description       *string          `json:"description"`
	CatalogPrice      *numeric.Decimal `json:"catalog_price"`
	Price             numeric.Decimal  `json:"price"`
	CostPrice         *numeric.Decimal `json:"cost_price"`
	MinPrice          *numeric.Decimal `json:"min_price"`
	AutoApproveOffers bool             `json:"auto_approve_offers"`
	Stock             int64            `json:"stock"`
	Active            bool             `json:"active"`
	OnOrder           bool             `json:"on_order"`
	Images            []*web.Upload    `json:"images"`
	RemovedImages     []int64          `json:"removed_images"`
}

func (f *PerfumeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(255)).Label("el nombre"),
		rule.Field(&f.Slug, rules.MaxChars(255), rules.Slug).Label("el slug"),
		rule.Field(&f.CategoryID, rules.Required, rule.Func(func(ctx context.Context, field validation.Field) error {
			return perfumeCategoryExists(ctx, f.CategoryID, field)
		})).Label("la categoría").Invalid("Elige una categoría."),
		rule.Field(&f.Brand, rules.Required, rules.MaxChars(100)).Label("la marca"),
		rule.Field(&f.Gender, rules.OneOf(models.PerfumeGenders...)).Label("el género"),
		rule.Field(&f.FragranceType, rules.MaxChars(80)).Label("el tipo de producto"),
		rule.Field(&f.Volume, rules.Required, rules.MaxChars(40)).Label("la presentación"),
		rule.Field(&f.Description, rules.MaxChars(5000)).Label("la descripción"),
		rule.Field(&f.CatalogPrice, rules.AtLeast(0)).Label("el precio de catálogo").Invalid("Escribe un precio válido."),
		rule.Field(&f.Price, rules.Required, rules.AtLeast(1)).Label("el precio ofrecido").Invalid("Escribe un precio válido, por ejemplo 250.00."),
		rule.Field(&f.CostPrice, rules.AtLeast(0)).Label("el costo").Invalid("Escribe un costo válido."),
		rule.Field(&f.MinPrice, rules.AtLeast(0)).Label("el precio mínimo").Invalid("Escribe un precio mínimo válido."),
		rule.Field(&f.Stock, rules.Between(0, 999999)).Label("el stock").Invalid("Escribe un número entero."),
		rule.Field(&f.Images,
			rule.Message(rule.Max(6), "Puedes subir hasta :max imágenes."),
			rule.Each(rules.Image, rules.MaxKB(4096)).Label("una imagen"),
		).Label("las imágenes"),
	)
}

func perfumeCategoryExists(ctx context.Context, id int64, field validation.Field) error {
	if id <= 0 {
		return field.Fail("Elige una categoría de perfumería.")
	}

	exists, err := model.Query[models.Category]().
		Scope(models.PerfumeCategories).
		WhereEq("id", id).
		Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return field.Fail("Elige una categoría de perfumería válida.")
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	products, err := model.Query[models.Product]().
		Scope(models.Perfumes).
		Scope(models.WithGallery).
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Perfumes/Products/Index", inertia.Props{"products": products})
}

func Create(r *web.Request) *web.Response {
	return renderForm(r, nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PerfumeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := validatePricing(&form); err != nil {
		return web.Fail(err)
	}

	uploaded, err := storeImages(r, form.Images)
	if err != nil {
		return web.Fail(err)
	}

	brand := strings.TrimSpace(form.Brand)
	volume := strings.TrimSpace(form.Volume)
	product := models.Product{
		Section:           models.SectionPerfumes,
		CategoryID:        form.CategoryID,
		Name:              strings.TrimSpace(form.Name),
		Slug:              strings.TrimSpace(form.Slug),
		Brand:             &brand,
		Gender:            trimmed(form.Gender),
		FragranceType:     trimmed(form.FragranceType),
		Volume:            &volume,
		Description:       trimmed(form.Description),
		CatalogPrice:      optionalMoney(form.CatalogPrice),
		Price:             form.Price.Round(2),
		CostPrice:         optionalMoney(form.CostPrice),
		MinPrice:          optionalMoney(form.MinPrice),
		AutoApproveOffers: form.AutoApproveOffers,
		Active:            form.Active,
		OnOrder:           form.OnOrder,
		Status:            models.ProductPublished,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &product); err != nil {
			return err
		}
		if err := model.CreateManyRelated(ctx, &product, "variants", []models.ProductVariant{{
			Size:  volume,
			Stock: form.Stock,
		}}); err != nil {
			return err
		}
		if len(uploaded) > 0 {
			return model.CreateManyRelated(ctx, &product, "images", imagesOf(uploaded, 0))
		}

		return nil
	})
	if err != nil {
		removeImages(r, uploaded)

		return web.Fail(slugTaken(err))
	}

	inertia.Flash(r, "toast", fmt.Sprintf("«%s» guardado en perfumería.", product.Name))

	return web.RedirectRoute("perfumes.products.edit", "product", &product)
}

func Edit(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().
		Scope(models.Perfumes).
		Scope(models.WithGallery).
		FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	return renderForm(r, &product)
}

func Update(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().
		Scope(models.Perfumes).
		Scope(models.WithGallery).
		FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PerfumeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := validatePricing(&form); err != nil {
		return web.Fail(err)
	}

	uploaded, err := storeImages(r, form.Images)
	if err != nil {
		return web.Fail(err)
	}

	brand := strings.TrimSpace(form.Brand)
	volume := strings.TrimSpace(form.Volume)

	err = db.Transaction(r, func(ctx context.Context) error {
		product.CategoryID = form.CategoryID
		product.Name = strings.TrimSpace(form.Name)
		if form.Slug != "" {
			product.Slug = strings.TrimSpace(form.Slug)
		}
		product.Brand = &brand
		product.Gender = trimmed(form.Gender)
		product.FragranceType = trimmed(form.FragranceType)
		product.Volume = &volume
		product.Description = trimmed(form.Description)
		product.CatalogPrice = optionalMoney(form.CatalogPrice)
		product.Price = form.Price.Round(2)
		product.CostPrice = optionalMoney(form.CostPrice)
		product.MinPrice = optionalMoney(form.MinPrice)
		product.AutoApproveOffers = form.AutoApproveOffers
		product.Active = form.Active
		product.OnOrder = form.OnOrder
		product.Status = models.ProductPublished

		if err := model.Save(ctx, &product); err != nil {
			return err
		}

		if len(product.Variants) > 0 {
			variant := &product.Variants[0]
			variant.Size = volume
			variant.Stock = form.Stock
			if err := model.Save(ctx, variant); err != nil {
				return err
			}
		} else {
			if err := model.CreateManyRelated(ctx, &product, "variants", []models.ProductVariant{{
				Size:  volume,
				Stock: form.Stock,
			}}); err != nil {
				return err
			}
		}

		return syncImages(ctx, &product, form.RemovedImages, uploaded)
	})
	if err != nil {
		removeImages(r, uploaded)

		return web.Fail(slugTaken(err))
	}

	inertia.Flash(r, "toast", "Perfume actualizado.")

	return web.RedirectRoute("perfumes.products.edit", "product", &product)
}

func Destroy(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().
		Scope(models.Perfumes).
		With("images").
		FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}
	for _, image := range product.Images {
		storage.Use("public").Delete(r, image.Path)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("«%s» fue eliminado.", product.Name))

	return web.RedirectRoute("perfumes.products.index")
}

func renderForm(r *web.Request, product *models.Product) *web.Response {
	categories, err := model.Query[models.Category]().
		Scope(models.PerfumeCategories).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"categories":     categories,
		"brands":         models.PerfumeBrands,
		"genders":        models.PerfumeGenders,
		"fragranceTypes": models.PerfumeFragranceTypes,
	}
	if product != nil {
		props["product"] = product
	}

	return inertia.Render("Perfumes/Products/Form", props)
}

func validatePricing(form *PerfumeForm) error {
	if form.MinPrice != nil && form.MinPrice.Sign() > 0 && form.MinPrice.Cmp(form.Price) > 0 {
		return rules.Fail("min_price", "El precio mínimo no puede ser mayor al precio ofrecido.")
	}
	if form.AutoApproveOffers && (form.MinPrice == nil || form.MinPrice.Sign() <= 0) {
		return rules.Fail("min_price", "Define un precio mínimo para poder auto-aprobar rebajas.")
	}

	return nil
}

func optionalMoney(value *numeric.Decimal) *numeric.Decimal {
	if value == nil || value.Sign() <= 0 {
		return nil
	}
	rounded := value.Round(2)

	return &rounded
}

func trimmed(value *string) *string {
	if value == nil {
		return nil
	}
	if clean := strings.TrimSpace(*value); clean != "" {
		return &clean
	}

	return nil
}

func imagesOf(paths []string, from int64) []models.ProductImage {
	images := make([]models.ProductImage, len(paths))
	for i, path := range paths {
		images[i] = models.ProductImage{Path: path, Position: from + int64(i)}
	}

	return images
}

func syncImages(ctx context.Context, product *models.Product, removed []int64, uploaded []string) error {
	gone := map[int64]bool{}
	for _, id := range removed {
		gone[id] = true
	}

	remaining := product.Images[:0]
	for _, image := range product.Images {
		if gone[image.ID] {
			if err := model.Delete(ctx, &image); err != nil {
				return err
			}
			storage.Use("public").Delete(ctx, image.Path)
			continue
		}
		if image.Position != int64(len(remaining)) {
			image.Position = int64(len(remaining))
			if err := model.Save(ctx, &image); err != nil {
				return err
			}
		}
		remaining = append(remaining, image)
	}
	product.Images = remaining

	if len(uploaded) == 0 {
		return nil
	}

	return model.CreateManyRelated(ctx, product, "images", imagesOf(uploaded, int64(len(remaining))))
}

func storeImages(r *web.Request, uploads []*web.Upload) ([]string, error) {
	paths := make([]string, 0, len(uploads))
	for _, upload := range uploads {
		path, err := upload.Store(r, storage.Use("public"), "products")
		if err != nil {
			removeImages(r, paths)

			return nil, err
		}
		paths = append(paths, path)
	}

	return paths, nil
}

func removeImages(r *web.Request, paths []string) {
	for _, path := range paths {
		storage.Use("public").Delete(r, path)
	}
}

func slugTaken(err error) error {
	if db.IsUniqueViolation(err) {
		return rules.Fail("slug", "Ese slug ya lo usa otro producto.")
	}

	return err
}
