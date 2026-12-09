package correlate_test

import (
	"testing"
	"time"

	"recall/pkg/correlate"
	"recall/pkg/db"
	"recall/pkg/parser"
)

// A "new match" press is a hard boundary: nothing on one side of it joins a
// match on the other, however close the two captures are.

func marker(t *testing.T, wall string) time.Time {
	t.Helper()
	at, err := time.Parse("2006-01-02T15:04:05", wall)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func summaryAt(clock, key string) db.SummaryRow {
	return db.SummaryRow{
		Filename: "Overwatch 2 Screenshot 2026.07.01 - " + clock + ".00 _s.png",
		MatchKey: key,
		Map:      "rialto",
		Hero:     "lucio",
	}
}

func TestResolveMatchKey_MarkerBetweenCapturesStartsANewMatch(t *testing.T) {
	snap := db.Screenshots{
		Summaries:    []db.SummaryRow{summaryAt("14.00.00", "match-2026-07-01T14-00-00")},
		MatchMarkers: []time.Time{marker(t, "2026-07-01T14:00:30")},
	}
	key, cands := correlate.ResolveMatchKey("Overwatch 2 Screenshot 2026.07.01 - 14.01.00.00 _p.png",
		&parser.MatchResult{Hero: "lucio"}, snap)
	if key != "match-2026-07-01T14-01-00" || cands != nil {
		t.Fatalf("key = %q, cands = %+v; want a fresh match minted after the marker", key, cands)
	}
}

func TestResolveMatchKey_MarkerAtTheCaptureSecondBelongsToTheNewMatch(t *testing.T) {
	snap := db.Screenshots{
		Summaries:    []db.SummaryRow{summaryAt("14.00.00", "match-2026-07-01T14-00-00")},
		MatchMarkers: []time.Time{marker(t, "2026-07-01T14:01:00")},
	}
	key, _ := correlate.ResolveMatchKey("Overwatch 2 Screenshot 2026.07.01 - 14.01.00.00 _p.png",
		&parser.MatchResult{Hero: "lucio"}, snap)
	if key != "match-2026-07-01T14-01-00" {
		t.Fatalf("key = %q; a capture in the marker's own second starts the new match", key)
	}
}

func TestResolveMatchKey_MarkerOutsideThePairStillMerges(t *testing.T) {
	snap := db.Screenshots{
		Summaries: []db.SummaryRow{summaryAt("14.00.00", "match-2026-07-01T14-00-00")},
		MatchMarkers: []time.Time{
			marker(t, "2026-07-01T13:50:00"),
			marker(t, "2026-07-01T14:05:00"),
		},
	}
	key, _ := correlate.ResolveMatchKey("Overwatch 2 Screenshot 2026.07.01 - 14.01.00.00 _p.png",
		&parser.MatchResult{Hero: "lucio"}, snap)
	if key != "match-2026-07-01T14-00-00" {
		t.Fatalf("key = %q; captures between the same two markers still merge", key)
	}
}

func TestResolveMatchKey_MarkerBlocksTheEADBridge(t *testing.T) {
	snap := db.Screenshots{
		Teams: []db.TeamsRow{{
			Filename:     "Overwatch 2 Screenshot 2026.07.01 - 13.50.00.00 _t.png",
			MatchKey:     "match-2026-07-01T13-50-00",
			Eliminations: 12, Assists: 4, Deaths: 3,
		}},
		MatchMarkers: []time.Time{marker(t, "2026-07-01T13:51:00")},
	}
	summary := &parser.MatchResult{Map: "rialto", Hero: "lucio", Eliminations: 12, Assists: 4, Deaths: 3}
	key, cands := correlate.ResolveMatchKey("Overwatch 2 Screenshot 2026.07.01 - 13.52.00.00 _s.png", summary, snap)
	if key != "match-2026-07-01T13-52-00" || cands != nil {
		t.Fatalf("key = %q, cands = %+v; an identical stat line across a marker is a different match", key, cands)
	}
}
