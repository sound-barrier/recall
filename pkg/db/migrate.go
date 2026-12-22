package db

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
)

// Migration framework.
//
// The schema is the sequence of versioned pairs under `migrations/`,
// starting from `0001_baseline` (the whole schema as of 0.36). Each
// open applies the pairs newer than the database's recorded version
// (`migrateDatabase`), after a snapshot when the database already
// holds tables. A shipped pair is never edited: a database that
// recorded its version never runs it again, so the change would reach
// fresh installs only. TestShippedMigrations_AreImmutable enforces it.
//
// File-pair conventions:
//
//   - Each migration is a versioned pair under `pkg/db/migrations/`:
//     `NNNN_<name>.up.sql` (forward) and `NNNN_<name>.down.sql`
//     (rollback). The version is the leading integer, parsed as int
//     and applied in ascending order.
//   - Statements inside a single file are split on `-- statement-end`
//     so a syntax error points at exactly one statement
//     (`splitStatements` lives in `schema.go` and is shared).
//   - Each migration runs in its own transaction; partial failure
//     rolls the version forward only if the SQL committed.
//   - Every `.up.sql` requires a paired `.down.sql`.

//go:embed migrations
var migrationsFS embed.FS

// migrationsDir is the directory read out of the migration FS. Named so
// the FS-taking seams below and the embed directive can't drift apart.
const migrationsDir = "migrations"

// ErrSchemaTooNew marks a database whose recorded schema version is newer than
// any migration this build ships: a newer Recall wrote it.
var ErrSchemaTooNew = errors.New("database was written by a newer version of Recall")

// BeforeMigrating, when set, is called with the database's path before any
// pending migration touches a database that already holds tables, and an
// error from it stops the open with the file untouched. The app wires it to a
// VACUUM INTO snapshot (pkg/snapshot imports this package, so the dependency
// can only run this way); nil skips the snapshot, as tests and tools do.
var BeforeMigrating func(dbPath string) error

// schemaVersion returns the highest applied migration version, or
// 0 if the schema_version table doesn't exist yet.
func schemaVersion(d *sql.DB) (int, error) {
	row := d.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name='schema_version'`)
	var name string
	if err := row.Scan(&name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("probe schema_version: %w", err)
	}
	var v sql.NullInt64
	if err := d.QueryRow(`SELECT MAX(version) FROM schema_version`).Scan(&v); err != nil {
		return 0, fmt.Errorf("read schema_version: %w", err)
	}
	if !v.Valid {
		return 0, nil
	}
	return int(v.Int64), nil
}

// migration is one parsed file pair.
type migration struct {
	version int
	name    string
	up      string
	down    string
}

// foldMigrationFile classifies one migrations/ entry by its
// .up.sql/.down.sql suffix and folds its body into the pair keyed by
// the shared `NNNN_<name>` stem. Non-SQL entries are skipped.
func foldMigrationFile(fsys fs.FS, byKey map[string]*migration, name string) error {
	var dir string
	switch {
	case strings.HasSuffix(name, ".up.sql"):
		dir = "up"
	case strings.HasSuffix(name, ".down.sql"):
		dir = "down"
	default:
		return nil
	}
	key := strings.TrimSuffix(name, "."+dir+".sql")
	num, _, err := splitVersion(key)
	if err != nil {
		return fmt.Errorf("parse %q: %w", name, err)
	}
	body, err := fs.ReadFile(fsys, migrationsDir+"/"+name)
	if err != nil {
		return fmt.Errorf("read %s: %w", name, err)
	}
	m, ok := byKey[key]
	if !ok {
		m = &migration{version: num, name: key}
		byKey[key] = m
	}
	if dir == "up" {
		m.up = string(body)
	} else {
		m.down = string(body)
	}
	return nil
}

// loadMigrationsFrom reads + parses every migration pair from an FS, sorted
// by version ascending. Returns an empty slice when no migration files have
// shipped yet (the pre-1.0 state). Errors when any `.up.sql` lacks a paired
// `.down.sql` (or vice-versa) or the filename doesn't parse as
// `NNNN_<name>.{up,down}.sql`.
//
// Production always passes the embedded FS; taking one as a parameter is the
// seam the framework's tests drive with synthetic pairs, so the pairing,
// version-parsing, and ordering rules are exercised before the first real
// migration depends on them.
func loadMigrationsFrom(fsys fs.FS) ([]migration, error) {
	entries, err := fs.ReadDir(fsys, migrationsDir)
	if err != nil {
		return nil, fmt.Errorf("read migrations dir: %w", err)
	}
	byKey := map[string]*migration{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if err := foldMigrationFile(fsys, byKey, e.Name()); err != nil {
			return nil, err
		}
	}
	out := make([]migration, 0, len(byKey))
	for _, m := range byKey {
		if m.up == "" {
			return nil, fmt.Errorf("migration %s: missing .up.sql", m.name)
		}
		if m.down == "" {
			return nil, fmt.Errorf("migration %s: missing .down.sql", m.name)
		}
		out = append(out, *m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].version < out[j].version })
	return out, nil
}

func splitVersion(key string) (int, string, error) {
	// key shape: "NNNN_<name>"
	idx := strings.Index(key, "_")
	if idx <= 0 {
		return 0, "", errors.New("missing version prefix")
	}
	num, err := strconv.Atoi(key[:idx])
	if err != nil {
		return 0, "", fmt.Errorf("non-numeric version: %w", err)
	}
	return num, key[idx+1:], nil
}

// ensureKnownVersion refuses a database whose recorded version is newer than
// any migration this build ships.
func ensureKnownVersion(d *sql.DB) error {
	migs, err := loadMigrationsFrom(migrationsFS)
	if err != nil {
		return err
	}
	current, err := schemaVersion(d)
	if err != nil {
		return err
	}
	return refuseNewer(current, latestVersion(migs))
}

func refuseNewer(current, latest int) error {
	if current > latest {
		return fmt.Errorf("%w: it is at schema version %d and this build knows up to %d; "+
			"update Recall to open it", ErrSchemaTooNew, current, latest)
	}
	return nil
}

// baselineName is migration 0001, the schema as it stood when migrations went
// live. Applying it also adopts a database written before then.
const baselineName = "0001_baseline"

// latestVersion is the highest version among the given migrations.
func latestVersion(migs []migration) int {
	if len(migs) == 0 {
		return 0
	}
	return migs[len(migs)-1].version
}

// migrateDatabase brings the database at path up to the newest shipped
// migration.
func migrateDatabase(d *sql.DB, path string) error {
	return migrateFrom(d, path, migrationsFS)
}

// migrateFrom applies every migration in fsys newer than the database's
// recorded version, in order. It refuses a database a newer build wrote, and
// before the first pending migration touches a database that already holds
// tables it calls BeforeMigrating, so a failed snapshot leaves the file as it
// was. Taking the FS is the seam the engine tests drive with synthetic pairs.
func migrateFrom(d *sql.DB, path string, fsys fs.FS) error {
	migs, err := loadMigrationsFrom(fsys)
	if err != nil {
		return err
	}
	current, err := schemaVersion(d)
	if err != nil {
		return err
	}
	latest := latestVersion(migs)
	if err := refuseNewer(current, latest); err != nil {
		return err
	}
	if current == latest {
		return nil
	}
	if err := snapshotBeforeMigrating(d, path); err != nil {
		return err
	}
	if err := ensureSchemaVersionTable(d); err != nil {
		return err
	}
	for _, m := range migs {
		if m.version <= current {
			continue
		}
		if err := applyOne(d, m); err != nil {
			return fmt.Errorf("apply migration %s: %w", m.name, err)
		}
	}
	return nil
}

// adoptionFor returns the step that runs inside a migration's own transaction
// after its statements: the baseline adopts a pre-migration database's column
// shape; every later migration carries its whole change in its SQL.
func adoptionFor(m migration) func(*sql.Tx) error {
	if m.name != baselineName {
		return nil
	}
	return func(tx *sql.Tx) error { return adoptPreMigrationShape(tx) }
}

// snapshotBeforeMigrating hands a database that already holds tables to
// BeforeMigrating. A fresh file and an in-memory database have nothing to
// protect.
func snapshotBeforeMigrating(d *sql.DB, path string) error {
	if BeforeMigrating == nil || path == ":memory:" {
		return nil
	}
	var tables int
	if err := d.QueryRow(`SELECT count(*) FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`).Scan(&tables); err != nil {
		return fmt.Errorf("probe for existing tables: %w", err)
	}
	if tables == 0 {
		return nil
	}
	if err := BeforeMigrating(path); err != nil {
		return fmt.Errorf("snapshot before migrating, so nothing was changed: %w", err)
	}
	return nil
}

func ensureSchemaVersionTable(d *sql.DB) error {
	_, err := d.Exec(`CREATE TABLE IF NOT EXISTS schema_version (
		version    INTEGER PRIMARY KEY,
		name       TEXT NOT NULL,
		applied_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
	) STRICT`)
	if err != nil {
		return fmt.Errorf("create schema_version: %w", err)
	}
	return nil
}

// applyOne applies m, then its adoption step if it has one, and records its
// version, all in one transaction: they land together or not at all.
func applyOne(d *sql.DB, m migration) error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, stmt := range splitStatements(m.up) {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("statement %q: %w", firstLine(stmt), err)
		}
	}
	if adopt := adoptionFor(m); adopt != nil {
		if err := adopt(tx); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_version (version, name) VALUES (?, ?)`, m.version, m.name); err != nil {
		return fmt.Errorf("record version: %w", err)
	}
	return tx.Commit()
}

// revertOne runs a single migration's `.down.sql` inside a
// transaction and removes its row from `schema_version`. Test-only
// today — the production runner has no rollback path, but the
// round-trip test exercises this so a bad `.down.sql` fails CI
// instead of failing first in a real rollback.
func revertOne(d *sql.DB, m migration) error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, stmt := range splitStatements(m.down) {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("statement %q: %w", firstLine(stmt), err)
		}
	}
	if _, err := tx.Exec(`DELETE FROM schema_version WHERE version = ?`, m.version); err != nil {
		return fmt.Errorf("clear version %d: %w", m.version, err)
	}
	return tx.Commit()
}
