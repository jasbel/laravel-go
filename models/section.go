package models

// StoreSection separa las líneas del negocio dentro de la misma aplicación:
// la tienda textil (Hilo), los juguetes diminutos y la sección de perfumería.
type StoreSection string

const (
	SectionApparel  StoreSection = "apparel"
	SectionToys     StoreSection = "toys"
	SectionPerfumes StoreSection = "perfumes"
)

const (
	AdminScopeAll      = "all"
	AdminScopeApparel  = "apparel"
	AdminScopeToys     = "toys"
	AdminScopePerfumes = "perfumes"
)

var ValidAdminScopes = []string{AdminScopeAll, AdminScopeApparel, AdminScopeToys, AdminScopePerfumes}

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
