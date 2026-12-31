package actions

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// SalonCorrectionPayment es un pago como queda tras la corrección. Con ID es uno
// que ya estaba (se le cambia el monto o la forma); sin ID es plata que entra
// ahora. Un pago que estaba y no viene, se quita.
type SalonCorrectionPayment struct {
	ID     int64
	Amount numeric.Decimal
	Method string
}

// SalonCorrection es cómo debió quedar una atención ya cobrada, y quién la
// corrige, desde dónde y por qué.
type SalonCorrection struct {
	Items          []SalonCheckoutItem
	Payments       []SalonCorrectionPayment
	Discount       numeric.Decimal
	DiscountReason string
	Notes          *string
	Reason         string

	// Con Stock la corrección trae también el tinte usado y los productos
	// vendidos tal como debieron quedar; sin él, esos se dejan como estaban.
	Stock bool
	Uses  []SalonProductUse
	Sales []SalonProductSale

	By        *models.User
	IP        string
	UserAgent string
}

// CheckSalonCorrection dice si la persona puede corregir esta atención. La cajera
// corrige lo suyo del día mientras la caja siga abierta; lo demás es de la
// administradora.
func CheckSalonCorrection(ctx context.Context, user *models.User, appointment models.SalonAppointment) error {
	if appointment.Status != models.SalonCompleted {
		return web.Errorf(http.StatusConflict, "Solo se corrige una atención ya cobrada.")
	}
	if appointment.PackageBookingID != nil {
		return web.Errorf(http.StatusConflict, "Es una sesión de paquete: se reabre en vez de corregirse.")
	}

	return checkSalonCashierDay(ctx, user, appointment.AppointmentDate)
}

// checkSalonCashierDay deja a la cajera tocar solo lo de hoy y mientras la caja
// siga abierta; la administradora toca cualquier día.
func checkSalonCashierDay(ctx context.Context, user *models.User, day string) error {
	if !user.IsSalonCashier() {
		return nil
	}

	today := models.SalonToday(ctx)
	if day != today {
		return web.Errorf(http.StatusForbidden, "Lo de otros días lo corrige la administradora.")
	}
	closed, err := model.Query[models.SalonCashClosure]().WhereEq("closure_date", today).Exists(ctx)
	if err != nil {
		return err
	}
	if closed {
		return web.Errorf(http.StatusForbidden, "La caja de hoy ya se cerró: pide a la administradora que la corrija.")
	}

	return nil
}

// CorrectSalonAppointment rehace una atención cobrada como debió quedar. Las
// comisiones se recalculan; si alguna ya se le pagó a la especialista, la
// diferencia queda en su saldo para la próxima liquidación. Los cierres de caja
// de los días tocados quedan a revisar, y todo queda en la bitácora.
func CorrectSalonAppointment(ctx context.Context, appointment *models.SalonAppointment, correction SalonCorrection) error {
	if err := CheckSalonCorrection(ctx, correction.By, *appointment); err != nil {
		return err
	}

	reason := strings.TrimSpace(correction.Reason)
	if utf8.RuneCountInString(reason) < 5 {
		return rules.Fail("reason", "Escribe por qué corriges esta atención.")
	}
	if len(correction.Items) == 0 {
		return rules.Fail("items", "Deja al menos un servicio en la atención.")
	}

	discount := models.Bolivianos(correction.Discount)
	if discount.Sign() < 0 {
		return rules.Fail("discount", "El descuento no puede ser negativo.")
	}
	discountReason := strings.TrimSpace(correction.DiscountReason)
	if discount.Sign() > 0 && discountReason == "" {
		return rules.Fail("discount_reason", "Escribe por qué le hiciste el descuento.")
	}
	if discount.Sign() == 0 {
		discountReason = ""
	}

	settings, err := models.LoadSalonSettings(ctx)
	if err != nil {
		return err
	}

	oldItems, err := model.Query[models.SalonAppointmentItem]().WhereEq("appointment_id", appointment.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	if correction.By.IsSalonCashier() {
		correction.Items = keepSalonCommissions(correction.Items, oldItems)
	}

	items, subtotal, err := salonCheckoutLines(ctx, appointment.ID, correction.Items, settings)
	if err != nil {
		return err
	}
	if discount.Cmp(subtotal) > 0 {
		return rules.Fail("discount", "El descuento no puede ser mayor al total de la atención.")
	}
	spreadSalonDiscount(items, subtotal, discount)
	priceSalonCommissions(items, settings.CommissionBase)

	var saleLines []salonSaleLine
	var sold numeric.Decimal
	if correction.Stock {
		saleLines, sold, err = salonSaleLines(ctx, correction.Sales)
	} else {
		sold, err = salonAppointmentSales(ctx, appointment.ID)
	}
	if err != nil {
		return err
	}
	subtotal = models.Bolivianos(subtotal.Add(sold))
	total := models.Bolivianos(subtotal.Sub(discount))

	oldPayments, err := model.Query[models.SalonPayment]().
		WhereEq("appointment_id", appointment.ID).
		WhereEq("status", models.SalonPaymentPaid).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	today := models.SalonDate(now)
	cashier := correction.By.IsSalonCashier()

	// Lo que la cajera toque de la plata tiene que ser de la caja de hoy: la de
	// otro día ya se contó.
	touchable := func(payment models.SalonPayment) error {
		if cashier && payment.PaidDate != today {
			return web.Errorf(http.StatusForbidden, "Un pago de la caja del %s solo lo corrige la administradora.", payment.PaidDate)
		}
		return nil
	}

	existing := map[int64]models.SalonPayment{}
	for _, payment := range oldPayments {
		existing[payment.ID] = payment
	}
	kept := map[int64]bool{}
	var updated []SalonCorrectionPayment
	var added []SalonCorrectionPayment
	paid := numeric.Decimal{}
	for _, payment := range correction.Payments {
		amount := models.Bolivianos(payment.Amount)
		if amount.Sign() <= 0 {
			return rules.Fail("payments", "Cada pago tiene que ser mayor a cero.")
		}
		if !isSalonMethod(payment.Method) {
			return rules.Fail("payments", "Elige cómo pagó la clienta.")
		}
		payment.Amount = amount
		paid = paid.Add(amount)

		if payment.ID == 0 {
			added = append(added, payment)
			continue
		}
		before, ok := existing[payment.ID]
		if !ok || kept[payment.ID] {
			return rules.Fail("payments", "Uno de los pagos ya no es de esta atención.")
		}
		kept[payment.ID] = true
		if before.Amount.Cmp(amount) != 0 || before.Method != payment.Method {
			if err := touchable(before); err != nil {
				return err
			}
			updated = append(updated, payment)
		}
	}
	var removed []int64
	for _, payment := range oldPayments {
		if kept[payment.ID] {
			continue
		}
		if err := touchable(payment); err != nil {
			return err
		}
		removed = append(removed, payment.ID)
	}
	if models.Bolivianos(paid).Cmp(total) > 0 {
		return rules.Fail("payments", "Los pagos suman más de lo que cuesta la atención.")
	}

	stylists, err := salonStylistNames(ctx)
	if err != nil {
		return err
	}
	before := salonSnapshotOf(*appointment, oldItems, oldPayments, stylists)
	if before.Dye, before.Sold, err = salonSnapshotStock(ctx, appointment.ID); err != nil {
		return err
	}

	// Las líneas de una especialista a la que ya se le liquidó siguen marcadas
	// con esa liquidación: lo que cambie de su comisión se ve en su saldo, que
	// es lo ganado de siempre menos lo pagado de siempre.
	settled := map[int64]*int64{}
	for _, item := range oldItems {
		if item.PayoutID != nil {
			settled[item.StylistID] = item.PayoutID
		}
	}
	for i := range items {
		items[i].PayoutID = settled[items[i].StylistID]
	}
	soldBefore, err := model.Query[models.SalonStockMovement]().
		WhereEq("appointment_id", appointment.ID).
		WhereEq("kind", models.SalonStockSale).
		WhereNotNull("payout_id").
		Get(ctx)
	if err != nil {
		return err
	}
	settledSales := map[int64]*int64{}
	for _, movement := range soldBefore {
		if movement.StylistID != nil {
			settledSales[*movement.StylistID] = movement.PayoutID
		}
	}
	for i := range saleLines {
		if saleLines[i].stylistID != nil {
			saleLines[i].payoutID = settledSales[*saleLines[i].stylistID]
		}
	}

	// Los días que esta corrección mueve: el de la atención, por sus ventas y
	// comisiones, y el de cada pago que cambia.
	days := map[string]bool{appointment.AppointmentDate: true}
	for _, payment := range updated {
		days[existing[payment.ID].PaidDate] = true
	}
	for _, id := range removed {
		days[existing[id].PaidDate] = true
	}
	if len(added) > 0 {
		days[today] = true
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.SalonAppointmentItem]().WhereEq("appointment_id", appointment.ID).Delete(ctx); err != nil {
			return err
		}
		if correction.Stock {
			if err := useSalonProducts(ctx, appointment.ID, appointment.AppointmentDate, correction.Uses, items); err != nil {
				return err
			}
			if err := returnSalonAppointmentSales(ctx, appointment.ID); err != nil {
				return err
			}
			if err := recordSalonSales(ctx, saleLines, appointment.AppointmentDate, &appointment.ID, nil); err != nil {
				return err
			}
		}
		if err := model.InsertMany(ctx, items); err != nil {
			return err
		}

		for _, payment := range updated {
			record := existing[payment.ID]
			if err := model.Update(ctx, &record, db.Values{"amount": payment.Amount, "method": payment.Method}); err != nil {
				return err
			}
		}
		if len(removed) > 0 {
			if _, err := model.Query[models.SalonPayment]().WhereIn("id", removed).Delete(ctx); err != nil {
				return err
			}
		}
		for _, payment := range added {
			if err := model.Create(ctx, &models.SalonPayment{
				AppointmentID: appointment.ID,
				Amount:        payment.Amount,
				Method:        payment.Method,
				Status:        models.SalonPaymentPaid,
				PaidDate:      today,
				PaidAt:        &now,
				CreatedByID:   salonActor(ctx),
			}); err != nil {
				return err
			}
		}

		paidNow, err := salonPaidAmount(ctx, appointment.ID)
		if err != nil {
			return err
		}
		values := db.Values{
			"subtotal":        subtotal,
			"discount_amount": discount,
			"discount_reason": nil,
			"total":           total,
			"paid_amount":     paidNow,
			"end_min":         appointment.StartMin + salonItemsDuration(items),
		}
		if discountReason != "" {
			values["discount_reason"] = discountReason
		}
		if correction.Notes != nil {
			values["notes"] = trimOptional(correction.Notes)
		}
		if err := model.Update(ctx, appointment, values); err != nil {
			return err
		}
		fresh, err := model.Find[models.SalonAppointment](ctx, appointment.ID)
		if err != nil {
			return err
		}
		*appointment = fresh

		newItems, err := model.Query[models.SalonAppointmentItem]().WhereEq("appointment_id", appointment.ID).OrderBy("id").Get(ctx)
		if err != nil {
			return err
		}
		newPayments, err := model.Query[models.SalonPayment]().
			WhereEq("appointment_id", appointment.ID).
			WhereEq("status", models.SalonPaymentPaid).
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return err
		}
		after := salonSnapshotOf(*appointment, newItems, newPayments, stylists)
		if after.Dye, after.Sold, err = salonSnapshotStock(ctx, appointment.ID); err != nil {
			return err
		}
		if after.equal(before) {
			return rules.Fail("reason", "No cambiaste nada de la atención.")
		}

		touched := make([]string, 0, len(days))
		for day := range days {
			touched = append(touched, day)
		}
		if _, err := model.Query[models.SalonCashClosure]().
			WhereIn("closure_date", touched).
			Update(ctx, db.Values{"stale_at": now}); err != nil {
			return err
		}

		return recordAudit(ctx, auditEntry{
			Action:       models.AuditSalonCorrection,
			SubjectType:  models.AuditSubjectSalonAppointment,
			SubjectID:    appointment.ID,
			SubjectLabel: appointment.Code + " · " + appointment.ClientName,
			Reason:       reason,
			Before:       before,
			After:        after,
			By:           correction.By,
			IP:           correction.IP,
			UserAgent:    correction.UserAgent,
		})
	})
}

// salonSnapshot es una atención como la lee la bitácora: lo que se cobró, a
// quién se le dio la comisión y con qué pagó.
type salonSnapshot struct {
	Subtotal       numeric.Decimal        `json:"subtotal"`
	Discount       numeric.Decimal        `json:"discount"`
	DiscountReason string                 `json:"discount_reason"`
	Total          numeric.Decimal        `json:"total"`
	Paid           numeric.Decimal        `json:"paid"`
	Notes          string                 `json:"notes"`
	Items          []salonSnapshotItem    `json:"items"`
	Payments       []salonSnapshotPayment `json:"payments"`
	Dye            []salonSnapshotProduct `json:"dye"`
	Sold           []salonSnapshotProduct `json:"sold"`
}

// salonSnapshotProduct es tinte gastado o producto vendido en la atención; el
// monto solo lo tiene lo vendido.
type salonSnapshotProduct struct {
	Product  string          `json:"product"`
	Quantity numeric.Decimal `json:"quantity"`
	Unit     string          `json:"unit"`
	Amount   numeric.Decimal `json:"amount"`
}

type salonSnapshotItem struct {
	Service        string          `json:"service"`
	Stylist        string          `json:"stylist"`
	Price          numeric.Decimal `json:"price"`
	NetPrice       numeric.Decimal `json:"net_price"`
	CommissionRate numeric.Decimal `json:"commission_rate"`
	Commission     numeric.Decimal `json:"commission"`
}

type salonSnapshotPayment struct {
	ID       int64           `json:"id"`
	Method   string          `json:"method"`
	Amount   numeric.Decimal `json:"amount"`
	PaidDate string          `json:"paid_date"`
}

func salonSnapshotOf(appointment models.SalonAppointment, items []models.SalonAppointmentItem, payments []models.SalonPayment, stylists map[int64]string) salonSnapshot {
	snapshot := salonSnapshot{
		Subtotal: models.Bolivianos(appointment.Subtotal),
		Discount: models.Bolivianos(appointment.DiscountAmount),
		Total:    models.Bolivianos(appointment.Total),
		Paid:     models.Bolivianos(appointment.PaidAmount),
		Items:    []salonSnapshotItem{},
		Payments: []salonSnapshotPayment{},
	}
	if appointment.DiscountReason != nil {
		snapshot.DiscountReason = *appointment.DiscountReason
	}
	if appointment.Notes != nil {
		snapshot.Notes = *appointment.Notes
	}
	for _, item := range items {
		service := item.ServiceName
		switch {
		case item.IsAssistant:
			service += " (asistente)"
		case item.IsModel:
			service += " (modelo)"
		}
		snapshot.Items = append(snapshot.Items, salonSnapshotItem{
			Service:        service,
			Stylist:        stylists[item.StylistID],
			Price:          models.Bolivianos(item.ListPrice),
			NetPrice:       models.Bolivianos(item.NetPrice),
			CommissionRate: item.CommissionRate,
			Commission:     models.Bolivianos(item.CommissionAmount),
		})
	}
	for _, payment := range payments {
		snapshot.Payments = append(snapshot.Payments, salonSnapshotPayment{
			ID:       payment.ID,
			Method:   payment.Method,
			Amount:   models.Bolivianos(payment.Amount),
			PaidDate: payment.PaidDate,
		})
	}

	return snapshot
}

// salonSnapshotStock lee el tinte usado y lo vendido en una atención, en orden
// fijo para que dos lecturas iguales se comparen iguales.
func salonSnapshotStock(ctx context.Context, appointmentID int64) (dye, sold []salonSnapshotProduct, err error) {
	movements, err := model.Query[models.SalonStockMovement]().
		With("product", "stylist").
		WhereEq("appointment_id", appointmentID).
		WhereIn("kind", []string{models.SalonStockUse, models.SalonStockSale}).
		OrderBy("product_id").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	dye, sold = []salonSnapshotProduct{}, []salonSnapshotProduct{}
	for _, movement := range movements {
		line := salonSnapshotProduct{Quantity: models.Bolivianos(movement.Quantity.Neg()), Amount: models.Bolivianos(movement.Amount)}
		if movement.Product != nil {
			line.Product = movement.Product.Label()
			line.Unit = movement.Product.Unit
		}
		if movement.Stylist != nil {
			line.Product += " · " + movement.Stylist.Name
		}
		if movement.Kind == models.SalonStockSale {
			sold = append(sold, line)
		} else {
			dye = append(dye, line)
		}
	}

	return dye, sold, nil
}

func (s salonSnapshot) equal(other salonSnapshot) bool {
	a, _ := json.Marshal(s)
	b, _ := json.Marshal(other)

	return string(a) == string(b)
}

func salonStylistNames(ctx context.Context) (map[int64]string, error) {
	stylists, err := model.Query[models.SalonStylist]().Get(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(stylists))
	for _, stylist := range stylists {
		names[stylist.ID] = stylist.Name
	}

	return names, nil
}

// auditEntry es lo que se anota en la bitácora; Before y After se guardan como JSON.
type auditEntry struct {
	Action       string
	SubjectType  string
	SubjectID    int64
	SubjectLabel string
	Reason       string
	Before       any
	After        any
	By           *models.User
	IP           string
	UserAgent    string
}

func recordAudit(ctx context.Context, entry auditEntry) error {
	before, err := json.Marshal(entry.Before)
	if err != nil {
		return err
	}
	after, err := json.Marshal(entry.After)
	if err != nil {
		return err
	}

	log := models.AuditLog{
		Action:       entry.Action,
		SubjectType:  entry.SubjectType,
		SubjectID:    entry.SubjectID,
		SubjectLabel: entry.SubjectLabel,
		Reason:       entry.Reason,
		Before:       string(before),
		After:        string(after),
		IPAddress:    optional(entry.IP, 45),
		UserAgent:    optional(entry.UserAgent, 255),
	}
	if entry.By != nil {
		log.UserID = &entry.By.ID
		log.UserName = entry.By.FullName()
		log.UserEmail = entry.By.Email
		scope := entry.By.EffectiveAdminScope()
		log.UserScope = &scope
	}

	return model.Create(ctx, &log)
}

// optional recorta un dato de la petición al largo de su columna, o lo deja
// vacío si no vino.
func optional(value string, limit int) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if len(value) > limit {
		value = value[:limit]
	}

	return &value
}

// SalonSaleVoid es quién anula una venta de mostrador, desde dónde y por qué.
type SalonSaleVoid struct {
	Reason string

	By        *models.User
	IP        string
	UserAgent string
}

// VoidSalonSale anula una venta de mostrador mal anotada: los tubos vuelven al
// estante, la plata sale de la caja de su día y la venta queda en la bitácora.
// Si era otra cosa, se vuelve a registrar bien.
func VoidSalonSale(ctx context.Context, sale models.SalonSale, void SalonSaleVoid) error {
	if err := checkSalonCashierDay(ctx, void.By, sale.SaleDate); err != nil {
		return err
	}
	reason := strings.TrimSpace(void.Reason)
	if utf8.RuneCountInString(reason) < 5 {
		return rules.Fail("reason", "Escribe por qué anulas esta venta.")
	}

	lines, err := model.Query[models.SalonStockMovement]().With("product").WhereEq("sale_id", sale.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	payments, err := model.Query[models.SalonSalePayment]().WhereEq("sale_id", sale.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	before := salonSnapshot{
		Subtotal: models.Bolivianos(sale.Total),
		Total:    models.Bolivianos(sale.Total),
		Items:    []salonSnapshotItem{},
		Payments: []salonSnapshotPayment{},
		Dye:      []salonSnapshotProduct{},
		Sold:     []salonSnapshotProduct{},
	}
	for _, payment := range payments {
		before.Paid = before.Paid.Add(payment.Amount)
		before.Payments = append(before.Payments, salonSnapshotPayment{
			ID:       payment.ID,
			Method:   payment.Method,
			Amount:   models.Bolivianos(payment.Amount),
			PaidDate: payment.PaidDate,
		})
	}
	before.Paid = models.Bolivianos(before.Paid)
	for _, line := range lines {
		item := salonSnapshotProduct{Quantity: models.Bolivianos(line.Quantity.Neg()), Amount: models.Bolivianos(line.Amount)}
		if line.Product != nil {
			item.Product = line.Product.Label()
			item.Unit = line.Product.Unit
		}
		before.Sold = append(before.Sold, item)
	}
	after := salonSnapshot{
		Items:    []salonSnapshotItem{},
		Payments: []salonSnapshotPayment{},
		Dye:      []salonSnapshotProduct{},
		Sold:     []salonSnapshotProduct{},
	}

	days := []string{sale.SaleDate}
	for _, payment := range payments {
		days = append(days, payment.PaidDate)
	}

	label := "Venta de mostrador"
	if sale.ClientName != nil && *sale.ClientName != "" {
		label += " · " + *sale.ClientName
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, line := range lines {
			if err := moveSalonStock(ctx, line.ProductID, line.Quantity.Neg()); err != nil {
				return err
			}
		}
		if _, err := model.Query[models.SalonStockMovement]().WhereEq("sale_id", sale.ID).Delete(ctx); err != nil {
			return err
		}
		if _, err := model.Query[models.SalonSalePayment]().WhereEq("sale_id", sale.ID).Delete(ctx); err != nil {
			return err
		}
		if _, err := model.Query[models.SalonSale]().WhereEq("id", sale.ID).Delete(ctx); err != nil {
			return err
		}
		if _, err := model.Query[models.SalonCashClosure]().
			WhereIn("closure_date", days).
			Update(ctx, db.Values{"stale_at": date.Now(ctx)}); err != nil {
			return err
		}

		return recordAudit(ctx, auditEntry{
			Action:       models.AuditSalonSaleVoid,
			SubjectType:  models.AuditSubjectSalonSale,
			SubjectID:    sale.ID,
			SubjectLabel: label,
			Reason:       reason,
			Before:       before,
			After:        after,
			By:           void.By,
			IP:           void.IP,
			UserAgent:    void.UserAgent,
		})
	})
}
