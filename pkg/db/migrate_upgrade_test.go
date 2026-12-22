package db_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"recall/pkg/db"
)

// These tests pin what an UPGRADE does to a real user's database: the case the
// rest of the suite never sees, because every other test opens a fresh file.
// Before migrations went live, every install that predates a schema change was
// either patched by an additive-column list or told to wipe its history.

// snapshotRecorder swaps db.BeforeMigrating for the length of one test and
// records each database path it was asked to snapshot.
func snapshotRecorder(t *testing.T, fail error) *[]string {
	t.Helper()
	var calls []string
	prev := db.BeforeMigrating
	db.BeforeMigrating = func(dbPath string) error {
		calls = append(calls, dbPath)
		return fail
	}
	t.Cleanup(func() { db.BeforeMigrating = prev })
	return &calls
}

func openFile(t *testing.T, path string) *db.SQLStore {
	t.Helper()
	store, err := db.NewSQLStore(path)
	if err != nil {
		t.Fatalf("NewSQLStore(%s): %v", path, err)
	}
	return store
}

func closeStore(t *testing.T, store *db.SQLStore) {
	t.Helper()
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

// legacyDatabase writes what a 0.36 install leaves on disk: today's tables and
// a row of user data, but no record of any migration, because none existed.
func legacyDatabase(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "recall.db")
	store := openFile(t, path)
	raw := db.RawDB(store)
	if _, err := raw.Exec(`INSERT INTO user_match_data (match_key, map) VALUES ('manual:2026-12-01T20:00:00', 'busan')`); err != nil {
		t.Fatalf("seed user data: %v", err)
	}
	if _, err := raw.Exec(`DROP TABLE IF EXISTS schema_version`); err != nil {
		t.Fatalf("strip migration record: %v", err)
	}
	closeStore(t, store)
	return path
}

func versionOf(t *testing.T, path string) int {
	t.Helper()
	d, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer func() { _ = d.Close() }()
	v, err := db.SchemaVersion(d)
	if err != nil {
		t.Fatalf("SchemaVersion: %v", err)
	}
	return v
}

func schemaOf(t *testing.T, path string) map[string]string {
	t.Helper()
	d, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer func() { _ = d.Close() }()
	rows, err := d.Query(`SELECT name, sql FROM sqlite_master
		WHERE name NOT LIKE 'sqlite_%' AND name <> 'schema_version' AND sql IS NOT NULL`)
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var name, stmt string
		if err := rows.Scan(&name, &stmt); err != nil {
			t.Fatalf("scan schema: %v", err)
		}
		out[name] = stmt
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("schema rows: %v", err)
	}
	return out
}

func TestNewSQLStore_FreshDatabaseOpensAtTheLatestVersionWithoutASnapshot(t *testing.T) {
	calls := snapshotRecorder(t, nil)
	path := filepath.Join(t.TempDir(), "recall.db")
	closeStore(t, openFile(t, path))

	if got, want := versionOf(t, path), db.LatestMigrationVersion(); got != want || want < 1 {
		t.Errorf("fresh database at version %d, want the latest shipped (%d, at least 1)", got, want)
	}
	if len(*calls) != 0 {
		t.Errorf("a fresh database was snapshotted %d time(s); it has nothing to protect", len(*calls))
	}
}

// The first launch of a migration-aware build meets every existing install
// with no migration record. It must keep the user's data, take one snapshot
// BEFORE touching the file, and end up shaped exactly like a fresh database.
func TestNewSQLStore_AdoptsAPreMigrationDatabaseAndKeepsItsData(t *testing.T) {
	path := legacyDatabase(t)
	calls := snapshotRecorder(t, nil)

	store := openFile(t, path)
	var n int
	if err := db.RawDB(store).QueryRow(
		`SELECT count(*) FROM user_match_data WHERE match_key = 'manual:2026-12-01T20:00:00' AND map = 'busan'`,
	).Scan(&n); err != nil {
		t.Fatalf("read user data: %v", err)
	}
	closeStore(t, store)

	if n != 1 {
		t.Errorf("user data rows after upgrade = %d, want 1", n)
	}
	if len(*calls) != 1 || (*calls)[0] != path {
		t.Errorf("snapshot calls = %q, want exactly one for %s", *calls, path)
	}
	if got := versionOf(t, path); got != db.LatestMigrationVersion() {
		t.Errorf("upgraded database at version %d, want %d", got, db.LatestMigrationVersion())
	}

	fresh := filepath.Join(t.TempDir(), "fresh.db")
	closeStore(t, openFile(t, fresh))
	adopted, want := schemaOf(t, path), schemaOf(t, fresh)
	for name, stmt := range want {
		if adopted[name] != stmt {
			t.Errorf("%s differs between an upgraded and a fresh database", name)
		}
	}
	if len(adopted) != len(want) {
		t.Errorf("upgraded database has %d schema objects, fresh has %d", len(adopted), len(want))
	}

	*calls = nil
	closeStore(t, openFile(t, path))
	if len(*calls) != 0 {
		t.Errorf("an up-to-date database was snapshotted again (%d calls)", len(*calls))
	}
}

// No snapshot, no migration: a failed copy must leave the file exactly as the
// previous version wrote it, still openable by that version.
func TestNewSQLStore_ASnapshotFailureLeavesTheDatabaseUntouched(t *testing.T) {
	path := legacyDatabase(t)
	snapshotRecorder(t, errors.New("disk full"))

	if store, err := db.NewSQLStore(path); err == nil {
		_ = store.Close()
		t.Fatal("NewSQLStore opened a database it could not snapshot before migrating")
	}
	if got := versionOf(t, path); got != 0 {
		t.Errorf("database at version %d after a refused migration, want 0 (untouched)", got)
	}
}

// A database written by a newer build holds a shape this one cannot know.
// Opening it would let older code write rows the newer schema forbids.
func TestNewSQLStore_RefusesADatabaseFromANewerBuild(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recall.db")
	store := openFile(t, path)
	if _, err := db.RawDB(store).Exec(
		`INSERT INTO schema_version (version, name) VALUES (?, 'from_the_future')`,
		db.LatestMigrationVersion()+1,
	); err != nil {
		t.Fatalf("stamp a newer version: %v", err)
	}
	closeStore(t, store)

	_, err := db.NewSQLStore(path)
	if !errors.Is(err, db.ErrSchemaTooNew) {
		t.Fatalf("NewSQLStore error = %v, want ErrSchemaTooNew", err)
	}
}

// Restore vets a candidate before it replaces the live file. A newer build's
// backup passes integrity_check and has every sentinel table, so without this
// it would be swapped in and then refuse to open: the restore would have
// destroyed the working database to install one this build cannot read.
func TestValidateBackupFile_RefusesASnapshotFromANewerBuild(t *testing.T) {
	path := filepath.Join(t.TempDir(), "newer.db")
	store := openFile(t, path)
	if _, err := db.RawDB(store).Exec(
		`INSERT INTO schema_version (version, name) VALUES (?, 'from_the_future')`,
		db.LatestMigrationVersion()+1,
	); err != nil {
		t.Fatalf("stamp a newer version: %v", err)
	}
	closeStore(t, store)

	err := db.ValidateBackupFile(path)
	if !errors.Is(err, db.ErrInvalidBackup) || !errors.Is(err, db.ErrSchemaTooNew) {
		t.Fatalf("ValidateBackupFile error = %v, want ErrInvalidBackup wrapping ErrSchemaTooNew", err)
	}
}
