package migrations

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// La primera versión sembró dos precios de ejemplo: la camisa Nasdix infantil
// y la camisa juvenil. Estos son sus valores, para reconocer los que nadie tocó.
var examplePrices = []struct {
	keyword, from, to, unit, dozen string
}{
	{"Nasdix", "2", "8", "70.00", "500.00"},
	{"", "10", "14", "85.00", "620.00"},
}

// repriceSuggestedPrices lleva a los precios con los que la tienda carga de
// verdad las dos reglas de ejemplo que siguen intactas. Lo que alguien cambió
// en el panel, y las reglas que agregó, no se tocan.
func repriceSuggestedPrices(ctx context.Context) error {
	rules, err := model.Query[models.PriceRule]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	if defaults := models.DefaultPriceRules(); len(rules) == len(defaults) && isExample(rules) {
		for i := range rules {
			rules[i].CategoryID = nil
			rules[i].Keyword = nil
			rules[i].FromSize = defaults[i].FromSize
			rules[i].ToSize = defaults[i].ToSize
			rules[i].UnitPrice = defaults[i].UnitPrice
			rules[i].DozenPrice = defaults[i].DozenPrice

			if err := model.Save(ctx, &rules[i]); err != nil {
				return err
			}
		}
	}

	// «Añero» era la talla 0 con otro nombre.
	for i := range rules {
		zero := "0"
		changed := false

		if rules[i].FromSize != nil && *rules[i].FromSize == "Añero" {
			rules[i].FromSize = &zero
			changed = true
		}
		if rules[i].ToSize != nil && *rules[i].ToSize == "Añero" {
			rules[i].ToSize = &zero
			changed = true
		}

		if changed {
			if err := model.Save(ctx, &rules[i]); err != nil {
				return err
			}
		}
	}

	return nil
}

func isExample(rules []models.PriceRule) bool {
	for i, rule := range rules {
		example := examplePrices[i]

		if text(rule.Keyword) != example.keyword || text(rule.FromSize) != example.from || text(rule.ToSize) != example.to {
			return false
		}
		if !rule.UnitPrice.Equal(numeric.MustParse(example.unit)) || !rule.DozenPrice.Equal(numeric.MustParse(example.dozen)) {
			return false
		}
	}

	return true
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
