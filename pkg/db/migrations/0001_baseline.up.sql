-- Migration 0001: the baseline. The whole schema as of 0.36, which
-- was applied verbatim on every open before migrations went live.
-- Statements are separated by `-- statement-end`; the runner splits
-- on that token and executes each piece via a single Exec so a
-- syntax error points at exactly one statement.
--
-- THIS FILE IS FROZEN. Every shipped migration is hash-locked by
-- TestShippedMigrations_AreImmutable, because a database that
-- already recorded version 1 never runs it again: an edit here
-- reaches fresh installs only. A schema change is a new
-- NNNN_<name>.up.sql / .down.sql pair beside this one.
--
-- Every CREATE uses `IF NOT EXISTS` for a reason that outlives the
-- old apply-on-every-open model: an install from before migrations
-- already holds these tables, and runs this file once to adopt them
-- (prepareDatabase also brings its older column shapes up to date).
--
-- Conventions baked into this schema:
--
--   - Every table is declared STRICT: SQLite enforces each column's
--     declared datatype on write (a value that can't losslessly
--     convert raises SQLITE_CONSTRAINT_DATATYPE) instead of applying
--     loose type affinity. STRICT permits only
--     INT/INTEGER/REAL/TEXT/BLOB/ANY — notably NOT `DATETIME`.
--   - Timestamps are therefore TEXT holding an explicit RFC3339 UTC
--     string, stamped by `strftime('%Y-%m-%dT%H:%M:%SZ','now')` rather
--     than `CURRENT_TIMESTAMP` (whose space-separated output isn't
--     RFC3339). This keeps the on-disk value self-describing and
--     byte-identical to the RFC3339 the Go loaders scan — the former
--     `DATETIME` affinity used to synthesize that via a driver
--     time.Time round-trip, which STRICT/TEXT no longer triggers.
--     Matches `played_at_utc`, already TEXT RFC3339.
--   - Identifiers are snake_case throughout. The HTTP surface
--     mirrors this — REST path params + JSON keys are snake_case
--     end-to-end; see `.claude/rules/database.md` +
--     `.claude/rules/api-design.md`.
--   - `screenshots_dir_id` FKs use `ON DELETE RESTRICT` to forbid
--     deleting a `screenshots_dirs` row that any screenshot still
--     references. Drop dependent rows first to free the dir.
--   - Parent tables carry a composite `(match_key, parsed_at)`
--     index. The leading `match_key` covers the single-column
--     by-key queries (hard delete, ambiguous resolution). The
--     trailing `parsed_at` is currently unexploited headroom: the
--     bulk loads read `ORDER BY id` and the aggregator sorts each
--     match group in memory.
--   - `hero_raw` / `map_raw` preserve the OCR'd string when the
--     parser's canonical matcher rejects the candidate. UI surfaces
--     "Unknown hero (miyazaki?)" / "Unknown map (X?)" chips by
--     reading data.hero == '' AND data.hero_raw != '' (same for
--     map). After a YAML release adds a new hero/map, App.Startup's
--     boot re-aggregate walks WHERE hero='' AND hero_raw != '' and
--     re-runs the matcher against the current roster.

CREATE TABLE IF NOT EXISTS screenshots_dirs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  path TEXT NOT NULL UNIQUE,
  first_seen_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end
-- Sentinel row at id=1 for "dir unset" — referenced by every parent
-- row that lacks a real screenshots dir (test fixtures, legacy
-- pre-1.0 imports). `EnsureScreenshotsDir("")` returns 1, so the
-- foreign key always points at a real row and `screenshots_dir_id`
-- can be `NOT NULL`.
INSERT OR IGNORE INTO screenshots_dirs (id, path) VALUES (1, '');
-- statement-end

CREATE TABLE IF NOT EXISTS summary_screenshots (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  filename TEXT NOT NULL,
  match_key TEXT NOT NULL,
  parsed_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  -- references screenshots_dirs(id); RESTRICT prevents orphan rows
  screenshots_dir_id INTEGER NOT NULL DEFAULT 1 REFERENCES screenshots_dirs (id) ON DELETE RESTRICT,
  map TEXT NOT NULL DEFAULT '',
  map_raw TEXT NOT NULL DEFAULT '',
  playlist TEXT NOT NULL DEFAULT '',
  hero TEXT NOT NULL DEFAULT '',
  hero_raw TEXT NOT NULL DEFAULT '',
  -- '' when the banner did not read; the trio otherwise. given a CHECK like its
  -- user_match_data twin, because the IMPORT path validates neither.
  result TEXT NOT NULL DEFAULT '' CHECK (result IN ('', 'victory', 'defeat', 'draw')),
  final_score TEXT NOT NULL DEFAULT '',
  date TEXT NOT NULL DEFAULT '',
  finished_at TEXT NOT NULL DEFAULT '',
  game_length TEXT NOT NULL DEFAULT '',
  -- Canonical UTC instant of the match, derived at parse time by applying the
  -- machine's timezone identity to the naive local date+finished_at (DST-correct
  -- per match date). NULL when date/finished_at are absent/unparseable. The
  -- naive date/finished_at + match_key stay naive-local on purpose — the
  -- correlator (corroborated()) compares them against the naive filename axis;
  -- played_at_utc is an ADDITIVE canonical value, never a re-encoding.
  -- TEXT RFC3339 (like every timestamp here — see the header note); UTC
  -- RFC3339 sorts lexicographically.
  played_at_utc TEXT,
  -- The player's own E/A/D for the match, off the SUMMARY performance panel.
  -- Same names as teams_screenshots' columns because it is the same fact: two
  -- screenshots observe one number, and the read-time fold reconciles them.
  -- They were once perf_*_total, which read as a different quantity and cost a
  -- SUMMARY-only match its whole KDA — the aggregator populated the performance
  -- block from them and left the E/A/D scalars the UI actually renders at zero.
  eliminations INTEGER NOT NULL DEFAULT 0,
  assists INTEGER NOT NULL DEFAULT 0,
  deaths INTEGER NOT NULL DEFAULT 0,
  -- The per-10-minute rates are a SECOND observation off the same panel, not a
  -- derivation of the totals above — no writer computes one from the other, and
  -- game_length is itself OCR. They stay.
  perf_elim_avg_per_10min REAL NOT NULL DEFAULT 0,
  perf_assists_avg_per_10min REAL NOT NULL DEFAULT 0,
  perf_deaths_avg_per_10min REAL NOT NULL DEFAULT 0,
  -- Parser output vintage that produced this row (parser.Generation). NULL =
  -- written before the column existed, which is stale by definition. Drives the
  -- "these matches would gain data from a Re-parse All" count; see
  -- parser.Generation for when to bump it.
  parser_generation INTEGER,
  -- One file is one screenshot, PER FOLDER. filename is a basename
  -- (dedup.go uses e.Name()) and screenshots_dirs genuinely accumulates
  -- rows as the user re-points the folder, so filename alone asserted a
  -- dependency the domain does not hold: a same-named capture in a second
  -- folder was either silently never ingested, or — on Re-parse All —
  -- overwrote the first folder's row wholesale.
  UNIQUE (screenshots_dir_id, filename)
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_summary_match_key_parsed_at ON summary_screenshots (match_key, parsed_at);
-- statement-end

CREATE TABLE IF NOT EXISTS summary_heroes_played (
  summary_screenshot_id INTEGER NOT NULL REFERENCES summary_screenshots (id) ON DELETE CASCADE,
  hero TEXT NOT NULL,
  percent_played INTEGER NOT NULL DEFAULT 0,
  play_time TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (summary_screenshot_id, hero)
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS teams_screenshots (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  filename TEXT NOT NULL,
  match_key TEXT NOT NULL,
  parsed_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  -- references screenshots_dirs(id); RESTRICT prevents orphan rows
  screenshots_dir_id INTEGER NOT NULL DEFAULT 1 REFERENCES screenshots_dirs (id) ON DELETE RESTRICT,
  -- The in-game teams scoreboard is a combat-stats source only; match
  -- identity (map, playlist, hero, role) comes from the SUMMARY / RANK /
  -- PERSONAL screenshots and is merged in by correlation.
  eliminations INTEGER NOT NULL DEFAULT 0,
  assists INTEGER NOT NULL DEFAULT 0,
  deaths INTEGER NOT NULL DEFAULT 0,
  damage INTEGER NOT NULL DEFAULT 0,
  healing INTEGER NOT NULL DEFAULT 0,
  mitigation INTEGER NOT NULL DEFAULT 0,
  -- Queue format inferred from players-per-team on the teams:
  -- 'role' (5v5) or 'open' (6v6); '' when the count couldn't be read.
  -- A user-set match_queue annotation overrides this at read time.
  queue_type TEXT NOT NULL DEFAULT '' CHECK (queue_type IN ('', 'role', 'open')),
  -- Parser output vintage that produced this row (parser.Generation). NULL =
  -- written before the column existed, which is stale by definition. Drives the
  -- "these matches would gain data from a Re-parse All" count; see
  -- parser.Generation for when to bump it.
  parser_generation INTEGER,
  -- One file is one screenshot, PER FOLDER. filename is a basename
  -- (dedup.go uses e.Name()) and screenshots_dirs genuinely accumulates
  -- rows as the user re-points the folder, so filename alone asserted a
  -- dependency the domain does not hold: a same-named capture in a second
  -- folder was either silently never ingested, or — on Re-parse All —
  -- overwrote the first folder's row wholesale.
  UNIQUE (screenshots_dir_id, filename)
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_teams_match_key_parsed_at ON teams_screenshots (match_key, parsed_at);
-- statement-end

CREATE TABLE IF NOT EXISTS teams_hero_stats (
  teams_screenshot_id INTEGER NOT NULL REFERENCES teams_screenshots (id) ON DELETE CASCADE,
  hero TEXT NOT NULL,
  stat_key TEXT NOT NULL,
  stat_value INTEGER NOT NULL,
  PRIMARY KEY (teams_screenshot_id, hero, stat_key)
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS personal_screenshots (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  filename TEXT NOT NULL,
  match_key TEXT NOT NULL,
  parsed_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  -- references screenshots_dirs(id); RESTRICT prevents orphan rows
  screenshots_dir_id INTEGER NOT NULL DEFAULT 1 REFERENCES screenshots_dirs (id) ON DELETE RESTRICT,
  hero TEXT NOT NULL DEFAULT '',
  hero_raw TEXT NOT NULL DEFAULT '',
  -- Parser output vintage that produced this row (parser.Generation). NULL =
  -- written before the column existed, which is stale by definition. Drives the
  -- "these matches would gain data from a Re-parse All" count; see
  -- parser.Generation for when to bump it.
  parser_generation INTEGER,
  -- One file is one screenshot, PER FOLDER. filename is a basename
  -- (dedup.go uses e.Name()) and screenshots_dirs genuinely accumulates
  -- rows as the user re-points the folder, so filename alone asserted a
  -- dependency the domain does not hold: a same-named capture in a second
  -- folder was either silently never ingested, or — on Re-parse All —
  -- overwrote the first folder's row wholesale.
  UNIQUE (screenshots_dir_id, filename)
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_personal_match_key_parsed_at ON personal_screenshots (match_key, parsed_at);
-- statement-end

CREATE TABLE IF NOT EXISTS personal_hero_stats (
  personal_screenshot_id INTEGER NOT NULL REFERENCES personal_screenshots (id) ON DELETE CASCADE,
  hero TEXT NOT NULL,
  stat_key TEXT NOT NULL,
  stat_value INTEGER NOT NULL,
  PRIMARY KEY (personal_screenshot_id, hero, stat_key)
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS rank_screenshots (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  filename TEXT NOT NULL,
  match_key TEXT NOT NULL,
  parsed_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  -- references screenshots_dirs(id); RESTRICT prevents orphan rows
  screenshots_dir_id INTEGER NOT NULL DEFAULT 1 REFERENCES screenshots_dirs (id) ON DELETE RESTRICT,
  rank TEXT NOT NULL DEFAULT '',
  level INTEGER NOT NULL DEFAULT 0,
  -- NULLABLE, and that is a correction: both were NOT NULL DEFAULT 0, which
  -- gave "the caption did not read" and a real reading of 0 the same
  -- representation. It was not hypothetical — 21 of 44 rank captures in the
  -- corpus stored change_percent = 0 because the movement pill was never
  -- recovered, so every consumer was told those matches moved the rank exactly
  -- nowhere. 0 is meanwhile legitimate for both: the bottom of a division, and
  -- a match that genuinely moved nothing.
  rank_progress INTEGER,
  change_percent INTEGER,
  result TEXT NOT NULL DEFAULT '' CHECK (result IN ('', 'victory', 'defeat', 'draw')),
  -- Modifier-row text this release's vocabulary could not account for.
  --
  -- ONE COLUMN, not a child table, which bends "a new repeating-group dimension
  -- gets its own CREATE TABLE" in .claude/rules/database.md. The deviation is
  -- deliberate: there is no chip ENTITY to key rows on. The detector matches
  -- [A-Z]{5,} at WORD level, so "UPHILL BATTLE" is two tokens and the documented
  -- false positive "ENDORSEMENT RECEIVED" is two more — a (rank_screenshot_id,
  -- chip) primary key would normalize word fragments, not chips. rank_modifiers
  -- earns its table because three consumers query per-modifier (the narrow
  -- facets, the dossier counts, the user-override twin); this text feeds none of
  -- them by design, and a table with no join is speculative generality.
  --
  -- The trigger that EARNS the split: the first feature that wants to group by
  -- this value — "count matches by unrecognized chip", or a facet the user can
  -- filter on. At that point the tokenizer needs to emit whole chips too.
  --
  -- It has DELIBERATELY no CHECK: the rank_modifiers CHECK below IS the vocabulary, so
  -- a value that belongs here can never satisfy it — routing this text there
  -- would be a guaranteed constraint violation, which UpsertRank's log-and-skip
  -- would then turn into a guaranteed silent drop. That is this column's own bug
  -- moved one layer down.
  modifiers_raw TEXT NOT NULL DEFAULT '',
  -- Season-4 "HIGHER RANKED THAN 57% OF PLAYERS". Nullable for the same reason
  -- as the two above, which it predates: the caption is absent on every
  -- placement screen and on every capture before season 4, and 0 would assert
  -- the player is ranked above nobody rather than "not reported".
  -- Nullable is also what ensureAdditiveColumns can add to an existing DB.
  rank_percentile INTEGER,
  -- Parser output vintage that produced this row (parser.Generation). NULL =
  -- written before the column existed, which is stale by definition. Drives the
  -- "these matches would gain data from a Re-parse All" count; see
  -- parser.Generation for when to bump it.
  parser_generation INTEGER,
  -- One file is one screenshot, PER FOLDER. filename is a basename
  -- (dedup.go uses e.Name()) and screenshots_dirs genuinely accumulates
  -- rows as the user re-points the folder, so filename alone asserted a
  -- dependency the domain does not hold: a same-named capture in a second
  -- folder was either silently never ingested, or — on Re-parse All —
  -- overwrote the first folder's row wholesale.
  UNIQUE (screenshots_dir_id, filename)
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_rank_match_key_parsed_at ON rank_screenshots (match_key, parsed_at);
-- statement-end

CREATE TABLE IF NOT EXISTS rank_modifiers (
  rank_screenshot_id INTEGER NOT NULL REFERENCES rank_screenshots (id) ON DELETE CASCADE,
  -- Vocabulary mirrors parser.StorableModifiers(), i.e. pkg/parser/modifiers.yaml
  -- plus "demotion protection" (detected separately in parseRank). This list is
  -- ASSERTED against the parser by TestSchemaModifierCheck_MatchesTheParserVocabulary
  -- -- it is no longer kept in sync by this comment alone, because that failed:
  -- 'winning trend' / 'losing trend' reached the parser and never reached here,
  -- and UpsertRank writes parent and children in ONE transaction, so every rank
  -- row carrying either chip was discarded whole. Mirrors the
  -- leaver/queue_type/play_mode/result enum constraints on the sibling tables.
  modifier TEXT NOT NULL CHECK (modifier IN (
    'expected', 'uphill battle', 'reversal', 'consolation',
    'win streak', 'loss streak', 'calibration', 'volatile', 'variance',
    'winning trend', 'losing trend',
    'new map', 'leaver compensation', 'victory', 'defeat', 'draw',
    'demotion protection'
  )),
  PRIMARY KEY (rank_screenshot_id, modifier)
) STRICT;
-- statement-end

-- change is NULLABLE on purpose: NULL means the movement pill could not be
-- read, which is distinct from a match that moved 0 SR. The same distinction
-- rank_screenshots.change_percent already carries.
CREATE TABLE IF NOT EXISTS rank_sr (
  rank_screenshot_id INTEGER NOT NULL REFERENCES rank_screenshots (id) ON DELETE CASCADE,
  hero TEXT NOT NULL,
  sr INTEGER NOT NULL DEFAULT 0,
  change INTEGER,
  PRIMARY KEY (rank_screenshot_id, hero)
) STRICT;
-- statement-end

-- exclusion_reason says WHY a match should not count toward the win rate:
-- a placement, an MMR adjustment, a game lost to the user's own connection.
-- It is a closed vocabulary because a filter reads it back — free text would
-- mean nothing to the tally. '' is "counts normally", which is almost every
-- match, so it is the default rather than a NULL to test for.
CREATE TABLE IF NOT EXISTS match_annotations (
  match_key TEXT PRIMARY KEY,
  note TEXT,
  replay_code TEXT,
  exclusion_reason TEXT NOT NULL DEFAULT ''
    CHECK (exclusion_reason IN ('', 'placement', 'mmr_adjustment', 'outage')),
  annotated_at TEXT DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

-- A replay code names exactly one Overwatch match, and a match key is minted
-- from it, so two matches claiming one code is not a state to model.
--
-- PARTIAL on purpose: most matches have no code, and the column represents
-- that as both NULL and ''. SQLite lets NULLs coexist under a unique index
-- but not empty strings, so an unqualified UNIQUE would refuse to be created
-- the moment two matches had no code — which is to say immediately.
CREATE UNIQUE INDEX IF NOT EXISTS idx_match_annotations_replay_code
  ON match_annotations (replay_code)
  WHERE replay_code IS NOT NULL AND replay_code <> '';
-- statement-end

-- The PLAYER's own timestamped moments — a self-review that can point at
-- seconds the same way a coach's can. Sibling of match_annotations rather than
-- a column on it: several share a match, which is the whole point, and the
-- annotation is a single row by design.
--
-- Images attached to a moment: the frame the timestamped claim is ABOUT.
--
-- The first bytes this app takes custody of. Everything else it displays is a
-- file already sitting in the folder the user pointed at, served read-only —
-- these are ours, so they answer to the same lifecycle every other sidecar
-- does, and living in the database rather than beside it is what makes that
-- automatic: a profile move, a backup and a restore carry them without being
-- taught to.
--
-- CONTENT-ADDRESSED. The same screenshot pinned to three moments is one row,
-- and the reference survives a match rename, which a filename would not.
-- Deliberately NOT foreign-keyed from the moment tables: three of the four
-- are CASCADE-deleted children of a note, and a RESTRICT there would turn
-- every note deletion into a two-step. A reference with no row renders as a
-- missing image, which is a far smaller harm than a delete that cannot run;
-- PruneOrphanMomentImages is what collects the bytes afterwards.
CREATE TABLE IF NOT EXISTS moment_images (
  sha256 TEXT PRIMARY KEY,
  bytes BLOB NOT NULL,
  -- What the serving handler is willing to hand back. Anything else would be
  -- stored only to be refused at read time.
  mime TEXT NOT NULL CHECK (mime IN ('image/png', 'image/jpeg')),
  byte_size INTEGER NOT NULL,
  created_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

-- Deliberately NOT the same table as the coach's received moments. These are
-- the player's own words about their own match; folding both into one list
-- would make "who said this" a column instead of a boundary, and the coach
-- layer's rule is that a coach speaks in their own block.
CREATE TABLE IF NOT EXISTS match_moments (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  moment_id TEXT NOT NULL UNIQUE,
  match_key TEXT NOT NULL,
  match_clock TEXT NOT NULL,
  text TEXT NOT NULL,
  -- Same vocabulary as coach_note_focus_tags, plus '' for an untagged
  -- moment. The player and their coach file a match under the same words,
  -- which is most of what makes a review legible side by side. Unlike the
  -- received-note tables, this one is written straight from the API, so the
  -- CHECK is the last thing between a client and an unreadable tag.
  focus_tag TEXT NOT NULL DEFAULT '' CHECK (focus_tag IN (
    '', 'positioning', 'ult_economy', 'target_priority', 'cooldowns',
    'hero_pick', 'comms', 'mechanics', 'mental'
  )),
  sort_order INTEGER NOT NULL DEFAULT 0,
  -- The frame this moment is about, by content digest into moment_images.
  -- NULL when there is no picture; see that table for why it is not an FK.
  image_sha256 TEXT,
  created_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  updated_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

CREATE INDEX IF NOT EXISTS idx_match_moments_match_key
  ON match_moments (match_key, match_clock, sort_order);
-- statement-end

-- Who disrupted the match, per side. Two sibling set tables rather than a
-- scalar column: a match can carry a thrower on BOTH teams at once, and
-- "a teammate left, then I left" needs two leaver sides on one match.
CREATE TABLE IF NOT EXISTS match_annotation_leavers (
  match_key TEXT NOT NULL,
  side TEXT NOT NULL CHECK (side IN ('self', 'team', 'enemy')),
  PRIMARY KEY (match_key, side),
  FOREIGN KEY (match_key) REFERENCES match_annotations (match_key) ON UPDATE CASCADE ON DELETE CASCADE
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS match_annotation_throwers (
  match_key TEXT NOT NULL,
  side TEXT NOT NULL CHECK (side IN ('self', 'team', 'enemy')),
  PRIMARY KEY (match_key, side),
  FOREIGN KEY (match_key) REFERENCES match_annotations (match_key) ON UPDATE CASCADE ON DELETE CASCADE
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS match_annotation_members (
  match_key TEXT NOT NULL,
  member TEXT NOT NULL,
  PRIMARY KEY (match_key, member),
  FOREIGN KEY (match_key) REFERENCES match_annotations (match_key) ON UPDATE CASCADE ON DELETE CASCADE
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS match_annotation_tags (
  match_key TEXT NOT NULL,
  tag TEXT NOT NULL,
  PRIMARY KEY (match_key, tag),
  FOREIGN KEY (match_key) REFERENCES match_annotations (match_key) ON UPDATE CASCADE ON DELETE CASCADE
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_match_annotation_tags_tag ON match_annotation_tags (tag);
-- statement-end

-- User-curated pins: presence IS the pinned state (the hidden_matches
-- pattern). Pinned matches render in a dedicated section above the
-- date groups.
CREATE TABLE IF NOT EXISTS pinned_matches (
  match_key TEXT PRIMARY KEY,
  pinned_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS hidden_matches (
  match_key TEXT PRIMARY KEY,
  hidden_at TEXT DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

-- Acknowledged reference-data gaps: presence IS the acknowledged state
-- (the hidden_matches pattern). The Unknown tab's gap card warns that a
-- match's OCR'd hero/map didn't resolve against the shipped reference
-- data; acknowledging hides the WARNING while the match and its rows
-- stay — a future YAML update can still resolve it.
CREATE TABLE IF NOT EXISTS acknowledged_reference_gaps (
  match_key TEXT PRIMARY KEY,
  acknowledged_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS unknown_screenshots (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  filename TEXT NOT NULL,
  match_key TEXT NOT NULL,
  parsed_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  -- references screenshots_dirs(id); RESTRICT prevents orphan rows
  screenshots_dir_id INTEGER NOT NULL DEFAULT 1 REFERENCES screenshots_dirs (id) ON DELETE RESTRICT,
  -- Parser output vintage that produced this row (parser.Generation). NULL =
  -- written before the column existed, which is stale by definition. Drives the
  -- "these matches would gain data from a Re-parse All" count; see
  -- parser.Generation for when to bump it.
  parser_generation INTEGER,
  -- One file is one screenshot, PER FOLDER. filename is a basename
  -- (dedup.go uses e.Name()) and screenshots_dirs genuinely accumulates
  -- rows as the user re-points the folder, so filename alone asserted a
  -- dependency the domain does not hold: a same-named capture in a second
  -- folder was either silently never ingested, or — on Re-parse All —
  -- overwrote the first folder's row wholesale.
  UNIQUE (screenshots_dir_id, filename)
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_unknown_match_key_parsed_at ON unknown_screenshots (match_key, parsed_at);
-- statement-end

-- Candidate rows come from three producers: the per-file resolver
-- (EAD-bridge / timestamp-window ambiguity, distances <= 30 min), the
-- end-of-parse duplicate sweep (identical TEAMS stat line, 30 min to 7
-- days), and the re-capture sweep (same played-at instant, map, result
-- and final score, at any distance). The reason is STORED because that
-- third producer overlaps the first on the distance axis — while there
-- were only two, complementary bands, it was derived instead.
-- '' is the per-file resolver, which has nothing to add.
CREATE TABLE IF NOT EXISTS ambiguous_candidates (
  filename TEXT NOT NULL,
  match_key TEXT NOT NULL,
  distance_seconds INTEGER NOT NULL,
  reason TEXT NOT NULL DEFAULT ''
    CHECK (reason IN ('', 'duplicate_stats', 'same_instant')),
  PRIMARY KEY (filename, match_key)
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_ambig_cand_match_key ON ambiguous_candidates (match_key);
-- statement-end

-- A "keep separate" verdict on a possible duplicate. The judgment used to
-- live nowhere: resolving the ambiguity deleted the candidate rows, so the
-- next time the user met either card they had to make the same call again
-- with nothing to show they had already made it.
--
-- BOTH columns name a match, and only one of them is called match_key.
-- The rename registry keys on that name, so duplicate_of needs its own
-- entry in secondaryMatchKeyColumns or a resolve strands it — see db.go.
-- The link is read from both ends: "these two look like the same match"
-- is not a claim about one of them.
CREATE TABLE IF NOT EXISTS duplicate_matches (
  match_key TEXT PRIMARY KEY,
  duplicate_of TEXT NOT NULL,
  judged_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_duplicate_matches_of ON duplicate_matches (duplicate_of);
-- statement-end

CREATE TABLE IF NOT EXISTS match_reviews (
  match_key TEXT PRIMARY KEY,
  reviewed_by TEXT NOT NULL CHECK (reviewed_by IN ('self', 'coach')),
  reviewed_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS match_queue (
  match_key TEXT PRIMARY KEY,
  queue_type TEXT NOT NULL CHECK (queue_type IN ('role', 'open')),
  overridden_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS match_play_mode (
  match_key TEXT PRIMARY KEY,
  play_mode TEXT NOT NULL CHECK (play_mode IN ('quickplay', 'competitive')),
  overridden_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

-- Content-hash registry for every image the parse loop has examined.
-- duplicate_of names the canonical filename when this file was a
-- byte-identical copy (skipped before OCR); NULL for originals. Lets a
-- Steam+system-shortcut double-save cost zero Tesseract time and zero
-- duplicate rows. Only files ingested after this table shipped carry
-- hashes — older history simply never matches.
--
-- The self-reference is declared, and it is load-bearing rather than
-- decorative: a duplicate is skipped before OCR on EVERY run, ReParseAll
-- included, so a row naming a canonical that no longer exists costs the
-- player a recoverable screenshot with no diagnostic anywhere — no parent
-- row, no failed_files entry, nothing on the Unknown tab. CASCADE means the
-- copy cannot outlive what it is a copy of.
--
-- Keyed by (folder, filename): a filename is a basename, and two folders
-- hold same-named captures. A copy may live in another folder than its
-- canonical, so duplicate_of carries the canonical's folder too.
--
-- NULL rather than '' for originals because SQLite exempts a child key with
-- a NULL column from the FK check; '' would demand a parent row named ''. The
-- Go surface keeps a zero FileRef and the store maps the two at the boundary.
CREATE TABLE IF NOT EXISTS ingested_files (
  screenshots_dir_id INTEGER NOT NULL REFERENCES screenshots_dirs (id) ON DELETE RESTRICT,
  filename TEXT NOT NULL,
  content_hash TEXT NOT NULL,
  duplicate_of_dir_id INTEGER,
  duplicate_of TEXT,
  first_seen_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  PRIMARY KEY (screenshots_dir_id, filename),
  FOREIGN KEY (duplicate_of_dir_id, duplicate_of)
    REFERENCES ingested_files (screenshots_dir_id, filename) ON DELETE CASCADE
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_ingested_files_hash ON ingested_files (content_hash);
-- statement-end

CREATE TABLE IF NOT EXISTS ignored_screenshots (
  filename TEXT PRIMARY KEY,
  ignored_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

-- Per-file OCR failure ledger backing the Unknown tab's "Failed to read"
-- triage section. A row exists while the file's most recent parse attempt
-- failed; a later successful parse deletes it, Dismiss
-- (ignored_screenshots) deletes it, and Retry deletes it (which resets
-- attempts). Mostly not a skip list — a failed file is re-attempted on
-- the next few parse runs — but once attempts reaches the app layer's
-- cap the file is PARKED: normal runs skip it, Re-parse All re-attempts
-- it. screenshots_dir_id lets the diagnostic bundle resolve the on-disk
-- path later (PruneScreenshotsDirs unions this table so a dir referenced
-- only here survives the startup GC).
--
-- Keyed by (folder, filename) so parking and unparking stay in the folder
-- they happened in. kind says whether the parse ran and failed
-- ('parse_failed', which counts an attempt) or never reached the file
-- because the OCR engine was not there ('ocr_unavailable', which counts
-- none — an outage is not a verdict on the file, and must not park the
-- whole backlog it touched).
CREATE TABLE IF NOT EXISTS failed_files (
  screenshots_dir_id INTEGER NOT NULL DEFAULT 1 REFERENCES screenshots_dirs (id) ON DELETE RESTRICT,
  filename TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'parse_failed' CHECK (kind IN ('ocr_unavailable', 'parse_failed')),
  error TEXT NOT NULL DEFAULT '',
  attempts INTEGER NOT NULL DEFAULT 1,
  first_failed_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  last_failed_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  parser_generation INTEGER,
  PRIMARY KEY (screenshots_dir_id, filename)
) STRICT;
-- statement-end

-- Recognized-but-unstored skip list for the PERSONAL "All Heroes" aggregate
-- view. The parser classifies it ("all_heroes") but extracts nothing — its
-- combat totals duplicate the TEAMS screen and its card icons defeat the OCR.
-- Recording only the file (folder + name) keeps the screen out of the next OCR run (like
-- ignored_screenshots) without a garbage match row or an Unknown-tab entry.
CREATE TABLE IF NOT EXISTS all_heroes_screenshots (
  screenshots_dir_id INTEGER NOT NULL REFERENCES screenshots_dirs (id) ON DELETE RESTRICT,
  filename TEXT NOT NULL,
  recognized_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  PRIMARY KEY (screenshots_dir_id, filename)
) STRICT;
-- statement-end

-- Recognized-but-unstored skip list for the career profile's HISTORY -> GAME
-- REPORTS list. It is not a match screen, so the parser classifies it
-- ("history") and extracts nothing; recording the file (folder + name) keeps it out of the
-- next OCR run, the failed-files ledger, and the Unknown tab.
CREATE TABLE IF NOT EXISTS history_screenshots (
  screenshots_dir_id INTEGER NOT NULL REFERENCES screenshots_dirs (id) ON DELETE RESTRICT,
  filename TEXT NOT NULL,
  recognized_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  PRIMARY KEY (screenshots_dir_id, filename)
) STRICT;
-- statement-end

-- Where on each screenshot its readings came from, so a reading can be shown
-- beside the pixels it was read from (cropped live from the file) and checked
-- against the template readers' second opinion. Written by the parse path on
-- every typed or unknown parse, replacing the screenshot's whole record, so it
-- always describes the latest parse and a field a re-parse no longer reads
-- leaves no region behind.
--
-- Keyed by the screenshot's identity, (folder, filename), and NOT by
-- match_key: the regions are a fact about the file's pixels, which a match
-- rename or an ambiguity resolution does not change. A screenshot's typed row
-- lives in one of five parent tables, so no foreign key can reach it; every
-- store method that deletes parent rows deletes these too.
--
-- screenshot_images holds the pixel size the rects are in, and is the parent
-- of the per-field rows. The CASCADE is what makes "forget this screenshot's
-- evidence" one DELETE: a record is replaced whole, never patched, so there is
-- no state in which a size describes one parse and its rects another.
CREATE TABLE IF NOT EXISTS screenshot_images (
  screenshots_dir_id INTEGER NOT NULL REFERENCES screenshots_dirs (id) ON DELETE RESTRICT,
  filename TEXT NOT NULL,
  width INTEGER NOT NULL CHECK (width > 0),
  height INTEGER NOT NULL CHECK (height > 0),
  PRIMARY KEY (screenshots_dir_id, filename)
) STRICT;
-- statement-end

-- One region per field path (parser.FieldPath, the same dotted spelling the
-- edit layer uses). The template_* columns are the reference templates'
-- reading of that region: all three set when they read it with confidence,
-- all three NULL when they did not.
CREATE TABLE IF NOT EXISTS screenshot_field_evidence (
  screenshots_dir_id INTEGER NOT NULL,
  filename TEXT NOT NULL,
  field TEXT NOT NULL CHECK (field <> ''),
  x INTEGER NOT NULL CHECK (x >= 0),
  y INTEGER NOT NULL CHECK (y >= 0),
  width INTEGER NOT NULL CHECK (width > 0),
  height INTEGER NOT NULL CHECK (height > 0),
  template_value TEXT,
  template_score REAL,
  template_margin REAL,
  PRIMARY KEY (screenshots_dir_id, filename, field),
  FOREIGN KEY (screenshots_dir_id, filename)
    REFERENCES screenshot_images (screenshots_dir_id, filename) ON DELETE CASCADE,
  CHECK ((template_value IS NULL) = (template_score IS NULL)),
  CHECK ((template_value IS NULL) = (template_margin IS NULL))
) STRICT;
-- statement-end

-- A flagged reading the user confirmed as read (the cross-checks in
-- pkg/crosscheck raise the flags at read time; nothing about a flag is
-- stored but this). confirmed_value is the reading the user looked at: the
-- confirmation holds only while the match still reads that value, so a
-- re-parse that reads something else re-opens the flag instead of carrying a
-- verdict about a different number. Keyed by match_key, like the sibling
-- acknowledged_reference_gaps, so it follows a rename (matchKeyTables). Not in
-- export or coach bundles: a local verdict about this install's parse, which
-- the receiving install re-parses for itself.
CREATE TABLE IF NOT EXISTS confirmed_field_readings (
  match_key TEXT NOT NULL,
  -- GLOB, not LIKE: LIKE ignores ASCII case, and paths are lower case.
  field TEXT NOT NULL CHECK (field GLOB 'data.*'),
  confirmed_value TEXT NOT NULL,
  confirmed_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  PRIMARY KEY (match_key, field)
) STRICT;
-- statement-end

-- User match-data override layer. The single source for BOTH features:
--   * editing an OCR match  -> a row with only the changed columns non-NULL
--   * a hand-entered match  -> a row + children with NO screenshot rows anywhere
-- Grafted over the OCR Data at read time by AttachUserData (pkg/aggregate),
-- mirroring the match_annotations / match_queue override pattern. Reset-to-OCR
-- and manual-delete both = DELETE the row (children cascade).
--
-- Every scalar may be NULL on purpose: NULL means "not overridden, use OCR",
-- so a user-entered damage of 0 (non-NULL) is distinct from "unset" (NULL).
-- queue_type / play_mode are NOT here — they keep their existing aux tables
-- (match_queue / match_play_mode); manual entry writes those directly.
CREATE TABLE IF NOT EXISTS user_match_data (
  match_key TEXT PRIMARY KEY,
  map TEXT,
  hero TEXT,
  eliminations INTEGER,
  assists INTEGER,
  deaths INTEGER,
  damage INTEGER,
  healing INTEGER,
  mitigation INTEGER,
  result TEXT CHECK (result IS NULL OR result IN ('victory', 'defeat', 'draw')),
  final_score TEXT,
  date TEXT,
  finished_at TEXT,
  game_length TEXT,
  -- Canonical UTC instant (see summary_screenshots.played_at_utc). Manual
  -- entries carry an offset on the wire so this is exact; the naive
  -- date/finished_at/key stay naive-local for axis consistency with OCR rows.
  played_at_utc TEXT,
  rank TEXT,
  level INTEGER,
  rank_progress INTEGER,
  change_percent INTEGER,
  updated_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

-- Heroes-played list. position 0 = primary (drives card header + derived role,
-- matching the OCR "first in heroes_played is primary" rule). percent_played /
-- play_time may be NULL (manual entry has neither).
--
-- BOTH directions are keyed. The PK says one row per hero; UNIQUE (match_key,
-- position) says one hero per slot, which is what makes position an ordering
-- rather than a number the row happens to carry. Without it two heroes could
-- sit at 0, and the reader — which sorts on position alone — would let SQLite's
-- alphabetical tiebreak pick the primary hero, deterministically and stably
-- enough to read as data.
CREATE TABLE IF NOT EXISTS user_match_heroes (
  match_key TEXT NOT NULL REFERENCES user_match_data (match_key) ON UPDATE CASCADE ON DELETE CASCADE,
  hero TEXT NOT NULL,
  percent_played INTEGER,
  play_time TEXT,
  position INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (match_key, hero),
  UNIQUE (match_key, position)
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS user_match_hero_stats (
  match_key TEXT NOT NULL REFERENCES user_match_data (match_key) ON UPDATE CASCADE ON DELETE CASCADE,
  hero TEXT NOT NULL,
  stat_key TEXT NOT NULL,
  stat_value INTEGER NOT NULL,
  PRIMARY KEY (match_key, hero, stat_key)
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS user_match_sr (
  match_key TEXT NOT NULL REFERENCES user_match_data (match_key) ON UPDATE CASCADE ON DELETE CASCADE,
  hero TEXT NOT NULL,
  sr INTEGER NOT NULL DEFAULT 0,
  change INTEGER,
  PRIMARY KEY (match_key, hero)
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS user_match_rank_modifiers (
  match_key TEXT NOT NULL REFERENCES user_match_data (match_key) ON UPDATE CASCADE ON DELETE CASCADE,
  -- Same vocabulary as the OCR twin rank_modifiers above, and asserted against
  -- the parser by the same test — a modifier the parser accepts must not be
  -- unenterable as a user edit (and vice versa).
  modifier TEXT NOT NULL CHECK (modifier IN (
    'expected', 'uphill battle', 'reversal', 'consolation',
    'win streak', 'loss streak', 'calibration', 'volatile', 'variance',
    'winning trend', 'losing trend',
    'new map', 'leaver compensation', 'victory', 'defeat', 'draw',
    'demotion protection'
  )),
  PRIMARY KEY (match_key, modifier)
) STRICT;
-- statement-end

-- ── Coaching and review ─────────────────────────────────────────────────
--
-- Three families that one machine may carry at once (a user can be both a
-- coach and a player, and a player reviews their own games):
--
--   * coach-AUTHORED (coach_players / coach_notes / coach_sessions and its
--     coach_session_* children)
--     — what THIS user wrote about someone else's matches during a coaching
--     session. Keyed by the player, never by a local match_key; Clear() and
--     HardDeleteMatch() leave this family alone.
--   * coach-RECEIVED (match_coach_notes / coach_returns) — notes another
--     coach wrote about THIS user's matches, staged as a return and accepted
--     per note. Keyed by local match_key like every other sidecar, so
--     HardDeleteMatch / Clear / profiles.Move treat it as match history.
--   * player-AUTHORED SELF REVIEW (self_reviews and its self_review_*
--     children, at the end of this file) — a saved session in which THIS
--     user sat down with a set of their OWN matches and reviewed them the
--     way a coach would: per-match notes with focus tags, timestamped
--     moments, a set-level summary. Match history like the received family
--     (HardDeleteMatch removes a match from its reviews; Clear wipes them;
--     profiles.Move carries a review whole or refuses), but its own tables,
--     not rows in match_coach_notes with a nullable review id: the received
--     block travels field-for-field into bundles and profile moves, and an
--     integer review id in a target database either fails the import or
--     attaches the note to whichever unrelated review holds that id.

-- player_id is the UUID a "share with a coach" export mints on the player's
-- side; NULL for anonymous/older bundles, where the case-insensitive handle
-- is the only identity available (UNIQUE tolerates many NULLs). handle is
-- display-only and may be corrected by the coach.
--
-- handle carries no UNIQUE and cannot: two people genuinely do use one name.
-- Which is why findOrAdoptCoachPlayer refuses rather than picks when an
-- incoming id finds more than one id-less row under a handle — the adopt
-- backfills the id, so a wrong pick attributes one player's notes to another
-- and exports them to them.
-- kind separates a TEAM (a shared review filed under a group name, from a
-- codes session) from a player. A team and a player may share a handle —
-- they are different files of notes — so kind joins the handle lookup.
CREATE TABLE IF NOT EXISTS coach_players (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  player_id TEXT UNIQUE,
  handle TEXT NOT NULL COLLATE NOCASE,
  kind TEXT NOT NULL DEFAULT 'player' CHECK (kind IN ('player', 'team'))
) STRICT;
-- statement-end

-- One note per (player, match). note_id is the UUID the player's side
-- dedupes on, minted on first save and never rewritten by a re-save.
CREATE TABLE IF NOT EXISTS coach_notes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  note_id TEXT NOT NULL UNIQUE,
  player_ref INTEGER NOT NULL REFERENCES coach_players (id) ON DELETE CASCADE,
  match_key TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('note', 'reviewed_only')),
  text TEXT NOT NULL DEFAULT '',
  match_clock TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  updated_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  UNIQUE (player_ref, match_key)
) STRICT;
-- statement-end

-- The fixed focus vocabulary lives in the CHECK (mirrored by the coach
-- package and the frontend chip list); freeform "+ add" tags go in the
-- extra_tags sibling with no vocabulary.
CREATE TABLE IF NOT EXISTS coach_note_focus_tags (
  coach_note_id INTEGER NOT NULL REFERENCES coach_notes (id) ON DELETE CASCADE,
  tag TEXT NOT NULL CHECK (tag IN (
    'positioning', 'ult_economy', 'target_priority', 'cooldowns',
    'hero_pick', 'comms', 'mechanics', 'mental'
  )),
  PRIMARY KEY (coach_note_id, tag)
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS coach_note_extra_tags (
  coach_note_id INTEGER NOT NULL REFERENCES coach_notes (id) ON DELETE CASCADE,
  tag TEXT NOT NULL,
  PRIMARY KEY (coach_note_id, tag)
) STRICT;
-- statement-end

-- A note's timestamped moments: "3:23 — no off-angle, the tank ate the
-- pressure alone". The note stays the per-match record (the overall text, the
-- tags, the reviewed mark); the moments are what a coach points AT while
-- watching the replay, so they hang off it rather than replacing it.
--
-- Many per note, which is the whole point — a single review says several
-- things at several times. sort_order is the authored order, kept so two
-- moments sharing a clock stay where the coach put them; readers order by
-- (match_clock, sort_order) so the strip reads down the match.
CREATE TABLE IF NOT EXISTS coach_note_moments (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  -- Unique WITHIN a note, not globally. The id is minted by the client, so a
  -- global UNIQUE made it a shared namespace: an upsert conflicting on
  -- moment_id alone matched a row belonging to another note — another PLAYER,
  -- even — and rewrote it, while the caller's own write silently went nowhere.
  -- Scoping the constraint to the parent is what makes the conflict target
  -- name a row this note actually owns.
  moment_id TEXT NOT NULL,
  coach_note_id INTEGER NOT NULL REFERENCES coach_notes (id) ON DELETE CASCADE,
  match_clock TEXT NOT NULL,
  text TEXT NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  -- The frame this moment is about, by content digest into moment_images.
  -- NULL when there is no picture; see that table for why it is not an FK.
  image_sha256 TEXT,
  created_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  updated_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  UNIQUE (coach_note_id, moment_id)
) STRICT;
-- statement-end

CREATE INDEX IF NOT EXISTS idx_coach_note_moments_note
  ON coach_note_moments (coach_note_id, match_clock, sort_order);
-- statement-end

-- One focus tag per moment, same vocabulary as the note's. A moment names a
-- single thing that happened, so this is a single tag rather than a set — the
-- table shape exists to share the CHECK with its sibling above.
CREATE TABLE IF NOT EXISTS coach_note_moment_focus_tags (
  coach_note_moment_id INTEGER NOT NULL REFERENCES coach_note_moments (id) ON DELETE CASCADE,
  tag TEXT NOT NULL CHECK (tag IN (
    'positioning', 'ult_economy', 'target_priority', 'cooldowns',
    'hero_pick', 'comms', 'mechanics', 'mental'
  )),
  PRIMARY KEY (coach_note_moment_id, tag)
) STRICT;
-- statement-end

-- What this user tells a player to work on: the coach-AUTHORED half of the
-- focus list. One row per item, ordered, re-surfaced on every session with
-- that player — the same lifetime the single free-text summary this replaces
-- had, now with an identity per item so each one can travel, be accepted,
-- and be retired on its own.
--
-- item_id is a UUID minted client-side and stable across export/import, the
-- same identity rule note_id follows: an integer id in a player's database
-- would either collide or attach to an unrelated item.
CREATE TABLE IF NOT EXISTS coach_focus_items (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  item_id TEXT NOT NULL UNIQUE,
  player_ref INTEGER NOT NULL REFERENCES coach_players (id) ON DELETE CASCADE,
  text TEXT NOT NULL,
  -- Where the coach thinks the player stands on it. A coach's item starts
  -- 'new'; the session freeze copies it, so "what changed since last time"
  -- can say which items moved, not only which were reworded.
  status TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'working', 'done')),
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  updated_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_coach_focus_items_player
  ON coach_focus_items (player_ref, sort_order);
-- statement-end

-- Accepted coach notes on this user's own matches. Blocks accumulate per
-- match (one per coach note); note_id is the coach's UUID so importing the
-- same notes file twice upserts instead of duplicating.
CREATE TABLE IF NOT EXISTS match_coach_notes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  note_id TEXT NOT NULL UNIQUE,
  match_key TEXT NOT NULL,
  coach_name TEXT NOT NULL,
  session_date TEXT NOT NULL,
  text TEXT NOT NULL,
  match_clock TEXT NOT NULL DEFAULT '',
  accepted_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  -- The team a block was written for, when the review was addressed to one.
  -- Empty for an ordinary per-player file. Carried so the block the player
  -- keeps can say who it was FOR — a team review that reads as a personal
  -- note has lost the one thing that made it a team review.
  for_team TEXT NOT NULL DEFAULT '',
  -- The staged return whose accept wrote this block. Two returns share a
  -- note_id whenever a coach re-exports a review, so without this a skip in
  -- one return deleted the block another return's accept wrote. NULL once
  -- that return is discarded, or for a block a bundle or a move brought:
  -- the block outlives the archive, it just has no return to answer to.
  return_id INTEGER REFERENCES coach_returns (id) ON DELETE SET NULL
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_match_coach_notes_match_key ON match_coach_notes (match_key);
-- statement-end

CREATE TABLE IF NOT EXISTS match_coach_note_focus_tags (
  match_coach_note_id INTEGER NOT NULL REFERENCES match_coach_notes (id) ON DELETE CASCADE,
  -- Same vocabulary as coach_note_focus_tags — keep the two CHECK lists in
  -- sync, or a tag a coach can write becomes unacceptable on the way back.
  tag TEXT NOT NULL CHECK (tag IN (
    'positioning', 'ult_economy', 'target_priority', 'cooldowns',
    'hero_pick', 'comms', 'mechanics', 'mental'
  )),
  PRIMARY KEY (match_coach_note_id, tag)
) STRICT;
-- statement-end

-- The timestamped moments that came WITH an accepted note. Stored beside the
-- block rather than merged into its text: the player reads them as a list
-- down the match, the same way the coach wrote them, and a moment keeps its
-- own clock and tag rather than dissolving into a paragraph.
--
-- No focus-tag child here. The moment carries at most one tag and it arrives
-- already validated by the notes-file reader, so a whole table to hold one
-- string per row would be shape for its own sake.
CREATE TABLE IF NOT EXISTS match_coach_note_moments (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  match_coach_note_id INTEGER NOT NULL REFERENCES match_coach_notes (id) ON DELETE CASCADE,
  moment_id TEXT NOT NULL,
  match_clock TEXT NOT NULL,
  text TEXT NOT NULL,
  -- The sibling vocabulary, spelled out rather than trusted. notes_file.go
  -- validates every moment through IsFocusTag, but bundle.Import hands the
  -- moment straight to the writer, and the tag then escapes through
  -- GET /matches in violation of the CoachFocusTagEnum the API publishes.
  focus_tag TEXT NOT NULL DEFAULT '' CHECK (focus_tag IN (
    '', 'positioning', 'ult_economy', 'target_priority', 'cooldowns',
    'hero_pick', 'comms', 'mechanics', 'mental'
  )),
  sort_order INTEGER NOT NULL DEFAULT 0,
  -- The frame this moment is about, by content digest into moment_images.
  -- NULL when there is no picture; see that table for why it is not an FK.
  image_sha256 TEXT,
  -- Unique WITHIN the block, the same constraint its authored twin carries:
  -- the id comes from a file another machine wrote, so it is not a namespace
  -- to trust, and two rows sharing one collide as Vue keys downstream.
  UNIQUE (match_coach_note_id, moment_id)
) STRICT;
-- statement-end

-- Ordered by sort_order alone. The accept assigns it from the by-SECONDS sort,
-- so it already encodes reading order — adding match_clock to the ORDER BY
-- sorted the STRING and put "10:00" before "9:00", discarding the very
-- ordering the accept had just computed.
CREATE INDEX IF NOT EXISTS idx_match_coach_note_moments_note
  ON match_coach_note_moments (match_coach_note_id, sort_order);
-- statement-end

CREATE TABLE IF NOT EXISTS match_coach_note_extra_tags (
  match_coach_note_id INTEGER NOT NULL REFERENCES match_coach_notes (id) ON DELETE CASCADE,
  tag TEXT NOT NULL,
  PRIMARY KEY (match_coach_note_id, tag)
) STRICT;
-- statement-end

-- A staged notes file the player imported but has not finished deciding on.
-- notes_json is the file's notes.json kept verbatim (an uploaded document —
-- only the decisions are relational); content_hash makes the same file
-- imported twice the same row. "Pending" is derived (undecided + decidable);
-- there is no finish state.
CREATE TABLE IF NOT EXISTS coach_returns (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  content_hash TEXT NOT NULL UNIQUE,
  coach_name TEXT NOT NULL,
  player_handle TEXT NOT NULL,
  -- Whether player_handle names a player or a TEAM. A team file is
  -- addressed to the team you play for, which is your coach talking to
  -- you; a player file with a different handle is somebody else's.
  kind TEXT NOT NULL DEFAULT 'player' CHECK (kind IN ('player', 'team')),
  session_date TEXT NOT NULL,
  notes_json TEXT NOT NULL,
  imported_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS coach_return_decisions (
  return_id INTEGER NOT NULL REFERENCES coach_returns (id) ON DELETE CASCADE,
  note_id TEXT NOT NULL,
  decision TEXT NOT NULL CHECK (decision IN ('accepted', 'skipped')),
  decided_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  PRIMARY KEY (return_id, note_id)
) STRICT;
-- statement-end

-- ── Self review ─────────────────────────────────────────────────────────
--
-- One saved sitting over the player's own matches. review_id is a UUID and
-- is the wire id AND the bundle/move identity, so no integer ever leaves
-- the database (see the family note above). finished_at is NULL while the
-- review is in progress; Finish stamps it and marks every member match
-- reviewed_by 'self' where a coach has not already outranked it.
-- The coach's own sittings — one row per session, opened when the corpus is
-- claimed and stamped when it is handed back.
--
-- Before this, the database recorded WHEN a coach worked only as each note's
-- own timestamps, so the dossier's "last session" honestly meant "last note
-- touched" and "what changed since last time" had no last time to compare
-- against. A session that produced no notes left no trace at all.
--
-- status is the sitting's lifecycle, named rather than inferred from a NULL:
--   open        — in progress; at most one, the live session
--   ended       — the coach closed it (or a restore/profile swap did)
--   interrupted — the app quit with it open; stamped and frozen on the way out
--   abandoned   — the process died with it open, found 'open' at the next
--                 start (AbandonOpenCoachSessions). A coach who opened a
--                 bundle and walked away did something, and a dossier that
--                 silently dropped it would misreport how often they meet.
-- ended_at is stamped for ended and interrupted, and NULL otherwise.
--
-- player_ref is nullable because a session has no identity until the coach
-- answers "who is this?" — and can be re-pointed when they answer it wrong.
-- handle and kind are SNAPSHOTS beside it, so a renamed player does not
-- rewrite the history of who a sitting was about.
CREATE TABLE IF NOT EXISTS coach_sessions (
  session_id TEXT PRIMARY KEY,
  player_ref INTEGER REFERENCES coach_players (id) ON DELETE SET NULL,
  handle TEXT NOT NULL DEFAULT '',
  kind TEXT NOT NULL DEFAULT 'player' CHECK (kind IN ('player', 'team')),
  source TEXT NOT NULL CHECK (source IN ('bundle', 'replay')),
  status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'ended', 'interrupted', 'abandoned')),
  opened_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  ended_at TEXT
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_coach_sessions_player ON coach_sessions (player_ref, opened_at);
-- statement-end

-- What the sitting covered. match_key here belongs to ANOTHER player's
-- corpus — the same rule coach_notes follows — so this table stays OUT of
-- the rename registry: renaming one of our own keys must not touch it.
CREATE TABLE IF NOT EXISTS coach_session_matches (
  session_id TEXT NOT NULL REFERENCES coach_sessions (session_id) ON DELETE CASCADE,
  match_key TEXT NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (session_id, match_key)
) STRICT;
-- statement-end

-- The focus list as it stood when the sitting ended, BY VALUE.
--
-- Not a foreign key to coach_focus_items: those rows are deleted and
-- reinserted on every autosave, so a reference would dangle within minutes
-- of being written. A snapshot is also what the question actually wants —
-- "what changed since last time" needs what the list SAID then, not what
-- the surviving rows say now.
CREATE TABLE IF NOT EXISTS coach_session_focus_items (
  session_id TEXT NOT NULL REFERENCES coach_sessions (session_id) ON DELETE CASCADE,
  sort_order INTEGER NOT NULL,
  text TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('new', 'working', 'done')),
  PRIMARY KEY (session_id, sort_order)
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS self_reviews (
  review_id TEXT PRIMARY KEY,
  title TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  updated_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  -- open while the player is writing in it; finished once Finish has stamped
  -- it and marked its matches, in one transaction. A finished sitting is on
  -- the record and refuses edits. The second CHECK keeps the stamp and the
  -- state from disagreeing, whichever writer set them.
  status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'finished')),
  finished_at TEXT,
  CHECK ((status = 'finished') = (finished_at IS NOT NULL))
) STRICT;
-- statement-end

-- The set a review is over, in the order the player laid it out. No foreign
-- key to a match table (sidecar rule 2 — a match is five parent rows keyed
-- by match_key, not one row to reference); HardDeleteMatch removes the
-- membership row, and the note below cascades off it.
CREATE TABLE IF NOT EXISTS self_review_matches (
  review_id TEXT NOT NULL REFERENCES self_reviews (review_id) ON DELETE CASCADE,
  match_key TEXT NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (review_id, match_key)
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_self_review_matches_match_key
  ON self_review_matches (match_key);
-- statement-end

-- One note per (review, match), the same per-match record the coach's
-- authored note is: kind says whether words were written or the match was
-- only looked at (a moment on a match with no note opens a reviewed_only
-- one). The composite FK to the membership row is what makes "remove this
-- match from the review" and "hard-delete this match" one statement each —
-- the note goes with the membership.
CREATE TABLE IF NOT EXISTS self_review_notes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  review_id TEXT NOT NULL,
  match_key TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('note', 'reviewed_only')),
  text TEXT NOT NULL DEFAULT '',
  match_clock TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  updated_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  UNIQUE (review_id, match_key),
  FOREIGN KEY (review_id, match_key)
    REFERENCES self_review_matches (review_id, match_key) ON UPDATE CASCADE ON DELETE CASCADE
) STRICT;
-- statement-end

-- Same vocabulary as coach_note_focus_tags — the third copy of the CHECK
-- list. Keep all three in step: the player and their coach file a match
-- under the same words, which is most of what makes a review legible.
CREATE TABLE IF NOT EXISTS self_review_note_focus_tags (
  self_review_note_id INTEGER NOT NULL REFERENCES self_review_notes (id) ON DELETE CASCADE,
  tag TEXT NOT NULL CHECK (tag IN (
    'positioning', 'ult_economy', 'target_priority', 'cooldowns',
    'hero_pick', 'comms', 'mechanics', 'mental'
  )),
  PRIMARY KEY (self_review_note_id, tag)
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS self_review_note_extra_tags (
  self_review_note_id INTEGER NOT NULL REFERENCES self_review_notes (id) ON DELETE CASCADE,
  tag TEXT NOT NULL,
  PRIMARY KEY (self_review_note_id, tag)
) STRICT;
-- statement-end

-- A note's timestamped moments, riding inside the note the way a received
-- block's do. moment_id is minted client-side and unique WITHIN the note,
-- like its two siblings. focus_tag is a CHECK column rather than a child
-- table, like match_moments: written straight from the API, so the CHECK is
-- the last thing between a client and an unreadable tag.
CREATE TABLE IF NOT EXISTS self_review_note_moments (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  self_review_note_id INTEGER NOT NULL REFERENCES self_review_notes (id) ON DELETE CASCADE,
  moment_id TEXT NOT NULL,
  match_clock TEXT NOT NULL,
  text TEXT NOT NULL,
  focus_tag TEXT NOT NULL DEFAULT '' CHECK (focus_tag IN (
    '', 'positioning', 'ult_economy', 'target_priority', 'cooldowns',
    'hero_pick', 'comms', 'mechanics', 'mental'
  )),
  sort_order INTEGER NOT NULL DEFAULT 0,
  -- The frame this moment is about, by content digest into moment_images.
  -- NULL when there is no picture; see that table for why it is not an FK.
  image_sha256 TEXT,
  created_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  updated_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  UNIQUE (self_review_note_id, moment_id)
) STRICT;
-- statement-end

-- The SENT ledger: one row per "share with a coach" export — the receipt
-- that something left. Not match history: a share is a fact about a file
-- that was handed over, so HardDeleteMatch leaves it alone (the child row
-- names a key that may no longer resolve; the count is the claim). Clear
-- wipes it with everything else. saved_path is empty in server mode, where
-- the browser owns the download.
CREATE TABLE IF NOT EXISTS share_exports (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  handle TEXT NOT NULL,
  message TEXT NOT NULL DEFAULT '',
  exported_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  saved_path TEXT NOT NULL DEFAULT ''
) STRICT;
-- statement-end

CREATE TABLE IF NOT EXISTS share_export_matches (
  export_id INTEGER NOT NULL REFERENCES share_exports (id) ON DELETE CASCADE,
  match_key TEXT NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (export_id, match_key)
) STRICT;
-- statement-end

-- ── The player's focus list ─────────────────────────────────────────────
--
-- "What to work on", as rows. Two tables because the two sources have the
-- two lifetimes the families above already draw the line between: what YOU
-- wrote in your own sitting dies with that sitting, what a COACH sent you is
-- match history that outlives every sitting you ever open.
--
-- status is the player's own progress, and there is no 'denied': a coach's
-- item is active the moment it lands (accepting it acknowledges it rather
-- than admitting it), and 'done' retires an item from the live-session
-- readout without deleting what was said.
--   new     — a coach sent it and you have not acknowledged it yet
--   working — you are on it (where your own items start)
--   done    — you have got this; retired, still on the record

CREATE TABLE IF NOT EXISTS self_review_focus_items (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  item_id TEXT NOT NULL UNIQUE,
  review_id TEXT NOT NULL REFERENCES self_reviews (review_id) ON DELETE CASCADE,
  text TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'working' CHECK (status IN ('new', 'working', 'done')),
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  updated_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_self_review_focus_items_review
  ON self_review_focus_items (review_id, sort_order);
-- statement-end

-- A coach's items as they landed here. They belong to the RETURN they arrived
-- in, and to nothing else: who sent them and when are the return's facts, read
-- back through the join rather than copied down here.
--
-- The copy was worse than untidy. coach_returns is keyed on content_hash
-- because (coach_name, session_date) is NOT unique — a coach who sends a
-- morning file and a corrected afternoon one the same day has two returns
-- with identical strings — and the discard deleted items by exactly that
-- non-unique pair. Discarding the afternoon file took the morning file's
-- items with it, statuses and all, and with no per-item deny there was no way
-- to put them back except re-importing them as `new`.
--
-- ON DELETE CASCADE now IS the discard: a coach's item cannot outlive the
-- return that carried it, and cannot die with a different one.
CREATE TABLE IF NOT EXISTS received_focus_items (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  item_id TEXT NOT NULL UNIQUE,
  return_id INTEGER NOT NULL REFERENCES coach_returns (id) ON DELETE CASCADE,
  text TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'working', 'done')),
  sort_order INTEGER NOT NULL DEFAULT 0,
  received_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now')),
  updated_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end
CREATE INDEX IF NOT EXISTS idx_received_focus_items_status
  ON received_focus_items (status, sort_order);
-- statement-end
CREATE INDEX IF NOT EXISTS idx_received_focus_items_return
  ON received_focus_items (return_id);
-- statement-end

-- The player's saved roster: the BattleTag a teammate is tagged by, and the
-- name the player actually calls them. NOT a foreign key for
-- match_annotation_members — a teammate tagged before they were rostered must
-- keep working, and un-rostering somebody must not erase them from the
-- matches they played. This table only supplies display names and
-- completions.
CREATE TABLE IF NOT EXISTS roster_members (
  tag TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  note TEXT NOT NULL DEFAULT '',
  added_at TEXT NOT NULL DEFAULT (STRFTIME('%Y-%m-%dT%H:%M:%SZ', 'now'))
) STRICT;
-- statement-end

-- The player's "new match" presses: a hard boundary the correlator never
-- merges across. marked_at is on the SAME naive-local wall-clock axis as the
-- screenshot filename timestamps it is compared with (database.md, "Match
-- time"), so it carries no Z — stamping it UTC would shift every marker by
-- the player's offset. Whole seconds, because filename timestamps are.
-- Not keyed on a match, so not in matchKeyTables; wiped by Clear.
CREATE TABLE IF NOT EXISTS match_markers (
  marked_at TEXT PRIMARY KEY CHECK (marked_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]')
) STRICT;
-- statement-end
