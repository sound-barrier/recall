package db_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io/fs"
	"slices"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"recall/pkg/db"
)

func openMem(t *testing.T) *sql.DB {
	t.Helper()
	d, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if _, err := d.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("fk pragma: %v", err)
	}
	return d
}

// shippedMigrationHashes locks every migration a release has carried. A
// database that recorded a version never runs that file again, so editing a
// shipped file changes fresh installs and leaves every upgraded one behind,
// with nothing to say the two have diverged. Change the schema with a NEW
// pair; when you add one, record its hashes here (sha256sum pkg/db/migrations/*.sql).
var shippedMigrationHashes = map[string]string{
	"0001_baseline.up.sql":   "5852b9624dc4c67c01c7feeb288941cbe1fe0400b3f324cd1715b0e73a67a0a6",
	"0001_baseline.down.sql": "017c85225436580c7ef6dcae89a74cf68a7e1cfa3994d559c7838c6fb031fdf3",
}

func TestShippedMigrations_AreImmutable(t *testing.T) {
	entries, err := fs.ReadDir(db.ShippedMigrationsFS, "migrations")
	if err != nil {
		t.Fatalf("read migrations: %v", err)
	}
	seen := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}
		seen[name] = true
		body, err := fs.ReadFile(db.ShippedMigrationsFS, "migrations/"+name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		sum := sha256.Sum256(body)
		want, locked := shippedMigrationHashes[name]
		switch {
		case !locked:
			t.Errorf("%s is not in shippedMigrationHashes: record its hash %x once the pair is final", name, sum)
		case hex.EncodeToString(sum[:]) != want:
			t.Errorf("%s was edited after it shipped. Upgraded databases already ran it and will "+
				"never see the change; put it in a new migration pair instead", name)
		}
	}
	for name := range shippedMigrationHashes {
		if !seen[name] {
			t.Errorf("shipped migration %s is gone; databases that recorded it still need it", name)
		}
	}
}

// Every shipped pair applies on an empty database and its .down.sql undoes
// it, newest first, leaving nothing behind. A broken rollback fails here
// rather than the first time someone needs it.
func TestShippedMigrations_RoundTrip(t *testing.T) {
	d := openMem(t)
	migs, err := db.LoadMigrations()
	if err != nil {
		t.Fatalf("load migrations: %v", err)
	}
	if len(migs) == 0 {
		t.Fatal("no migrations shipped; the baseline is migration 0001")
	}
	if err := db.EnsureSchemaVersionTable(d); err != nil {
		t.Fatalf("ensureSchemaVersionTable: %v", err)
	}
	for _, m := range migs {
		if err := db.ApplyOne(d, m); err != nil {
			t.Fatalf("apply: %v", err)
		}
	}
	for _, m := range slices.Backward(migs) {
		if err := db.RevertOne(d, m); err != nil {
			t.Fatalf("revert: %v", err)
		}
	}
	left := scalarInt(t, d, `SELECT count(*) FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%' AND name <> 'schema_version'`)
	if left != 0 {
		t.Errorf("%d table(s) survive reverting every migration", left)
	}
}

func TestSplitVersion(t *testing.T) {
	cases := []struct {
		key     string
		wantNum int
		wantOK  bool
	}{
		{"0001_init", 1, true},
		{"0042_add_index", 42, true},
		{"missing_prefix", 0, false},
		{"_no_version", 0, false},
		{"abc_not_numeric", 0, false},
	}
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			n, _, err := db.SplitVersion(c.key)
			if c.wantOK && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !c.wantOK && err == nil {
				t.Errorf("expected error, got nil")
			}
			if c.wantOK && n != c.wantNum {
				t.Errorf("got version %d, want %d", n, c.wantNum)
			}
		})
	}
}

// applyOne + revertOne are framework primitives that have no
// shipped migrations to exercise yet. This test feeds them a
// synthetic in-memory migration so a bad apply / revert path fails
// here before the first real migration lands.
func TestApplyOneAndRevertOne_RoundTripsSyntheticMigration(t *testing.T) {
	d := openMem(t)
	if err := db.EnsureSchemaVersionTable(d); err != nil {
		t.Fatalf("ensureSchemaVersionTable: %v", err)
	}
	m := db.NewMigration(
		9001,
		"synthetic",
		`CREATE TABLE synthetic (id INTEGER PRIMARY KEY)`,
		`DROP TABLE synthetic`,
	)
	if err := db.ApplyOne(d, m); err != nil {
		t.Fatalf("applyOne: %v", err)
	}
	v, err := db.SchemaVersion(d)
	if err != nil {
		t.Fatalf("schemaVersion: %v", err)
	}
	if v != 9001 {
		t.Errorf("schema_version = %d, want 9001", v)
	}
	if err := db.RevertOne(d, m); err != nil {
		t.Fatalf("revertOne: %v", err)
	}
	v, _ = db.SchemaVersion(d)
	if v != 0 {
		t.Errorf("schema_version after revert = %d, want 0", v)
	}
	row := d.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table' AND name='synthetic'`)
	var n int
	if err := row.Scan(&n); err != nil {
		t.Fatalf("probe synthetic: %v", err)
	}
	if n != 0 {
		t.Errorf("synthetic table still exists after revert")
	}
}
