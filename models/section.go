package models

// StoreSection separa las dos líneas del negocio dentro de la misma aplicación:
// la tienda textil (Hilo) y la sección de perfumería (Yanbal y otras marcas).
type StoreSection string

const (
	SectionApparel  StoreSection = "apparel"
	SectionPerfumes StoreSection = "perfumes"
)

const (
	AdminScopeAll      = "all"
	AdminScopeApparel  = "apparel"
	AdminScopePerfumes = "perfumes"
)

var ValidAdminScopes = []string{AdminScopeAll, AdminScopeApparel, AdminScopePerfumes}

// Catálogos de referencia sugeridos para la carga rápida de perfumes.
var PerfumeBrands = []string{
	"Yanbal",
	"Natura",
	"Esika",
	"L'Bel",
	"Cyzone",
	"Avon",
	"Otra",
}

var PerfumeGenders = []string{
	"mujer",
	"hombre",
	"unisex",
}

var PerfumeFragranceTypes = []string{
	"Eau de Parfum",
	"Eau de Toilette",
	"Colonia",
	"Body Splash",
	"Set / Regalo",
	"Crema / Cuidado",
	"Otro",
}
