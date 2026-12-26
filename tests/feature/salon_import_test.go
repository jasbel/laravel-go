package feature_test

import (
	"bytes"
	"net/url"
	"testing"

	"github.com/xuri/excelize/v2"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

// excelCSV arma un archivo como lo guarda Excel en español: con la marca BOM y
// las columnas separadas por punto y coma.
func excelCSV(lines ...string) []byte {
	content := "\uFEFF"
	for _, line := range lines {
		content += line + "\r\n"
	}

	return []byte(content)
}

func csvFile(name string, content []byte) webtest.File {
	return webtest.File{Field: "file", Name: name, Content: content}
}

func TestSalonImportPreviewsClientsAndSavesOnlyWhenConfirmed(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)
	if err := model.Create(client.Context(), &models.SalonClient{Name: "Ana", Phone: "70711234", FirstSource: models.SalonSourceOther}); err != nil {
		t.Fatal(err)
	}

	file := csvFile("clientas.csv", excelCSV(
		"Nombre;Teléfono;Notas;Origen",
		"Ana Pérez;+591 707 11234;Alérgica al amoníaco;",
		"Beatriz Mamani;71122334;;TikTok",
		"Carla;123;;",
		"Beatriz otra vez;71122334;;",
		";;;",
	))

	client.ActingAs(&owner).Upload("/salon/imports", url.Values{"kind": {"clients"}}, file).AssertValid().
		AssertFlash("import.created", 1).
		AssertFlash("import.updated", 1).
		AssertFlash("import.failed", 2).
		AssertFlash("import.saved", false).
		AssertFlash("import.rows.2.line", 4).
		AssertFlash("import.rows.2.errors.0", "El celular «123» no tiene 8 dígitos.").
		AssertFlash("import.rows.3.errors.0", "Está repetida: es la misma que la fila 3.")

	count, err := model.Query[models.SalonClient]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("la vista previa no debía guardar nada, hay %d clientas", count)
	}

	client.ActingAs(&owner).Upload("/salon/imports", url.Values{"kind": {"clients"}, "confirm": {"1"}}, file).AssertValid().
		AssertFlash("import.saved", true)

	ana, err := model.Query[models.SalonClient]().WhereEq("phone", "70711234").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if ana.Name != "Ana Pérez" || ana.Notes == nil || *ana.Notes != "Alérgica al amoníaco" {
		t.Fatalf("la clienta que ya existía no se actualizó: %+v", ana)
	}
	beatriz, err := model.Query[models.SalonClient]().WhereEq("phone", "71122334").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if beatriz.Name != "Beatriz Mamani" || beatriz.FirstSource != models.SalonSourceTikTok {
		t.Fatalf("la clienta nueva quedó mal: %+v", beatriz)
	}

	log, err := model.Query[models.AuditLog]().WhereEq("subject_type", models.AuditSubjectSalonImport).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if log.UserEmail != owner.Email || log.SubjectLabel != "Clientas · clientas.csv" {
		t.Fatalf("la importación no quedó en la bitácora: %+v", log)
	}
}

func TestSalonImportReadsExcelAmountsAndKeepsWhatIsLeftBlank(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)
	existing := salonService(client, "Corte mujer", 60, "80.00", "20.00")

	client.ActingAs(&owner).Upload("/salon/imports", url.Values{"kind": {"services"}, "confirm": {"1"}}, csvFile("servicios.csv", excelCSV(
		"nombre;categoria;duracion_min;precio;sena",
		"corte MUJER;cabello;45;90,50;",
		"Tinte completo;Cabello;120;1.250,00;100",
		"Uñas acrílicas;Manos;60;150;",
	))).AssertValid().
		AssertFlash("import.created", 1).
		AssertFlash("import.updated", 1).
		AssertFlash("import.failed", 1)

	updated, err := model.Find[models.SalonService](client.Context(), existing.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Price.Cmp(numeric.MustParse("90.50")) != 0 || updated.DurationMinutes != 45 || updated.DepositAmount.Cmp(numeric.MustParse("20")) != 0 {
		t.Fatalf("el servicio debía tomar precio y duración y conservar su seña: %+v", updated)
	}
	dye, err := model.Query[models.SalonService]().WhereEq("name", "Tinte completo").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if dye.Price.Cmp(numeric.MustParse("1250")) != 0 || !dye.Active || !dye.Public {
		t.Fatalf("el servicio nuevo quedó mal: %+v", dye)
	}

	// Las especialistas, con su comisión obligatoria al crearlas.
	client.ActingAs(&owner).Upload("/salon/imports", url.Values{"kind": {"stylists"}, "confirm": {"1"}}, csvFile("equipo.csv", excelCSV(
		"nombre;celular;comision %",
		"Rosa Quispe;707 11 101;40",
		"Marta;;",
	))).AssertValid().
		AssertFlash("import.created", 1).
		AssertFlash("import.rows.1.errors.0", "Falta el porcentaje de comisión.")

	rosa, err := model.Query[models.SalonStylist]().WhereEq("name", "Rosa Quispe").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if rosa.CommissionRate.Cmp(numeric.MustParse("40")) != 0 || rosa.Phone == nil || *rosa.Phone != "70711101" || rosa.Color == "" {
		t.Fatalf("la especialista quedó mal: %+v", rosa)
	}
}

func TestSalonImportProductsLeavesStockWithItsTrail(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)
	cashier := salonCashier(client)
	header := "marca;linea;tono;nombre;unidad;contenido_envase;costo_envase;precio_envase;se_vende;stock_envases"

	client.ActingAs(&owner).Upload("/salon/imports", url.Values{"kind": {"products"}, "confirm": {"1"}}, csvFile("tintes.csv", excelCSV(
		header,
		"Igora Royal;Royal;7.1;Rubio ceniza;gramos;60;45,00;70,00;sí;4",
	))).AssertValid().AssertFlash("import.created", 1)

	product, err := model.Query[models.SalonProduct]().WhereEq("shade", "7.1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if product.Stock.Cmp(numeric.MustParse("240")) != 0 || product.Unit != models.SalonUnitGram || !product.Sellable || product.Category != models.SalonProductDyes {
		t.Fatalf("el producto quedó mal: %+v", product)
	}

	// Volver a subirlo con otro conteo no pisa el stock: deja un ajuste.
	client.ActingAs(&owner).Upload("/salon/imports", url.Values{"kind": {"products"}, "confirm": {"1"}}, csvFile("tintes.csv", excelCSV(
		header,
		"igora royal;Royal;7.1;Rubio Ceniza;g;60;48,00;;;3",
	))).AssertValid().AssertFlash("import.updated", 1)

	product, err = model.Find[models.SalonProduct](client.Context(), product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if product.Stock.Cmp(numeric.MustParse("180")) != 0 || product.PackageCost.Cmp(numeric.MustParse("48")) != 0 || product.PackagePrice.Cmp(numeric.MustParse("70")) != 0 {
		t.Fatalf("la actualización quedó mal: %+v", product)
	}
	movements, err := model.Query[models.SalonStockMovement]().WhereEq("product_id", product.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(movements) != 2 || movements[1].Quantity.Cmp(numeric.MustParse("-60")) != 0 {
		t.Fatalf("el stock debía quedar con su historial: %+v", movements)
	}

	// Un archivo sin las columnas obligatorias se rechaza entero.
	client.ActingAs(&owner).Upload("/salon/imports", url.Values{"kind": {"products"}}, csvFile("malo.csv", excelCSV("marca;nombre", "Igora;Rubio"))).
		AssertInvalid("file")

	client.ActingAs(&owner).Get("/salon/imports").AssertOK().AssertInertia("Salon/Imports/Index")
	client.ActingAs(&owner).Get("/salon/imports/products/template").AssertOK().
		AssertDownload("plantilla-productos.xlsx")
	client.ActingAs(&cashier).Get("/salon/imports").AssertForbidden()
	client.ActingAs(&cashier).Upload("/salon/imports", url.Values{"kind": {"clients"}}, csvFile("x.csv", excelCSV("nombre;celular", "Ana;70711234"))).
		AssertForbidden()
}

func TestSalonImportTakesTheExcelTemplateWithItsLists(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	download := client.ActingAs(&owner).Get("/salon/imports/clients/template").AssertOK().
		AssertDownload("plantilla-clientas.xlsx")
	book, err := excelize.OpenReader(bytes.NewReader([]byte(download.Body)))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	// El origen se elige de una lista, no se escribe.
	validations, err := book.GetDataValidations("Plantilla")
	if err != nil || len(validations) != 1 || validations[0].Sqref != "D2:D2000" {
		t.Fatalf("la columna origen debía traer su lista: %+v, %v", validations, err)
	}

	// La dueña llena la plantilla; el celular queda como número si Excel quiere.
	book.SetCellStr("Plantilla", "A2", "Ana Pérez")
	book.SetCellInt("Plantilla", "B2", 70711234)
	book.SetCellStr("Plantilla", "C2", "")
	book.SetCellStr("Plantilla", "D2", "Llegó al salón")
	book.SetSheetRow("Plantilla", "A3", &[]any{"Lucía Mamani", "70722345", "Tinte 7.1", "TikTok"})
	var filled bytes.Buffer
	if err := book.Write(&filled); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Upload("/salon/imports", url.Values{"kind": {"clients"}, "confirm": {"1"}},
		csvFile("clientas.xlsx", filled.Bytes())).AssertValid()

	ana, err := model.Query[models.SalonClient]().WhereEq("phone", "70711234").First(client.Context())
	if err != nil || ana.Name != "Ana Pérez" || ana.FirstSource != models.SalonSourceWalkIn {
		t.Fatalf("Ana debía entrar desde el Excel: %+v, %v", ana, err)
	}
	if count, _ := model.Query[models.SalonClient]().Count(client.Context()); count != 2 {
		t.Fatalf("debían entrar las dos clientas, hay %d", count)
	}

	// Un Excel antiguo se pide guardar de nuevo.
	client.ActingAs(&owner).From("/salon/imports").Upload("/salon/imports", url.Values{"kind": {"clients"}},
		csvFile("viejo.xls", []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1})).
		AssertInvalidMessage("file", "Ese es un Excel antiguo (.xls). Ábrelo y guárdalo como «Libro de Excel (.xlsx)», o usa la plantilla.")
}
