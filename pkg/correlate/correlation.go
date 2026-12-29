package correlate

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"recall/pkg/crosscheck"
	"recall/pkg/db"
	"recall/pkg/match"
	"recall/pkg/parser"
)

// MergeWindow is how close two screenshot filenames must be in time to count
// as belonging to the same match. 2 minutes is generous enough to absorb a
// slow tab-cycler but tight enough that two separate matches never collide.
const MergeWindow = 2 * time.Minute

// ParseFilenameTimestamp walks the per-tool format list and returns
// the embedded timestamp for the first match. Source-of-truth for
// the format list is pkg/parser/screenshot_sources.yaml — add a new
// capture tool by appending an entry to the YAML; this loop reads
// it without further Go-side edits.
//
// Returns ok=false for filenames that match no canonical OW capture
// tool — those land with an `unmatched-<filename>` sentinel via the
// resolver.
func ParseFilenameTimestamp(f string) (time.Time, bool) {
	for _, src := range parser.Sources() {
		if !strings.HasPrefix(f, src.Prefix) {
			continue
		}
		m := src.Regex.FindStringSubmatch(f)
		if m == nil {
			continue
		}
		return timestampFromCaptures(m, src.YearOffset)
	}
	return time.Time{}, false
}

// timestampFromCaptures builds the UTC timestamp from the six numeric
// regex captures, strictly rejecting out-of-range components.
func timestampFromCaptures(m []string, yearOffset int) (time.Time, bool) {
	year, ok := atoiCapture(m[1])
	if !ok {
		return time.Time{}, false
	}
	year += yearOffset
	month, ok1 := atoiCapture(m[2])
	day, ok2 := atoiCapture(m[3])
	hour, ok3 := atoiCapture(m[4])
	minute, ok4 := atoiCapture(m[5])
	sec, ok5 := secondsCapture(m[6])
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return time.Time{}, false
	}
	// time.Date normalizes out-of-range values silently (month
	// 13 becomes January next year, day 32 rolls over). We want
	// strict rejection: build a canonical RFC3339 string and let
	// time.Parse refuse the invalid date.
	s := fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02dZ", year, month, day, hour, minute, sec)
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// secondsCapture reads the seconds group. A tool that names its files to
// the minute (Radeon ReLive) captures it empty, which reads as :00.
func secondsCapture(b string) (int, bool) {
	if b == "" {
		return 0, true
	}
	return atoiCapture(b)
}

// atoiCapture is a minimal regex-capture-to-int helper kept inline so
// the per-file cost of ParseFilenameTimestamp stays in the same
// allocation budget as the old single-regex implementation. Negative
// values are impossible (the regex captures `\d{N}` only).
func atoiCapture(b string) (int, bool) {
	n, err := strconv.Atoi(b)
	if err != nil {
		return 0, false
	}
	return n, true
}

// ResolveMatchKey returns the match_key the just-parsed file should
// adopt, based on existing screenshots in the store:
//
//   - If exactly one existing screenshot has the same non-zero (E, A, D)
//     signature, no conflict on (map, hero), AND it's within
//     eadBridgeAutoWindow of this filename — adopt its key.
//   - Else if EAD candidates exist within eadBridgeAmbiguousWindow
//     (single in 5–30 min zone, OR multiple anywhere in 0–30 min) —
//     mint "ambiguous:<filename>" and return the Candidate list. The
//     caller persists the candidates via store.ApplyAmbiguity so the
//     user can pick the correct match via the Unknown tab.
//   - Else if an existing screenshot is within MergeWindow of this
//     filename AND no signature field conflicts — adopt its key,
//     unless multiple distinct match_keys tie within
//     TieToleranceWindow of the closest, in which case mint
//     "ambiguous-<filename>" + the tied candidates.
//   - Else mint a fresh key: `match-<ts>` from the filename, or
//     `unmatched-<filename>` for files without a parseable timestamp.
//
// Pre-1.0 break: separator is `-`, not `:`. Match keys are now
// URL-safe alphanumerics + `-` (modulo any chars carried over from
// the embedded filename in unmatched/ambiguous), so callers can drop
// the encodeURIComponent dance for the match-<ts> form. The
// timestamp portion uses `-` for both date and time separators
// (`YYYY-MM-DDTHH-MM-SS`) so the whole key stays parseable by humans
// + URL parsers.
func ResolveMatchKey(filename string, result *parser.MatchResult, snap db.Screenshots) (string, []db.AmbiguousCandidate) {
	cand := CandidateFromParse(filename, result)
	if k, cands, ok := MatchByEAD(cand, snap); ok {
		if k != "" {
			return k, nil
		}
		return match.NewAmbiguousMatchKey(filename).String(), cands
	}
	if k, cands, ok := MatchByTimestampWindow(cand, snap); ok {
		if k != "" {
			return k, nil
		}
		return match.NewAmbiguousMatchKey(filename).String(), cands
	}
	if cand.hasTS {
		return match.NewTrackedMatchKey(cand.ts.UTC().Format("2006-01-02T15-04-05")).String(), nil
	}
	return match.NewUnmatchedMatchKey(filename).String(), nil
}

// Candidate is the comparison shape used by the two match passes.
// Carries the same signature fields RowsConflict checks plus the file's
// timestamp for the window predicate. r is the reading as read, whose
// E/A/D triple is the EAD bridge's fingerprint; compared is the view
// RowsConflict holds it to (see conflictView).
type Candidate struct {
	filename string
	ts       time.Time
	hasTS    bool
	r        *parser.MatchResult
	compared *parser.MatchResult
}

// CandidateFromParse is a just-parsed screenshot as the passes compare it.
// r itself is not touched, so the row stores what was read.
func CandidateFromParse(filename string, r *parser.MatchResult) Candidate {
	c := Candidate{filename: filename, r: r, compared: conflictView(crosscheck.Source{
		File: filename, Type: parser.Classify(r), Data: *r, Evidence: r.Evidence,
	})}
	if ts, ok := ParseFilenameTimestamp(filename); ok {
		c.ts = ts
		c.hasTS = true
	}
	return c
}

// existing pulls every screenshot in the snapshot into one comparison
// slice. Each entry carries its parent type's MatchKey + a Candidate
// view of its scalar fields, plus the per-match-key hero set so the
// hero-conflict predicate in RowsConflict can recognize multi-hero
// matches (SUMMARY anchored on one hero with TEAMS / PERSONAL
// captured during a mid-game swap to another).
type existing struct {
	key         string
	c           Candidate
	matchHeroes map[string]bool
}

// matchHeroSets returns map[matchKey] → set of every hero that appears
// in any row attributed to that match. SUMMARY contributes its primary
// Hero plus every HeroesPlayed entry; TEAMS and PERSONAL each
// contribute their row Hero. The set is what RowsConflict consults
// when deciding whether a hero mismatch between cand and an existing
// row is a real conflict or just a swap captured in one of the two
// rows but missing from the other.
func matchHeroSets(snap db.Screenshots) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	add := func(key, hero string) {
		if key == "" || hero == "" {
			return
		}
		if out[key] == nil {
			out[key] = map[string]bool{}
		}
		out[key][hero] = true
	}
	for _, r := range snap.Summaries {
		add(r.MatchKey, r.Hero)
		for _, h := range r.HeroesPlayed {
			add(r.MatchKey, h.Hero)
		}
	}
	// Teams rows carry no hero — the in-game scoreboard is a combat-stats
	// source only — so they contribute nothing to the per-match hero set.
	for _, r := range snap.Personals {
		add(r.MatchKey, r.Hero)
	}
	return out
}

// summaryExistingCandidate exposes a SUMMARY row's identity fields plus
// its perf totals — the SUMMARY's authoritative E/A/D — so MatchByEAD
// can bridge a just-arrived TEAMS to an existing SUMMARY (closing the
// cascade after a SUMMARY adopts an in-game TEAMS key via finished_at
// corroboration). evidence is the row's stored record, which tells
// conflictView a 0 the pixels read from one they never read.
func summaryExistingCandidate(r db.SummaryRow, evidence []parser.FieldEvidence) Candidate {
	identity := func(totals parser.MatchResult) *parser.MatchResult {
		return &parser.MatchResult{
			Map: r.Map, Playlist: r.Playlist, Hero: r.Hero,
			Date: r.Date, FinishedAt: r.FinishedAt,
			Eliminations: totals.Eliminations, Assists: totals.Assists, Deaths: totals.Deaths,
		}
	}
	perf := summaryPerfReading(r)
	return Candidate{
		filename: r.Filename,
		r:        identity(perf),
		compared: identity(*conflictView(crosscheck.Source{
			File: r.Filename, Type: parser.TypeSummary, Data: perf, Evidence: evidence,
		})),
	}
}

// summaryPerfReading is what a SUMMARY row says about its performance cards:
// each total, its rate, and the heroes' play time the rates were taken over.
func summaryPerfReading(r db.SummaryRow) parser.MatchResult {
	reading := parser.MatchResult{
		Eliminations: r.Eliminations, Assists: r.Assists, Deaths: r.Deaths,
		Performance: &parser.Performance{
			Eliminations: parser.PerformanceStat{AvgPer10Min: r.PerfElimAvgPer10Min},
			Assists:      parser.PerformanceStat{AvgPer10Min: r.PerfAssistsAvgPer10Min},
			Deaths:       parser.PerformanceStat{AvgPer10Min: r.PerfDeathsAvgPer10Min},
		},
	}
	for _, h := range r.HeroesPlayed {
		reading.HeroesPlayed = append(reading.HeroesPlayed, parser.HeroPlay{
			Hero: h.Hero, PercentPlayed: h.PercentPlayed, PlayTime: h.PlayTime,
		})
	}
	return reading
}

// conflictView is the reading RowsConflict holds a screenshot to. A SUMMARY
// total misread by OCR would split one match from its own scoreboard, so a
// total its own card's rate disowns — the disagreement that raises its
// perf_total_vs_rate flag — is left unknown, which conflicts with nothing.
// It is not replaced by the rate's total, and it is no EAD fingerprint
// either way: the check cannot tell whether the total, the rate or the play
// time was misread, and a derived triple bridged a stale misread row as a
// second key for its own match on Re-parse All. The stored reading keeps
// what was read, and the flag stays open for the user to judge.
func conflictView(s crosscheck.Source) *parser.MatchResult {
	reading := crosscheck.WithoutDisownedTotals(s)
	return &reading
}

// readCandidate is an existing row's Candidate whose every reading is
// compared as read.
func readCandidate(filename string, r *parser.MatchResult) Candidate {
	return Candidate{filename: filename, r: r, compared: r}
}

func teamsExistingCandidate(r db.TeamsRow) Candidate {
	return readCandidate(r.Filename, &parser.MatchResult{
		Eliminations: r.Eliminations,
		Assists:      r.Assists,
		Deaths:       r.Deaths,
		Damage:       r.Damage,
		Healing:      r.Healing,
		Mitigation:   r.Mitigation,
	})
}

func rankExistingCandidate(r db.RankRow) Candidate {
	return readCandidate(r.Filename, &parser.MatchResult{Rank: r.Rank, Result: r.Result})
}

func snapshotExisting(snap db.Screenshots) []existing {
	heroSets := matchHeroSets(snap)
	var out []existing
	add := func(key string, c Candidate) {
		out = append(out, existing{key: key, c: c, matchHeroes: heroSets[key]})
	}
	for _, r := range snap.Summaries {
		file := db.FileRef{DirID: r.ScreenshotsDirID, Filename: r.Filename}.Filed()
		add(r.MatchKey, summaryExistingCandidate(r, snap.FieldEvidence[file].Fields))
	}
	for _, r := range snap.Teams {
		add(r.MatchKey, teamsExistingCandidate(r))
	}
	for _, r := range snap.Personals {
		add(r.MatchKey, readCandidate(r.Filename, &parser.MatchResult{Hero: r.Hero}))
	}
	for _, r := range snap.Ranks {
		add(r.MatchKey, rankExistingCandidate(r))
	}
	for _, r := range snap.Unknowns {
		add(r.MatchKey, readCandidate(r.Filename, &parser.MatchResult{}))
	}
	for i := range out {
		if ts, ok := ParseFilenameTimestamp(out[i].c.filename); ok {
			out[i].c.ts = ts
			out[i].c.hasTS = true
		}
	}
	return out
}

// corroborated reports whether the existing key carries a strong
// same-match signal beyond EAD agreement. EAD alone can collide
// between unrelated matches; finished_at HH:MM equality is unlikely
// to align by coincidence.
//
// SUMMARY.finished_at HH:MM equals the existing screenshot's filename
// HH:MM. The SUMMARY's finished_at is the match's actual end-of-match
// clock time; an existing row taken in that same minute is almost
// certainly the same match. (A map+hero+date triple agreement rule
// was considered, but the bridge's usual pair is a SUMMARY against a
// TEAMS row, and a TEAMS row carries no map, hero or date: finished_at
// against the filename clock is the one signal both sides have.)
func corroborated(cand Candidate, e existing) bool {
	if cand.r.FinishedAt != "" && e.c.hasTS {
		if cand.r.FinishedAt == e.c.ts.UTC().Format("15:04") {
			return true
		}
	}
	return false
}

// separatedByMarker reports whether a "new match" press falls between two
// capture instants. A capture in the marker's own second belongs to the
// match the marker starts, so a marker m separates lo and hi when
// lo < m <= hi. markers is ascending, as LoadAll returns it.
func separatedByMarker(a, b time.Time, markers []time.Time) bool {
	lo, hi := a, b
	if hi.Before(lo) {
		lo, hi = hi, lo
	}
	i := sort.Search(len(markers), func(i int) bool { return markers[i].After(lo) })
	return i < len(markers) && !markers[i].After(hi)
}

// TieToleranceWindow groups timestamp-window candidates from
// different match_keys whose distances are within this slack of
// each other. Two minute-scale screenshots a few seconds apart on
// either side of a tie are functionally equidistant; arbitrarily
// picking the closer one hides a real attribution decision from
// the user. Five seconds catches both strict ties and the
// real-world capture-jitter case while staying well below the
// 30 s default offset between adjacent screenshots in the same
// match.
const TieToleranceWindow = 5 * time.Second

// closestPerKey returns, for each existing match key, the smallest absolute
// timestamp gap to cand among its in-window, non-conflicting screenshots.
// Keys with no qualifying screenshot are absent from the map.
func closestPerKey(cand Candidate, snap db.Screenshots) map[string]time.Duration {
	closestByKey := map[string]time.Duration{}
	for _, e := range snapshotExisting(snap) {
		if !e.c.hasTS {
			continue
		}
		d := cand.ts.Sub(e.c.ts)
		if d < 0 {
			d = -d
		}
		if d > MergeWindow || separatedByMarker(cand.ts, e.c.ts, snap.MatchMarkers) {
			continue
		}
		if RowsConflict(cand.compared, e.c.compared, e.matchHeroes) {
			continue
		}
		if prev, ok := closestByKey[e.key]; !ok || d < prev {
			closestByKey[e.key] = d
		}
	}
	return closestByKey
}

// MatchByTimestampWindow looks for an existing screenshot within
// MergeWindow of cand and with no signature conflicts. Returns:
//
//	key, nil, true    — single distinct match_key wins by a clear
//	                    margin (> TieToleranceWindow ahead of any
//	                    other match's closest screenshot); auto-adopt.
//	"",  cands, true  — two or more distinct match_keys tie within
//	                    TieToleranceWindow; caller mints
//	                    "ambiguous:<filename>".
//	"",  nil, false   — no candidates within MergeWindow.
//
// Candidates are deduped by match_key (closest screenshot per key
// wins) and the returned Candidate slice is sorted by distance
// ascending.
func MatchByTimestampWindow(cand Candidate, snap db.Screenshots) (string, []db.AmbiguousCandidate, bool) {
	if !cand.hasTS {
		return "", nil, false
	}
	closestByKey := closestPerKey(cand, snap)
	if len(closestByKey) == 0 {
		return "", nil, false
	}
	type kd struct {
		key string
		d   time.Duration
	}
	sorted := make([]kd, 0, len(closestByKey))
	for k, d := range closestByKey {
		sorted = append(sorted, kd{k, d})
	}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].d != sorted[j].d {
			return sorted[i].d < sorted[j].d
		}
		return sorted[i].key < sorted[j].key
	})
	minD := sorted[0].d
	// Pull every Candidate within TieToleranceWindow of the minimum
	// into the tie set. Any further keys lose by a clear margin.
	ties := sorted[:0:0]
	for _, h := range sorted {
		if h.d-minD <= TieToleranceWindow {
			ties = append(ties, h)
			continue
		}
		break
	}
	if len(ties) == 1 {
		return ties[0].key, nil, true
	}
	cands := make([]db.AmbiguousCandidate, 0, len(ties))
	for _, t := range ties {
		cands = append(cands, db.AmbiguousCandidate{
			MatchKey:        t.key,
			DistanceSeconds: int(t.d / time.Second),
		})
	}
	return "", cands, true
}

// RowsConflict reports whether cand and an existing row disagree on a
// signature field strongly enough to block the bridge. existingMatchHeroes
// is the per-match-key hero set from snapshotExisting; it lets the
// predicate recognize multi-hero matches where SUMMARY anchors on one
// hero and TEAMS / PERSONAL were captured during a mid-game swap
// to another. A hero mismatch is a soft conflict — allowed iff the
// Candidate's hero is already in the existing match's hero set, or the
// existing row's hero is in the Candidate's HeroesPlayed list.
func RowsConflict(cand, existing *parser.MatchResult, existingMatchHeroes map[string]bool) bool {
	if StringsConflict(cand.Map, existing.Map) ||
		StringsConflict(cand.Date, existing.Date) ||
		StringsConflict(cand.FinishedAt, existing.FinishedAt) {
		return true
	}
	if StringsConflict(cand.Hero, existing.Hero) && !heroesOverlap(cand, existing, existingMatchHeroes) {
		return true
	}
	if IntsConflict(cand.Eliminations, existing.Eliminations) ||
		IntsConflict(cand.Assists, existing.Assists) ||
		IntsConflict(cand.Deaths, existing.Deaths) {
		return true
	}
	return false
}

// heroesOverlap is true when either cand's hero is in the existing
// match's known-hero set, OR existing's hero is in cand's
// HeroesPlayed list. Either direction means the two rows plausibly
// belong to the same multi-hero match.
func heroesOverlap(cand, existing *parser.MatchResult, existingMatchHeroes map[string]bool) bool {
	if existingMatchHeroes[cand.Hero] {
		return true
	}
	for _, hp := range cand.HeroesPlayed {
		if hp.Hero == existing.Hero {
			return true
		}
	}
	return false
}

// UnionSortedStrings returns the set-union of a and b as a sorted slice.
func UnionSortedStrings(a, b []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(a)+len(b))
	for _, s := range a {
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	for _, s := range b {
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
