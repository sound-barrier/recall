package cmd_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"recall/pkg/app"
	"recall/pkg/cmd"
	"recall/pkg/gamedata"
	"recall/pkg/matchedit"
	"recall/pkg/profiles"
	"recall/pkg/snapshot"
)

// The sentinel ladder — the regression net for carving pkg/app apart.
//
// Every write handler funnels a failure through writeError, which picks an
// HTTP status by errors.Is against a sentinel. 43 app.Err* values reach that
// ladder from pkg/cmd today, and a decomposition moves many of them into leaf
// packages behind `var ErrX = leaf.ErrX` re-exports.
//
// A DROPPED alias is not the danger: pkg/cmd names app.ErrX directly, so
// deleting one is a compile error. The silent failure is an alias that is
// RE-DECLARED rather than aliased (`var ErrX = errors.New("...")`), or one
// re-wrapped as `fmt.Errorf("%w: …", leaf.ErrX)`. The first breaks errors.Is,
// so the route quietly falls through to 500; the second keeps errors.Is but
// changes the problem+json `detail` the client reads, which no status
// assertion would catch. Both are invisible at the mapping site.
//
// So this pins three things a carve must preserve: the exact message, the
// distinct identity, and the match-through-a-wrap. It passes today; it exists
// to keep passing.

type sentinel struct {
	name string
	err  error
	// msg is the exact Error() string. Empty means the sentinel is already a
	// re-export of a leaf package's value — the message is owned there, and
	// pinning it here would duplicate that package's own test.
	msg string
}

// Every app.Err* that pkg/cmd references. Kept sorted; the completeness test
// below fails if the source grows one this table does not name.
var sentinels = []sentinel{
	{"ErrAmbiguousNotFound", app.ErrAmbiguousNotFound, "ambiguous screenshot not found"},
	{"ErrCoachNameInvalid", app.ErrCoachNameInvalid, "invalid coach name"},
	{"ErrNoPlayerHandle", app.ErrNoPlayerHandle, "no player handle to share under"},
	{"ErrDataUpdateChecksum", app.ErrDataUpdateChecksum, ""},               // re-export of a leaf sentinel; message owned there
	{"ErrDataUpdateMainFetchFailed", app.ErrDataUpdateMainFetchFailed, ""}, // re-export of a leaf sentinel; message owned there
	{"ErrDataUpdateMalformed", app.ErrDataUpdateMalformed, ""},             // re-export of a leaf sentinel; message owned there
	{"ErrEmptyAnnotation", app.ErrEmptyAnnotation, "annotation has no content; use DELETE to clear it"},
	{"ErrIgnoreFilenameRequired", app.ErrIgnoreFilenameRequired, "filename is required"},
	{"ErrImportMalformed", app.ErrImportMalformed, ""}, // re-export of a leaf sentinel; message owned there
	{"ErrInvalidAmbiguousKey", app.ErrInvalidAmbiguousKey, "invalid ambiguous match key"},
	{"ErrInvalidBackupInterval", app.ErrInvalidBackupInterval, "invalid auto-backup interval"},
	{"ErrInvalidHotkey", app.ErrInvalidHotkey, "invalid hotkey"},
	{"ErrInvalidTrackerPlacement", app.ErrInvalidTrackerPlacement, "invalid capture tracker placement"},
	{"ErrTrackerWindowUnsupported", app.ErrTrackerWindowUnsupported, "the pop-out tracker needs the desktop app"},
	{"ErrInvalidLeaver", app.ErrInvalidLeaver, "invalid leaver: each side must be 'self', 'team', or 'enemy'"},
	{"ErrInvalidReplayCode", app.ErrInvalidReplayCode, "invalid replay_code: must be six letters or digits"},
	{"ErrReplayCodeTaken", app.ErrReplayCodeTaken, "that replay code is already on another match"},
	{"ErrRosterTagEmpty", app.ErrRosterTagEmpty, "roster: a teammate needs a tag"},
	{"ErrInvalidMaintenanceOp", app.ErrInvalidMaintenanceOp, "unknown maintenance operation"},
	{"ErrInvalidMoment", app.ErrInvalidMoment, "invalid moment"},
	{"ErrImageTooLarge", app.ErrImageTooLarge, "image too large"},
	{"ErrMomentEmpty", app.ErrMomentEmpty, "a moment needs text"},
	{"ErrInvalidPlayMode", app.ErrInvalidPlayMode, "invalid play_mode: must be 'quickplay' or 'competitive'"},
	{"ErrInvalidPlayedAt", app.ErrInvalidPlayedAt, "invalid played_at: must be RFC 3339"},
	{"ErrInvalidProfileName", app.ErrInvalidProfileName, ""}, // re-export of a leaf sentinel; message owned there
	{"ErrInvalidQueueType", app.ErrInvalidQueueType, "invalid queue_type: must be 'role' or 'open'"},
	{"ErrInvalidRank", app.ErrInvalidRank, "invalid rank: division, progress, or change_percent out of range"},
	{"ErrInvalidResolution", app.ErrInvalidResolution, "resolved_to is not a valid candidate"},
	{"ErrInvalidReport", app.ErrInvalidReport, "invalid parse report"},
	{"ErrInvalidResult", app.ErrInvalidResult, "invalid result: must be 'victory', 'defeat', or 'draw'"},
	{"ErrInvalidReviewedBy", app.ErrInvalidReviewedBy, "invalid reviewed_by: must be 'self' or 'coach'"},
	{"ErrInvalidScreenshotsDir", app.ErrInvalidScreenshotsDir, "screenshots directory is not configured or unreadable"},
	{"ErrInvalidTesseractPath", app.ErrInvalidTesseractPath, "tesseract path is invalid"},
	{"ErrInvalidThrower", app.ErrInvalidThrower, "invalid thrower: each side must be 'self', 'team', or 'enemy'"},
	{"ErrInvalidExclusionReason", app.ErrInvalidExclusionReason, "invalid exclusion reason: must be 'placement', 'mmr_adjustment', or 'outage'"},
	{"ErrManualNeedsMap", app.ErrManualNeedsMap, "map is required"},
	{"ErrMatchKeyExists", app.ErrMatchKeyExists, "a match already exists for that time; pick a different minute"},
	{"ErrMatchKeyRequired", app.ErrMatchKeyRequired, "match_key required"},
	{"ErrMoveStrandsCandidate", app.ErrMoveStrandsCandidate, ""}, // re-export of a leaf sentinel; message owned there
	{"ErrMoveSplitsSelfReview", app.ErrMoveSplitsSelfReview, ""}, // re-export of a leaf sentinel; message owned there
	{"ErrMoveTargetIsActive", app.ErrMoveTargetIsActive, ""},     // re-export of a leaf sentinel; message owned there
	{"ErrNoParseInFlight", app.ErrNoParseInFlight, "no parse in flight"},
	{"ErrNothingToConfirm", app.ErrNothingToConfirm, "no flagged reading to confirm"},
	{"ErrNothingToReport", app.ErrNothingToReport, "no screenshots to report"},
	{"ErrParseInFlight", app.ErrParseInFlight, "a parse is already in flight"},
	{"ErrProfileActive", app.ErrProfileActive, ""},     // re-export of a leaf sentinel; message owned there
	{"ErrProfileExists", app.ErrProfileExists, ""},     // re-export of a leaf sentinel; message owned there
	{"ErrProfileNotFound", app.ErrProfileNotFound, ""}, // re-export of a leaf sentinel; message owned there
	{"ErrProfileSwitchDuringParse", app.ErrProfileSwitchDuringParse, "profiles: a parse is in flight — retry when it finishes"},
	{"ErrReadingChanged", app.ErrReadingChanged, "the flagged reading changed since it was shown"},
	{"ErrRunNotCancelable", app.ErrRunNotCancelable, "the running operation cannot be canceled"},
	{"ErrStoreSwapInProgress", app.ErrStoreSwapInProgress, "the database is being swapped — retry in a moment"},
	{"ErrStoreUnavailable", app.ErrStoreUnavailable, "no database is open"},
	{"ErrSelfUpdateStaged", app.ErrSelfUpdateStaged, "an update is already staged — restart to apply it"},
	{"ErrTesseractBundled", app.ErrTesseractBundled, "this platform always uses the Tesseract bundled with Recall"},
	{"ErrSelfUpdateNotReady", app.ErrSelfUpdateNotReady, "no update is staged to apply"},
	{"ErrRestoreInvalid", app.ErrRestoreInvalid, "restore: not a valid Recall database"},
	{"ErrShareNeedsReplayCode", app.ErrShareNeedsReplayCode, "share needs a replay code on every match"},
	{"ErrSelfUpdateUnavailable", app.ErrSelfUpdateUnavailable, "self-update unavailable on this install"},
	{"ErrWindowSizeUnavailable", app.ErrWindowSizeUnavailable, "no desktop window on this install"},
	{"ErrDuplicateHeroPosition", app.ErrDuplicateHeroPosition, "invalid heroes: two heroes share one position"},
	{"ErrStatOutOfRange", app.ErrStatOutOfRange, "invalid stat: a numeric value is out of range"},
	{"ErrUnknownHero", app.ErrUnknownHero, "unknown hero: not in the Overwatch roster"},
	{"ErrUnknownMap", app.ErrUnknownMap, "unknown map: not in the Overwatch roster"},
	{"ErrUnknownRank", app.ErrUnknownRank, "unknown rank: not on the competitive ladder"},
}

func TestSentinelLadder_MessagesAreStable(t *testing.T) {
	for _, s := range sentinels {
		if s.err == nil {
			t.Errorf("%s is nil — a carve dropped its value", s.name)
			continue
		}
		if s.msg == "" {
			continue
		}
		if got := s.err.Error(); got != s.msg {
			t.Errorf("%s message = %q, want %q — the problem+json detail changed with it",
				s.name, got, s.msg)
		}
	}
}

// Two sentinels collapsing to one value is what happens when a carve aliases a
// batch and mistypes one of them. errors.Is would then map both to whichever
// status the wrong one carries, on every route that raises either.
func TestSentinelLadder_SentinelsAreDistinct(t *testing.T) {
	for i, a := range sentinels {
		for _, b := range sentinels[i+1:] {
			if a.err == nil || b.err == nil {
				continue
			}
			if errors.Is(a.err, b.err) {
				t.Errorf("%s and %s are the same value — one aliases the other", a.name, b.name)
			}
		}
	}
}

// The carve-critical property. Leaves return their sentinel wrapped with
// context (`fmt.Errorf("%w: %s", ErrUnknownMap, name)`), and the whole ladder
// rests on that surviving the trip through an alias.
func TestSentinelLadder_WrappedSentinelsStillMatch(t *testing.T) {
	for _, s := range sentinels {
		if s.err == nil {
			continue
		}
		wrapped := fmt.Errorf("context that a leaf would add: %w", s.err)
		if !errors.Is(wrapped, s.err) {
			t.Errorf("%s does not survive %%w wrapping — errors.Is is broken for it", s.name)
		}
	}
}

// The route-INDEPENDENT half of the mapping. A sentinel in defaultProblems
// carries the same status everywhere; the rest get theirs from a handler's own
// cases, and for those writeError alone is documented to reach the 500 rung.
// Pinning that split is what catches a rung being added or lost by accident.
// routeIndependentStatuses indexes the sentinels whose status is the same on
// every route — the defaultProblems rungs. Everything else takes its status
// from a handler's own cases, so writeError alone reaches the 500 rung.
func routeIndependentStatuses(t *testing.T) map[string]int {
	t.Helper()
	out := map[string]int{}
	for i := range cmd.DefaultProblems {
		slug, status := cmd.ErrStatusProblem(i)
		if slug == "" {
			t.Errorf("defaultProblems[%d] has a problem type with no slug", i)
		}
		for _, s := range sentinels {
			if s.err != nil && errors.Is(s.err, cmd.ErrStatusIs(i)) {
				out[s.name] = status
			}
		}
	}
	return out
}

func assertLadderStatus(t *testing.T, s sentinel, want int, routeIndependent bool) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/api/v1/probe", nil)
	if !cmd.WriteError(rec, req, s.err) {
		t.Errorf("%s: writeError reported nothing written", s.name)
		return
	}
	if rec.Code != want {
		verdict := "route-specific (status comes from the handler's own cases)"
		if routeIndependent {
			verdict = "route-independent (defaultProblems)"
		}
		t.Errorf("%s: writeError status = %d, want %d — %s", s.name, rec.Code, want, verdict)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/problem+json") {
		t.Errorf("%s: Content-Type = %q, want problem+json", s.name, ct)
	}
}

// The route-INDEPENDENT half of the mapping. Pinning the split is what catches
// a defaultProblems rung being added or lost by accident.
func TestSentinelLadder_RouteIndependentStatuses(t *testing.T) {
	inDefault := routeIndependentStatuses(t)
	for _, s := range sentinels {
		if s.err == nil {
			continue
		}
		want, routeIndependent := inDefault[s.name]
		if !routeIndependent {
			want = http.StatusInternalServerError
		}
		assertLadderStatus(t, s, want, routeIndependent)
	}
}

// The blind spot the tests above cannot see, and the one the carve actually
// risks. Everything so far compares app.ErrX against ITSELF, so an alias
// re-declared as `errors.New("<the same message>")` passes all of it: the
// message matches, it is still distinct from its siblings, it survives its own
// %w wrap, and writeError still maps it. Production breaks anyway — the leaf
// returns matchedit.ErrX, pkg/cmd checks app.ErrX, the two are different
// values, errors.Is is false, and the route answers 500.
//
// So this asserts the identity that actually matters: the value a LEAF
// produces is the value the shell's alias names. Every carved sentinel gets a
// row; the row is deleted only if the sentinel comes home.
type carvedSentinel struct {
	name  string
	alias error
	leaf  error
}

// Package-level so the completeness test below can read it too. Kept beside
// the identity test it primarily serves.
func carvedSentinels() []carvedSentinel {
	return []carvedSentinel{
		{"ErrInvalidLeaver", app.ErrInvalidLeaver, matchedit.ErrInvalidLeaver},
		{"ErrInvalidReplayCode", app.ErrInvalidReplayCode, matchedit.ErrInvalidReplayCode},
		{"ErrReplayCodeTaken", app.ErrReplayCodeTaken, matchedit.ErrReplayCodeTaken},
		{"ErrInvalidMoment", app.ErrInvalidMoment, matchedit.ErrInvalidMoment},
		{"ErrMomentEmpty", app.ErrMomentEmpty, matchedit.ErrMomentEmpty},
		{"ErrInvalidThrower", app.ErrInvalidThrower, matchedit.ErrInvalidThrower},
		{"ErrInvalidExclusionReason", app.ErrInvalidExclusionReason, matchedit.ErrInvalidExclusionReason},
		{"ErrEmptyAnnotation", app.ErrEmptyAnnotation, matchedit.ErrEmptyAnnotation},
		{"ErrInvalidPlayMode", app.ErrInvalidPlayMode, matchedit.ErrInvalidPlayMode},
		{"ErrInvalidQueueType", app.ErrInvalidQueueType, matchedit.ErrInvalidQueueType},
		{"ErrInvalidReviewedBy", app.ErrInvalidReviewedBy, matchedit.ErrInvalidReviewedBy},
		{"ErrIgnoreFilenameRequired", app.ErrIgnoreFilenameRequired, matchedit.ErrIgnoreFilenameRequired},
		{"ErrMatchKeyRequired", app.ErrMatchKeyRequired, matchedit.ErrMatchKeyRequired},
		{"ErrInvalidResult", app.ErrInvalidResult, matchedit.ErrInvalidResult},
		{"ErrStatOutOfRange", app.ErrStatOutOfRange, matchedit.ErrStatOutOfRange},
		{"ErrDuplicateHeroPosition", app.ErrDuplicateHeroPosition, matchedit.ErrDuplicateHeroPosition},
		{"ErrUnknownMap", app.ErrUnknownMap, matchedit.ErrUnknownMap},
		{"ErrUnknownHero", app.ErrUnknownHero, matchedit.ErrUnknownHero},
		{"ErrUnknownRank", app.ErrUnknownRank, matchedit.ErrUnknownRank},
		{"ErrManualNeedsMap", app.ErrManualNeedsMap, matchedit.ErrManualNeedsMap},
		{"ErrInvalidPlayedAt", app.ErrInvalidPlayedAt, matchedit.ErrInvalidPlayedAt},
		{"ErrInvalidRank", app.ErrInvalidRank, matchedit.ErrInvalidRank},
		{"ErrMatchKeyExists", app.ErrMatchKeyExists, matchedit.ErrMatchKeyExists},
		{"ErrNothingToConfirm", app.ErrNothingToConfirm, matchedit.ErrNothingToConfirm},
		{"ErrReadingChanged", app.ErrReadingChanged, matchedit.ErrReadingChanged},
		{"ErrRestoreInvalid", app.ErrRestoreInvalid, snapshot.ErrRestoreInvalid},
		// The one carved sentinel whose alias is spelled differently from its
		// leaf: pkg/cmd keeps naming ErrInvalidBackupInterval, and inside a
		// package called snapshot the "Backup" half was stutter. A rename on
		// one side only is exactly the mistake this row catches.
		{"ErrInvalidBackupInterval", app.ErrInvalidBackupInterval, snapshot.ErrInvalidInterval},

		// The EARLIER carves. These were not part of this campaign, and that is
		// precisely why they were missing: the table was written for the six
		// packages being carved and nothing asserted it covered the rest, so
		// pkg/profiles and pkg/gamedata sat outside every rung of the ladder.
		// Re-declaring ErrMoveStrandsCandidate left the whole Go suite green
		// while POST /api/v1/matches/transfers started answering 500 in place
		// of 409. The completeness test below is what stops that recurring.
		{"ErrProfileExists", app.ErrProfileExists, profiles.ErrProfileExists},
		{"ErrProfileNotFound", app.ErrProfileNotFound, profiles.ErrProfileNotFound},
		{"ErrProfileActive", app.ErrProfileActive, profiles.ErrProfileActive},
		{"ErrInvalidProfileName", app.ErrInvalidProfileName, profiles.ErrInvalidProfileName},
		{"ErrMoveTargetIsActive", app.ErrMoveTargetIsActive, profiles.ErrMoveTargetIsActive},
		{"ErrMoveStrandsCandidate", app.ErrMoveStrandsCandidate, profiles.ErrMoveStrandsCandidate},
		{"ErrMoveSplitsSelfReview", app.ErrMoveSplitsSelfReview, profiles.ErrMoveSplitsSelfReview},
		{"ErrDataUpdateMalformed", app.ErrDataUpdateMalformed, gamedata.ErrDataUpdateMalformed},
		{"ErrDataUpdateChecksum", app.ErrDataUpdateChecksum, gamedata.ErrDataUpdateChecksum},
		{"ErrDataUpdateIO", app.ErrDataUpdateIO, gamedata.ErrDataUpdateIO},
		{"ErrDataUpdateMainFetchFailed", app.ErrDataUpdateMainFetchFailed, gamedata.ErrDataUpdateMainFetchFailed},
	}
}

func TestSentinelLadder_LeafSentinelsAreTheSameValue(t *testing.T) {
	for _, c := range carvedSentinels() {
		if c.alias == nil || c.leaf == nil {
			t.Errorf("%s: alias or leaf sentinel is nil", c.name)
			continue
		}
		// Identity, deliberately — NOT errors.Is. errors.Is would also pass
		// for an alias that merely WRAPS the leaf, and a wrapping alias keeps
		// the status while silently changing the problem+json detail the
		// client reads. The two must be the same value.
		//nolint:errorlint,err113 // identity is the assertion; errors.Is would accept a wrapping alias, which is the bug
		if c.alias != c.leaf {
			t.Errorf("%s: the shell's alias is not the leaf's value — a leaf error "+
				"will not satisfy errors.Is against it, and the route falls to 500", c.name)
		}
	}
}

// The table above goes stale the moment someone adds a sentinel and wires it
// into a handler. Reading the source is the only way to notice — the same
// approach the frontend uses to pin TIER_ORDER against ranks.yaml.
func TestSentinelLadder_EveryCmdSentinelIsPinned(t *testing.T) {
	pinned := map[string]bool{}
	for _, s := range sentinels {
		pinned[s.name] = true
	}

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	ref := regexp.MustCompile(`\bapp\.(Err[A-Za-z]+)\b`)
	missing := map[string]string{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		for _, m := range ref.FindAllStringSubmatch(string(src), -1) {
			if !pinned[m[1]] {
				missing[m[1]] = f
			}
		}
	}
	if len(missing) > 0 {
		names := make([]string, 0, len(missing))
		for n := range missing {
			names = append(names, n+" ("+missing[n]+")")
		}
		sort.Strings(names)
		t.Errorf("pkg/cmd references %d sentinel(s) the ladder does not pin: %s\n"+
			"Add them to the sentinels table — an unpinned sentinel can lose its "+
			"identity in a carve and silently become a 500.", len(missing), strings.Join(names, ", "))
	}
}

// The carved table above has the same staleness problem the sentinels table
// has, and for a worse reason: a sentinel that is a leaf re-export AND carries
// msg:"" in the sentinels table (message owned by the leaf) gets NEITHER
// message coverage NOR identity coverage if its carved row is missing. It sits
// in the ladder while being outside every rung of it.
//
// That was not hypothetical. Three sentinels were in exactly that state —
// ErrMoveStrandsCandidate, ErrMoveTargetIsActive, ErrDataUpdateMalformed —
// left behind by the profiles and gamedata carves that predate this campaign.
// Re-declaring any of them as a same-message errors.New kept the entire Go
// suite green while the matching route silently fell from 409 to 500.
//
// So: every plain alias in pkg/app/*_alias.go must have an identity row. The
// alias files are the authoritative list because a plain alias is the ONLY
// safe form — the alias blocks say so, and this reads them rather than
// trusting that they were followed.
func TestSentinelLadder_EveryAliasedSentinelHasAnIdentityRow(t *testing.T) {
	pinned := map[string]bool{}
	for _, c := range carvedSentinels() {
		pinned[c.name] = true
	}

	files, err := filepath.Glob(filepath.Join("..", "app", "*_alias.go"))
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no pkg/app/*_alias.go files found — the carve layout moved and " +
			"this test would silently pass forever; fix the glob")
	}

	// `ErrX = leafpkg.ErrY` — the plain-alias form. A re-declaration
	// (errors.New) or a wrap (fmt.Errorf) does not match, and is caught by the
	// identity assertions instead.
	alias := regexp.MustCompile(`(?m)^\s*(Err[A-Za-z0-9]+)\s+=\s+[a-z][A-Za-z0-9_]*\.Err[A-Za-z0-9]+`)
	missing := map[string]string{}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		for _, m := range alias.FindAllStringSubmatch(string(src), -1) {
			if !pinned[m[1]] {
				missing[m[1]] = filepath.Base(f)
			}
		}
	}

	if len(missing) > 0 {
		names := make([]string, 0, len(missing))
		for n := range missing {
			names = append(names, n+" ("+missing[n]+")")
		}
		sort.Strings(names)
		t.Errorf("%d aliased sentinel(s) have no identity row: %s\n"+
			"Add a row to the carved table. Without one, re-declaring the alias "+
			"instead of aliasing it passes every test here and turns its route "+
			"into a silent 500.", len(missing), strings.Join(names, ", "))
	}
}
