# Dev reference

Reference tables for Recall development. **Not auto-loaded into any Claude Code
session** — read on demand when you need a specific command, env var, or layout
detail. Behavioral rules live in `.claude/rules/*.md`; the always-on summary is
in the root `CLAUDE.md`.

## Build flavors

Two binary flavors, selected by the `serveronly` Go build tag:

| Tag | Entry point | CGo | Description |
|---|---|---|---|
| *(default)* | `main.go` + `pkg/app/app_wails.go` | Yes | Full Wails desktop app |
| `serveronly` | `main_server.go` + `pkg/app/app_server.go` | No | Headless HTTP server (addr from `RECALL_SERVER_ADDR`, default `127.0.0.1:7000`) |
| *(none — both)* | `assets.go` | No | `//go:embed all:frontend/dist` — embedded FS shared by both variants |

## Full task catalog

The build runner is [go-task](https://taskz.dev) (`Taskfile.yml`); run
`task --list` for the live catalog. The toolchain itself (Go, Node, the Wails
CLI, every linter) is pinned in `mise.toml` and provisioned by
[mise](https://mise.jdx.dev) — `mise install`. mise also exports the project
env (`RECALL_DATA_DIR`, the version pins) when activated, replacing the old
`.envrc`/direnv + `tool-versions.env`.

| Command | Purpose |
|---|---|
| `task init` | Fresh-clone setup via `initialize.sh`: installs mise + system packages (Tesseract, container runtime, pipx), then `mise install` (Go, Node, `wails3`, every linter), Debian GTK4 + WebKitGTK 6.0 dev libs, `npm ci`, `task tools-install`, `lefthook install`. Idempotent. |
| `task dev` | Hot-reload Wails v3 dev server (`wails3 dev`, macOS / Debian / Ubuntu). Deletes the dev DB first (fresh schema every boot). |
| `task build-windows` | Windows/amd64 Wails v3 app + NSIS installer → `dist/windows/` via a **native** cross-compile (`CGO_ENABLED=0` — v3's WebView2 loader is pure Go, no Docker; needs `wails3` + node + `makensis`). The shipped release target. |
| `task build-windows-exe` | Just the exe → `bin/Recall.exe`, no installer. The first half of `build-windows`. |
| `task build-windows-installer` | NSIS installer around whatever `bin/Recall.exe` currently holds → `bin/recall-amd64-installer.exe`. The second half. The halves exist so `release.yml` can Authenticode-sign the exe **before** NSIS embeds it — see `docs/signing.md`. |
| `task build-mac` | macOS Wails app → `dist/mac/Recall.app` (macOS host). **Local dev target only — not released.** |
| `go build ./...` / `-tags serveronly ./...` | Compile-check Wails / server variant. |
| `bash -n scripts/X.sh` | Syntax-check a shell script. |
| `brew bundle` | macOS bootstrap from `Brewfile`: mise, go-task, Tesseract, Podman, pipx, cloc. Everything else (Go/Node toolchains + all linters + `wails3`) comes from `mise install`. |
| `mise install` | Provision the pinned toolchain from `mise.toml` ([tools] + [env]). |
| `eval "$(mise activate zsh)"` | One-time shell hook (or `bash`) so the toolchain + `RECALL_DATA_DIR` load automatically on `cd`. |
| `cd frontend && npm ci` | Install frontend deps (required after clone / `task clean`). |
| `task tools-install` | Install the npm CLIs listed in `tools/package.json` (locked by `tools/package-lock.json`) with `npm ci --ignore-scripts`, plus the `tools/node_modules/go.mod` sentinel that keeps them out of `go list ./...`. `lint-json`, `lint-md`, `lint-openapi`, `pages-build` and `cloc` run it first; skipped when `tools/` is unchanged. |
| `task fmt` | Go (`golangci-lint fmt` — gci import groups + gofmt -s) + shell (`shfmt -w -i 2 -ci -bn`). Sub-targets `fmt-go`, `fmt-shell`. |
| `task lint` | golangci-lint (both tags), ESLint, Stylelint, HTMLHint, shellcheck + shfmt diff, the release-script smoke suite (`smoke-release-scripts`), yamllint, taplo (TOML), sqlfluff (SQL), Biome (JSON), Spectral, typos, markdownlint, actionlint + zizmor (`lint-actions`), semgrep — plus the structural gates: dependency-cruiser (`lint-arch`), jscpd (`lint-dupes`), knip (`dead-code-ts`), `check-go-mod-tidy` (`go mod tidy -diff`), `check-doc-paths`, `check-test-exports`, `check-tool-pins`. NOT the bundle budget or the API-drift fuzz: those need a build or a server, so they live in `task verify` and CI. |
| `task clean` | Remove `dist/`, `build/bin/`, `frontend/{dist,node_modules}`. |
| `task update-deps` | `go get -u ./...` + `go mod tidy` + `npm update`. |
| `task check-deps` | Compare pinned tools vs latest. |
| `task check-tool-pins` | Fail when a tool pin floats or two pins disagree: `scripts/ci/check-tool-pins.sh` (in `task lint` and CI's lint job). |
| `task roster-watch` | Report where the shipped roster has fallen behind the game (read-only). Exit 1 = drift, 2 = a source could not be read. |
| `task update-signing -- keygen -out PATH` | Maintainer-only (`cmd/update-signing`): create the Ed25519 key that signs self-update releases. Writes the one-line private key to a new 0600 file in a directory that already exists, outside the current directory and every git work tree, and prints the public key PEM on stdout. A refused run generates nothing, but a shell redirect of stdout has already created its empty target. Run it in your own terminal, never in CI or an agent session. |
| `task update-signing -- sign FILE...` | Maintainer-only: write `FILE.sig` beside each file, the raw 64-byte Ed25519 signature over `"recall-update-signature-v1\n"` + the file's base name + `"\n"` + its raw SHA-256. The key comes only from the `RECALL_UPDATE_SIGNING_KEY` environment variable and is never echoed: an unset or undecodable key fails the run, a key that is not the one pinned in `pkg/updatesig/public_key.pem` is refused, and an existing `.sig` is never replaced. The release job is what signs a release. |
| `task update-signing -- verify FILE...` | Check each file against its `FILE.sig` with the pinned public key, the check an installed Recall makes before it updates. Prints `OK FILE` per pass and fails when any file has no signature or does not verify. Needs no secret, so anyone can run it on a downloaded release asset. For `sign` and `verify` alike: `task` runs the tool from the repo root, so give each FILE as an absolute path, and a failure exits non-zero without the tool's own code, since `go run` reports any failure as 1 and go-task replaces that with its own. Only a built binary (`go build -o build/bin/update-signing ./cmd/update-signing`) keeps the codes that tell a failed file (1) from a usage, key or I/O error (2). |
| `task trivy` | Trivy scan (Go + npm); fails on HIGH/CRITICAL. |
| `task secrets` | gitleaks over every commit reachable from HEAD, never other branches (`gitleaks git`, config `.gitleaks.toml`); fails on any finding. `git` mode rather than `dir`, so gitignored scratch files are never read. CI's `secrets` job runs the same task; the lefthook pre-commit hook scans the staged diff. |
| `task cloc` / `cloc-detail` | Line counts via the cloc pinned in `tools/` (config in `.clocrc`, tracked files only). `cloc` (`scripts/cloc-report.sh`) prints the whole-repo table, then **production Go** (the non-test files of every package the app compiles in, from `go list -deps` of the Windows desktop and serveronly builds) and **production frontend** (hand-written `.ts`/`.js`/`.vue` under `frontend/src`, excluding tests, `test-utils` and the generated `src/client`), then test-to-production code-line ratios for each. `cloc-detail` is the per-file table. Advisory, never a gate. |
| `task icon` | Resync `build/appicon.png` from `assets/icon.png` (macOS-only `sips`). |
| `task swagger` | Swagger UI v5 in a container (default `:8080`, `SWAGGER_PORT` override). |
| `task pages-build` / `pages-preview` | Build docs book + Swagger UI under `dist/pages/`. |
| `task lint-openapi` | Spectral (`spectral:oas` + `.spectral.yaml`, `--fail-severity=warn`). |
| `task test` | Go unit (`-race`; `pkg/{app,db,parser}/*_test.go`) + Vitest. CI's `go-test` uses `-short` to skip the golden tests; `.github/workflows/golden-corpus.yml` runs them (nightly, on demand, and on PRs touching `pkg/parser/**`, `pkg/glyphs/**`, `pkg/crosscheck/**` or `testdata/**`), along with the `pkg/glyphs` reference-cut check and template calibration and the `pkg/crosscheck` corpus false-positive run. |
| `task cover` / `cover-go` / `cover-frontend` | **Unit** coverage → `coverage/go/` + `frontend/coverage/`. Go fails below `GO_COVERAGE_MIN`; frontend below `vitest.config.ts` `coverage.thresholds`. |
| `task verify` | The full pre-merge battery on demand — whole-project lint sweeps, coverage gate, bundle budget, dead code, semgrep, secret scan, complexity, Playwright smoke, API drift. Everything the fast pre-push no longer runs (CI still gates all of it). |
| `task cover-e2e` | **Integration** coverage from one Playwright run → `coverage/e2e/` (`go/` + `frontend/`). Builds an instrumented frontend (`E2E_COVERAGE=1` inline maps) + server (`go build -cover`); Go counters flush on the server's graceful SIGTERM shutdown, frontend V8 coverage is remapped to source by monocart (Chromium only). Informational — no floor gate; kept out of the `cover` umbrella so pre-push stays fast. |
| `task test-e2e` | Playwright. Builds frontend + `serveronly` into `/tmp/recall-e2e/recall-server`, installs Chromium + WebKit, runs with `HOME=/tmp/recall-e2e` on `127.0.0.1:7099`. |
| `task test-all` | `task test` + `task test-e2e`. |
| `task gen-types` | Regenerate the `frontend/src/client` SDK from `api/openapi.yaml`. |
| `task typecheck` | TS 7.1 + the Vue content mapper from `frontend/typecheck/` (src + `.vue`), then `typecheck:e2e` on TS 6. `allowJs: false` blocks JS introduction. |
| `task fetch-fixtures` | Init/update the `recall-testdata` image submodule at `testdata/images/` (the parser golden tests read PNG images from there; they skip cleanly until it's fetched). |
| `task update-goldens` | Regenerate parser golden sidecars (or set `RECALL_FIXTURE_UPDATE=1`). Reads images from the submodule, writes goldens to `testdata/`; depends on `fetch-fixtures`. |
| `task goldens SRC=<file-or-dir>` | Generate parser goldens for any screenshot file or folder (not just `testdata/`) to eyeball what the parser extracts and spot bugs. Wraps `scripts/gen-goldens.sh`; isolates a single file so it doesn't touch siblings. |
| `task cut-references` | Recut the `pkg/glyphs/refs/` reference PNG files from the corpus pixels `pkg/glyphs/refs/manifest.yaml` names (`RECALL_REFS_UPDATE=1`). The manifest is written by hand from the screenshots, never from parser output; the golden lane fails when a committed PNG is not a fresh cut of its rect. |
| `task import-report BUNDLE=<zip> [CONSENTED=1]` | Stage a user's parse-problem report (or the screenshots of an export bundle) for fixture work: hash-dedupes each screenshot against the corpus, writes goldens for the new ones under `tmp/reports/<name>/new/`, and a triage summary with the reporter's notes to `tmp/report-<name>.md`. `CONSENTED=1` (only when the issue's test-corpus box is ticked) also copies the new images into the `testdata/images` submodule and their goldens into `testdata/`. Wraps `scripts/import-report.sh`. |
| `task seed-dev N=300 PROFILE=demo [SEED=time] [FORCE=1] [CHAOS=0.15] [STYLE=…]` | Populate a SQLite profile with N synthetic matches via `cmd/seed-dev`. Refuses non-empty profiles unless `FORCE=1` wipes first. `SEED=time` is a sentinel that substitutes the current Unix timestamp for a fresh shuffle. `CHAOS=<0..1>` mixes pathological data shapes into that fraction of matches. `STYLE=` defaults to `flex` (covers every map + hero); also accepts `one-trick`, `one-role`, or `random`. See "Manual testing with a seeded corpus" below. |
| `task seed-clear PROFILE=demo` | Wipe a SQLite profile without re-seeding. No-op (and exits 0) when the profile is already empty. |

> **Drift note:** specific numeric gates (`GO_COVERAGE_MIN`, Vitest thresholds,
> bundle budgets) and version pins (Wails, Go, Node, tool versions) are
> intentionally NOT duplicated here — read them from `vitest.config.ts`,
> `mise.toml`, `go.mod`, and `Brewfile` so this doc can't go stale.

## Package layout (`pkg/`)

| Package | Contents |
|---|---|
| `pkg/app` | `App` struct + file-per-concern under `pkg/app/*.go`. Production / test files are 1:1 (`watcher.go` ↔ `watch_events_test.go`). Build-tag pair `app_wails.go` / `app_server.go`. `ls pkg/app/*.go` is the source of truth. |
| `pkg/cmd` | `RunWails` (Wails init) and `RunServer` (HTTP server + REST API). |
| `pkg/db` | SQLite `Init()` + `DB` variable. |
| `pkg/parser` | OCR pipeline split per concern. `ls pkg/parser/*.go` is the source of truth. |
| `pkg/glyphs` | Pure-Go normalized cross-correlation: stat digits matched against reference cuts embedded from `pkg/glyphs/refs/` (layout in its `README.md`). A cross-check beside Tesseract that answers "not ok" rather than guess. Standard library only, and a leaf: `pkg/parser` imports it (and borrows its `Luminance`/`Resample`), never the reverse. |
| `pkg/crosscheck` | Flags a match's readings that disagree with each other: a SUMMARY total against its own rate, a hero's percent against its play time, the result against the rank movement, two screenshots of one match, implausible values, templates against OCR. A registry of checks keyed by `match.CheckID` (held to the OpenAPI `FieldCheckEnum` by a test). Never decides which reading is right. A leaf over `parser` + `match`; `pkg/aggregate` runs it in `FoldGroup`. |
| `pkg/coach` | The coach's desk, as a leaf: bundle → in-memory records (no store), note validation, and the notes archive + `ledger.html`. Depends on `bundle`/`aggregate`/`db`/`match`; nothing depends back. Store access goes through the consumer-side `NoteStore` seam, which is what makes "a session never writes the coach's database" a property you can test rather than a claim. |
| `pkg/coachreturn` | The player's inbox: a coach's archive staged against your own history, and the accept/skip decision on each note. Imports `pkg/coach` for the archive format; nothing points back, so the separation from the coach's desk is enforced by the package boundary rather than by care. |
| `pkg/review` | The player's own review sittings — the self-review half of the same cycle. |
| `pkg/matchedit` | Shared validation for the things a note and a moment both are. |
| `pkg/bundle` | Export/import of the share bundle a player sends a coach. |
| `pkg/sse` | The server-sent-event hub the parse run reports through. |
| `pkg/updatesig` | The update-signing contract: the pinned release public key (`public_key.pem`, embedded), signing and verifying release assets, the key's encodings, and the guard that keeps `keygen` from writing a key into a work tree. Standard library only, because the release job that holds the key compiles it. |

`.devcontainer/devcontainer.json` + `postCreate.sh` mirror the Brewfile on a
Debian + Docker-in-Docker base for VS Code Dev Containers / Codespaces. The Wails
GUI can't render inside the container; contributors there use
`go run -tags serveronly . --server` and access port 7000 via the forwarded host
port. Native-window dev hosts: **macOS** and **Debian/Ubuntu** (both run
`task dev`); Windows is a release target only (dev via WSL2 Ubuntu).

## Reference-data publishing surface

The parser ships six YAMLs (`heroes.yaml`, `maps.yaml`,
`screenshot_sources.yaml`, `seasons.yaml`, `ranks.yaml`, `patches.yaml`) on two
parallel channels. `hero_stats.yaml` and `modifiers.yaml` are embed-only — they
ride a binary release and never a data update:

| Channel | Producer | Consumer entry point | URL shape |
|---|---|---|---|
| **Release-bundled** | `.github/workflows/release.yml` (`recall-<version>-{file}.yaml` + `.sha256` + SLSA attestation) | `pkg/gamedata/fetch_gamedata.go::FetchReleaseRosters` | `https://github.com/sound-barrier/recall/releases/download/v<v>/recall-<v>-<file>` |
| **Live from main** | `.github/workflows/pages.yml` (re-deploys on every push that touches `pkg/parser/*.yaml`) | `pkg/gamedata/fetch_gamedata.go::fetchMainRosters` | `https://sound-barrier.github.io/recall/data/<file>` (+ `<file>.sha256`, + `version.json`) |

Both feed `pkg/gamedata/apply_data_update.go::commitVerifiedAssets` which
SHA-256-verifies, atomically writes under `<RECALL_DATA_DIR>/data/`,
triggers `parser.Reload()`, and updates `manifest.json`. Adding a new
YAML file to the bundle takes a path-filter edit in `pages.yml` + a
stage step + an entry in `dataYAMLFiles` (`apply_data_update.go`). The
file shape — same SHA-256 sidecar format the existing `verifySha256`
reads — stays identical across channels so the consumer code branches
only on URL.

## Environment variable overrides (all optional, mainly for debugging)

| Var | Default | Effect |
|---|---|---|
| `RECALL_DATA_DIR` | platform user-config dir | Install-wide base directory. Each profile gets `<base>/profiles/<name>/{settings.json,db/recall.db}`. mise.toml `[env]` sets this to `<repo>/data` when mise is active. |
| `RECALL_PROFILE` | *(unset — script-only)* | Forces `scripts/db/db-*.sh` to operate on a specific profile. Mirrors the app's `--profile=<name>` CLI flag. Not read by the app binaries. |
| `RECALL_DEBUG_DIR` | system temp | Directory for Tesseract work files; also dumps raw Tesseract `.txt` output per OCR call when set. |
| `RECALL_SERVER_ADDR` | `127.0.0.1:7000` | Override the HTTP server bind address. |
| `RECALL_PPROF` | *(off)* | Mounts `net/http/pprof` under `/debug/pprof/` in server mode. Never expose publicly. |
| `RECALL_FIXTURE_DIR` | `../../testdata/images` (from `pkg/parser/`) | `.png` image dir for `TestParseScreenshot_GoldenFiles` (the `recall-testdata` submodule). Override with an ABSOLUTE path; set alone, goldens are read/written beside the images (single-dir mode). |
| `RECALL_GOLDEN_DIR` | `../../testdata` (from `pkg/parser/`) | `.golden.json` sidecar dir for `TestParseScreenshot_GoldenFiles`, the `pkg/glyphs` calibration and `TestCrosscheck_CorpusFalsePositives`. Override with an ABSOLUTE path. |
| `RECALL_OCR_EVAL_DIR` | *(off)* | OCR engine evaluation (`pkg/parser/ocr_eval_test.go`). `TestOCREval_Dump` parses the corpus with the real Tesseract and writes every OCR call's preprocessed + raw crop, spec and reading there; `TestOCREval_Replay` replays each engine's readings found there through the full parse and writes `report.json` + `report.md`. Both at once give the Linux-only sanity check (Tesseract's own replay must reproduce every golden): `RECALL_OCR_EVAL_DIR="$PWD/tmp/ocr-eval" go test -count=1 -timeout 40m -run '^TestOCREval_(Dump\|Replay)$' ./pkg/parser/`. The Windows engines run only in `.github/workflows/winocr-eval.yml`, see the Windows OCR evaluation section below. |
| `RECALL_REFS_UPDATE` | *(off)* | `pkg/glyphs`: rewrite `refs/` from `manifest.yaml` instead of checking it (what `task cut-references` sets). Reads images from `RECALL_FIXTURE_DIR`. |
| `RECALL_REFS_PROPOSE` / `RECALL_REFS_REGION` | *(off)* | `pkg/glyphs` labeling aid: `RECALL_REFS_PROPOSE=<fixture> RECALL_REFS_REGION=x,y,w,h go test -run TestProposeSegmentation -v ./pkg/glyphs/` prints the glyph boxes the matcher segments there, each with a suggested manifest rect. The label is still read off the pixels by eye. |

## Helper scripts (`scripts/`)

| Script | What it does |
|---|---|
| `db-list.sh` / `db-show.sh` / `db-delete.sh` / `db-export.sh` / `clear-db.sh` / `db-stats.sh` / `db-where.sh` / `db-orphans.sh` / `db-reparse.sh` | SQLite CRUD + diagnostics. `db-show` accepts id/match_key/filename substring; `db-orphans` finds child rows whose parent vanished; `db-reparse` queues a re-parse. |
| `_lib.sh` | Shared `docker_config_aside()` helper for the gcloud cred-helper trap. |
| `check-deps.sh` | Compares pinned tool versions vs latest GitHub releases. |
| `install-mise.sh` | Installs the mise release CI pins into `~/.local/bin`, SHA-256-checked (Linux: `initialize.sh`, devcontainer). Its version must match `.github/actions/setup-mise` and `mise.toml` `min_version`. |
| `check-action-pins.sh` | Validates every `uses:` is SHA-pinned with a `# vX.Y.Z` comment. |
| `check-tool-pins.sh` | Fails on a floating tool pin: a non-exact `mise.toml` value, a `mise.lock` that disagrees with it (or has uncommitted changes), `.node-version` off `[tools] node`, `@latest` or an on-demand package fetch (`npx <pkg>@<version>`, `npx --yes`, `pnpm dlx`, `uvx`, …) in a workflow, Taskfile, hook or script, a `go install` literal off its `mise.toml` pin, `jdx/mise-action` outside `setup-mise`, a mise version or hash that differs between `setup-mise`, `install-mise.sh` and `min_version`, a literal `setup-node` `node-version`, or a non-exact `tools/` pin. Takes an optional repository root, so it can check another worktree. |
| `deadcode-check.sh` | Runs `deadcode` against `serveronly`, filters via `scripts/ci/deadcode-allow.txt`, fails on non-empty residual. |
| `render-pr-report.py` | Renders the markdown PR report from CI artifacts. |
| `audit-bundle.sh` | Top-N (default 20) Vite chunks by size + JS/CSS totals. Snapshot tool, not a gate — informs lazy-load decisions. Pair with the size gate in `check-bundle-size.sh`. |
| `check-bundle-size.sh` | Per-chunk + total JS/CSS budgets. Runs on every CI push + lefthook pre-push; fails non-zero when a chunk exceeds its budget. |
| `check-package-size.sh` | Per-directory file budgets for Go packages and `frontend/src` / `frontend/tests`. Reads `scripts/ci/package-size-budgets.txt` (a budget + its reason per entry, `exempt` for generated trees, an optional third column recording a temporary over-target waiver); unregistered directories get a default of 12. A gate: CI's `lint` job, `task verify`, lefthook pre-push. Run `--list` (or `task package-size-audit`) for the read-only audit that informs split-vs-bump. |
| `gobco-report.sh` | Go condition (branch) coverage via `rillig/gobco` — informational, never gates. Names each condition never observed both true and false, so every line is one missing test case. Runs inside a throwaway `git worktree` (gobco copies the module per package), `-short`, default build tags, never `-race`. `task cover-go-branch`; CI job `branch-coverage` is `continue-on-error`. |

## Windows OCR evaluation (`winocr-eval.yml`)

An evaluation lane, not a gate: it measures whether Windows.Media.Ocr could
read the crops the parser already cuts, and how fast, beside the pinned
Tesseract on the same Windows runner. It runs on PRs that touch its own
files (the workflow, `scripts/ci/winocr-eval.ps1`, the
`pkg/parser/ocr_eval*_test.go` files, the bundled Tesseract's
`third_party/tesseract/packages.yaml`) and on demand:

`gh workflow run winocr-eval.yml --ref <branch>`, then
`gh run watch` / `gh run download <run-id> --name ocr-eval-report`.

GitHub dispatches only workflows that exist on the default branch, so until
`winocr-eval.yml` is on `main` the dispatch above fails with a not-found
error, and the lane runs only through its PR's `pull_request` trigger. Take
the report from that run instead:
`gh run list --workflow winocr-eval.yml --branch <branch>`, then
`gh run download <run-id> --name ocr-eval-report`.

Jobs: `crops` (ubuntu: `TestOCREval_Dump` against the pinned Tesseract) and
`lint-ps` (PSScriptAnalyzer, version and package SHA-256 pinned in the
workflow's `env`, over
`scripts/**/*.ps1`) → `winocr` (`windows-2025`, Windows PowerShell 5.1:
Windows OCR on the preprocessed and the raw crop, plus the Tesseract the
installer bundles, staged by `crops` from
`third_party/tesseract/packages.yaml`, on the preprocessed crop, all timed per
crop) → `compare` (ubuntu: `TestOCREval_Replay` per engine label
`tesseract`, `tesseract-win`, `wmo-pre`, `wmo-raw`; it fails unless
`tesseract`'s replay reproduces the dump's own parse of every screenshot).
The step summary carries
`report.md`; the `ocr-eval-report` artifact carries `report.json`, the
machine-readable copy. PSScriptAnalyzer runs only there: `pwsh` is not a mise
tool, so `task lint` cannot count on it.

## Bundle audit cadence

`task bundle-audit` runs `scripts/ci/audit-bundle.sh`. Use it when:

1. A `check-bundle-size.sh` gate is about to trip — find the offending chunk before bumping the budget.
2. Adding a new view / modal / heavyweight composable — confirm it landed in its own chunk if you lazy-loaded it via `defineAsyncComponent`.
3. As a periodic check (~once per release cycle, or when the Matches tab feels noticeably heavier on cold start).

The audit is read-only; it doesn't gate CI. The gate is `check-bundle-size.sh`. If the audit shows a single chunk dominating the budget, treat that as the candidate for extraction — cross-reference `App.lazy-views.test.ts` / `MatchesView.lazy-views.test.ts` so a future refactor can't silently undo the win.

## Manual testing with a seeded corpus

When eyeballing the UI against a large match set — dossier widgets, the
Campaign Log + Geography bands, infinite-scroll virtualization, sort/group with
hundreds of rows — parsing real screenshots is too slow. Use `task seed-dev` to write
synthetic rows straight into a profile's SQLite DB.

### One-time setup

mise.toml `[env]` already pins `RECALL_DATA_DIR=<repo>/data`. With mise activated
(`eval "$(mise activate zsh)"`), every `task dev` / `task seed-dev` invocation
reads + writes under `<repo>/data/`, never under
`~/Library/Application Support/Recall/`. Real installs stay untouched.

### `task dev` starts from a FRESH database

`task dev` deletes every dev profile's SQLite files (`data/profiles/*/db/`)
before booting the server (Vite `:5173`, Wails IPC `:34115`), so each dev run
opens on the current schema — a dev DB created under an older shape keeps its
old column constraints forever and once broke every matches load. Settings and
the profile registry live outside `db/` and survive the wipe; seeded corpora do
NOT. Seed AFTER the server is up (order below), and use `task dev-db-reset` for
a standalone wipe without booting.

### Workflow

```sh
# Boot the app first — task dev wipes the dev DB on the way up, so a
# corpus seeded beforehand would be deleted.
task dev

# Then (second shell) seed a profile and switch to it via the masthead
# chip; scroll Matches / inspect widgets / try sort + group.
task seed-dev N=300 PROFILE=demo
```

### Re-seeding and wiping

```sh
# A non-empty profile refuses on purpose:
task seed-dev N=300 PROFILE=demo
# seed-dev: profile "demo" already contains 893 rows;
# pass --force to wipe and reseed (or --clear to wipe without re-seeding)

# Reseed in place (wipes first):
task seed-dev N=300 PROFILE=demo FORCE=1

# Wipe without re-seeding:
task seed-clear PROFILE=demo

# Fresh shuffle every run (seed = current Unix timestamp):
task seed-dev N=300 PROFILE=demo FORCE=1 SEED=time
```

### Flags + defaults

| Make var | Underlying flag | Default | Purpose |
|---|---|---|---|
| `N` | `--n` | `500` | Number of matches. Each match writes 1 Summary + 1 Teams, ~60% also write a Personal, ~40% a Rank — mirrors the mixed-coverage shape real parses produce. Default sized so the full canonical pool (55 heroes × 38 maps) gets enough natural appearances on top of coverage-pass cameos to read densely in the dossier. |
| `PROFILE` | `--profile` | `demo` | Target profile name. Created if missing. Pass the active profile name to seed your in-use profile (think twice). |
| `SEED` | `--seed` | `1` | Deterministic RNG seed — same `(N, SEED)` → byte-identical rows. Pass `SEED=time` for a different shuffle every run (the Taskfile substitutes the current Unix time). |
| `FORCE` | `--force` | *(unset)* | Wipes every row in the target profile before seeding. Without it, a non-empty profile is a hard error. |
| `CHAOS` | `--chaos` | `0` | Fraction of matches (0..1) to receive pathological data shapes. `0` = clean corpus; `0.15` = ~15% of matches carry weirdness. See "Chaos seeding" below. |
| `seed-clear` target | `--clear` | *(target only)* | Wipe-and-exit, no seeding. Idempotent on already-empty profiles. |

### What the corpus looks like

The distribution is tuned to read as one player's season, not a uniform spray:

- **Dates** are sampled over `[2026-01-01, 2026-06-03]` with per-day activity
  weights — ~40% of days are inactive, the rest get a long tail of small
  to medium counts, plus the occasional marathon day. Sessions form
  naturally because the per-day count varies wildly.
- **Time of day** weights toward evening (peak 19-21h) but rolls morning,
  afternoon, and late-night samples too. Some days are an evening session,
  others a noon session.
- **Maps** are top-heavy — per-seed shuffled order + exponential decay
  weights (factor 0.75). With the full 32-map canonical pool the top
  map carries ~25% of the corpus and the tail tapers to under 1%.
  Every map is still guaranteed to appear at least once (see coverage
  pass below) so UI eyeballing sees every map label / icon. The pool
  itself derives from `pkg/parser/maps.yaml` at `init()` time — adding
  a new OW map to the YAML auto-populates the fixture without
  touching `pkg/app/fixtures.go`.
- **Hero pool** derives from `pkg/parser/heroes.yaml` (55 heroes — 15 tank, 16 support, 24 DPS), normalized to the same lower-case keys the real parser writes to `data.hero`. New patch heroes auto-populate when the YAML is updated.
- **Heroes** follow the `STYLE` flag:
  - **`flex`** (default): 2–3 main heroes **per role** (6–9 mains
    total), plus 10% off-main experiments. A flex-only coverage pass
    forces any missing pool hero into a random match so every hero
    icon renders. Designed for default eyeball UI testing.
  - **`one-trick`**: 95% the same hero, occasional experiments in their
    main role. No coverage forcing.
  - **`one-role`**: mostly main-role heroes with same-hero streaks,
    15% off-role experiments. No coverage forcing.
  - **`random`**: per-seed RNG picks one of the three styles (20% /
    30% / 50%). Preserved for multi-seed sweeps that want variety.
- **Results** weight to ~49.5% wins, ~49.5% losses, ~1% draws — a real
  player's W/L split, not the 33/33/33 a uniform pick produces.
- **Reviews** land on ~1.5% of matches (≈70% `self`, ≈30% `coach`).
  Use this to exercise the dossier's "days since last review" tile +
  the reviewed-by filter without manually clicking through 300 matches.

The default `STYLE=flex` is the right pick for "I want one corpus that
exercises every dossier widget, every map icon, every hero icon."
Switch styles only when you specifically want to test a one-trick or
one-role read of the UI:

```sh
task seed-dev N=300 PROFILE=onetrick FORCE=1 STYLE=one-trick
```

Use `STYLE=random` + multi-seed sweeps to spread across all three.

### Where the fixture lives

`pkg/app/fixtures.go` exports `GenerateMatchFixture(n, seed)` returning four
slices — `[]db.SummaryRow`, `[]db.TeamsRow`, `[]db.PersonalRow`,
`[]db.RankRow`. `cmd/seed-dev/main.go` loops them into the matching
`store.Upsert*` calls. The same generator is reusable from tests
(`pkg/app/fixtures_test.go` round-trips it through `dbtest.Fake`) so the
fixture shape never needs to be duplicated. The date range, play-style
probabilities, and hour weights are package consts at the top of
`fixtures.go` — adjust there.

### What's deliberately missing

- **No screenshot files on disk.** The UI shows "no preview" for these rows;
  fine for layout / aggregation / dossier work, not for testing the screenshot
  lightbox or source-file UI. Parse a real folder for those.
- **No ambiguous / unmatched rows.** Every match gets a tracked
  `match-<timestamp>` key. The Unknown tab will be empty.
- **No annotations / hidden flags / reviews.** Use the app to set those once
  you've seeded.

## Chaos seeding (edge-case resilience)

`task seed-dev` accepts a `CHAOS=<0..1>` fraction that mixes pathological
data shapes into that share of matches. The intent is exploratory: seed
a corpus with weirdness sprinkled through it, click around the UI, see
what breaks. `CHAOS=0.15` (~15% of matches) is a good starting point —
enough to surface bugs without making the whole profile unusable.

```sh
task seed-dev N=300 PROFILE=chaos FORCE=1 CHAOS=0.15
task dev    # switch to "chaos" profile, eyeball the UI
```

### What the chaos categories probe

Each chaotic match picks 1–2 shapes uniformly from these six:

| Category | What it does | What it surfaces |
|---|---|---|
| **long-strings** | Hero name = 200 chars, map name = 150 chars | Frontend truncation, sort comparators, dossier widget label space |
| **unicode** | Emojis + zalgo prefix on map / hero | URL encoding, axe-core a11y readouts, font fallback |
| **numeric-extreme** | EAD into the millions, negative healing, billion-scale damage | Integer overflow in dossier sums, K/D division-by-zero, chart Y-axis blowout |
| **cardinality** | 50 `HeroesPlayed` entries, 200 `HeroStat` rows on teams | Frontend list rendering, `aggregateAll` fold cost |
| **date-extreme** | Date = `1970-01-01`, `2099-12-31`, or malformed (`"yesterday"`) | Date-range filter, Campaign Log scale, calendar boundaries |
| **aggregation-conflict** | 1–2 extra summary rows sharing the original's `match_key` but with different `map` / `hero` / `result` | `mergeMatchResult` fold under contradictory inputs — which value wins? Is it deterministic? |

The chaos RNG is seeded from `seed + 1` so toggling `CHAOS` doesn't shift
the underlying corpus's heroes / maps / dates. Same seed → same "season,"
just with more or less weirdness layered in.

### Querying the seeded chaos

`sqlite3 data/profiles/chaos/db/recall.db`:

```sql
-- Aggregation-conflict rows (multiple summaries per match_key)
SELECT match_key, COUNT(*) FROM summary_screenshots
  GROUP BY match_key HAVING COUNT(*) > 1;

-- Long-string victims
SELECT match_key, length(hero) FROM summary_screenshots WHERE length(hero) > 100;

-- Date-extreme rows
SELECT match_key, date FROM summary_screenshots
  WHERE date IN ('1970-01-01','2099-12-31','yesterday');
```

### What chaos seeding is NOT

- **Not a regression gate.** Use it to find bugs, not to lock in behavior.
  The chaos categories are deliberately broad and will evolve.
- **Not a fuzzer for the parser** — the data goes through `store.Upsert*`
  directly, bypassing `parser.MatchResult` classification + `resolveMatchKey`.
  To probe those, hand-craft inputs and feed them through `App.insertParsed`.
- **Not a HTTP-surface stress** — the chaos lives in the DB. Server-mode
  resilience (URL encoding, body size, concurrent reads/writes) is a
  separate concern not covered here.

## Quick local exploration

For a throwaway probe outside the test runner, an `x*_test.go` in `pkg/app/` that
imports `recall/pkg/app` directly and calls `app.Startup` +
`app.ParseScreenshots` works — delete the file when done so it doesn't accumulate.
