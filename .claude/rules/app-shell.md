---
paths:
  - "pkg/app/**"
---

# App shell (`pkg/app/`)

`App` owns:

- `settings` (`<App.dataDir()>/settings.json` =
  `<appBaseDir>/profiles/<active>/settings.json`): screenshots dir, tesseract
  path, watch enabled. Each toggle persists on change. Per-profile.
  `appBaseDir()` install roots: `~/Library/Application Support/Recall/` (macOS),
  `~/.config/recall/` (Linux), `%AppData%\Recall\` (Windows).
- `profiles` (`*Profiles`, `pkg/app/profile.go`): owns the install's profile
  manager. `<base>/profiles.json` tracks active profile + the list. Each profile
  gets `<base>/profiles/<name>/{settings.json,db/recall.db}`. Methods:
  `Create`/`Activate`/`Rename`/`Delete`. App methods:
  `GetProfiles`/`CreateProfile`/`SwitchProfile`/`RenameProfile`/`DeleteProfile`
  (each tears down + re-inits store/watcher for the active swap).
  Cross-profile match move: `App.MoveMatches(keys, target)` in
  `pkg/app/profile_move.go` — two-phase (write target, delete source) so a
  mid-transfer crash leaves the canonical copy on the target. **No migration**
  from any prior single-profile layout — fresh installs only.
- Cross-profile screenshot ownership (`claims`, `pkg/profiles/claims.go`,
  `<base>/claims.db`): a content hash belongs to the first profile that
  registers it (`Claim` in dedup). `parsedSkipSet` skips foreign-owned files
  even on Re-parse All, never the profile's own. Released on hard delete and on
  dismiss (`pkg/app/screenshot_claims.go`); re-synced to what the database
  holds after a Clear or a restore (`resyncClaims`); transferred by `MoveMatches`; kept
  on profile delete; renamed with the profile. `ClaimFolderScreenshots` is the
  explicit takeover (moves the owner's matches, then transfers). Seeded once
  from every profile's `ingested_files`, earliest ingest wins. A nil ledger
  (`NewWithStore` tests) turns the feature off.
- **The store holder (`store_holder.go`).** There is no bare `a.store`:
  every read and write leases the store through `useStore()` (or
  `useStoreForWrite()`, below) and defers the release. The holder is a
  typed machine, `closed | open | swapping`. A lease never blocks — a swap
  refuses it with `ErrStoreSwapInProgress`, no store with
  `ErrStoreUnavailable`, both 503 over HTTP (`store-swapping` carries
  `Retry-After`) — so a lease taken inside another lease cannot deadlock.
  The store swaps (restore, profile switch, profile rename) run under
  `withStoreSwap(kind, work)`: `closeStoreForSwapOnly` steps to swapping,
  waits out the leases already taken and only then closes the old store;
  `endSwap` installs the new one, and `withStoreSwap` abandons the swap to
  `closed` if none could be opened. A swap's caller must hold no lease
  (it would wait on itself). Long holders are fine: a parse leases once for
  its whole run (`parseRunState.store`), and the run slot already keeps
  swaps out of its way.
- **The coaching write gate (`store_holder.go`, design rule 1).** Every
  mutating orchestrator enters the gate before it touches anything and
  holds it until the write lands — `useStoreForWrite()` (lease + gate) or
  `enterWriteGate()` when the method leases nothing itself. The session
  slot is a typed machine, `coachSlot{empty | opening | open}` under
  `coachMu`: entering is refused (`coach.ErrSessionActive`) unless the
  slot is empty, and an open steps to opening and waits out the writes
  already admitted before it builds the session. Entering never blocks,
  so a gated write calling another cannot deadlock against an opener.
  User-initiated parses hold the gate only while they claim the run slot
  (`claimParseGated`) — once claimed, a parse only ingests the coach's own
  screenshots, which the watcher's parse does during a session anyway.
  `GetCoachSessionMatches` hands out a copy: the HTTP layer encodes it
  after the lock is gone, while a context edit rewrites the records.
- File watcher (`watcher`, `watchedDir`, `watchTrigger`, `watchMu`) with
  `watchDebounce = 15*time.Second`, flushed at once by a
  "new match" press (`flushWatchDebounce`). `watchTrigger` is an explicit machine
  (`debounce` in `watcher.go`: idle → armed → idle, or armed → deferred when
  the run slot is busy). Any new `.png`/`.jpg` re-arms it in a new generation;
  a timer whose generation was replaced by a later arm or a stop does
  nothing. Expiry runs `parseSync` (which ends its run with `run-finished`
  itself); a busy slot defers the round, and `finishRun` re-arms it shortly
  after the slot frees instead of dropping it. The watcher's own lifecycle
  is `watchState` (`off | watching | unavailable`, the API's
  `watch_state` on `GET /settings/watcher` and the guaranteed `watch-state`
  event): Watch on with a folder that is unset, missing or unreadable — or
  removed/renamed while watched (fsnotify Remove/Rename on the folder
  itself, which closes the watcher) — is `unavailable`, and a recheck
  timer it owns (`watchRecheckInterval`, generation-guarded like the
  debounce) returns it to `watching` when the folder comes back. Setting a
  new folder restarts the watcher at once. The masthead dot reads this
  state, never the setting.
- **Self-update (`selfupdate.go`).** One typed phase, `idle | checking |
  downloading | ready | error`, mirroring the framework updater's and
  owned by the app alone. A start while a pass runs is a no-op; once
  `ready`, a start refuses with `ErrSelfUpdateStaged` (another pass would
  discard the staged binary) and `RestartToApply` refuses with
  `ErrSelfUpdateNotReady` until then — both 409, with their own problem
  types (`self-update-staged`, `self-update-not-ready`) so a client tells
  them apart without reading the detail text.
- **Duplicate sweep** (`pkg/app/duplicate_sweep.go`): runs at the END of
  `runClaimedParse`, after the OCR loop, and demotes run-created tracked
  matches that duplicate an existing one into the ambiguous queue via
  `Store.DemoteMatchToAmbiguous` (inverse of `ResolveAmbiguous`). TWO
  producers behind one entry point: the TEAMS stat line (30 min - 7 days)
  and the match's own played-at identity (unwindowed, and the only one that
  works with no TEAMS shot). Only keys absent from
  `parseRunState.preRunKeys` are judged - pre-existing history is never
  demoted and `ReParseAll` is exempt by construction (every re-adopted key
  pre-exists). Candidate "reason" is STAMPED by its producer and stored on
  the row: the two overlap on the distance axis, so it cannot be derived.
  **Build `correlate.NewDuplicateScan(snap)` ONCE and call `CandidatesFor`
  per key** - the one-shot `FindDuplicateCandidates` re-reads the whole
  snapshot, which made a first import quadratic (18 s at 5 000 matches).
  Resolving to a fresh key records the verdict in `duplicate_matches`, and
  both cards carry a "possible duplicate of" chip naming the other.
- **The run slot (`parse_run.go`) — single-flight, an explicit state
  machine.** One `runSlot` value under `runMu`: `idle | running | canceling`,
  with the run's `RunKind` (`parse`, `reparse`, and the store swaps
  `restore`, `maintenance`, `profile_switch`, `profile_rename`,
  `screenshot_takeover`, and `backup` — the boot-time automatic snapshot,
  whose goroutine `ServiceShutdown` waits for), its `RunID` and its progress. Only the methods in
  that file step it: `claim`, `progress`, `requestCancel`, `end` — each
  returns the next value or an error, and a report or end naming an old
  `RunID` is refused, never applied. `claimRun` / `finishRun` bracket every
  holder; store swaps use `withRunSlot(kind, work)`. A second claim fails
  fast with `ErrParseInFlight` (no queuing). `CancelParse` stops only a
  parse or re-parse — a store swap answers `ErrRunNotCancelable` (409),
  because stopping one halfway would strand the app between two databases.
  **Every claim ends in exactly one `run-finished{run_id, kind, outcome,
  summary?, error?}`**, emitted by `finishRun` from a `defer` — completed,
  canceled, failed or panicked alike — so a client never waits on a run
  that already ended. `StartParse(force)` runs the parse in a **background
  goroutine** and returns its `RunID` (server `POST /parses`, 202 with
  `{run_id}`); `ParseScreenshots`/`ReParseAll` are the synchronous Wails-IPC,
  watcher and test path. `parse-progress` carries `run_id` too.
  `ActiveParse()` (`GET /api/v1/parses/active`) is the resync snapshot,
  discriminated on `state`; an idle slot carries nothing else.
- `SSEHub *SSEHub` — non-nil in server mode; broadcasts the run events to
  connected browser tabs.

**File layout**: `ls pkg/app/*.go` — file-per-concern (`tesseract.go`,
`watcher.go`, `aggregate.go`, `coach_session.go`, …); production + test files are
1:1 (`watcher.go` ↔ `watch_events_test.go`). Build-tag pairs: `app_wails.go` /
`app_server.go` (dialog + event-emit shims).

**Wails-bound methods**: every exported `*app.App` method is auto-bound —
`grep -rE '^func \(a \*App\) [A-Z]' pkg/app/*.go` lists the surface. Same methods
exposed under `/api/v1/...` via `pkg/cmd/server.go`. `api/openapi.yaml` is the
contract for both transports; `task gen-types` regenerates `api.gen.d.ts`. (Full
endpoint rules: `.claude/rules/api-design.md`.)

**Constructor**: `app.New()` in `pkg/app`.

**HTTP server mode** fires when `-s`/`--server` is passed to the Wails binary, or
always when compiled `serveronly`. `PickScreenshotsDir` / `PickTesseractBinary`
(native dialogs) are replaced by `PUT /api/v1/settings/screenshots-folder` +
`PUT /api/v1/settings/tesseract`; `api.ts` falls back to `window.prompt()`.

**Wails-bound handler**: `ScreenshotHandler()` serves `/_screenshot/<filename>`
from the configured screenshots dir — used by both Wails `AssetServer.Handler`
and the server-mode mux.

## Read-time inference

`pkg/aggregate/inference.go` helpers (`InferSoleHeroPercent`, `InferResultFromRank`)
run on the way *out* via `GetMatchResults` — never inside
`mergeMatchResult` or any write path. Storing an inferred value would shadow a
later screenshot's real value in the first-non-empty-wins fold (e.g. inferred
`result="victory"` from SR change would block a SUMMARY's authoritative
`result`).

## Storage-side classification

**`parser.Classify(r)` walks an ordered ladder** (`screenshotTypeChecks`):
all-heroes → history → rank → summary → teams (E/A/D) → personal (hero stats)
→ unknown. Summary must precede teams, because a SUMMARY parse also fills the
E/A/D totals. Teams and personal are disjoint today: a TEAMS parse fills only
its six stat cells, a PERSONAL parse only `r.HeroesPlayed[*].Stats`.

## Path-input boundary validators (security-sensitive)

User-controlled paths from HTTP go through a boundary validator before
`exec.Command` / `os.Stat`. Canonical: `validateScreenshotsDir`
(`screenshots_dir.go`) + `validateTesseractPath` (`tesseract.go`) — shared
`safePathChars` regex + `filepath.Clean` equality + return the cleaned value so
the sanitized form reaches syscalls. CodeQL recognizes this as a sanitizer for
`go/command-injection` + `go/path-injection`. New path-accepting endpoints must
reuse `safePathChars`.

**Windows Tesseract installer paths contain spaces and parens** —
`defaultTesseractPath()` returns `C:\Program Files\Tesseract-OCR\…` or
`C:\Program Files (x86)\Tesseract-OCR\…` on Windows. Any regex constraining path
strings must allow `()` or it'll reject the Windows default out of the box (a
past test cycle was spent tracking this down — don't repeat).

## Test seams

**Test binaries are fenced out of real app data.** `appBaseDir()` panics in a
test binary on a base dir outside the OS temp dir, and `pkg/app` + `pkg/cmd`
isolate through `TestMain` → `apptest.Run` (rule and rationale in
`pkg/CLAUDE.md` → *Tests*). The `init` in `parser_dir.go` skips its startup
roster `Reload` in a test binary for the same reason: package init runs before
any `TestMain` can isolate the data dir.

**Outbound HTTP uses a `var url = "..."` seam, not an injected `*http.Client`.**
`pkg/release/release.go` exposes `ReleasesURL` (and `pkg/gamedata/fetch_gamedata.go`
its release and Pages URLs) as package vars so `pkg/app/check_for_update_test.go`
can swap to an `httptest.NewServer` URL. Same pattern
works for any package-level test mutation (`withVersion(t, "0.1.0-dev")` swaps the
ldflags-injected `Version`). Recipe: `prev := X; X = newVal; t.Cleanup(func() { X = prev })`.
