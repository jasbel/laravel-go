package feature_test

import (
	"os"
	"strings"
	"testing"

	"app/models"
)

// La vitrina ofrece la ciudad en un desplegable con su propia copia de la
// lista, así que una ciudad agregada solo en un lado haría que el formulario
// mande algo que la API rechaza.
func TestTheStorefrontOffersTheSameCities(t *testing.T) {
	const path = "../../vitrina/src/lib/cities.ts"

	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	offered := strings.Count(string(source), "    '")
	if offered != len(models.Cities) {
		t.Errorf("%s ofrece %d ciudades y models.Cities tiene %d", path, offered, len(models.Cities))
	}

	for _, city := range models.Cities {
		if !strings.Contains(string(source), "'"+city+"'") {
			t.Errorf("%s no ofrece %q", path, city)
		}
	}
}
