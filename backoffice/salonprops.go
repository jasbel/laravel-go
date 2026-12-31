package backoffice

import (
	"bytes"
	"encoding/json"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

// Lo que gana cada especialista solo lo ve la administradora. Estas claves se
// quitan de todo lo que viaja a la pantalla de la cajera, por anidadas que estén.
var salonCommissionKeys = []string{
	"commission", "commission_rate", "commission_amount", "commission_fixed",
	"default_commission_rate", "default_commission_amount", "model_commission",
	"commission_kind", "commission_value",
}

// SalonProps devuelve las propiedades de una pantalla del salón como las puede
// ver quien está en el panel.
func SalonProps(r *web.Request, props inertia.Props) inertia.Props {
	if !models.CurrentUser(r).IsSalonCashier() {
		return props
	}

	clean := inertia.Props{}
	for name, value := range props {
		encoded, err := json.Marshal(value)
		if err != nil {
			// Antes que mandar algo sin revisar, no se manda.
			continue
		}
		decoder := json.NewDecoder(bytes.NewReader(encoded))
		decoder.UseNumber()
		var decoded any
		if decoder.Decode(&decoded) != nil {
			continue
		}
		clean[name] = withoutSalonCommissions(decoded)
	}

	return clean
}

func withoutSalonCommissions(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		for _, key := range salonCommissionKeys {
			delete(typed, key)
		}
		for key, inner := range typed {
			typed[key] = withoutSalonCommissions(inner)
		}
	case []any:
		for i := range typed {
			typed[i] = withoutSalonCommissions(typed[i])
		}
	}

	return value
}
