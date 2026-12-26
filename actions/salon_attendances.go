package actions

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// SalonAttendance es una clienta atendida y cobrada, en una sola línea: lo que
// la dueña revisa al cerrar el período y lo que lleva a su planilla.
type SalonAttendance struct {
	ID             int64           `json:"id"`
	Code           string          `json:"code"`
	Date           string          `json:"date"`
	Time           string          `json:"time"`
	ClientName     string          `json:"client_name"`
	ClientPhone    string          `json:"client_phone"`
	Services       string          `json:"services"`
	Specialists    string          `json:"specialists"`
	Subtotal       numeric.Decimal `json:"subtotal"`
	Discount       numeric.Decimal `json:"discount"`
	DiscountReason string          `json:"discount_reason"`
	Total          numeric.Decimal `json:"total"`
	Paid           numeric.Decimal `json:"paid"`
	Balance        numeric.Decimal `json:"balance"`
	Payments       string          `json:"payments"`
	Commission     numeric.Decimal `json:"commission"`
	Source         string          `json:"source"`
	Campaign       string          `json:"campaign"`
	// Corrections es cuántas veces se corrigió después de cobrarla.
	Corrections int64 `json:"corrections"`
}

// SalonAttendances lista las atenciones cobradas del rango, por el día en que se
// atendieron, igual que las ventas del balance: así la suma de la lista es la
// venta neta que muestra la pantalla.
func SalonAttendances(ctx context.Context, from, to string) ([]SalonAttendance, error) {
	appointments, err := model.Query[models.SalonAppointment]().
		WhereEq("status", models.SalonCompleted).
		WhereBetween("appointment_date", from, to).
		With("items.stylist", "payments").
		OrderBy("appointment_date").
		OrderBy("start_min").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(appointments))
	for _, appointment := range appointments {
		ids = append(ids, appointment.ID)
	}
	corrections := map[int64]int64{}
	if len(ids) > 0 {
		logs, err := model.Query[models.AuditLog]().
			WhereEq("subject_type", models.AuditSubjectSalonAppointment).
			WhereIn("subject_id", ids).
			Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, log := range logs {
			corrections[log.SubjectID]++
		}
	}

	attendances := make([]SalonAttendance, 0, len(appointments))
	for _, appointment := range appointments {
		attendance := salonAttendance(appointment)
		attendance.Corrections = corrections[appointment.ID]
		attendances = append(attendances, attendance)
	}

	return attendances, nil
}

func salonAttendance(appointment models.SalonAppointment) SalonAttendance {
	var services, specialists []string
	var commission numeric.Decimal
	for _, item := range appointment.Items {
		services = append(services, item.ServiceName)
		if item.Stylist != nil && !slices.Contains(specialists, item.Stylist.Name) {
			specialists = append(specialists, item.Stylist.Name)
		}
		commission = commission.Add(item.CommissionAmount)
	}

	// Solo la plata que entró de verdad: un comprobante rechazado o por revisar
	// no es un cobro.
	var payments []string
	for _, payment := range appointment.Payments {
		if payment.Status != models.SalonPaymentPaid {
			continue
		}
		label := models.SalonMethodLabels[payment.Method]
		if payment.IsDeposit {
			label += " (seña)"
		}
		label += " " + models.Bolivianos(payment.Amount).String()
		// Lo adelantado entró a la caja de otro día: sin la fecha, el arqueo de
		// este día parece no cuadrar con la lista.
		if payment.PaidDate != appointment.AppointmentDate {
			label += " el " + shortSalonDay(payment.PaidDate)
		}
		payments = append(payments, label)
	}

	attendance := SalonAttendance{
		ID:          appointment.ID,
		Code:        appointment.Code,
		Date:        appointment.AppointmentDate,
		Time:        appointment.StartsAt(),
		ClientName:  appointment.ClientName,
		ClientPhone: appointment.ClientPhone,
		Services:    strings.Join(services, ", "),
		Specialists: strings.Join(specialists, ", "),
		Subtotal:    models.Bolivianos(appointment.Subtotal),
		Discount:    models.Bolivianos(appointment.DiscountAmount),
		Total:       models.Bolivianos(appointment.Total),
		Paid:        models.Bolivianos(appointment.PaidAmount),
		Balance:     models.Bolivianos(appointment.Balance()),
		Payments:    strings.Join(payments, " + "),
		Commission:  models.Bolivianos(commission),
		Source:      models.SalonSourceLabels[appointment.Source],
	}
	if appointment.DiscountReason != nil {
		attendance.DiscountReason = *appointment.DiscountReason
	}
	if appointment.Campaign != nil {
		attendance.Campaign = *appointment.Campaign
	}

	return attendance
}

// shortSalonDay escribe «2026-12-25» como «25/12».
func shortSalonDay(day string) string {
	if len(day) != len("2026-12-25") {
		return day
	}

	return day[8:10] + "/" + day[5:7]
}
