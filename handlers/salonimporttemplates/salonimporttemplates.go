// Package salonimporttemplates descarga la plantilla de Excel de cada
// importación: sus columnas, una fila de ejemplo, listas para elegir donde el
// valor es uno de pocos, y una hoja que explica cada columna.
package salonimporttemplates

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"

	"github.com/xuri/excelize/v2"

	"go.laravel.com/web"

	"app/actions"
)

// Filas de la plantilla que traen la lista para elegir. Más que esto no entra
// en una importación igual.
const templateRows = 2000

const (
	dataSheet = "Plantilla"
	helpSheet = "Instrucciones"
	// Las opciones de cada lista viven en una hoja escondida: una lista escrita
	// dentro de la validación no admite más de 255 letras.
	listSheet = "Listas"
)

func Show(r *web.Request) *web.Response {
	kind := r.PathValue("kind")
	columns, ok := actions.SalonImportColumns[kind]
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	book, err := workbook(columns)
	if err != nil {
		return web.Fail(err)
	}
	defer book.Close()

	var file bytes.Buffer
	if err := book.Write(&file); err != nil {
		return web.Fail(err)
	}

	name := "plantilla-" + strings.ToLower(actions.SalonImportLabels[kind]) + ".xlsx"

	return web.Attachment(name, bytes.NewReader(file.Bytes()))
}

func workbook(columns []actions.SalonImportColumn) (*excelize.File, error) {
	book := excelize.NewFile()
	if err := book.SetSheetName("Sheet1", dataSheet); err != nil {
		return nil, err
	}
	if _, err := book.NewSheet(helpSheet); err != nil {
		return nil, err
	}
	if _, err := book.NewSheet(listSheet); err != nil {
		return nil, err
	}

	required, err := book.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1F2A44"}},
	})
	if err != nil {
		return nil, err
	}
	optional, err := book.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"E8E1D3"}},
	})
	if err != nil {
		return nil, err
	}
	// Texto, para que Excel no le quite ceros ni convierta un celular en 7,07E+07.
	text, err := book.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return nil, err
	}

	lists := 0
	for index, column := range columns {
		letter, err := excelize.ColumnNumberToName(index + 1)
		if err != nil {
			return nil, err
		}

		style := optional
		if column.Required {
			style = required
		}
		if err := book.SetCellStr(dataSheet, letter+"1", column.Name); err != nil {
			return nil, err
		}
		if err := book.SetCellStyle(dataSheet, letter+"1", letter+"1", style); err != nil {
			return nil, err
		}
		if err := book.SetCellStr(dataSheet, letter+"2", column.Example); err != nil {
			return nil, err
		}
		if err := book.SetColWidth(dataSheet, letter, letter, float64(max(len(column.Name), len(column.Example), 12)+4)); err != nil {
			return nil, err
		}
		if column.Name == "celular" {
			if err := book.SetColStyle(dataSheet, letter, text); err != nil {
				return nil, err
			}
		}

		if len(column.Options) > 0 {
			lists++
			list, err := excelize.ColumnNumberToName(lists)
			if err != nil {
				return nil, err
			}
			for row, option := range column.Options {
				if err := book.SetCellStr(listSheet, fmt.Sprintf("%s%d", list, row+1), option); err != nil {
					return nil, err
				}
			}

			validation := excelize.NewDataValidation(true)
			validation.Sqref = fmt.Sprintf("%s2:%s%d", letter, letter, templateRows)
			validation.SetSqrefDropList(fmt.Sprintf("%s!$%s$1:$%s$%d", listSheet, list, list, len(column.Options)))
			validation.SetError(excelize.DataValidationErrorStyleStop, "Valor no válido", "Elige "+column.Name+" de la lista.")
			if err := book.AddDataValidation(dataSheet, validation); err != nil {
				return nil, err
			}
		}
	}
	if err := book.SetPanes(dataSheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return nil, err
	}
	if err := book.SetSheetVisible(listSheet, false); err != nil {
		return nil, err
	}

	if err := help(book, columns, required); err != nil {
		return nil, err
	}

	return book, nil
}

// help escribe la hoja que explica cada columna, para llenar la plantilla sin
// tener la pantalla del sistema al lado.
func help(book *excelize.File, columns []actions.SalonImportColumn, header int) error {
	rows := [][]string{
		{"Llena la hoja «Plantilla»: una fila por registro. La fila 2 es un ejemplo, bórrala o escribe encima."},
		{"Las columnas en azul son obligatorias. Donde aparece una flecha, elige de la lista."},
		{},
		{"Columna", "¿Obligatoria?", "Qué va", "Opciones"},
	}
	for _, column := range columns {
		must := "no"
		if column.Required {
			must = "sí"
		}
		rows = append(rows, []string{column.Name, must, column.Hint, strings.Join(column.Options, ", ")})
	}

	for index, row := range rows {
		cell := fmt.Sprintf("A%d", index+1)
		values := make([]any, len(row))
		for i, value := range row {
			values[i] = value
		}
		if err := book.SetSheetRow(helpSheet, cell, &values); err != nil {
			return err
		}
	}
	if err := book.SetCellStyle(helpSheet, "A4", "D4", header); err != nil {
		return err
	}
	if err := book.SetColWidth(helpSheet, "A", "B", 18); err != nil {
		return err
	}
	if err := book.SetColWidth(helpSheet, "C", "D", 60); err != nil {
		return err
	}
	return nil
}
