package commands

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/storage"
)

// El disco donde viven los respaldos: una carpeta en desarrollo, un bucket de R2
// en producción, para que un disco roto no se lleve la base de datos y su única
// copia al mismo tiempo.
const backupDisk = "backups"

// BackupDB snapshots the SQLite database. The store lives in one file, so a
// corrupted disk or a bad deploy costs everything unless a copy exists.
type BackupDB struct {
	keep int
}

func (*BackupDB) Name() string        { return "db:backup" }
func (*BackupDB) Description() string { return "Snapshot the SQLite database onto the backups disk" }

func (b *BackupDB) Flags(flags *flag.FlagSet) {
	flags.IntVar(&b.keep, "keep", 14, "How many `snapshots` to keep")
}

func (b *BackupDB) Run(ctx context.Context, c *console.Console) error {
	name, err := BackupDatabase(ctx, b.keep)
	if err != nil {
		return err
	}

	c.Successf("Database snapshot written to %s on the %s disk.", name, backupDisk)

	return nil
}

// BackupDatabase copies the database onto the backups disk and deletes the
// oldest snapshots. SQLite can only vacuum into a path on the server, so the
// snapshot is written beside the application first and streamed from there.
func BackupDatabase(ctx context.Context, keep int) (string, error) {
	name := "hilo-" + date.Now(ctx).Format("20060102-150405") + ".sqlite"

	local, err := os.MkdirTemp("", "hilo-backup")
	if err != nil {
		return "", fmt.Errorf("creating the directory for the snapshot: %w", err)
	}
	defer os.RemoveAll(local)

	path := filepath.Join(local, name)
	if err := vacuumInto(ctx, path); err != nil {
		return "", fmt.Errorf("backing up the database: %w", err)
	}

	snapshot, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("reading the snapshot: %w", err)
	}
	defer snapshot.Close()

	if err := storage.Use(backupDisk).WriteStream(ctx, name, snapshot); err != nil {
		return "", fmt.Errorf("storing the snapshot: %w", err)
	}

	if err := pruneSnapshots(ctx, keep); err != nil {
		return name, err
	}

	return name, nil
}

// vacuumInto writes a consistent copy of the database to path while the store
// keeps serving. It opens its own connection because SQLite refuses to vacuum
// from inside a transaction, and the scheduler runs this beside live requests.
func vacuumInto(ctx context.Context, path string) error {
	cfg := config.From(ctx)

	conn, err := db.Open(db.Config{URL: cfg.Database.URL, BasePath: cfg.App.BasePath}, sqlite.Driver)
	if err != nil {
		return err
	}
	defer conn.Close()

	_, err = conn.Exec(ctx, "VACUUM INTO ?", path)

	return err
}

// pruneSnapshots keeps the newest ones. Snapshot names start with their
// timestamp, so they sort oldest first.
func pruneSnapshots(ctx context.Context, keep int) error {
	disk := storage.Use(backupDisk)

	var names []string
	for name, err := range disk.Files(ctx, ".") {
		if err != nil {
			return fmt.Errorf("listing the snapshots: %w", err)
		}
		if strings.HasPrefix(name, "hilo-") && strings.HasSuffix(name, ".sqlite") {
			names = append(names, name)
		}
	}

	slices.Sort(names)
	for _, name := range names[:max(0, len(names)-keep)] {
		if err := disk.Delete(ctx, name); err != nil {
			return fmt.Errorf("deleting the old snapshot %s: %w", name, err)
		}
	}

	return nil
}
