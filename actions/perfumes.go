package actions

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// OfferRequest es la propuesta de rebaja que un cliente envía desde la vitrina
// de perfumería para un producto y cantidad concretos.
type OfferRequest struct {
	ProductID     int64
	VariantID     *int64
	Quantity      int64
	ProposedTotal numeric.Decimal
	CustomerName  string
	CustomerPhone string
	UserID        *int64
	Note          *string
}

// SellerOfferItem es un perfume y cantidad que la vendedora incluye en un
// acuerdo directo de precio para compartir por WhatsApp.
type SellerOfferItem struct {
	ProductID       int64
	VariantID       *int64
	Quantity        int64
	AgreedUnitPrice *numeric.Decimal
}

type SellerOffer struct {
	Items         []SellerOfferItem
	AgreedTotal   *numeric.Decimal
	CustomerName  *string
	CustomerPhone *string
	SellerNote    *string
	ExpiresHours  int64
}

// RequestOffer registra la propuesta de precio de un cliente desde la web. Si
// el producto permite auto-aprobación y la oferta alcanza o supera su precio
// mínimo, el acuerdo queda aprobado al instante con enlace y código listos.
func RequestOffer(ctx context.Context, input OfferRequest) (models.PriceAgreement, error) {
	product, err := model.Query[models.Product]().
		Scope(models.Perfumes).
		Scope(models.OnSale).
		Scope(models.WithGallery).
		Find(ctx, input.ProductID)
	if db.IsNotFound(err) {
		return models.PriceAgreement{}, rules.Fail("product_id", "Ese perfume ya no está disponible.")
	}
	if err != nil {
		return models.PriceAgreement{}, err
	}

	variant := resolvePerfumeVariant(&product, input.VariantID)
	if variant == nil {
		return models.PriceAgreement{}, rules.Fail("variant_id", "Esa presentación no está disponible.")
	}
	if !product.OnOrder && variant.Stock < input.Quantity {
		return models.PriceAgreement{}, rules.Fail("quantity", fmt.Sprintf("Solo quedan %d unidades disponibles de %s.", variant.Stock, product.Name))
	}

	regularTotal := models.Bolivianos(product.Price.Mul(numeric.FromInt(input.Quantity)))
	proposed := models.Bolivianos(input.ProposedTotal)
	if proposed.Sign() <= 0 {
		return models.PriceAgreement{}, rules.Fail("proposed_total", "Escribe el precio que propones.")
	}
	if proposed.Cmp(regularTotal) >= 0 {
		return models.PriceAgreement{}, rules.Fail("proposed_total", fmt.Sprintf("Tu propuesta debe ser menor al precio actual (Bs %s).", regularTotal))
	}

	phone := models.NormalizePhone(input.CustomerPhone)
	duplicate, err := hasOpenOfferForProduct(ctx, phone, product.ID)
	if err != nil {
		return models.PriceAgreement{}, err
	}
	if duplicate {
		return models.PriceAgreement{}, rules.Fail("proposed_total", "Ya tienes una propuesta pendiente para este perfume. Espera la respuesta o escríbenos por WhatsApp.")
	}

	settings, err := models.LoadPerfumeSettings(ctx)
	if err != nil {
		return models.PriceAgreement{}, err
	}

	now := date.Now(ctx)
	proposedUnit := proposed.Div(numeric.FromInt(input.Quantity), 2)
	autoApprove := product.AutoApproveOffers && product.MinPrice != nil && product.MinPrice.Sign() > 0 && proposedUnit.Cmp(*product.MinPrice) >= 0

	var costTotal *numeric.Decimal
	if product.CostPrice != nil {
		c := models.Bolivianos(product.CostPrice.Mul(numeric.FromInt(input.Quantity)))
		costTotal = &c
	}

	name := strings.TrimSpace(input.CustomerName)
	token := models.NewAgreementToken()
	code, err := uniqueAgreementCode(ctx)
	if err != nil {
		return models.PriceAgreement{}, err
	}

	agreement := models.PriceAgreement{
		Code:          code,
		Token:         &token,
		Section:       models.SectionPerfumes,
		Source:        models.SourceCustomerRequest,
		Status:        models.AgreementPending,
		AutoApproved:  autoApprove,
		UserID:        input.UserID,
		CustomerName:  &name,
		CustomerPhone: &phone,
		OriginalTotal: regularTotal,
		ProposedTotal: &proposed,
		CostTotal:     costTotal,
		CustomerNote:  trimOptional(input.Note),
	}

	agreedUnit := proposedUnit
	if autoApprove {
		agreement.Status = models.AgreementApproved
		agreement.AgreedTotal = &proposed
		agreement.ReviewedAt = &now
		exp := now.Add(settings.AgreementDuration())
		agreement.ExpiresAt = &exp
	}

	item := models.PriceAgreementItem{
		ProductID:        product.ID,
		VariantID:        &variant.ID,
		ProductName:      product.Name,
		Presentation:     variant.Size,
		Quantity:         input.Quantity,
		RegularUnitPrice: models.Bolivianos(product.Price),
		AgreedUnitPrice:  models.Bolivianos(agreedUnit),
		CostUnitPrice:    product.CostPrice,
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &agreement); err != nil {
			return err
		}

		return model.CreateManyRelated(ctx, &agreement, "items", []models.PriceAgreementItem{item})
	})
	if err != nil {
		return models.PriceAgreement{}, err
	}

	agreement.Items = []models.PriceAgreementItem{item}

	return agreement, nil
}

// CreateSellerAgreement genera un enlace y código de precio acordado desde el
// backoffice de perfumería (pensado para negociaciones directas por WhatsApp).
func CreateSellerAgreement(ctx context.Context, seller *models.User, input SellerOffer) (models.PriceAgreement, error) {
	if len(input.Items) == 0 {
		return models.PriceAgreement{}, rules.Fail("items", "Agrega al menos un perfume al acuerdo.")
	}

	settings, err := models.LoadPerfumeSettings(ctx)
	if err != nil {
		return models.PriceAgreement{}, err
	}

	items := make([]models.PriceAgreementItem, 0, len(input.Items))
	originalTotal := numeric.Decimal{}
	costSum := numeric.Decimal{}
	hasAnyCost := false
	explicitTotal := numeric.Decimal{}
	allHaveUnit := true

	for i, line := range input.Items {
		if line.Quantity <= 0 {
			return models.PriceAgreement{}, rules.Fail(fmt.Sprintf("items.%d.quantity", i), "La cantidad debe ser al menos 1.")
		}

		product, err := model.Query[models.Product]().
			Scope(models.Perfumes).
			Scope(models.WithGallery).
			Find(ctx, line.ProductID)
		if db.IsNotFound(err) {
			return models.PriceAgreement{}, rules.Fail(fmt.Sprintf("items.%d.product_id", i), "Ese perfume no existe.")
		}
		if err != nil {
			return models.PriceAgreement{}, err
		}

		variant := resolvePerfumeVariant(&product, line.VariantID)
		if variant == nil {
			return models.PriceAgreement{}, rules.Fail(fmt.Sprintf("items.%d.product_id", i), fmt.Sprintf("%s no tiene presentación cargada.", product.Name))
		}

		regUnit := models.Bolivianos(product.Price)
		originalTotal = originalTotal.Add(regUnit.Mul(numeric.FromInt(line.Quantity)))

		if product.CostPrice != nil {
			hasAnyCost = true
			costSum = costSum.Add(product.CostPrice.Mul(numeric.FromInt(line.Quantity)))
		}

		agreedUnit := regUnit
		if line.AgreedUnitPrice != nil && line.AgreedUnitPrice.Sign() > 0 {
			agreedUnit = models.Bolivianos(*line.AgreedUnitPrice)
			explicitTotal = explicitTotal.Add(agreedUnit.Mul(numeric.FromInt(line.Quantity)))
		} else {
			allHaveUnit = false
		}

		items = append(items, models.PriceAgreementItem{
			ProductID:        product.ID,
			VariantID:        &variant.ID,
			ProductName:      product.Name,
			Presentation:     variant.Size,
			Quantity:         line.Quantity,
			RegularUnitPrice: regUnit,
			AgreedUnitPrice:  agreedUnit,
			CostUnitPrice:    product.CostPrice,
		})
	}

	originalTotal = models.Bolivianos(originalTotal)
	var finalTotal numeric.Decimal
	if input.AgreedTotal != nil && input.AgreedTotal.Sign() > 0 {
		finalTotal = models.Bolivianos(*input.AgreedTotal)
		distributeAgreedTotal(items, finalTotal)
	} else if allHaveUnit && explicitTotal.Sign() > 0 {
		finalTotal = models.Bolivianos(explicitTotal)
	} else {
		return models.PriceAgreement{}, rules.Fail("agreed_total", "Escribe el precio acordado.")
	}

	if finalTotal.Sign() <= 0 {
		return models.PriceAgreement{}, rules.Fail("agreed_total", "El precio acordado debe ser mayor a cero.")
	}

	now := date.Now(ctx)
	duration := settings.AgreementDuration()
	if input.ExpiresHours > 0 {
		duration = time.Duration(input.ExpiresHours) * time.Hour
	}
	expiresAt := now.Add(duration)

	var costTotal *numeric.Decimal
	if hasAnyCost {
		c := models.Bolivianos(costSum)
		costTotal = &c
	}

	var phone *string
	if clean := trimOptional(input.CustomerPhone); clean != nil {
		norm := models.NormalizePhone(*clean)
		if norm != "" {
			phone = &norm
		}
	}

	code, err := uniqueAgreementCode(ctx)
	if err != nil {
		return models.PriceAgreement{}, err
	}
	token := models.NewAgreementToken()

	agreement := models.PriceAgreement{
		Code:          code,
		Token:         &token,
		Section:       models.SectionPerfumes,
		Source:        models.SourceSellerOffer,
		Status:        models.AgreementApproved,
		CustomerName:  trimOptional(input.CustomerName),
		CustomerPhone: phone,
		OriginalTotal: originalTotal,
		AgreedTotal:   &finalTotal,
		CostTotal:     costTotal,
		SellerNote:    trimOptional(input.SellerNote),
		ReviewedByID:  &seller.ID,
		ReviewedAt:    &now,
		ExpiresAt:     &expiresAt,
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &agreement); err != nil {
			return err
		}

		return model.CreateManyRelated(ctx, &agreement, "items", items)
	})
	if err != nil {
		return models.PriceAgreement{}, err
	}

	agreement.Items = items

	return agreement, nil
}

// ApproveAgreement aprueba una solicitud pendiente al precio propuesto por el
// cliente, o la contraoferta con otro precio acordado por la vendedora.
func ApproveAgreement(ctx context.Context, agreement *models.PriceAgreement, seller *models.User, agreedTotal *numeric.Decimal, note *string, expiresHours int64) error {
	if agreement.Status != models.AgreementPending {
		return web.Errorf(http.StatusConflict, "El acuerdo %s ya fue resuelto.", agreement.Code)
	}

	items, err := model.Related[models.PriceAgreementItem](agreement, "items").Get(ctx)
	if err != nil {
		return err
	}

	settings, err := models.LoadPerfumeSettings(ctx)
	if err != nil {
		return err
	}

	target := agreement.OriginalTotal
	if agreedTotal != nil && agreedTotal.Sign() > 0 {
		target = models.Bolivianos(*agreedTotal)
	} else if agreement.ProposedTotal != nil && agreement.ProposedTotal.Sign() > 0 {
		target = models.Bolivianos(*agreement.ProposedTotal)
	}
	if target.Sign() <= 0 {
		return rules.Fail("agreed_total", "Escribe un precio válido para aprobar el acuerdo.")
	}

	status := models.AgreementApproved
	if agreement.ProposedTotal != nil && !target.Equal(models.Bolivianos(*agreement.ProposedTotal)) {
		status = models.AgreementCountered
	}

	distributeAgreedTotal(items, target)

	now := date.Now(ctx)
	duration := settings.AgreementDuration()
	if expiresHours > 0 {
		duration = time.Duration(expiresHours) * time.Hour
	}
	expiresAt := now.Add(duration)
	if agreement.Token == nil || *agreement.Token == "" {
		token := models.NewAgreementToken()
		agreement.Token = &token
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		agreement.Status = status
		agreement.AgreedTotal = &target
		agreement.SellerNote = trimOptional(note)
		agreement.ReviewedByID = &seller.ID
		agreement.ReviewedAt = &now
		agreement.ExpiresAt = &expiresAt
		if err := model.Save(ctx, agreement); err != nil {
			return err
		}

		for i := range items {
			if err := model.Save(ctx, &items[i]); err != nil {
				return err
			}
		}

		return nil
	})
}

func RejectAgreement(ctx context.Context, agreement *models.PriceAgreement, seller *models.User, reason *string) error {
	if agreement.Status != models.AgreementPending {
		return web.Errorf(http.StatusConflict, "El acuerdo %s ya fue resuelto.", agreement.Code)
	}

	now := date.Now(ctx)
	agreement.Status = models.AgreementRejected
	agreement.SellerNote = trimOptional(reason)
	agreement.ReviewedByID = &seller.ID
	agreement.ReviewedAt = &now

	return model.Save(ctx, agreement)
}

func CancelAgreement(ctx context.Context, agreement *models.PriceAgreement, seller *models.User) error {
	if agreement.Status == models.AgreementRedeemed {
		return web.Errorf(http.StatusConflict, "El acuerdo %s ya fue usado en un pedido.", agreement.Code)
	}
	if agreement.Status == models.AgreementCancelled || agreement.Status == models.AgreementRejected {
		return web.Errorf(http.StatusConflict, "El acuerdo %s ya no está activo.", agreement.Code)
	}

	now := date.Now(ctx)
	agreement.Status = models.AgreementCancelled
	agreement.Token = nil
	agreement.ReviewedByID = &seller.ID
	agreement.ReviewedAt = &now

	return model.Save(ctx, agreement)
}

// ExpireAgreements vence los acuerdos aprobados o contraofertados cuya fecha
// límite ya pasó.
func ExpireAgreements(ctx context.Context) error {
	now := date.Now(ctx)
	_, err := model.Query[models.PriceAgreement]().
		WhereIn("status", []models.AgreementStatus{models.AgreementApproved, models.AgreementCountered}).
		WhereNotNull("expires_at").
		WhereLt("expires_at", now).
		Update(ctx, db.Values{
			"status": models.AgreementExpired,
			"token":  nil,
		})

	return err
}

// FindAgreementByKey busca un acuerdo por su token secreto del enlace o por su
// código corto (ej. AC-7K4M9P).
func FindAgreementByKey(ctx context.Context, rawKey string) (*models.PriceAgreement, error) {
	key := strings.TrimSpace(rawKey)
	if key == "" {
		return nil, nil
	}

	upper := strings.ToUpper(key)
	found, err := model.Query[models.PriceAgreement]().
		WithQuery("items.product.images", models.ImagesInOrder).
		With("items.product.category").
		WhereGroup(func(q *model.Builder[models.PriceAgreement]) *model.Builder[models.PriceAgreement] {
			return q.WhereEq("token", key).OrWhereEq("code", upper)
		}).
		Limit(1).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, nil
	}

	agreement := found[0]
	now := date.Now(ctx)
	if (agreement.Status == models.AgreementApproved || agreement.Status == models.AgreementCountered) && agreement.IsExpiredAt(now) {
		agreement.Status = models.AgreementExpired
		agreement.Token = nil
		_ = model.Save(ctx, &agreement)
	}

	return &agreement, nil
}

type PerfumeCheckout struct {
	Customer      Customer
	Lines         []Line
	AgreementKey  *string
	PaymentMode   models.PaymentMode
}

// PlacePerfumeOrder registra un pedido exclusivo de perfumería: exige entrega
// personal en las ciudades habilitadas (Cochabamba por ahora), aplica el
// acuerdo de rebaja si existe (de uso único) y soporta pago contra entrega.
func PlacePerfumeOrder(ctx context.Context, input PerfumeCheckout) (models.Order, string, error) {
	settings, err := models.LoadPerfumeSettings(ctx)
	if err != nil {
		return models.Order{}, "", err
	}

	city := ""
	if input.Customer.City != nil {
		city = strings.TrimSpace(*input.Customer.City)
	}
	if !settings.AllowsCity(city) {
		return models.Order{}, "", rules.Fail("customer.city", fmt.Sprintf("Por el momento la entrega personal de perfumes solo está disponible en %s.", strings.Join(settings.AllowedCities, ", ")))
	}

	mode := input.PaymentMode
	if mode == "" {
		mode = models.PaymentModePrepaid
	}
	if mode != models.PaymentModePrepaid && mode != models.PaymentModeOnDelivery {
		return models.Order{}, "", rules.Fail("payment_mode", "Elige una forma de pago válida.")
	}
	if mode == models.PaymentModeOnDelivery && !settings.AllowOnDelivery {
		return models.Order{}, "", rules.Fail("payment_mode", "El pago contra entrega no está habilitado por el momento.")
	}

	if err := validatePerfumeDelivery(ctx, settings, city, input.Customer.DeliveryOptionID); err != nil {
		return models.Order{}, "", err
	}

	token, tokenHash := models.NewToken()
	phone := models.NormalizePhone(input.Customer.Phone)
	now := date.Now(ctx)

	order := models.Order{
		Section:              models.SectionPerfumes,
		Status:               models.OrderPending,
		Kind:                 models.OrderStore,
		PaymentMode:          mode,
		UserID:               input.Customer.UserID,
		CustomerName:         input.Customer.Name,
		CustomerEmail:        input.Customer.Email,
		CustomerPhone:        &phone,
		CustomerCI:           input.Customer.CI,
		CustomerCity:         &city,
		DeliveryOptionID:     input.Customer.DeliveryOptionID,
		DeliveryOptionName:   input.Customer.DeliveryOptionName,
		DeliveryOptionDetail: input.Customer.DeliveryOptionDetail,
		DeliveryNote:         input.Customer.DeliveryNote,
		Currency:             "BOB",
		TokenHash:            tokenHash,
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		var agreement *models.PriceAgreement
		if input.AgreementKey != nil && strings.TrimSpace(*input.AgreementKey) != "" {
			loaded, err := FindAgreementByKey(ctx, *input.AgreementKey)
			if err != nil {
				return err
			}
			if loaded == nil {
				return rules.Fail("agreement", "Ese código o enlace de rebaja no existe.")
			}
			if !loaded.IsRedeemable(now) {
				if loaded.Status == models.AgreementRedeemed {
					return rules.Fail("agreement", "Ese acuerdo de rebaja ya fue utilizado en otro pedido.")
				}
				if loaded.Status == models.AgreementExpired || loaded.IsExpiredAt(now) {
					return rules.Fail("agreement", "Ese acuerdo de rebaja ya venció. Pide uno nuevo por WhatsApp.")
				}

				return rules.Fail("agreement", "Ese acuerdo todavía no está aprobado para usarse.")
			}
			agreement = loaded
		}

		var (
			items []models.OrderItem
			err   error
		)
		if agreement != nil && len(input.Lines) == 0 {
			items, err = reserveFromAgreement(ctx, agreement)
		} else if agreement != nil {
			items, err = reservePerfumeLinesWithAgreement(ctx, input.Lines, agreement)
		} else {
			items, err = reservePerfumeLines(ctx, input.Lines)
		}
		if err != nil {
			return err
		}

		regularSum := numeric.Decimal{}
		for _, item := range items {
			order.Total = order.Total.Add(item.Subtotal)
			if item.OriginalUnitPrice != nil {
				regularSum = regularSum.Add(item.OriginalUnitPrice.Mul(numeric.FromInt(item.Quantity)))
			} else {
				regularSum = regularSum.Add(item.Subtotal)
			}
		}
		order.Total = models.Bolivianos(order.Total)
		regularSum = models.Bolivianos(regularSum)

		if agreement != nil {
			order.PriceAgreementID = &agreement.ID
			order.OriginalTotal = &regularSum
			discount := regularSum.Sub(order.Total)
			if discount.Sign() > 0 {
				order.DiscountAmount = models.Bolivianos(discount)
			}
			order.AgreementNote = agreement.SellerNote
		}

		if err := model.Create(ctx, &order); err != nil {
			return err
		}
		if err := model.CreateManyRelated(ctx, &order, "items", items); err != nil {
			return err
		}

		if agreement != nil {
			// Bloqueo atómico de uso único: solo marca canjeado si sigue aprobado/contraofertable.
			updated, err := model.Query[models.PriceAgreement]().
				WhereEq("id", agreement.ID).
				WhereIn("status", []models.AgreementStatus{models.AgreementApproved, models.AgreementCountered}).
				WhereNull("redeemed_order_id").
				Update(ctx, db.Values{
					"status":            models.AgreementRedeemed,
					"redeemed_order_id": order.ID,
					"redeemed_at":       now,
					"token":             nil,
				})
			if err != nil {
				return err
			}
			if updated == 0 {
				return rules.Fail("agreement", "Ese acuerdo de rebaja ya fue utilizado.")
			}
		}

		return nil
	})
	if err != nil {
		return models.Order{}, "", err
	}

	notifyOrderPlaced(ctx, &order, token)
	notifyOrderReceived(ctx, &order)

	return order, token, nil
}

// SettleOnDelivery cobra el saldo pendiente en persona y marca el pedido como
// entregado en una sola operación (ideal para entregas personales en Cochabamba).
func SettleOnDelivery(ctx context.Context, order *models.Order, staff *models.User, methodID *int64, note *string) error {
	if order.Status == models.OrderCancelled {
		return web.Errorf(http.StatusConflict, "El pedido %s está cancelado.", order.Code())
	}

	if order.HasDebt() {
		noteText := trimOptional(note)
		if noteText == nil {
			fallback := "Cobrado en entrega personal"
			noteText = &fallback
		}
		if _, err := RecordPayment(ctx, order, order.Balance(), methodID, noteText, staff); err != nil {
			return err
		}
		if err := model.Refresh(ctx, order); err != nil {
			return err
		}
	}

	if !order.IsDelivered() {
		return MarkDelivered(ctx, order)
	}

	return nil
}

// ApplyOrderDiscount ajusta el total de un pedido de perfumería pendiente tras
// un acuerdo directo con el cliente, dejando rastro en price_agreements.
func ApplyOrderDiscount(ctx context.Context, order *models.Order, seller *models.User, newTotal numeric.Decimal, note *string) error {
	if order.Status == models.OrderCancelled {
		return web.Errorf(http.StatusConflict, "No puedes rebajar un pedido cancelado.")
	}
	if !order.HasDebt() {
		return web.Errorf(http.StatusConflict, "El pedido %s ya está pagado completo.", order.Code())
	}

	target := models.Bolivianos(newTotal)
	if target.Sign() <= 0 {
		return rules.Fail("new_total", "Escribe un total válido mayor a cero.")
	}
	if target.Cmp(order.PaidAmount) < 0 {
		return rules.Fail("new_total", fmt.Sprintf("El total no puede ser menor a lo ya abonado (Bs %s).", models.Bolivianos(order.PaidAmount)))
	}
	if target.Cmp(order.Total) >= 0 {
		return rules.Fail("new_total", fmt.Sprintf("El nuevo total debe ser menor al actual (Bs %s).", models.Bolivianos(order.Total)))
	}

	baseTotal := models.Bolivianos(order.Total)
	if order.OriginalTotal != nil && order.OriginalTotal.Sign() > 0 {
		baseTotal = models.Bolivianos(*order.OriginalTotal)
	}

	discount := models.Bolivianos(baseTotal.Sub(target))
	now := date.Now(ctx)
	code, err := uniqueAgreementCode(ctx)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		agreement := models.PriceAgreement{
			Code:            code,
			Section:         models.SectionPerfumes,
			Source:          models.SourceOrderAdjustment,
			Status:          models.AgreementRedeemed,
			UserID:          order.UserID,
			CustomerName:    &order.CustomerName,
			CustomerPhone:   order.CustomerPhone,
			OriginalTotal:   baseTotal,
			AgreedTotal:     &target,
			SellerNote:      trimOptional(note),
			ReviewedByID:    &seller.ID,
			ReviewedAt:      &now,
			RedeemedOrderID: &order.ID,
			RedeemedAt:      &now,
		}
		if err := model.Create(ctx, &agreement); err != nil {
			return err
		}

		order.PriceAgreementID = &agreement.ID
		order.OriginalTotal = &baseTotal
		order.DiscountAmount = discount
		order.AgreementNote = trimOptional(note)
		order.Total = target
		if order.IsSettled() {
			order.Status = models.OrderPaid
			order.PaidAt = &now
		}

		return model.Save(ctx, order)
	})
}

func validatePerfumeDelivery(ctx context.Context, settings models.PerfumeSettings, city string, optionID *int64) error {
	available, err := models.PerfumeDeliveryOptions(ctx, settings.AllowedCities)
	if err != nil {
		return err
	}

	var forCity []models.DeliveryOption
	for _, option := range available {
		if option.City != nil && *option.City == city {
			forCity = append(forCity, option)
		}
	}

	if optionID == nil {
		if len(forCity) > 0 {
			return rules.Fail("delivery_option_id", "Debes elegir un punto o modalidad de entrega personal.")
		}

		return nil
	}

	for _, option := range forCity {
		if option.ID == *optionID {
			return nil
		}
	}

	return rules.Fail("delivery_option_id", "Esa opción de entrega no está disponible para entrega personal en "+city+".")
}

func reservePerfumeLines(ctx context.Context, lines []Line) ([]models.OrderItem, error) {
	items := []models.OrderItem{}
	firstOf := map[int64]int{}
	var invalid validation.Errors

	for i, line := range lines {
		field := fmt.Sprintf("items.%d.quantity", i)
		variant, err := model.Find[models.ProductVariant](ctx, line.VariantID)
		if db.IsNotFound(err) {
			invalid.Add(fmt.Sprintf("items.%d.variant_id", i), "Ese perfume ya no está disponible.")
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("loading variant %d: %w", line.VariantID, err)
		}

		product, err := model.Find[models.Product](ctx, variant.ProductID)
		if err != nil {
			return nil, fmt.Errorf("loading product %d: %w", variant.ProductID, err)
		}
		if !product.Active || !product.IsPerfume() {
			invalid.Add(field, fmt.Sprintf("%s ya no está disponible en perfumería.", product.Name))
			continue
		}

		reserved, err := takeStock(ctx, variant.ID, line.Quantity)
		if err != nil {
			return nil, err
		}
		if !reserved {
			invalid.Add(field, fmt.Sprintf("Solo quedan %d unidades de %s (%s).", variant.Stock, product.Name, variant.Size))
			continue
		}

		regUnit := models.Bolivianos(product.Price)
		if j, ok := firstOf[variant.ID]; ok {
			items[j].Quantity += line.Quantity
			items[j].Subtotal = regUnit.Mul(numeric.FromInt(items[j].Quantity))
			continue
		}

		firstOf[variant.ID] = len(items)
		items = append(items, models.OrderItem{
			ProductID:         &product.ID,
			VariantID:         &variant.ID,
			ProductName:       product.Name,
			Size:              variant.Size,
			OriginalUnitPrice: &regUnit,
			UnitPrice:         regUnit,
			CostUnitPrice:     product.CostPrice,
			Quantity:          line.Quantity,
			Subtotal:          regUnit.Mul(numeric.FromInt(line.Quantity)),
		})
	}

	if len(invalid) > 0 {
		return nil, &web.InputError{Fields: invalid}
	}

	return items, nil
}

func reserveFromAgreement(ctx context.Context, agreement *models.PriceAgreement) ([]models.OrderItem, error) {
	agreedItems := agreement.Items
	if len(agreedItems) == 0 {
		loaded, err := model.Related[models.PriceAgreementItem](agreement, "items").Get(ctx)
		if err != nil {
			return nil, err
		}
		agreedItems = loaded
	}

	if len(agreedItems) == 0 {
		return nil, rules.Fail("agreement", "Ese acuerdo no tiene perfumes asociados.")
	}

	orderItems := make([]models.OrderItem, 0, len(agreedItems))
	var invalid validation.Errors

	for i, line := range agreedItems {
		product, err := model.Query[models.Product]().Scope(models.WithGallery).Find(ctx, line.ProductID)
		if db.IsNotFound(err) {
			invalid.Add(fmt.Sprintf("items.%d.product_id", i), fmt.Sprintf("%s ya no está disponible.", line.ProductName))
			continue
		}
		if err != nil {
			return nil, err
		}
		if !product.Active || !product.IsPerfume() {
			invalid.Add(fmt.Sprintf("items.%d.product_id", i), fmt.Sprintf("%s ya no está disponible.", product.Name))
			continue
		}

		variant := resolvePerfumeVariant(&product, line.VariantID)
		if variant == nil {
			invalid.Add(fmt.Sprintf("items.%d.variant_id", i), fmt.Sprintf("%s no tiene presentación disponible.", product.Name))
			continue
		}

		reserved, err := takeStock(ctx, variant.ID, line.Quantity)
		if err != nil {
			return nil, err
		}
		if !reserved {
			invalid.Add(fmt.Sprintf("items.%d.quantity", i), fmt.Sprintf("Solo quedan %d unidades de %s (%s).", variant.Stock, product.Name, variant.Size))
			continue
		}

		regUnit := models.Bolivianos(line.RegularUnitPrice)
		unitPrice := models.Bolivianos(line.AgreedUnitPrice)
		cost := product.CostPrice
		if cost == nil {
			cost = line.CostUnitPrice
		}

		orderItems = append(orderItems, models.OrderItem{
			ProductID:         &product.ID,
			VariantID:         &variant.ID,
			ProductName:       product.Name,
			Size:              variant.Size,
			OriginalUnitPrice: &regUnit,
			UnitPrice:         unitPrice,
			CostUnitPrice:     cost,
			Quantity:          line.Quantity,
			Subtotal:          models.Bolivianos(unitPrice.Mul(numeric.FromInt(line.Quantity))),
		})
	}

	if len(invalid) > 0 {
		return nil, &web.InputError{Fields: invalid}
	}

	// Ajusta el último centavo sobre el primer ítem si el redondeo unitario difiere del total acordado.
	if agreement.AgreedTotal != nil && len(orderItems) > 0 {
		alignOrderItemsTotal(orderItems, models.Bolivianos(*agreement.AgreedTotal))
	}

	return orderItems, nil
}

func reservePerfumeLinesWithAgreement(ctx context.Context, lines []Line, agreement *models.PriceAgreement) ([]models.OrderItem, error) {
	agreedItems := agreement.Items
	if len(agreedItems) == 0 {
		loaded, err := model.Related[models.PriceAgreementItem](agreement, "items").Get(ctx)
		if err != nil {
			return nil, err
		}
		agreedItems = loaded
	}

	// Verifica que el carrito incluya exactamente los productos y cantidades del acuerdo.
	requested := map[int64]int64{}
	for _, line := range lines {
		requested[line.VariantID] += line.Quantity
	}

	expected := map[int64]int64{}
	for _, item := range agreedItems {
		if item.VariantID == nil {
			return nil, rules.Fail("agreement", "Abre el enlace de tu acuerdo para confirmar este precio especial.")
		}
		expected[*item.VariantID] += item.Quantity
	}

	if len(requested) != len(expected) {
		return nil, rules.Fail("agreement", "Ese código de rebaja aplica a una selección distinta de perfumes. Abre el enlace del acuerdo para confirmarlo.")
	}
	for variantID, qty := range expected {
		if requested[variantID] != qty {
			return nil, rules.Fail("agreement", "Ese código de rebaja aplica a cantidades distintas. Revisa tu carrito o abre el enlace del acuerdo.")
		}
	}

	return reserveFromAgreement(ctx, agreement)
}

func resolvePerfumeVariant(product *models.Product, variantID *int64) *models.ProductVariant {
	if variantID != nil && *variantID > 0 {
		for i := range product.Variants {
			if product.Variants[i].ID == *variantID {
				return &product.Variants[i]
			}
		}

		return nil
	}

	return product.DefaultVariant()
}

func hasOpenOfferForProduct(ctx context.Context, phone string, productID int64) (bool, error) {
	if phone == "" {
		return false, nil
	}

	pendingIDs := model.Query[models.PriceAgreement]().
		WhereEq("customer_phone", phone).
		WhereEq("status", models.AgreementPending).
		Select("id")

	return model.Query[models.PriceAgreementItem]().
		WhereIn("price_agreement_id", pendingIDs).
		WhereEq("product_id", productID).
		Exists(ctx)
}

func uniqueAgreementCode(ctx context.Context) (string, error) {
	for range 8 {
		code := models.NewAgreementCode()
		taken, err := model.Query[models.PriceAgreement]().WhereEq("code", code).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !taken {
			return code, nil
		}
	}

	return models.NewAgreementCode(), nil
}

// distributeAgreedTotal reparte un total acordado entre las líneas del acuerdo
// en proporción a su precio normal de lista.
func distributeAgreedTotal(items []models.PriceAgreementItem, agreedTotal numeric.Decimal) {
	if len(items) == 0 {
		return
	}

	regularSum := numeric.Decimal{}
	for _, item := range items {
		regularSum = regularSum.Add(item.RegularUnitPrice.Mul(numeric.FromInt(item.Quantity)))
	}
	if regularSum.Sign() <= 0 {
		return
	}

	remaining := agreedTotal
	for i := len(items) - 1; i > 0; i-- {
		lineReg := items[i].RegularUnitPrice.Mul(numeric.FromInt(items[i].Quantity))
		share := agreedTotal.Mul(lineReg).Div(regularSum, 2)
		items[i].AgreedUnitPrice = share.Div(numeric.FromInt(items[i].Quantity), 2)
		remaining = remaining.Sub(models.Bolivianos(items[i].AgreedUnitPrice.Mul(numeric.FromInt(items[i].Quantity))))
	}
	items[0].AgreedUnitPrice = remaining.Div(numeric.FromInt(items[0].Quantity), 2)
}

func alignOrderItemsTotal(items []models.OrderItem, target numeric.Decimal) {
	sum := numeric.Decimal{}
	for _, item := range items {
		sum = sum.Add(item.Subtotal)
	}
	diff := target.Sub(sum)
	if diff.Sign() == 0 {
		return
	}
	items[0].Subtotal = models.Bolivianos(items[0].Subtotal.Add(diff))
	if items[0].Quantity > 0 {
		items[0].UnitPrice = items[0].Subtotal.Div(numeric.FromInt(items[0].Quantity), 2)
	}
}

func trimOptional(value *string) *string {
	if value == nil {
		return nil
	}
	if clean := strings.TrimSpace(*value); clean != "" {
		return &clean
	}

	return nil
}
