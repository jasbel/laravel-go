package actions

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/rules"
)

// Lo que el salón puede subir en lote desde una planilla.
const (
	SalonImportClients  = "clients"
	SalonImportServices = "services"
	SalonImportStylists = "stylists"
	SalonImportProducts = "products"
)

var SalonImportKinds = []string{SalonImportClients, SalonImportServices, SalonImportStylists, SalonImportProducts}

var SalonImportLabels = map[string]string{
	SalonImportClients:  "Clientas",
	SalonImportServices: "Servicios",
	SalonImportStylists: "Especialistas",
	SalonImportProducts: "Productos",
}

// Un archivo de una planilla de salón no pasa de unos miles de filas; más que
// esto es un archivo equivocado.
const salonImportMaxRows = 5000

// SalonImportColumn es una columna de la plantilla: su nombre, otros nombres con
// que la dueña la puede haber escrito, si es obligatoria y un ejemplo.
type SalonImportColumn struct {
	Name     string   `json:"name"`
	Aliases  []string `json:"-"`
	Required bool     `json:"required"`
	Example  string   `json:"example"`
	Hint     string   `json:"hint"`
	// Options son los valores que se eligen de una lista en la plantilla de
	// Excel; sin ellas la celda es libre.
	Options []string `json:"options,omitempty"`
}

var salonYesNo = []string{"sí", "no"}

func salonSourceOptions() []string {
	labels := make([]string, 0, len(models.SalonSources))
	for _, source := range models.SalonSources {
		labels = append(labels, models.SalonSourceLabels[source])
	}

	return labels
}

func salonProductCategoryOptions() []string {
	labels := make([]string, 0, len(models.SalonProductCategories))
	for _, category := range models.SalonProductCategories {
		labels = append(labels, models.SalonProductCategoryLabels[category])
	}

	return labels
}

// SalonImportColumns son las columnas de cada plantilla, en el orden en que
// salen en el archivo de ejemplo.
var SalonImportColumns = map[string][]SalonImportColumn{
	SalonImportClients: {
		{Name: "nombre", Required: true, Example: "Ana Pérez", Hint: "Nombre de la clienta."},
		{Name: "celular", Aliases: []string{"telefono", "whatsapp", "cel"}, Required: true, Example: "70711234", Hint: "WhatsApp de 8 dígitos. Con él se reconoce si ya existe."},
		{Name: "notas", Aliases: []string{"nota", "ficha", "observaciones"}, Example: "Alérgica al amoníaco", Hint: "Ficha técnica: alergias, fórmula de tinte…"},
		{Name: "origen", Aliases: []string{"como llego", "fuente"}, Example: "TikTok", Hint: "Cómo llegó la primera vez.", Options: salonSourceOptions()},
	},
	SalonImportServices: {
		{Name: "nombre", Required: true, Example: "Corte mujer", Hint: "Con él se reconoce si ya existe."},
		{Name: "categoria", Required: true, Example: "Cabello", Hint: strings.Join(models.SalonServiceCategories, ", ") + ".", Options: models.SalonServiceCategories},
		{Name: "duracion_min", Aliases: []string{"duracion", "minutos"}, Required: true, Example: "60", Hint: "Minutos, entre 5 y 600."},
		{Name: "precio", Required: true, Example: "80,00", Hint: "Precio de lista en Bs."},
		{Name: "sena", Aliases: []string{"seña", "anticipo"}, Example: "20,00", Hint: "Seña para reservar por internet. Vacío: 0."},
		{Name: "costo_insumo", Aliases: []string{"insumo", "costo"}, Example: "10,00", Hint: "Lo que gasta en material. Vacío: 0."},
		{Name: "comision_pct", Aliases: []string{"comision", "comision %", "porcentaje"}, Example: "", Hint: "Si el servicio paga una comisión distinta a la de la especialista."},
		{Name: "descripcion", Example: "Lavado, corte y secado", Hint: "Lo que ve la clienta en la vitrina."},
		{Name: "activo", Example: "sí", Hint: "sí o no. Vacío: sí.", Options: salonYesNo},
		{Name: "en_vitrina", Aliases: []string{"publico", "vitrina"}, Example: "sí", Hint: "Si se puede reservar por internet. Vacío: sí.", Options: salonYesNo},
	},
	SalonImportStylists: {
		{Name: "nombre", Required: true, Example: "Rosa Quispe", Hint: "Con él se reconoce si ya existe."},
		{Name: "celular", Aliases: []string{"telefono", "whatsapp"}, Example: "70711101", Hint: "WhatsApp de 8 dígitos."},
		{Name: "especialidad", Example: "Color y mechas", Hint: "Lo que mejor hace."},
		{Name: "comision_pct", Aliases: []string{"comision", "comision %", "porcentaje"}, Required: true, Example: "40", Hint: "Porcentaje que gana por servicio, de 0 a 100."},
		{Name: "activo", Example: "sí", Hint: "sí o no. Vacío: sí.", Options: salonYesNo},
		{Name: "reserva_online", Aliases: []string{"vitrina", "en_vitrina"}, Example: "sí", Hint: "Si las clientas la eligen por internet. Vacío: sí.", Options: salonYesNo},
	},
	SalonImportProducts: {
		{Name: "marca", Required: true, Example: "Igora Royal", Hint: "Marca, línea, tono y nombre juntos reconocen si ya existe."},
		{Name: "linea", Example: "Royal", Hint: "Línea de la marca."},
		{Name: "tono", Example: "7.1", Hint: "Código del tono."},
		{Name: "nombre", Required: true, Example: "Rubio ceniza", Hint: "Cómo lo llama la cajera."},
		{Name: "categoria", Example: "Tintes", Hint: categoryHint(), Options: salonProductCategoryOptions()},
		{Name: "unidad", Required: true, Example: "g", Hint: "g (gramos), ml o u (unidad): en qué se gasta.", Options: models.SalonProductUnits},
		{Name: "contenido_envase", Aliases: []string{"contenido", "envase"}, Required: true, Example: "60", Hint: "Cuánto trae un envase en esa unidad: 60 g un tubo."},
		{Name: "costo_envase", Aliases: []string{"costo"}, Example: "45,00", Hint: "Lo que pagó el salón por envase."},
		{Name: "precio_envase", Aliases: []string{"precio"}, Example: "70,00", Hint: "A cuánto vende el envase."},
		{Name: "se_vende", Aliases: []string{"vendible"}, Example: "sí", Hint: "Si se vende en la caja. Vacío: no.", Options: salonYesNo},
		{Name: "stock_envases", Aliases: []string{"stock", "envases"}, Example: "4", Hint: "Envases que hay hoy. Si ya existía, queda como ajuste por conteo."},
		{Name: "stock_minimo", Aliases: []string{"minimo"}, Example: "60", Hint: "Aviso de stock bajo, en la unidad (g, ml o u)."},
	},
}

func categoryHint() string {
	labels := salonProductCategoryOptions()

	return strings.Join(labels, ", ") + ". Vacío: " + labels[0] + "."
}

// SalonImportRow es lo que pasará con una fila: se crea, se actualiza o no se
// puede por los errores que dice.
type SalonImportRow struct {
	Line   int      `json:"line"`
	Label  string   `json:"label"`
	Action string   `json:"action"`
	Errors []string `json:"errors"`
}

const (
	salonImportCreate = "create"
	salonImportUpdate = "update"
	salonImportError  = "error"
)

// SalonImportResult es la vista previa de un archivo, o el resumen de lo que se
// guardó cuando se confirmó.
type SalonImportResult struct {
	Kind    string           `json:"kind"`
	File    string           `json:"file"`
	Saved   bool             `json:"saved"`
	Created int              `json:"created"`
	Updated int              `json:"updated"`
	Failed  int              `json:"failed"`
	Rows    []SalonImportRow `json:"rows"`
}

// SalonImport es un archivo subido para importar.
type SalonImport struct {
	Kind string
	File string
	Data []byte
	// Save guarda las filas válidas; sin él solo se arma la vista previa.
	Save bool

	By        *models.User
	IP        string
	UserAgent string
}

// ImportSalonSheet lee una planilla y dice qué haría con cada fila. Con Save,
// además guarda las válidas en una sola transacción y deja la importación en la
// bitácora; las filas con error se saltan.
func ImportSalonSheet(ctx context.Context, upload SalonImport) (SalonImportResult, error) {
	result := SalonImportResult{Kind: upload.Kind, File: upload.File, Rows: []SalonImportRow{}}
	columns, ok := SalonImportColumns[upload.Kind]
	if !ok {
		return result, rules.Fail("kind", "Elige qué vas a importar.")
	}

	sheet, err := readSalonSheet(upload.Data, upload.File, columns)
	if err != nil {
		return result, err
	}

	importer, err := newSalonImporter(ctx, upload)
	if err != nil {
		return result, err
	}

	var writes []func(context.Context) error
	for _, record := range sheet.records {
		row, write := importer.row(record)
		row.Line = record.line
		switch row.Action {
		case salonImportCreate:
			result.Created++
		case salonImportUpdate:
			result.Updated++
		default:
			result.Failed++
		}
		result.Rows = append(result.Rows, row)
		if write != nil {
			writes = append(writes, write)
		}
	}

	if !upload.Save {
		return result, nil
	}
	if len(writes) == 0 {
		return result, rules.Fail("file", "No hay ninguna fila válida para guardar.")
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, write := range writes {
			if err := write(ctx); err != nil {
				return err
			}
		}

		return recordAudit(ctx, auditEntry{
			Action:       models.AuditSalonImport,
			SubjectType:  models.AuditSubjectSalonImport,
			SubjectLabel: SalonImportLabels[upload.Kind] + " · " + upload.File,
			Reason:       fmt.Sprintf("Importación: %d nuevas, %d actualizadas, %d saltadas por error", result.Created, result.Updated, result.Failed),
			Before:       map[string]any{},
			After:        result,
			By:           upload.By,
			IP:           upload.IP,
			UserAgent:    upload.UserAgent,
		})
	})
	if err != nil {
		return result, err
	}
	result.Saved = true

	return result, nil
}

// salonRecord es una fila del archivo con sus valores por columna de la plantilla.
type salonRecord struct {
	line   int
	values map[string]string
}

func (r salonRecord) get(column string) string {
	return strings.TrimSpace(r.values[column])
}

type salonSheet struct {
	records []salonRecord
}

// readSalonSheet lee la planilla, sea un libro de Excel o un CSV. Los
// encabezados se reconocen sin importar mayúsculas, tildes ni espacios.
func readSalonSheet(data []byte, file string, columns []SalonImportColumn) (salonSheet, error) {
	grid, err := salonGrid(data, file)
	if err != nil {
		return salonSheet{}, err
	}
	if len(grid) == 0 {
		return salonSheet{}, rules.Fail("file", "El archivo está vacío.")
	}
	header := grid[0]

	positions := map[string]int{}
	for index, title := range header {
		key := foldHeader(title)
		for _, column := range columns {
			if _, taken := positions[column.Name]; taken {
				continue
			}
			if key == foldHeader(column.Name) || slices.ContainsFunc(column.Aliases, func(alias string) bool { return key == foldHeader(alias) }) {
				positions[column.Name] = index
				break
			}
		}
	}
	var missing []string
	for _, column := range columns {
		if _, found := positions[column.Name]; column.Required && !found {
			missing = append(missing, column.Name)
		}
	}
	if len(missing) > 0 {
		return salonSheet{}, rules.Fail("file", "Al archivo le faltan las columnas: "+strings.Join(missing, ", ")+". Descarga la plantilla para ver cómo va.")
	}

	sheet := salonSheet{}
	for index, fields := range grid[1:] {
		line := index + 2
		if strings.TrimSpace(strings.Join(fields, "")) == "" {
			continue
		}
		if len(sheet.records) == salonImportMaxRows {
			return salonSheet{}, rules.Fail("file", fmt.Sprintf("El archivo tiene más de %d filas. Divídelo en partes.", salonImportMaxRows))
		}

		record := salonRecord{line: line, values: map[string]string{}}
		for name, index := range positions {
			if index < len(fields) {
				record.values[name] = fields[index]
			}
		}
		sheet.records = append(sheet.records, record)
	}
	if len(sheet.records) == 0 {
		return salonSheet{}, rules.Fail("file", "El archivo solo tiene los encabezados: no hay filas para importar.")
	}

	return sheet, nil
}

// Las primeras letras de cada formato: un .xlsx es un ZIP y un .xls viejo es un
// documento OLE.
var (
	zipMagic = []byte("PK\x03\x04")
	oleMagic = []byte{0xD0, 0xCF, 0x11, 0xE0}
)

// salonGrid deja la planilla como filas de texto, sin importar en qué formato
// llegó.
func salonGrid(data []byte, file string) ([][]string, error) {
	switch {
	case bytes.HasPrefix(data, zipMagic):
		return salonWorkbookGrid(data)
	case bytes.HasPrefix(data, oleMagic):
		return nil, rules.Fail("file", "Ese es un Excel antiguo (.xls). Ábrelo y guárdalo como «Libro de Excel (.xlsx)», o usa la plantilla.")
	case strings.HasSuffix(strings.ToLower(file), ".xlsx"):
		return nil, rules.Fail("file", "El Excel está dañado: vuelve a guardarlo o descarga la plantilla.")
	}

	return salonCSVGrid(data)
}

// salonWorkbookGrid lee la primera hoja del libro. Lee el valor guardado y no el
// que se ve, así un monto con formato «Bs 80,00» llega como 80.
func salonWorkbookGrid(data []byte) ([][]string, error) {
	book, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, rules.Fail("file", "No se pudo abrir el Excel: vuelve a guardarlo como .xlsx.")
	}
	defer book.Close()

	sheets := book.GetSheetList()
	if len(sheets) == 0 {
		return nil, rules.Fail("file", "El Excel no tiene hojas.")
	}
	rows, err := book.GetRows(sheets[0], excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, rules.Fail("file", "No se pudo leer la primera hoja del Excel.")
	}
	return rows, nil
}

// salonCSVGrid lee el CSV como lo guarda Excel: en español separa con punto y
// coma, en inglés con coma, y a veces deja la marca BOM al principio.
func salonCSVGrid(data []byte) ([][]string, error) {
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}

	firstLine, _, _ := bytes.Cut(data, []byte("\n"))
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = sniffDelimiter(string(firstLine))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	var grid [][]string
	for {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return grid, nil
		}
		if err != nil {
			if len(grid) == 0 {
				return nil, rules.Fail("file", "No se pudo leer el archivo. Guárdalo desde Excel como «CSV UTF-8» o como .xlsx.")
			}
			return nil, rules.Fail("file", fmt.Sprintf("La fila %d está mal formada: revisa las comillas.", len(grid)+1))
		}
		grid = append(grid, fields)
	}
}

func sniffDelimiter(line string) rune {
	best, count := ',', strings.Count(line, ",")
	for _, candidate := range []rune{';', '\t'} {
		if n := strings.Count(line, string(candidate)); n > count {
			best, count = candidate, n
		}
	}

	return best
}

var accents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")

// fold deja un texto listo para compararlo: sin tildes, sin mayúsculas y sin
// espacios de más.
func fold(text string) string {
	return strings.Join(strings.Fields(accents.Replace(strings.ToLower(text))), " ")
}

func foldHeader(text string) string {
	return strings.NewReplacer(" ", "", "_", "", "%", "pct", "(", "", ")", "", ".", "").Replace(fold(text))
}

var thousands = regexp.MustCompile(`^\d{1,3}(\.\d{3})+$`)

// parseSalonAmount lee un monto como lo deja Excel: «80», «80,50», «1.234,50»,
// «1,234.50» o «Bs 80».
func parseSalonAmount(text string) (numeric.Decimal, bool) {
	text = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(text), "Bs."), "Bs"))
	text = strings.ReplaceAll(text, " ", "")
	if text == "" {
		return numeric.Decimal{}, false
	}

	comma, dot := strings.LastIndex(text, ","), strings.LastIndex(text, ".")
	switch {
	case comma >= 0 && dot >= 0 && comma > dot:
		text = strings.ReplaceAll(text, ".", "")
		text = strings.Replace(text, ",", ".", 1)
	case comma >= 0 && dot >= 0:
		text = strings.ReplaceAll(text, ",", "")
	case comma >= 0:
		text = strings.Replace(text, ",", ".", 1)
	case thousands.MatchString(text):
		text = strings.ReplaceAll(text, ".", "")
	}

	amount, err := numeric.Parse(text)
	if err != nil {
		return numeric.Decimal{}, false
	}

	return amount, true
}

// parseSalonFlag lee un sí o un no como lo escribe una persona.
func parseSalonFlag(text string) (bool, bool) {
	switch fold(text) {
	case "si", "s", "x", "1", "true", "verdadero", "yes":
		return true, true
	case "no", "n", "0", "false", "falso":
		return false, true
	}

	return false, false
}

// salonImporter valida y escribe las filas de un tipo. Conoce lo que ya existe
// para decir si una fila crea o actualiza, y recuerda las claves que ya vio para
// que el mismo archivo no cree dos veces lo mismo.
type salonImporter struct {
	kind string
	by   *models.User
	seen map[string]int

	clients  map[string]models.SalonClient
	services map[string]models.SalonService
	stylists map[string]models.SalonStylist
	products map[string]models.SalonProduct
}

func newSalonImporter(ctx context.Context, upload SalonImport) (*salonImporter, error) {
	importer := &salonImporter{kind: upload.Kind, by: upload.By, seen: map[string]int{}}

	switch upload.Kind {
	case SalonImportClients:
		found, err := model.Query[models.SalonClient]().Get(ctx)
		if err != nil {
			return nil, err
		}
		importer.clients = map[string]models.SalonClient{}
		for _, client := range found {
			importer.clients[client.Phone] = client
		}
	case SalonImportServices:
		found, err := model.Query[models.SalonService]().Get(ctx)
		if err != nil {
			return nil, err
		}
		importer.services = map[string]models.SalonService{}
		for _, service := range found {
			importer.services[fold(service.Name)] = service
		}
	case SalonImportStylists:
		found, err := model.Query[models.SalonStylist]().Get(ctx)
		if err != nil {
			return nil, err
		}
		importer.stylists = map[string]models.SalonStylist{}
		for _, stylist := range found {
			importer.stylists[fold(stylist.Name)] = stylist
		}
	case SalonImportProducts:
		found, err := model.Query[models.SalonProduct]().Get(ctx)
		if err != nil {
			return nil, err
		}
		importer.products = map[string]models.SalonProduct{}
		for _, product := range found {
			importer.products[productKey(product.Brand, deref(product.Line), deref(product.Shade), product.Name)] = product
		}
	}

	return importer, nil
}

// row valida una fila y devuelve qué pasará con ella y la escritura que la
// guarda, que es nil cuando la fila tiene errores.
func (i *salonImporter) row(record salonRecord) (SalonImportRow, func(context.Context) error) {
	var row SalonImportRow
	var write func(context.Context) error
	var key string

	switch i.kind {
	case SalonImportClients:
		key, row, write = i.client(record)
	case SalonImportServices:
		key, row, write = i.service(record)
	case SalonImportStylists:
		key, row, write = i.stylist(record)
	case SalonImportProducts:
		key, row, write = i.product(record)
	}

	if key != "" && len(row.Errors) == 0 {
		if line, repeated := i.seen[key]; repeated {
			row.Errors = append(row.Errors, fmt.Sprintf("Está repetida: es la misma que la fila %d.", line))
		} else {
			i.seen[key] = record.line
		}
	}
	if len(row.Errors) > 0 {
		row.Action = salonImportError
		return row, nil
	}

	return row, write
}

// amount lee una columna de monto: vacía devuelve fallback, mal escrita anota el
// error.
func importAmount(record salonRecord, column string, fallback numeric.Decimal, label string, errs *[]string) numeric.Decimal {
	text := record.get(column)
	if text == "" {
		return fallback
	}
	value, ok := parseSalonAmount(text)
	if !ok {
		*errs = append(*errs, fmt.Sprintf("%s «%s» no es un número.", label, text))
		return fallback
	}
	if value.Sign() < 0 {
		*errs = append(*errs, label+" no puede ser negativo.")
		return fallback
	}

	return value
}

func importFlag(record salonRecord, column string, fallback bool, label string, errs *[]string) bool {
	text := record.get(column)
	if text == "" {
		return fallback
	}
	value, ok := parseSalonFlag(text)
	if !ok {
		*errs = append(*errs, fmt.Sprintf("%s «%s»: escribe sí o no.", label, text))
		return fallback
	}

	return value
}

func importText(record salonRecord, column string, fallback *string, limit int, label string, errs *[]string) *string {
	text := record.get(column)
	if text == "" {
		return fallback
	}
	if len([]rune(text)) > limit {
		*errs = append(*errs, fmt.Sprintf("%s pasa de %d letras.", label, limit))
	}

	return &text
}

func importRate(record salonRecord, column string, fallback *numeric.Decimal, errs *[]string) *numeric.Decimal {
	if record.get(column) == "" {
		return fallback
	}
	value := importAmount(record, column, numeric.Decimal{}, "La comisión", errs)
	if value.Cmp(numeric.FromInt(100)) > 0 {
		*errs = append(*errs, "La comisión debe estar entre 0 y 100.")
	}
	value = models.Bolivianos(value)

	return &value
}

func (i *salonImporter) client(record salonRecord) (string, SalonImportRow, func(context.Context) error) {
	var errs []string
	name := record.get("nombre")
	phone := models.NormalizePhone(record.get("celular"))
	if name == "" {
		errs = append(errs, "Falta el nombre.")
	}
	if len(phone) != 8 {
		errs = append(errs, fmt.Sprintf("El celular «%s» no tiene 8 dígitos.", record.get("celular")))
	}
	source := models.SalonSourceOther
	if text := record.get("origen"); text != "" {
		source = salonSourceFrom(text)
		if source == "" {
			errs = append(errs, fmt.Sprintf("No conozco el origen «%s».", text))
		}
	}

	existing, found := i.clients[phone]
	notes := importText(record, "notas", existing.Notes, 1000, "La nota", &errs)
	row := SalonImportRow{Label: strings.TrimSpace(name + " · " + phone), Errors: errs, Action: salonImportCreate}
	if found {
		row.Action = salonImportUpdate
	}

	return phone, row, func(ctx context.Context) error {
		if found {
			return model.Update(ctx, &existing, db.Values{"name": name, "notes": notes})
		}

		return model.Create(ctx, &models.SalonClient{Name: name, Phone: phone, Notes: notes, FirstSource: source})
	}
}

func salonSourceFrom(text string) string {
	key := fold(text)
	for source, label := range models.SalonSourceLabels {
		if key == source || key == fold(label) {
			return source
		}
	}

	return ""
}

func (i *salonImporter) service(record salonRecord) (string, SalonImportRow, func(context.Context) error) {
	var errs []string
	name := record.get("nombre")
	if name == "" {
		errs = append(errs, "Falta el nombre.")
	} else if len([]rune(name)) > 160 {
		errs = append(errs, "El nombre pasa de 160 letras.")
	}
	existing, found := i.services[fold(name)]

	category := ""
	for _, option := range models.SalonServiceCategories {
		if fold(option) == fold(record.get("categoria")) {
			category = option
		}
	}
	if category == "" {
		errs = append(errs, fmt.Sprintf("La categoría «%s» no existe: usa %s.", record.get("categoria"), strings.Join(models.SalonServiceCategories, ", ")))
	}

	minutes, err := strconv.ParseInt(record.get("duracion_min"), 10, 64)
	if err != nil || minutes < 5 || minutes > 600 {
		errs = append(errs, fmt.Sprintf("La duración «%s» debe ser de 5 a 600 minutos.", record.get("duracion_min")))
	}
	price := numeric.Decimal{}
	if parsed, ok := parseSalonAmount(record.get("precio")); ok && parsed.Sign() > 0 {
		price = models.Bolivianos(parsed)
	} else {
		errs = append(errs, fmt.Sprintf("El precio «%s» debe ser un número mayor a cero.", record.get("precio")))
	}
	deposit := models.Bolivianos(importAmount(record, "sena", existing.DepositAmount, "La seña", &errs))
	if deposit.Cmp(price) > 0 {
		errs = append(errs, "La seña no puede ser mayor al precio.")
	}

	service := existing
	service.Name = name
	service.Category = category
	service.DurationMinutes = minutes
	service.Price = price
	service.DepositAmount = deposit
	service.MaterialCost = models.Bolivianos(importAmount(record, "costo_insumo", existing.MaterialCost, "El costo de insumo", &errs))
	service.DefaultCommissionRate = importRate(record, "comision_pct", existing.DefaultCommissionRate, &errs)
	service.Description = importText(record, "descripcion", existing.Description, 500, "La descripción", &errs)
	service.Active = importFlag(record, "activo", !found || existing.Active, "Activo", &errs)
	service.Public = importFlag(record, "en_vitrina", !found || existing.Public, "En vitrina", &errs)

	row := SalonImportRow{Label: name, Errors: errs, Action: salonImportCreate}
	if found {
		row.Action = salonImportUpdate
	}

	return fold(name), row, func(ctx context.Context) error {
		if found {
			return model.Save(ctx, &service)
		}

		return model.Create(ctx, &service)
	}
}

// Los colores con que la agenda pinta a las especialistas que llegan sin color.
var salonStylistColors = []string{"#b45309", "#0f766e", "#7c3aed", "#be123c", "#1d4ed8", "#4d7c0f"}

func (i *salonImporter) stylist(record salonRecord) (string, SalonImportRow, func(context.Context) error) {
	var errs []string
	name := record.get("nombre")
	if name == "" {
		errs = append(errs, "Falta el nombre.")
	} else if len([]rune(name)) > 120 {
		errs = append(errs, "El nombre pasa de 120 letras.")
	}
	existing, found := i.stylists[fold(name)]

	stylist := existing
	stylist.Name = name
	if text := record.get("celular"); text != "" {
		phone := models.NormalizePhone(text)
		if len(phone) != 8 {
			errs = append(errs, fmt.Sprintf("El celular «%s» no tiene 8 dígitos.", text))
		}
		stylist.Phone = &phone
	}
	stylist.Specialty = importText(record, "especialidad", existing.Specialty, 120, "La especialidad", &errs)

	commission := importRate(record, "comision_pct", nil, &errs)
	switch {
	case commission != nil:
		stylist.CommissionRate = *commission
	case !found:
		errs = append(errs, "Falta el porcentaje de comisión.")
	}
	stylist.Active = importFlag(record, "activo", !found || existing.Active, "Activo", &errs)
	stylist.AcceptsOnlineBooking = importFlag(record, "reserva_online", !found || existing.AcceptsOnlineBooking, "Reserva online", &errs)
	if stylist.Color == "" {
		stylist.Color = salonStylistColors[(len(i.stylists)+len(i.seen))%len(salonStylistColors)]
	}

	row := SalonImportRow{Label: name, Errors: errs, Action: salonImportCreate}
	if found {
		row.Action = salonImportUpdate
	}

	return fold(name), row, func(ctx context.Context) error {
		if found {
			return model.Save(ctx, &stylist)
		}

		return model.Create(ctx, &stylist)
	}
}

func productKey(brand, line, shade, name string) string {
	return fold(brand) + "|" + fold(line) + "|" + fold(shade) + "|" + fold(name)
}

func deref(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}

var salonUnitAliases = map[string]string{
	"g": models.SalonUnitGram, "gr": models.SalonUnitGram, "gramo": models.SalonUnitGram, "gramos": models.SalonUnitGram,
	"ml": models.SalonUnitMilliliter, "mililitro": models.SalonUnitMilliliter, "mililitros": models.SalonUnitMilliliter,
	"u": models.SalonUnitPiece, "un": models.SalonUnitPiece, "unidad": models.SalonUnitPiece, "unidades": models.SalonUnitPiece, "pieza": models.SalonUnitPiece,
}

func (i *salonImporter) product(record salonRecord) (string, SalonImportRow, func(context.Context) error) {
	var errs []string
	brand, name := record.get("marca"), record.get("nombre")
	line, shade := record.get("linea"), record.get("tono")
	if brand == "" {
		errs = append(errs, "Falta la marca.")
	}
	if name == "" {
		errs = append(errs, "Falta el nombre.")
	}
	if len([]rune(brand)) > 60 || len([]rune(line)) > 60 || len([]rune(shade)) > 20 || len([]rune(name)) > 120 {
		errs = append(errs, "La marca o la línea pasan de 60 letras, el tono de 20 o el nombre de 120.")
	}
	key := productKey(brand, line, shade, name)
	existing, found := i.products[key]

	category := models.SalonProductCategories[0]
	if found {
		category = existing.Category
	}
	if text := record.get("categoria"); text != "" {
		category = ""
		for _, option := range models.SalonProductCategories {
			if fold(text) == fold(option) || fold(text) == fold(models.SalonProductCategoryLabels[option]) {
				category = option
			}
		}
		if category == "" {
			errs = append(errs, fmt.Sprintf("La categoría «%s» no existe: usa %s", text, categoryHint()))
		}
	}

	unit, known := salonUnitAliases[fold(record.get("unidad"))]
	if !known {
		errs = append(errs, fmt.Sprintf("La unidad «%s» no existe: usa g, ml o u.", record.get("unidad")))
	}
	size := models.Bolivianos(importAmount(record, "contenido_envase", numeric.Decimal{}, "El contenido del envase", &errs))
	if size.Sign() <= 0 {
		errs = append(errs, "Escribe cuánto trae un envase, como 60 g un tubo.")
	}

	product := existing
	product.Category = category
	product.Brand = brand
	product.Line = optionalPointer(line)
	product.Shade = optionalPointer(shade)
	product.Name = name
	product.Unit = unit
	product.PackageSize = size
	product.PackageCost = models.Bolivianos(importAmount(record, "costo_envase", existing.PackageCost, "El costo del envase", &errs))
	product.PackagePrice = models.Bolivianos(importAmount(record, "precio_envase", existing.PackagePrice, "El precio del envase", &errs))
	product.Sellable = importFlag(record, "se_vende", found && existing.Sellable, "Se vende", &errs)
	product.MinStock = models.Bolivianos(importAmount(record, "stock_minimo", existing.MinStock, "El stock mínimo", &errs))
	if !found {
		product.Active = true
	}

	var counted *numeric.Decimal
	if record.get("stock_envases") != "" {
		packages := importAmount(record, "stock_envases", numeric.Decimal{}, "El stock", &errs)
		value := models.Bolivianos(packages.Mul(size))
		counted = &value
	}

	row := SalonImportRow{Label: product.Label(), Errors: errs, Action: salonImportCreate}
	if found {
		row.Action = salonImportUpdate
	}
	note := "Importado por CSV"
	by := i.by

	return key, row, func(ctx context.Context) error {
		if found {
			if err := model.Save(ctx, &product); err != nil {
				return err
			}
			// El stock de algo que ya existía no se pisa: queda como un ajuste por
			// conteo, con su rastro en el historial del producto.
			if counted == nil || counted.Cmp(product.Stock) == 0 {
				return nil
			}

			return AdjustSalonStock(ctx, &product, *counted, note, by)
		}

		if counted != nil {
			product.Stock = *counted
		}
		if err := model.Create(ctx, &product); err != nil {
			return err
		}
		if product.Stock.Sign() <= 0 {
			return nil
		}

		movement := models.SalonStockMovement{
			ProductID:    product.ID,
			MovementDate: models.SalonToday(ctx),
			Kind:         models.SalonStockAdjust,
			Quantity:     product.Stock,
			UnitCost:     product.UnitCost(),
			Note:         &note,
		}
		if by != nil {
			movement.CreatedByID = &by.ID
		}

		return model.Create(ctx, &movement)
	}
}

func optionalPointer(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}
