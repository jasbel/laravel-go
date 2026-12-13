package products

import (
	"context"
	"fmt"
	"net/http"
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

type VariantInput struct {
	ID    int64  `json:"id"`
	Size  string `json:"size"`
	Stock int64  `json:"stock"`
}

func (v *VariantInput) Rules() validation.Rules {
	return validation.For(v,
		rule.Field(&v.Size, rules.Required, rules.MaxChars(20)).Label("la talla"),
		rule.Field(&v.Stock, rules.Required, rules.Between(0, 999999)).Label("el stock").Invalid("Escribe un número entero."),
	)
}

type ProductForm struct {
	Name          string          `json:"name"`
	Slug          string          `json:"slug"`
	CategoryID    int64           `json:"category_id"`
	Description   *string         `json:"description"`
	Price         numeric.Decimal `json:"price"`
	DozenPrice    numeric.Decimal `json:"dozen_price"`
	Active        bool            `json:"active"`
	OnOrder       bool            `json:"on_order"`
	Variants      []VariantInput  `json:"variants"`
	Images        []*web.Upload   `json:"images"`
	RemovedImages []int64         `json:"removed_images"`
}

func (f *ProductForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(255)).Label("el nombre"),
		rule.Field(&f.Slug, rules.MaxChars(255), rules.Slug).Label("el slug"),
		rule.Field(&f.CategoryID, rules.Required, rule.Message(model.Exists[models.Category](), "Elige una categoría.")).Label("la categoría").Invalid("Elige una categoría."),
		rule.Field(&f.Description, rules.MaxChars(5000)).Label("la descripción"),
		rule.Field(&f.Price, rules.Required, rules.AtLeast(1)).Label("el precio").Invalid("Escribe un precio válido, por ejemplo 149.90."),
		rule.Field(&f.DozenPrice, rules.AtLeast(0)).Label("el precio por docena").Invalid("Escribe un precio válido, por ejemplo 500.00."),
		rule.Field(&f.Variants, rules.Required, rule.Message(rule.Max(20), "Un producto puede tener hasta :max tallas.")).Label("las tallas"),
		rule.Field(&f.Images,
			rule.Message(rule.Max(6), "Puedes subir hasta :max imágenes."),
			rule.Each(rules.Image, rules.MaxKB(4096)).Label("una imagen"),
		).Label("las imágenes"),
	)
}

func Index(r *web.Request) *web.Response {
	products, err := model.Query[models.Product]().Scope(models.Apparel).Scope(models.WithGallery).Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Index", inertia.Props{"products": products})
}

func Create(r *web.Request) *web.Response {
	return renderForm(r, nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Images) == 0 {
		return web.Invalid("images", "Sube al menos una imagen del producto.")
	}
	if invalid := repeatedSizes(form.Variants); invalid != nil {
		return web.InvalidErrors(*invalid)
	}

	uploaded, err := storeImages(r, form.Images)
	if err != nil {
		return web.Fail(err)
	}

	product := models.Product{
		Section:     models.SectionApparel,
		CategoryID:  form.CategoryID,
		Name:        form.Name,
		Slug:        form.Slug,
		Description: form.Description,
		Price:       form.Price.Round(2),
		DozenPrice:  form.DozenPrice.Round(2),
		Active:      form.Active,
		OnOrder:     form.OnOrder,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &product); err != nil {
			return err
		}
		if err := model.CreateManyRelated(ctx, &product, "variants", variantsOf(form.Variants)); err != nil {
			return err
		}

		return model.CreateManyRelated(ctx, &product, "images", imagesOf(uploaded, 0))
	})
	if err != nil {
		removeImages(r, uploaded)

		return web.Fail(slugTaken(err))
	}

	inertia.Flash(r, "toast", "Producto creado.")

	return web.RedirectRoute("products.edit", "product", &product)
}

func Edit(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().Scope(models.Apparel).Scope(models.WithGallery).FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	return renderForm(r, &product)
}

func Update(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().Scope(models.Apparel).Scope(models.WithGallery).FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := repeatedSizes(form.Variants); invalid != nil {
		return web.InvalidErrors(*invalid)
	}

	uploaded, err := storeImages(r, form.Images)
	if err != nil {
		return web.Fail(err)
	}

	wasDraft := product.IsDraft()
	placeholderSlug := wasDraft && strings.HasPrefix(product.Slug, "borrador") && (form.Slug == "" || form.Slug == product.Slug)

	err = db.Transaction(r, func(ctx context.Context) error {
		product.CategoryID = form.CategoryID
		product.Name = form.Name
		product.Description = form.Description
		product.Price = form.Price.Round(2)
		product.DozenPrice = form.DozenPrice.Round(2)
		product.Active = form.Active
		product.OnOrder = form.OnOrder
		if form.Active {
			product.Status = models.ProductPublished
		}
		if form.Slug != "" {
			product.Slug = form.Slug
		}
		if wasDraft && placeholderSlug {
			// A draft that was never named still carries the slug of the word
			// "Borrador": now that it has a name, it takes the name's slug.
			slug, err := models.ProductSlug(ctx, product.Name)
			if err != nil {
				return err
			}
			product.Slug = slug
		}
		if err := model.Save(ctx, &product); err != nil {
			return err
		}

		if err := syncVariants(ctx, &product, form.Variants); err != nil {
			return err
		}

		return syncImages(ctx, &product, form.RemovedImages, uploaded)
	})
	if err != nil {
		removeImages(r, uploaded)

		return web.Fail(slugTaken(err))
	}

	inertia.Flash(r, "toast", "Producto actualizado.")

	return web.RedirectRoute("products.edit", "product", &product)
}

func Destroy(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().Scope(models.Apparel).With("images").FromRoute(r, "product")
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

	return web.RedirectRoute("products.index")
}

func renderForm(r *web.Request, product *models.Product) *web.Response {
	categories, err := model.Query[models.Category]().Scope(models.ApparelCategories).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{"categories": categories, "sizeGroups": models.SizeGroups}
	if product != nil {
		props["product"] = product
	}

	return inertia.Render("Products/Form", props)
}

func repeatedSizes(inputs []VariantInput) *validation.Errors {
	seen := map[string]bool{}
	var invalid validation.Errors

	for i, input := range inputs {
		if seen[input.Size] {
			invalid.Add(fmt.Sprintf("variants.%d.size", i), "Esta talla ya está en la lista.")
		}
		seen[input.Size] = true
	}

	if len(invalid) > 0 {
		return &invalid
	}

	return nil
}

func variantsOf(inputs []VariantInput) []models.ProductVariant {
	variants := make([]models.ProductVariant, len(inputs))
	for i, input := range inputs {
		variants[i] = models.ProductVariant{Size: input.Size, Stock: input.Stock}
	}

	return variants
}

func imagesOf(paths []string, from int64) []models.ProductImage {
	images := make([]models.ProductImage, len(paths))
	for i, path := range paths {
		images[i] = models.ProductImage{Path: path, Position: from + int64(i)}
	}

	return images
}

// syncVariants updates the variants the form kept, adds the new ones, and deletes the rest.
func syncVariants(ctx context.Context, product *models.Product, inputs []VariantInput) error {
	kept := map[int64]bool{}
	var added []models.ProductVariant

	for _, input := range inputs {
		if input.ID == 0 {
			added = append(added, models.ProductVariant{Size: input.Size, Stock: input.Stock})

			continue
		}

		i := indexOfVariant(product.Variants, input.ID)
		if i == -1 {
			return web.Errorf(http.StatusConflict, "Las tallas cambiaron desde que abriste el formulario. Vuelve a cargarlo.")
		}

		product.Variants[i].Size = input.Size
		product.Variants[i].Stock = input.Stock
		if err := model.Save(ctx, &product.Variants[i]); err != nil {
			return err
		}
		kept[input.ID] = true
	}

	remaining := product.Variants[:0]
	for _, variant := range product.Variants {
		if kept[variant.ID] {
			remaining = append(remaining, variant)

			continue
		}
		if err := model.Delete(ctx, &variant); err != nil {
			return err
		}
	}
	product.Variants = remaining

	return model.CreateManyRelated(ctx, product, "variants", added)
}

// syncImages deletes the images the form removed and appends the new uploads after the rest.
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

	return model.CreateManyRelated(ctx, product, "images", imagesOf(uploaded, int64(len(remaining))))
}

func indexOfVariant(variants []models.ProductVariant, id int64) int {
	for i := range variants {
		if variants[i].ID == id {
			return i
		}
	}

	return -1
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
