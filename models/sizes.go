package models

// Las tallas que la tienda maneja, en los grupos en los que las compra y
// las vende. El orden de la lista es el orden de la talla: es el eje sobre el
// que se definen los rangos de los precios sugeridos, y por eso la 0, que es
// el añero, va primero.
type SizeGroup struct {
	Name  string   `json:"name"`
	Hint  string   `json:"hint"`
	Sizes []string `json:"sizes"`
}

var SizeGroups = []SizeGroup{
	{
		Name:  "Añero",
		Hint:  "Es la talla 0, la del recién nacido.",
		Sizes: []string{"0"},
	},
	{
		Name:  "Niños",
		Hint:  "De la 2 a la 8.",
		Sizes: []string{"2", "4", "6", "8"},
	},
	{
		Name:  "Juveniles",
		Hint:  "La numeración que sigue al infantil.",
		Sizes: []string{"10", "12", "14"},
	},
}

// AllSizes es el catálogo entero, de la talla más chica a la más grande.
func AllSizes() []string {
	sizes := make([]string, 0, 8)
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
