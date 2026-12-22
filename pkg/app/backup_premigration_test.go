package app_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"recall/pkg/app"
	"recall/pkg/db"
	"recall/pkg/snapshot"
)

// The first launch of a migration-aware build migrates every existing
// profile's database. That is the one moment a schema bug could eat a user's
// whole history, so the migration only runs after a VACUUM INTO copy of the
// file has landed in the profile's backups folder, where Settings → Backup &
// Restore can bring it back.

func preMigrationProfile(t *testing.T) (dbFile, backups string) {
	t.Helper()
	profile := filepath.Join(t.TempDir(), "profiles", "default")
	dbFile = filepath.Join(profile, "db", "recall.db")
	if err := os.MkdirAll(filepath.Dir(dbFile), 0o750); err != nil {
		t.Fatal(err)
	}
	store, err := db.NewSQLStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = raw.Close() }()
	if _, err := raw.ExecContext(t.Context(), `DROP TABLE schema_version`); err != nil {
		t.Fatalf("make it a pre-migration database: %v", err)
	}
	return dbFile, filepath.Join(profile, "backups")
}

func TestEnableSnapshotBeforeMigrating_CopiesTheProfileDatabaseFirst(t *testing.T) {
	dbFile, backups := preMigrationProfile(t)
	prev := db.BeforeMigrating
	t.Cleanup(func() { db.BeforeMigrating = prev })
	app.EnableSnapshotBeforeMigrating()

	store, err := db.NewSQLStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	_ = store.Close()

	entries, err := os.ReadDir(backups)
	if err != nil {
		t.Fatalf("read backups: %v", err)
	}
	var snaps []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), snapshot.PreMigrationPrefix) {
			snaps = append(snaps, e.Name())
		}
	}
	if len(snaps) != 1 {
		t.Fatalf("pre-migration snapshots in %s = %v, want exactly one", backups, snaps)
	}
	if err := db.ValidateBackupFile(filepath.Join(backups, snaps[0])); err != nil {
		t.Errorf("the snapshot is not a restorable database: %v", err)
	}
}
