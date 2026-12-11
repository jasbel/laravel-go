package models

// Las tallas que la tienda maneja, en los dos grupos en los que las compra y
// las vende. El orden de la lista es el orden de la talla: es el eje sobre el
// que se definen los rangos de los precios sugeridos, y por eso «Añero», que
// no es un número, va primero.
type SizeGroup struct {
	Name  string   `json:"name"`
	Hint  string   `json:"hint"`
	Sizes []string `json:"sizes"`
}

var SizeGroups = []SizeGroup{
	{
		Name:  "Niños",
		Hint:  "Añero para el bebé, y de la 2 a la 8 el infantil.",
		Sizes: []string{"Añero", "0", "2", "4", "6", "8"},
	},
	{
		Name:  "Juveniles",
		Hint:  "La numeración que sigue al infantil.",
		Sizes: []string{"10", "12", "14"},
	},
}

// AllSizes es el catálogo entero, de la talla más chica a la más grande.
func AllSizes() []string {
	sizes := make([]string, 0, 9)
	for _, group := range SizeGroups {
		sizes = append(sizes, group.Sizes...)
	}

	return sizes
}

// SizeIndex es el lugar de una talla en el catálogo, o -1 si la talla no es
// una de las que la tienda maneja.
func SizeIndex(size string) int {
	for i, known := range AllSizes() {
		if known == size {
			return i
		}
	}

	return -1
}
