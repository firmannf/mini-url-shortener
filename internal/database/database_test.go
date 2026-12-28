package database

import (
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestMigrateAppliesEachFileOnce(t *testing.T) {
	db, err := Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	files := fstest.MapFS{"migrations/001_a.up.sql": {Data: []byte(`CREATE TABLE a (id INTEGER)`)}}
	for _, want := range []int{1, 0} {
		applied, err := Migrate(t.Context(), db, "demo", files)
		if err != nil {
			t.Fatal(err)
		}
		if len(applied) != want {
			t.Fatalf("applied = %v, want %d file(s)", applied, want)
		}
	}
}

func TestMigrateRollsBackAFailedFile(t *testing.T) {
	db, err := Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	broken := fstest.MapFS{"migrations/001_a.up.sql": {Data: []byte(`CREATE TABLE a (id INTEGER); NOT SQL;`)}}
	if _, err := Migrate(t.Context(), db, "demo", broken); err == nil {
		t.Fatal("broken migration succeeded")
	}
	fixed := fstest.MapFS{"migrations/001_a.up.sql": {Data: []byte(`CREATE TABLE a (id INTEGER);`)}}
	if applied, err := Migrate(t.Context(), db, "demo", fixed); err != nil || len(applied) != 1 {
		t.Fatalf("applied = %v, err = %v", applied, err)
	}
}
