package db_test

import (
	"maps"
	"testing"

	"recall/pkg/db"
)

func TestSQLStore_LookupScreenshotsDir(t *testing.T) {
	s := openMemory(t)

	// Sentinel id resolves to empty path (the handler then falls back to
	// the configured screenshots dir) — no DB hit, no error.
	if path, err := s.LookupScreenshotsDir(db.SentinelScreenshotsDirID); err != nil || path != "" {
		t.Errorf("sentinel: got (%q, %v), want (\"\", nil)", path, err)
	}

	// Unknown id → empty path, no error (sql.ErrNoRows is swallowed).
	if path, err := s.LookupScreenshotsDir(99999); err != nil || path != "" {
		t.Errorf("unknown id: got (%q, %v), want (\"\", nil)", path, err)
	}

	// A real registered dir resolves to its on-disk path.
	const dir = "/Users/jacob/Documents/Overwatch/Screenshots"
	id, err := s.EnsureScreenshotsDir(dir)
	if err != nil {
		t.Fatalf("EnsureScreenshotsDir: %v", err)
	}
	if path, err := s.LookupScreenshotsDir(id); err != nil || path != dir {
		t.Errorf("registered dir: got (%q, %v), want (%q, nil)", path, err, dir)
	}
}

func TestSQLStore_PruneScreenshotsDirs(t *testing.T) {
	s := openMemory(t)

	idA, err := s.EnsureScreenshotsDir("/watch/folder-a")
	mustNoErr(t, err)
	idB, err := s.EnsureScreenshotsDir("/watch/folder-b")
	mustNoErr(t, err)
	if idA == idB {
		t.Fatal("expected distinct dir ids")
	}

	// A screenshot references dir A; dir B is orphaned (nothing references it).
	mustNoErr(t, s.UpsertRank(db.RankRow{Filename: "r.png", MatchKey: "k1", ScreenshotsDirID: idA}))

	n, err := s.PruneScreenshotsDirs()
	mustNoErr(t, err)
	if n != 1 {
		t.Errorf("pruned %d, want 1 (only orphaned dir B)", n)
	}

	// Dir A (referenced) survives; B is gone.
	if path, _ := s.LookupScreenshotsDir(idA); path != "/watch/folder-a" {
		t.Errorf("referenced dir A should survive, got %q", path)
	}
	if path, _ := s.LookupScreenshotsDir(idB); path != "" {
		t.Errorf("orphaned dir B should be pruned, got %q", path)
	}

	// Idempotent — nothing left to prune.
	if n, err := s.PruneScreenshotsDirs(); err != nil || n != 0 {
		t.Errorf("re-prune: got (%d, %v), want (0, nil)", n, err)
	}
}

// LoadAll's folder map names every folder a row can be filed under, the
// sentinel included: the baseline migration seeds it, so the SQL store reads it back,
// and the Fake must too or a row in the configured folder resolves to a
// different dir id in every test that stands the Fake in for SQLStore.
func TestStoreContract_LoadAllNamesTheSentinelFolder(t *testing.T) {
	for _, impl := range storeImpls {
		t.Run(impl.name, func(t *testing.T) {
			s := impl.open(t)
			const dir = "/watch/folder-a"
			id, err := s.EnsureScreenshotsDir(dir)
			mustNoErr(t, err)

			snap, err := s.LoadAll()
			mustNoErr(t, err)

			want := map[int64]string{db.SentinelScreenshotsDirID: "", id: dir}
			if !maps.Equal(snap.ScreenshotsDirs, want) {
				t.Errorf("ScreenshotsDirs = %v, want %v", snap.ScreenshotsDirs, want)
			}
		})
	}
}
