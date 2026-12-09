package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"recall/pkg/parser"
)

// Store is the persistence boundary the app interacts with. Five typed
// Upsert methods (one per screenshot type) write a parent row plus its
// child rows in a single transaction; LoadAll reads every parent row
// across the five tables with children pre-attached.
type Store interface {
	UpsertSummary(r SummaryRow) error
	UpsertTeams(r TeamsRow) error
	UpsertPersonal(r PersonalRow) error
	UpsertRank(r RankRow) error
	UpsertUnknown(r UnknownRow) error

	// DeleteScreenshotSiblings removes filename's rows in screenshots
	// folder dirID from every screenshot table except keepType's (children
	// CASCADE), including the recognized-skip registries. The write path
	// calls it on every insert so a re-parse that reclassifies a
	// screenshot doesn't strand the old-type row beside the new one. Rows
	// of the same name in other folders are other screenshots and stay.
	// Idempotent.
	DeleteScreenshotSiblings(dirID int64, filename string, keepType parser.ScreenshotType) error

	// DeleteScreenshotRows removes filename's rows from every screenshot
	// table (children CASCADE) and its pending candidate set, returning —
	// sorted — the match keys left with zero parent rows so the caller
	// can hard-delete them. The Dismiss path's store half: siblings and
	// the dedup registry survive. Idempotent on absent filenames.
	DeleteScreenshotRows(filename string) ([]string, error)

	// EnsureScreenshotsDir inserts a screenshots_dirs row for path if
	// one doesn't exist and returns its id. Idempotent — repeated calls
	// with the same path return the same id. Empty path returns the
	// id=1 sentinel row ("dir unset", seeded by schema.sql) so the
	// NOT NULL screenshots_dir_id FK always points at a real row.
	EnsureScreenshotsDir(path string) (int64, error)

	// LookupScreenshotsDir returns the on-disk path recorded for the
	// given screenshots_dirs row id. Used by ScreenshotHandler to
	// resolve `/_screenshot/<dir-id>/<filename>` URLs at request time.
	// Returns ("", nil) for id == 0 (the "use current setting"
	// sentinel embedded in URLs for unparsed files in the watched
	// folder) and for unknown ids. Errors only surface for DB-level
	// failures.
	LookupScreenshotsDir(id int64) (string, error)

	// LoadAllFilenames returns every filename across all five parent
	// tables, so the parse loop can skip OCR for already-parsed files.
	LoadAllFilenames() (map[string]bool, error)
	// LoadFilenamesForDir is LoadAllFilenames scoped to one screenshots
	// folder — what the parse skip set needs, since filename is a basename.
	LoadFilenamesForDir(dirID int64) (map[string]bool, error)

	// LoadAll bulk-reads every row across all 10 tables and returns
	// them grouped by parent type with children already attached.
	LoadAll() (Screenshots, error)

	// StaleParseCount reports how many distinct MATCHES hold at least one
	// screenshot row written by a parser older than `current`
	// (parser.Generation). It answers exactly one user-facing question — "would
	// Re-parse All actually improve anything?" — so it counts matches, the unit
	// the user sees, not screenshot rows.
	//
	// A NULL generation counts as stale: those rows predate the column, so they
	// certainly predate the current parser.
	StaleParseCount(current int) (int, error)

	// Ambiguous-attribution surface. When a screenshot's parse can't
	// pin a single match (EAD signature matches in the 5-30 min
	// ambiguous zone, multiple matches inside 0-30 min, or a
	// timestamp-window tie), the resolver records candidates here
	// and the screenshot's parent row stores
	// `match_key = "ambiguous-<base64url(filename)>"`. Other screenshots within
	// mergeWindow of that screenshot inherit the same sentinel via
	// the timestamp-window pass, so several rows can share one
	// ambiguous match_key. The user picks the real match via
	// `ResolveAmbiguous`, which rewrites every parent row carrying
	// that match_key in lockstep.
	//
	// ApplyAmbiguity is idempotent: it always deletes the filename's
	// rows first, then re-inserts iff cands is non-empty. Presence
	// of any row for filename in ambiguous_candidates is itself the
	// ambiguity flag.
	//
	// ResolveAmbiguous returns (true, nil) on success, (false, nil)
	// when there are no candidates to resolve (caller maps to 404). The
	// caller passes the decoded `filename` (the candidate-table key) since
	// the sentinel match_key now carries it base64url-encoded.
	// DemoteMatchToAmbiguous is ResolveAmbiguous's inverse, used by the
	// end-of-parse duplicate sweep: every parent row carrying matchKey
	// is rewritten onto the ambiguous sentinel and cands is recorded
	// under filename in one transaction. (false, nil) when no row
	// carried the key (nothing was demoted, no candidates recorded).
	ApplyAmbiguity(filename string, cands []AmbiguousCandidate) error
	LoadAmbiguousCandidatesFor(filename string) ([]AmbiguousCandidate, error)
	ResolveAmbiguous(filename, ambiguousMatchKey, newMatchKey string) (bool, error)
	DemoteMatchToAmbiguous(matchKey, ambiguousMatchKey, filename string, cands []AmbiguousCandidate) (bool, error)

	// The "keep separate" verdict on a possible duplicate — the judgment
	// the user made so they are not asked to make it twice.
	// LoadAllDuplicateLinks reads each stored row from BOTH ends, because
	// "these two look like the same match" is a claim about the pair.
	// The coach's own sittings — coach-AUTHORED, so they survive Clear()
	// like coach_notes. Written when the corpus is claimed, filed under a
	// player when the coach names them (or corrects it), stamped and
	// frozen when it is handed back. An unstamped row is an ABANDONED
	// sitting and is kept on purpose.
	StartCoachSession(row CoachSessionRow) error
	PointCoachSessionAt(sessionID string, playerRef int64, handle string, kind CoachKind) error
	EndCoachSession(sessionID string, outcome SittingStatus, focus []CoachSessionFocusRow) error
	// CoverCoachSessionMatches records the sitting's whole reel, in order —
	// a replay session's reel grows after open. ErrCoachSessionUnknown when
	// the sitting has no row; so do PointCoachSessionAt and EndCoachSession.
	CoverCoachSessionMatches(sessionID string, matchKeys []string) error
	ListCoachSessions(playerRef int64) ([]CoachSessionRow, error)

	LinkDuplicateMatches(matchKey, duplicateOf string) error
	LoadAllDuplicateLinks() (map[string][]string, error)

	// AddMatchMarker records a "new match" press at a naive-local wall-clock
	// instant, truncated to the second; pressing twice in one second is one
	// marker. LoadAll returns every marker in Screenshots.MatchMarkers.
	AddMatchMarker(at time.Time) error

	// Match-annotation surface — user-curated per-match notes.
	// SetAnnotation upserts; DeleteAnnotation removes by key; LoadAnnotations
	// returns the full map keyed by match_key for the aggregator to attach
	// to MatchRecords at read time.
	SetAnnotation(a Annotation) error
	// SetAnnotationAt is the restore-only variant: the row keeps the
	// `annotated_at` it carries instead of being re-stamped with the
	// import clock (empty still falls back to the server clock). Only a
	// bundle import supplies an instant — every live edit goes through
	// SetAnnotation so the timestamp stays the server's to assign.
	SetAnnotationAt(a Annotation) error
	DeleteAnnotation(matchKey string) error
	LoadAnnotations() (map[string]Annotation, error)

	// The player's own timestamped moments — many per match, so addressed by
	// the moment's own id rather than the match key. UpsertMatchMoment keeps
	// the id minted on the first save and refuses one already used on a
	// DIFFERENT match (ErrMomentMatchMismatch); the id comes from the client,
	// so it is not a namespace to trust.
	UpsertMatchMoment(m MatchMoment) (MatchMoment, error)
	DeleteMatchMoment(matchKey, momentID string) error
	LoadMatchMoments() (map[string][]MatchMoment, error)

	// Images a moment points at, content-addressed. The first bytes this app
	// owns rather than reads: they answer to Clear, to a match deletion, and
	// they ride a profile move and a backup because they live in the database.
	// PutMomentImage returns the digest it stored under; LoadMomentImage
	// reports `false` rather than an error for a digest nothing stored, since
	// a moment can outlive its picture. PruneOrphanMomentImages collects what
	// nothing points at any more.
	PutMomentImage(raw []byte, mime string) (string, error)
	LoadMomentImage(sha string) (MomentImage, bool, error)
	// PruneOrphanMomentImages collects images nothing points at and older than
	// minAge. The age matters: an upload precedes the save of the moment that
	// will name it, so a sweep with no grace period can take a frame somebody
	// is still in the middle of attaching.
	PruneOrphanMomentImages(minAge time.Duration) (int, error)

	// User match-data override layer — the single source for BOTH inline
	// edits of a parsed match AND hand-entered matches. UpsertUserMatchData
	// replaces a match's override row + children; DeleteUserMatchData removes
	// them (reset-to-OCR / manual-delete); LoadAllUserMatchData returns the
	// full map the aggregator grafts over the OCR Data at read time. A
	// match_key with a row here but no screenshot row anywhere is a manual
	// match.
	UpsertUserMatchData(d UserMatchData) error
	DeleteUserMatchData(matchKey string) error
	LoadAllUserMatchData() (map[string]UserMatchData, error)

	// MatchKeyExists reports whether matchKey is already used anywhere —
	// across the five parent tables and the user-data override layer. Used
	// to reject a manual-match create that would collide with an existing
	// match so the user picks a different minute.
	MatchKeyExists(matchKey string) (bool, error)

	// Soft-delete surface — flag a match as hidden so the aggregator
	// drops it from the default match list (FilterRail "Hidden · N"
	// toggle opts it back in). Per-screenshot rows stay intact so
	// re-parses skip the source files naturally.
	HideMatch(matchKey string) error
	UnhideMatch(matchKey string) error
	LoadHiddenKeys() (map[string]bool, error)

	// Reference-gap acknowledgements — presence-is-state sidecar for the
	// Unknown tab's gap warnings: acknowledging hides the WARNING while
	// the match and its rows stay (a future reference-data update can
	// still resolve it). Both writes idempotent.
	AcknowledgeReferenceGap(matchKey string) error
	UnacknowledgeReferenceGap(matchKey string) error
	LoadAcknowledgedReferenceGaps() (map[string]bool, error)

	// Field-reading confirmations — the user said a flagged reading is right
	// as read. Each holds the value confirmed, so the read path can re-open a
	// flag whose reading has since changed. Confirming again replaces the
	// value; unconfirming is idempotent. LoadFieldConfirmations is keyed by
	// match_key.
	ConfirmFieldReading(matchKey string, field parser.FieldPath, value string) error
	UnconfirmFieldReading(matchKey string, field parser.FieldPath) error
	LoadFieldConfirmations() (map[string]ConfirmedReadings, error)

	// Pinned matches — same presence-is-state sidecar as hidden.
	PinMatch(matchKey string) error
	UnpinMatch(matchKey string) error
	LoadPinnedKeys() (map[string]bool, error)

	// HardDeleteMatch removes every trace of matchKey from the DB —
	// rows across all five parent tables (children CASCADE), the
	// hidden_matches flag, the annotation, the review-status row, the
	// user override layer, the queue / play-mode aux rows, and the
	// ambiguity surface (candidate rows referencing the key, plus the
	// candidate sets of its own screenshots when the key is the
	// ambiguous sentinel). Surface for the Dismiss affordance
	// on the Hidden drawer. Idempotent.
	HardDeleteMatch(matchKey string) error

	// Per-match review-status surface — `'self'` (user reviewed the
	// VOD themselves) or `'coach'` (a coach reviewed it). Presence
	// in match_reviews IS the "reviewed" signal; absence means "not
	// reviewed." SetReview upserts; ClearReview deletes; LoadReviews
	// returns the full map keyed by match_key for the aggregator to
	// attach to match.Record. Each ReviewState carries `reviewed_at`
	// (a server-assigned timestamp) so the dossier can compute
	// activity windows like "days since last review."
	SetReview(matchKey, reviewedBy string) error
	// SetReviewAt is the restore-only variant of SetReview: reviewedAt is
	// the instant the bundle carried, replayed verbatim (empty falls back
	// to the server clock). Same split as SetAnnotationAt — a live "mark
	// reviewed" always stamps now.
	SetReviewAt(matchKey, reviewedBy, reviewedAt string) error
	ClearReview(matchKey string) error
	LoadReviews() (map[string]ReviewState, error)

	// Per-match queue-type surface — 'role' (5v5 role queue) or
	// 'open' (6v6 open queue). Presence in match_queue IS the "queue
	// known" signal; absence means "queue not set." Set by the user
	// via the right-panel radiogroup today; a future parser update
	// will also write here when it can count team rows on a
	// teams screenshot. SetMatchQueue upserts; ClearMatchQueue
	// deletes; LoadMatchQueues returns the full map keyed by
	// match_key for the aggregator to attach to match.Record.
	SetMatchQueue(matchKey, queueType string) error
	ClearMatchQueue(matchKey string) error
	LoadMatchQueues() (map[string]QueueState, error)
	// BulkSetMatchQueue upserts the same queue_type onto every key
	// in the slice inside ONE transaction. queueType="" deletes the
	// rows (bulk Clear). Single-transaction so a partial mid-write
	// crash leaves the table in a consistent state. Empty key slice
	// is a no-op — callers don't need to short-circuit.
	BulkSetMatchQueue(matchKeys []string, queueType string) error

	// Per-match play-mode override — 'quickplay' or 'competitive'.
	// User-set via the right-panel radiogroup; the aggregator falls
	// back to data.mode (parser-written) when this is absent, and
	// then to rank-row presence (rank only appears in ranked play)
	// before giving up. SetMatchPlayMode upserts; ClearMatchPlayMode
	// deletes; LoadMatchPlayModes returns the full map keyed by
	// match_key for the aggregator to attach to match.Record.
	SetMatchPlayMode(matchKey, playMode string) error
	ClearMatchPlayMode(matchKey string) error
	LoadMatchPlayModes() (map[string]PlayModeState, error)

	// ReAggregateUnknowns walks every per-screenshot row whose
	// canonical hero / map is empty but whose raw OCR is preserved,
	// runs the caller-supplied matchers against the current
	// roster, and writes back rows that now resolve to canonical. Used
	// at App.Startup so a YAML release that adds a new hero/map
	// (e.g. Miyazaki) retroactively promotes previously-unknown
	// records — no Tesseract re-run required. Returns the number
	// of rows promoted (hero promotions + map promotions, deduped
	// per row). One transaction across all three parent tables so
	// a partial mid-write crash leaves the table consistent.
	ReAggregateUnknowns(heroFn func(rawHero string) string, mapFn func(rawMap string) string) (int, error)
	// BulkSetMatchPlayMode upserts the same play_mode onto every key
	// in the slice inside ONE transaction. playMode="" deletes the
	// rows (bulk Clear). Same crash-consistency rationale as
	// BulkSetMatchQueue.
	BulkSetMatchPlayMode(matchKeys []string, playMode string) error

	// Ignored-screenshots surface — per-file suppress list for the
	// Dismiss affordance on the Unknown tab. Presence in
	// ignored_screenshots means "skip this filename on every future
	// parse run." Idempotent: adding an already-ignored filename
	// refreshes the timestamp; removing a non-ignored one is a no-op.
	//
	// LoadIgnoredFilenames is the hot path the parse loop consults
	// (presence-only map). ListIgnoredScreenshots returns the same
	// rows with their `ignored_at` timestamp for the Settings panel.
	// ClearIgnoredScreenshots truncates the table in one statement
	// for the bulk "Re-enable all" action.
	// Content-hash dedup registry: UpsertIngestedFile records a file's
	// hash (+ the canonical filename when it was a byte-identical
	// copy); LoadIngestedFiles is the one bulk read the parse loop's
	// dedup pre-scan consults.
	UpsertIngestedFile(file FileRef, contentHash string, duplicateOf FileRef) error
	LoadIngestedFiles() (map[FileRef]IngestedFile, error)

	// Per-screenshot field evidence: the region each reading came from and
	// the templates' second opinion on it. ReplaceFieldEvidence makes ev the
	// screenshot's whole record (an empty ev forgets it); LoadFieldEvidence
	// is the one bulk read. Every method that deletes a screenshot's rows
	// (Clear, HardDeleteMatch, DeleteScreenshotRows, DeleteUnknownScreenshot)
	// deletes its evidence too.
	ReplaceFieldEvidence(file FileRef, ev ScreenshotEvidence) error
	LoadFieldEvidence() (map[FileRef]ScreenshotEvidence, error)

	AddIgnoredScreenshot(filename string) error
	RemoveIgnoredScreenshot(filename string) error
	LoadIgnoredFilenames() (map[string]bool, error)
	ListIgnoredScreenshots() ([]IgnoredRow, error)
	ClearIgnoredScreenshots() error

	// Failed-file ledger — per-file OCR failure records for the Unknown
	// tab's "Failed to read" triage section, keyed by (folder, filename).
	// RecordFailedFile upserts (attempts+1 for a parse_failed kind, none for
	// ocr_unavailable; refreshed kind/error/last_failed_at, preserved
	// first_failed_at); RemoveFailedFile is the idempotent delete the
	// success path and Retry call; RemoveFailedFilesNamed drops the name in
	// every folder (Dismiss, whose ignore list is by name); ListFailedFiles
	// returns rows most recently failed first. LoadFailedFilenames(dirID,
	// minAttempts) is the parked-set loader: one folder's filenames at
	// or past the app layer's attempt cap, which normal runs skip.
	RecordFailedFile(file FileRef, kind FailureKind, errMsg string) error
	RemoveFailedFile(file FileRef) error
	RemoveFailedFilesNamed(filename string) error
	ListFailedFiles() ([]FailedFileRow, error)
	LoadFailedFilenames(dirID int64, minAttempts, generation int) (map[string]bool, error)

	// All-Heroes-screenshots surface — recognized-but-unstored skip list.
	// The PERSONAL "All Heroes" aggregate view carries no data worth
	// extracting (its combat totals duplicate the TEAMS screen, and its card
	// icons defeat the OCR), so the parser classifies it "all_heroes" and the
	// write path records only the filename here. Presence means "recognized,
	// skip on every future parse run" — the same hot-path role
	// LoadIgnoredFilenames plays — which keeps the screen out of both the
	// match aggregation and the Unknown tab without re-OCRing it each run.
	UpsertAllHeroesScreenshot(file FileRef) error
	LoadAllHeroesFilenames(dirID int64) (map[string]bool, error)

	// History-screenshots surface — the same recognized-skip role for the
	// career profile's HISTORY list, which is not a match screen at all.
	UpsertHistoryScreenshot(file FileRef) error
	LoadHistoryFilenames(dirID int64) (map[string]bool, error)
	// DeleteUnknownScreenshot retires a recognized file's Unknown row and its
	// pending ambiguity, leaving any typed row alone.
	DeleteUnknownScreenshot(filename string) error

	// Coaching surface — coach-authored notes keyed by player, the received
	// layer keyed by match_key, staged returns, and the tracked-key
	// registry. See store_coach.go.
	CoachStore

	// The player's saved self-review sittings over their own matches. Match
	// history like the received coach layer. See store_self_review.go.
	SelfReviewStore

	// The "share with a coach" SENT ledger. See store_share_exports.go.
	ShareExportStore

	// "What to work on", as rows — the coach's authored list, the player's
	// own, and what a coach sent them. See store_focus_items.go.
	FocusItemStore

	// The player's saved teammates — tag to display name. Not keyed on a
	// match, and not wiped by Clear. See store_roster.go.
	RosterStore

	// Clear deletes every row in every table — children cascade — EXCEPT the
	// coach-authored family (coach_players / coach_notes /
	// coach_sessions) and the saved roster, neither of which is match
	// history.
	Clear() error
	// Database health + maintenance surface (Settings → Advanced →
	// Database health). Health is read-only and safe mid-parse;
	// Optimize / Vacuum are serialized against parses by the app
	// layer (Vacuum takes an exclusive lock for its duration).
	Health() (Health, error)
	Optimize() error
	Vacuum() error

	Close() error

	// InTransaction runs fn against a Store whose every write lands in one
	// transaction: all of them when fn returns nil, none when it returns an
	// error or panics. A nested call is ErrNestedTransaction. The Store fn
	// receives is valid only inside fn.
	InTransaction(fn func(Store) error) error
}

// SQLStore is the production Store, backed by *sql.DB. Methods are
// split across `store_<concern>.go` files — `ls pkg/db/store_*.go` is
// the source of truth for the available concerns.
//
// Per-concern UPSERT methods (one parent + its children) run inside
// a single transaction so a child constraint violation rolls the
// parent back too. Parent UPSERT excludes parsed_at from the SET
// clause so the first-insert timestamp is preserved across re-parses;
// the INSERT writes the row's own ParsedAt when it carries one (see
// suppliedInstantOrNow) so a restore replays the original instant.
// Child writes use DELETE-then-INSERT — the child table has no UNIQUE
// on a non-PK column we could hook ON CONFLICT to, and the parent's
// id may also change semantically on conflict-update. Wiping and
// re-inserting is correct and simple.
type SQLStore struct {
	db conn
	// path is the on-disk database location (":memory:" for test
	// stores) — retained so Health() can stat the file + WAL sizes.
	path string
}

var _ Store = (*SQLStore)(nil)

// NewSQLStore opens the SQLite database at path, applies the schema, and
// enables foreign-key enforcement so ON DELETE CASCADE fires for child
// rows. path may be ":memory:" for tests.
// prepareDatabase brings an opened handle up to what this build believes:
// the schema it expects, and the data shapes today's loaders can read.
//
// The ORDER is the substance. Each step assumes the ones above it have run,
// and two of them assume it in a way that decides whether the app opens at
// all — see the replay-code step.
func prepareDatabase(d *sql.DB) error {
	if err := applySchema(d); err != nil {
		return fmt.Errorf("schema: %w", err)
	}
	// Add nullable columns introduced after the DB was first created (the one
	// case CREATE TABLE IF NOT EXISTS can't cover) so an upgraded DB keeps its
	// history instead of 500ing every insert. Additive-only; see schema.go.
	if err := ensureAdditiveColumns(d); err != nil {
		return fmt.Errorf("ensure additive columns: %w", err)
	}
	// Heal rows written before a now-NOT-NULL column existed (legacy
	// nullable shapes keep their NULLs; the loaders scan plain strings).
	if err := backfillLegacyNulls(d); err != nil {
		return fmt.Errorf("backfill legacy nulls: %w", err)
	}
	// The opposite direction, and it cannot be healed: a column that has SHED
	// its NOT NULL can't be altered in place by SQLite. Refuse to open rather
	// than let every NULL write roll a whole rank row back — see schema.go.
	if err := ensureNoStaleNotNull(d); err != nil {
		return err
	}
	// No-op until the first migration file lands post-1.0; the
	// framework is wired in so adding one is a drop-in addition.
	if err := applyMigrations(d); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

func NewSQLStore(path string) (*SQLStore, error) {
	// Pragmas ride the DSN so modernc applies them to EVERY pooled
	// connection — a one-off d.Exec only configures whichever single
	// connection ran it, leaving the rest of the pool on SQLite defaults.
	// The load-bearing one is busy_timeout: its default of 0 means a read
	// racing the parse's write fails immediately with SQLITE_BUSY, which
	// surfaced as an intermittent 500 on GET /matches mid-parse. A non-zero
	// timeout makes the loser wait for the lock instead. foreign_keys(1)
	// likewise reaches every connection (CASCADE was only enforced on one).
	// journal_mode(wal) lets the UI's reads proceed against the last
	// committed snapshot while the parse loop writes, instead of queuing
	// behind the writer's lock (it persists in the file; re-asserting per
	// connection is harmless). synchronous(normal) is the WAL-recommended
	// durability point — fsync at checkpoint, not per-commit; the WAL
	// still guarantees crash consistency — and is per-connection, so it
	// MUST ride the DSN. Restore already drops stale -wal/-shm sidecars
	// when swapping the database file (pkg/app/backup.go).
	// :memory: stays bare — it's single-connection by reuse, so the Exec
	// below is the reliable setter there; the query-string DSN isn't worth
	// the shared-cache complexity for tests.
	dsn := path
	if path != ":memory:" {
		dsn += "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)" +
			"&_pragma=journal_mode(wal)&_pragma=synchronous(normal)"
	}
	d, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// Reliable for :memory: (and a harmless re-assert on file paths, where
	// the DSN already enabled it). SQLite ships FK enforcement OFF — without
	// it the schema's ON DELETE CASCADE rules are parsed and silently ignored.
	if _, err := d.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		_ = d.Close()
		return nil, err
	}
	if err := prepareDatabase(d); err != nil {
		_ = d.Close()
		return nil, err
	}
	store := &SQLStore{db: poolConn{d}, path: path}
	// Reclaim screenshots_dirs rows orphaned by deleted matches / changed watch
	// folders (the FK is RESTRICT, so they never go on their own).
	if _, err := store.PruneScreenshotsDirs(); err != nil {
		_ = d.Close()
		return nil, fmt.Errorf("prune screenshots_dirs: %w", err)
	}
	if err := store.abandonOpenCoachSessions(); err != nil {
		_ = d.Close()
		return nil, err
	}
	return store, nil
}

// Close closes the database. A Store handed out by InTransaction has
// nothing of its own to close.
func (s *SQLStore) Close() error {
	pool, ok := s.db.(poolConn)
	if !ok {
		return ErrNestedTransaction
	}
	return pool.Close()
}

// suppliedInstantOrNow is the VALUES expression for a server-assigned
// timestamp the caller may override: the instant bound to the placeholder
// when it is non-empty — a bundle restore replays the stamps its rows carried
// rather than rewriting when everything happened — and the server clock when
// it is empty, which is what every live path passes.
const suppliedInstantOrNow = `COALESCE(NULLIF(?,''), strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))`

// dirIDOrSentinel maps a zero `screenshots_dir_id` to the sentinel
// row's id (1, seeded by `schema.sql`). Every parent-row insert must
// supply a valid FK target now that the column is `NOT NULL`; the
// sentinel exists so callers that don't have a real dir at hand
// (test fixtures, legacy imports with orphan FKs) can write a row
// without a constraint violation.
func dirIDOrSentinel(n int64) int64 {
	if n == 0 {
		return SentinelScreenshotsDirID
	}
	return n
}

// staleParseTables are the pipeline parents whose rows carry a parser vintage.
// ignored_screenshots and the recognized-skip registries are deliberately
// absent: the first is a user decision rather than parsed data, and the others
// store only a recognition marker there is nothing to re-read.
var staleParseTables = []string{
	"summary_screenshots", "teams_screenshots",
	"personal_screenshots", "rank_screenshots", "unknown_screenshots",
}

// StaleParseCount implements Store.
func (s *SQLStore) StaleParseCount(current int) (int, error) {
	keys := map[string]struct{}{}
	for _, t := range staleParseTables {
		if err := s.collectStaleKeys(t, current, keys); err != nil {
			return 0, err
		}
	}
	return len(keys), nil
}

// collectStaleKeys adds one table's stale match keys to seen. Extracted so a
// single deferred Close covers every exit path (sqlclosecheck).
func (s *SQLStore) collectStaleKeys(table string, current int, seen map[string]struct{}) error {
	// #nosec G202 -- table comes from staleParseTables, a hard-coded list.
	// Rows whose file is in a recognized-skip registry are excluded, and that
	// is a truth claim rather than a convenience: a file that now classifies as
	// all_heroes or history keeps its older typed row on purpose (evicting it
	// would turn a probe false-positive into silent data loss), and re-parsing
	// it just re-registers it. Its data can never improve, so counting it would
	// promise a gain Re-parse All cannot deliver — and the count would never
	// reach zero however many times the user tried.
	rows, err := s.db.Query(
		"SELECT DISTINCT match_key FROM "+table+
			" WHERE (parser_generation IS NULL OR parser_generation < ?)"+
			" AND (screenshots_dir_id, filename) NOT IN ("+recognizedFilenamesSQL()+")", current)
	if err != nil {
		return fmt.Errorf("stale parse count %s: %w", table, err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return err
		}
		seen[key] = struct{}{}
	}
	return rows.Err()
}
