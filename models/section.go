package models

// StoreSection separa las líneas del negocio dentro de la misma aplicación:
// la tienda textil (Hilo), los juguetes diminutos, Bazar USA, perfumería y el
// salón de belleza, que no vende productos sino horas de trabajo.
type StoreSection string

const (
	SectionApparel  StoreSection = "apparel"
	SectionToys     StoreSection = "toys"
	SectionBazar    StoreSection = "bazar"
	SectionPerfumes StoreSection = "perfumes"
	SectionSalon    StoreSection = "salon"
)

const (
	AdminScopeAll      = "all"
	AdminScopeApparel  = "apparel"
	AdminScopeToys     = "toys"
	AdminScopeBazar    = "bazar"
	AdminScopePerfumes = "perfumes"
	AdminScopeSalon    = "salon"
	// AdminScopeSalonCashier es la cajera del salón: registra atenciones, cobra y
	// cierra la caja del día, pero no ve comisiones, costos ni utilidad.
	AdminScopeSalonCashier = "salon_cashier"
)

var ValidAdminScopes = []string{AdminScopeAll, AdminScopeApparel, AdminScopeToys, AdminScopeBazar, AdminScopePerfumes, AdminScopeSalon, AdminScopeSalonCashier}

// Estado físico de los artículos variados de Bazar USA (retornos/liquidaciones).
const (
	ConditionNew     = "new"
	ConditionOpenBox = "open_box"
	ConditionUsed    = "used"
)

var ValidProductConditions = []string{ConditionNew, ConditionOpenBox, ConditionUsed}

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
