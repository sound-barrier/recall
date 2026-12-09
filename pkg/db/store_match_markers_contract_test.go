package db_test

import (
	"slices"
	"testing"
	"time"
)

func wallClock(t *testing.T, s string) time.Time {
	t.Helper()
	at, err := time.Parse("2006-01-02T15:04:05", s)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func TestStoreContract_MatchMarkersLoadInOrderWithTheSnapshot(t *testing.T) {
	for _, impl := range storeImpls {
		t.Run(impl.name, func(t *testing.T) {
			s := impl.open(t)
			later := wallClock(t, "2026-12-09T20:31:00")
			earlier := wallClock(t, "2026-12-09T20:05:12")
			mustNoErr(t, s.AddMatchMarker(later))
			mustNoErr(t, s.AddMatchMarker(earlier))
			mustNoErr(t, s.AddMatchMarker(later)) // a double press is one marker

			snap, err := s.LoadAll()
			mustNoErr(t, err)
			want := []time.Time{earlier, later}
			if !slices.EqualFunc(snap.MatchMarkers, want, time.Time.Equal) {
				t.Fatalf("MatchMarkers = %v, want %v", snap.MatchMarkers, want)
			}
		})
	}
}

func TestStoreContract_MatchMarkersDropSubSecondPrecision(t *testing.T) {
	for _, impl := range storeImpls {
		t.Run(impl.name, func(t *testing.T) {
			s := impl.open(t)
			mustNoErr(t, s.AddMatchMarker(wallClock(t, "2026-12-09T20:31:00").Add(750*time.Millisecond)))

			snap, err := s.LoadAll()
			mustNoErr(t, err)
			want := []time.Time{wallClock(t, "2026-12-09T20:31:00")}
			if !slices.EqualFunc(snap.MatchMarkers, want, time.Time.Equal) {
				t.Fatalf("MatchMarkers = %v, want %v (filename timestamps carry whole seconds)", snap.MatchMarkers, want)
			}
		})
	}
}

func TestStoreContract_ClearWipesMatchMarkers(t *testing.T) {
	for _, impl := range storeImpls {
		t.Run(impl.name, func(t *testing.T) {
			s := impl.open(t)
			mustNoErr(t, s.AddMatchMarker(wallClock(t, "2026-12-09T20:31:00")))
			mustNoErr(t, s.Clear())

			snap, err := s.LoadAll()
			mustNoErr(t, err)
			if len(snap.MatchMarkers) != 0 {
				t.Fatalf("MatchMarkers after Clear = %v, want none", snap.MatchMarkers)
			}
		})
	}
}
