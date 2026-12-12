package commands

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

// DBInfo answers which database file the application has open and what is
// inside it. Asking SQLite by hand is how a healthy store looks empty:
// `sqlite3 ruta/que/no/existe` creates that file instead of failing, and then
// every query answers `no such table`. This command cannot make that mistake,
// because it asks the connection the application is already using.
type DBInfo struct{}

func (*DBInfo) Name() string { return "db:info" }

func (*DBInfo) Description() string {
	return "Show which database file the application is using, and what is inside it"
}

func (*DBInfo) Flags(*flag.FlagSet) {}

// Las tablas que distinguen la base de la tienda de una vacía. `jobs` y
// `failed_jobs` van en la lista porque son lo primero que se mira cuando un
// correo no llega.
var countedTables = []string{"users", "products", "orders", "jobs", "failed_jobs"}

func (*DBInfo) Run(ctx context.Context, c *console.Console) error {
	path, err := databasePath(ctx)
	if err != nil {
		return err
	}

	rows := [][]string{{"Archivo", path}}

	// El tamaño va aparte porque es lo que delata un archivo recién creado: una
	// base de 0 bytes es un archivo vacío, no una tienda sin pedidos.
	if info, err := os.Stat(path); err == nil {
		rows = append(rows, []string{"Tamaño", fmt.Sprintf("%.1f MiB", float64(info.Size())/(1<<20))})
	} else {
		rows = append(rows, []string{"Tamaño", "no se pudo leer: " + err.Error()})
	}

	mode, err := db.SelectOne[string](ctx, "pragma journal_mode")
	if err != nil {
		return fmt.Errorf("reading the journal mode: %w", err)
	}
	rows = append(rows, []string{"journal_mode", mode})

	for _, table := range countedTables {
		// La tabla la nombra esta lista, no nadie de afuera, así que concatenarla
		// no abre ninguna puerta.
		count, err := db.SelectOne[int64](ctx, "select count(*) from "+table)
		if err != nil {
			if strings.Contains(err.Error(), "no such table") {
				rows = append(rows, []string{table, "la tabla no existe"})
				continue
			}

			return fmt.Errorf("counting %s: %w", table, err)
		}

		rows = append(rows, []string{table, fmt.Sprintf("%d", count)})
	}

	c.Table([]string{"Qué", "Valor"}, rows)

	return nil
}

// databasePath asks the open connection for the file it attached, which is the
// one answer that cannot disagree with what the application is reading.
func databasePath(ctx context.Context) (string, error) {
	type attached struct {
		Name string
		File string
	}

	bases, err := db.Select[attached](ctx, "pragma database_list")
	if err != nil {
		return "", fmt.Errorf("asking the connection for its database: %w", err)
	}

	for _, base := range bases {
		if base.Name == "main" {
			return base.File, nil
		}
	}

	return "", fmt.Errorf("the connection has no main database attached")
}
