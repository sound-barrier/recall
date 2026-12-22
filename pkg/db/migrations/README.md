# Migrations

The schema, as versioned pairs. `0001_baseline` is the whole schema as
it stood when migrations went live (0.36); every change since is a pair
of its own. `NewSQLStore` applies the pairs newer than the database's
recorded version (`schema_version` table) on every open — see
`../migrate.go`.

Conventions:

- `NNNN_<name>.up.sql` + `NNNN_<name>.down.sql`. The version is the
  leading integer, parsed as int and applied in ascending order.
- Statements inside one file are separated by a whole-line
  `-- statement-end` sentinel; the runner splits on that token and
  executes each piece via a single `Exec` call.
- Each migration runs in its own transaction, and records its version
  in the same one.
- **A shipped pair is never edited.** A database that recorded its
  version never runs the file again, so an edit would reach fresh
  installs and leave every upgraded one behind.
  `TestShippedMigrations_AreImmutable` hash-locks every pair: record a
  new pair's hashes there once it is final.
- Every `.up.sql` requires a paired `.down.sql`, exercised by
  `TestShippedMigrations_RoundTrip` so a bad rollback fails CI.
- Before the first pending migration touches a database that already
  holds tables, the app writes a `pre-migration-*` snapshot to the
  profile's `backups/` folder; a failed snapshot refuses the open.

This `README.md` is embedded by `//go:embed migrations` and ignored by
the loader (suffix filter). Don't rename it without updating the embed
pattern.
