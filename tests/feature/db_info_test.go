package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

// db:info existe para que nadie tenga que adivinar la ruta de la base en
// producción: adivinarla con sqlite3 crea el archivo que no encuentra, y
// entonces una tienda sana contesta "no such table".
func TestDBInfoNamesTheDatabaseTheApplicationHasOpen(t *testing.T) {
	client := tests.New(t)

	path, err := db.SelectOne[string](client.Context(), "select file from pragma_database_list where name = 'main'")
	if err != nil {
		t.Fatalf("asking the connection for its database: %v", err)
	}

	client.Command("db:info").
		AssertSuccessful().
		AssertOutputContains(path).
		AssertOutputContains("journal_mode")
}

func TestDBInfoCountsTheTablesThatSayTheDatabaseIsNotEmpty(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)

	result := client.Command("db:info").AssertSuccessful()

	for _, table := range []string{"users", "products", "orders", "jobs", "failed_jobs"} {
		result.AssertOutputContains(table)
	}
	result.AssertOutputMissing("la tabla no existe")
}
