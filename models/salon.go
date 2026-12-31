package models

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// El salón trabaja en hora de Bolivia. El servidor corre en UTC, así que una
// cita de las 19:00 guardada como instante cae al día siguiente y el balance del
// día la contaría mal. Por eso la agenda y la contabilidad del salón guardan la
// fecha como texto YYYY-MM-DD y la hora como minutos desde la medianoche.
var salonZone = time.FixedZone("BOT", -4*60*60)

// SalonLocation es la zona horaria del salón. Es un desfase fijo porque Bolivia
// no cambia de hora, así que no depende de la base de zonas del sistema.
func SalonLocation() *time.Location {
	return salonZone
}

// SalonToday es la fecha de hoy en el salón, en el formato en que se guardan las
// fechas operativas.
func SalonToday(ctx context.Context) string {
	return SalonDate(date.Now(ctx))
}

func SalonDate(moment time.Time) string {
	return moment.In(salonZone).Format(time.DateOnly)
}

// SalonMinuteOfDay es qué minuto del día es ahora en el salón, que es con lo que
// el motor de disponibilidad decide si un horario de hoy ya pasó.
func SalonMinuteOfDay(moment time.Time) int64 {
	local := moment.In(salonZone)

	return int64(local.Hour()*60 + local.Minute())
}

// SalonClock escribe un minuto del día como lo lee una persona: 570 → «09:30».
func SalonClock(minute int64) string {
	return fmt.Sprintf("%02d:%02d", minute/60, minute%60)
}

// SalonMinutes lee un reloj de la pantalla («09:30», que es lo que manda un
// <input type="time">) como los minutos desde la medianoche que guarda la base.
// El segundo valor es falso cuando el texto no es una hora del día.
func SalonMinutes(clock string) (int64, bool) {
	parsed, err := time.Parse("15:04", strings.TrimSpace(clock))
	if err != nil {
		return 0, false
	}

	return int64(parsed.Hour()*60 + parsed.Minute()), true
}

// SalonWeekday es el día de la semana de una fecha del salón (0 domingo .. 6
// sábado), o -1 cuando la fecha no se puede leer.
func SalonWeekday(day string) int64 {
	parsed, err := time.ParseInLocation(time.DateOnly, day, salonZone)
	if err != nil {
		return -1
	}

	return int64(parsed.Weekday())
}

// IsSalonDate reporta si el texto es una fecha del calendario en el formato que
// guarda el salón.
func IsSalonDate(day string) bool {
	_, err := time.ParseInLocation(time.DateOnly, day, salonZone)

	return err == nil
}

// SalonRange normaliza el rango de un informe: lo que no sea una fecha cae en el
// mes en curso, y un desde mayor que el hasta se invierte, para que la consulta
// siempre reciba un rango sensato aunque la pantalla mande cualquier cosa.
func SalonRange(ctx context.Context, from, to string) (string, string) {
	start, end := SalonMonthStart(ctx), SalonToday(ctx)
	if IsSalonDate(from) {
		start = from
	}
	if IsSalonDate(to) {
		end = to
	}
	if start > end {
		start, end = end, start
	}

	return start, end
}

// SalonMonthStart es el primer día del mes en curso en el salón.
func SalonMonthStart(ctx context.Context) string {
	today := SalonToday(ctx)

	return today[:8] + "01"
}

// SalonWeek son los siete días de la semana de pago que contiene la fecha, con
// startsOn como primer día (0 domingo .. 6 sábado).
func SalonWeek(day string, startsOn int64) (from, to string) {
	parsed, err := time.ParseInLocation(time.DateOnly, day, salonZone)
	if err != nil {
		return day, day
	}
	back := (int64(parsed.Weekday()) - startsOn + 7) % 7
	start := parsed.AddDate(0, 0, -int(back))

	return start.Format(time.DateOnly), start.AddDate(0, 0, 6).Format(time.DateOnly)
}

// SalonWeekdayNames son los días como los muestra la agenda, en el orden en que
// los guarda la base: el índice es el valor de la columna weekday.
var SalonWeekdayNames = []string{"Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado"}

// SalonServiceCategories agrupa los servicios como los piensa el salón.
var SalonServiceCategories = []string{
	"Cabello",
	"Uñas",
	"Cejas y Pestañas",
	"Maquillaje",
	"Tratamientos",
	"Otro",
}

// SalonService es algo que el salón hace y cobra: dura un rato, tiene precio de
// lista y puede pedir una seña para reservarlo por internet.
type SalonService struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	Category        string          `json:"category"`
	Description     *string         `json:"description"`
	ImagePath       *string         `json:"image_path"`
	DurationMinutes int64           `json:"duration_minutes"`
	Price           numeric.Decimal `json:"price"`
	DepositAmount   numeric.Decimal `json:"deposit_amount" db:",default"`
	MaterialCost    numeric.Decimal `json:"material_cost" db:",default"`
	// DefaultCommissionRate manda sobre el porcentaje de la especialista cuando el
	// servicio paga distinto, como un tratamiento donde el insumo es casi todo.
	DefaultCommissionRate *numeric.Decimal `json:"default_commission_rate"`
	// DefaultCommissionAmount es lo mismo en bolivianos fijos; va uno u otro.
	DefaultCommissionAmount *numeric.Decimal `json:"default_commission_amount"`
	Active                  bool             `json:"active" db:",default"`
	Public                  bool             `json:"public" db:",default"`
	SortOrder               int64            `json:"sort_order" db:",default"`
	CreatedAt               time.Time        `json:"created_at"`
	UpdatedAt               time.Time        `json:"updated_at"`
}

// SalonStylist es quien atiende: cobra un porcentaje de comisión por cada
// servicio que hace.
type SalonStylist struct {
	ID                   int64           `json:"id"`
	Name                 string          `json:"name"`
	Phone                *string         `json:"phone"`
	Specialty            *string         `json:"specialty"`
	Color                string          `json:"color" db:",default"`
	CommissionRate       numeric.Decimal `json:"commission_rate" db:",default"`
	Active               bool            `json:"active" db:",default"`
	AcceptsOnlineBooking bool            `json:"accepts_online_booking" db:",default"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`

	Hours []SalonStylistHours `json:"hours,omitzero" model:"has_many,foreign_key=stylist_id"`
	// Services hay que cargarlo antes de preguntar Does o ServiceTerms.
	Services []SalonStylistService `json:"services,omitzero" model:"has_many,foreign_key=stylist_id"`
}

// ServiceTerms es lo acordado con ella para un servicio, si está en su lista.
func (s SalonStylist) ServiceTerms(serviceID int64) (SalonStylistService, bool) {
	for _, terms := range s.Services {
		if terms.ServiceID == serviceID {
			return terms, true
		}
	}

	return SalonStylistService{}, false
}

// Does reporta si hace el servicio. Sin lista cargada hace todo, para que nadie
// desaparezca de la agenda antes de que la dueña anote sus servicios.
func (s SalonStylist) Does(serviceID int64) bool {
	_, listed := s.ServiceTerms(serviceID)

	return listed || len(s.Services) == 0
}

// SalonStylistService es un servicio que una especialista hace y lo que gana por
// él: un porcentaje o un monto fijo. Sin ninguno, gana lo que diga el servicio o
// su ficha.
type SalonStylistService struct {
	ID               int64            `json:"id"`
	StylistID        int64            `json:"stylist_id"`
	ServiceID        int64            `json:"service_id"`
	CommissionRate   *numeric.Decimal `json:"commission_rate"`
	CommissionAmount *numeric.Decimal `json:"commission_amount"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

func (s SalonStylist) WhatsApp() string {
	if s.Phone == nil {
		return ""
	}

	return WhatsAppLink(*s.Phone)
}

// SalonStylistHours es el horario de una especialista en un día de la semana, con
// su rato de almuerzo si lo tiene.
type SalonStylistHours struct {
	ID            int64  `json:"id"`
	StylistID     int64  `json:"stylist_id"`
	Weekday       int64  `json:"weekday"`
	StartMin      int64  `json:"start_min"`
	EndMin        int64  `json:"end_min"`
	BreakStartMin *int64 `json:"break_start_min"`
	BreakEndMin   *int64 `json:"break_end_min"`
	Active        bool   `json:"active" db:",default"`

	Stylist *SalonStylist `json:"stylist,omitzero" model:"belongs_to"`
}

// El nombre de la tabla se dice a mano porque «Hours» ya está en plural y la
// convención le agregaría otra terminación.
func (SalonStylistHours) TableName() string {
	return "salon_stylist_hours"
}

func (h SalonStylistHours) HasBreak() bool {
	return h.BreakStartMin != nil && h.BreakEndMin != nil && *h.BreakEndMin > *h.BreakStartMin
}

// SalonBlock es un rato en que no se atiende: el día libre de una especialista, una
// capacitación, o el cierre de todo el salón cuando no lleva especialista.
type SalonBlock struct {
	ID        int64      `json:"id"`
	StylistID *int64     `json:"stylist_id"`
	BlockDate string     `json:"block_date"`
	StartMin  *int64     `json:"start_min"`
	EndMin    *int64     `json:"end_min"`
	Reason    *string    `json:"reason"`
	CreatedAt *time.Time `json:"created_at"`

	Stylist *SalonStylist `json:"stylist,omitzero" model:"belongs_to"`
}

// IsWholeDay reporta si el bloqueo tapa el día entero, que es como se carga un
// feriado o el día libre de alguien.
func (b SalonBlock) IsWholeDay() bool {
	return b.StartMin == nil || b.EndMin == nil
}

// Covers reporta si el bloqueo tapa el rato [start, end).
func (b SalonBlock) Covers(start, end int64) bool {
	if b.IsWholeDay() {
		return true
	}

	return start < *b.EndMin && *b.StartMin < end
}
