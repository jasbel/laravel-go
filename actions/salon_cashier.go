package actions

import (
	"app/models"
)

// WithoutSalonCommissions borra las comisiones escritas en las líneas: las pone
// la administradora, así que las que mande la cajera no cuentan.
func WithoutSalonCommissions(lines []SalonCheckoutItem) []SalonCheckoutItem {
	for i := range lines {
		lines[i].CommissionRate, lines[i].CommissionAmount = nil, nil
		for j := range lines[i].Assistants {
			lines[i].Assistants[j].CommissionRate, lines[i].Assistants[j].CommissionAmount = nil, nil
		}
	}

	return lines
}

// keepSalonCommissions conserva en una corrección de la cajera lo que ya se
// había pactado en cada línea que sigue igual, para no pisar lo que la
// administradora escribió al cobrar.
func keepSalonCommissions(lines []SalonCheckoutItem, before []models.SalonAppointmentItem) []SalonCheckoutItem {
	lines = WithoutSalonCommissions(lines)
	agreed := func(serviceID, stylistID int64, assistant, model bool) (models.SalonAppointmentItem, bool) {
		for _, item := range before {
			if item.ServiceID != nil && *item.ServiceID == serviceID && item.StylistID == stylistID &&
				item.IsAssistant == assistant && item.IsModel == model {
				return item, true
			}
		}

		return models.SalonAppointmentItem{}, false
	}

	for i := range lines {
		line := &lines[i]
		if item, ok := agreed(line.ServiceID, line.StylistID, false, line.IsModel); ok {
			if item.CommissionFixed != nil {
				line.CommissionAmount = item.CommissionFixed
			} else {
				line.CommissionRate = &item.CommissionRate
			}
		}
		for j := range line.Assistants {
			assistant := &line.Assistants[j]
			if item, ok := agreed(line.ServiceID, assistant.StylistID, true, false); ok {
				if item.CommissionFixed != nil {
					assistant.CommissionAmount = item.CommissionFixed
				} else {
					assistant.CommissionRate = &item.CommissionRate
				}
			}
		}
	}

	return lines
}
