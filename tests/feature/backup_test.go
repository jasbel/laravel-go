package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"

	"app/tests"
)

func TestABackupLandsOnTheBackupsDisk(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("backups"))

	client.Command("db:backup").AssertSuccessful().AssertErrorOutputContains("on the backups disk")

	if kept := snapshots(t, client); len(kept) != 1 {
		t.Fatalf("the disk holds %v after one backup", kept)
	}
}

func TestBackupsKeepOnlyTheNewestSnapshots(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("backups"))
	disk := client.Disk("backups")

	// Los nombres llevan la fecha, así que el respaldo nuevo queda al final.
	for _, name := range []string{"hilo-20260101-000000.sqlite", "hilo-20260102-000000.sqlite", "otra-cosa.txt"} {
		if err := disk.Put(client.Context(), name, []byte("x")); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}

	client.Command("db:backup --keep=2").AssertSuccessful()

	kept := snapshots(t, client)
	if len(kept) != 2 || kept[0] != "hilo-20260102-000000.sqlite" {
		t.Errorf("the disk keeps %v, which drops the wrong snapshots", kept)
	}
	disk.AssertMissing("hilo-20260101-000000.sqlite")
	disk.AssertExists("otra-cosa.txt")
}

// snapshots are the backups on the disk, oldest first.
func snapshots(t *testing.T, client *laraveltest.Client) []string {
	t.Helper()

	var names []string
	for name, err := range storage.From(client.Context()).Disk("backups").Files(client.Context(), ".") {
		if err != nil {
			t.Fatalf("listing the snapshots: %v", err)
		}
		if strings.HasPrefix(name, "hilo-") {
			names = append(names, name)
		}
	}

	return names
}
