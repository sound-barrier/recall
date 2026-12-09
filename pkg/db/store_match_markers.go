package db

import (
	"fmt"
	"time"
)

// matchMarkerLayout is marked_at's column format: naive local wall clock,
// whole seconds, no zone — the axis the filename timestamps live on.
const matchMarkerLayout = "2006-01-02T15:04:05"

func (s *SQLStore) AddMatchMarker(at time.Time) error {
	_, err := s.db.Exec(
		`INSERT INTO match_markers (marked_at) VALUES (?) ON CONFLICT(marked_at) DO NOTHING`,
		at.Format(matchMarkerLayout),
	)
	return err
}

func loadMatchMarkers(q querier) ([]time.Time, error) {
	rows, err := q.Query(`SELECT marked_at FROM match_markers ORDER BY marked_at`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]time.Time, 0)
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		at, err := time.Parse(matchMarkerLayout, raw)
		if err != nil {
			return nil, fmt.Errorf("match marker %q: %w", raw, err)
		}
		out = append(out, at)
	}
	return out, rows.Err()
}
