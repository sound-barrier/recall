# Contributing

This guide covers setting up a local development environment, building the
project for all target platforms, and maintaining code quality. For a
high-level architecture overview see [`ARCHITECTURE.md`](ARCHITECTURE.md); for
the detailed internal conventions see [`CLAUDE.md`](CLAUDE.md).

> Before opening an issue or PR, please read the
> [Code of Conduct](CODE_OF_CONDUCT.md). TL;DR: be kind, and respect that
> the project is maintained in spare time and given away free — no demands,
> no SLAs on replies, bug fixes, or feature requests.

## Table of Contents

- [Development setup](#development-setup)
  - [Dev Container (any host, zero install)](#dev-container-any-host-zero-install)
  - [macOS](#macos)
  - [Debian / Ubuntu](#debian--ubuntu)
  - [Windows (via WSL2)](#windows-via-wsl2)
- [Building](#building)
  - [Wails desktop app](#wails-desktop-app)
  - [Server binary (dev/test)](#server-binary-devtest)
  - [Other build commands](#other-build-commands)
- [Maintenance](#maintenance)
  - [Tool pins and the mise lockfile](#tool-pins-and-the-mise-lockfile)
  - [npm supply-chain cooldown](#npm-supply-chain-cooldown)
  - [Git hooks (lefthook)](#git-hooks-lefthook)
  - [Preparing frontend/dist in CI jobs](#preparing-frontenddist-in-ci-jobs)
  - [Pinning GitHub Actions](#pinning-github-actions)
  - [Tagging and releasing](#tagging-and-releasing)
- [Releases](RELEASES.md) — separate doc; covers cutting stable releases and prereleases, approving the signing job, the `task release-fire` shortcut, and recovery procedures.
- [Test-only APIs](#test-only-apis)
- [Bug-report bundles](#bug-report-bundles)
  - [What's in a bundle](#whats-in-a-bundle)
  - [Validating a bundle (`recall-bug-finder`)](#validating-a-bundle-recall-bug-finder)
  - [Importing a bundle into the running app](#importing-a-bundle-into-the-running-app)
- [API specification](#api-specification)

## Development setup

```sh
task help       # list all available targets
```

> **Schema changes ship as migrations** (`pkg/db/migrations/`, see
> `.claude/rules/database.md` → "Adding a field"), so pulling one
> upgrades your dev database in place. The one time to wipe it is after
> you reworked an UNSHIPPED migration your dev database already ran: it
> recorded that version and won't run the new text. Wipe and start fresh:
>
> | OS | Path |
> |---|---|
> | macOS | `rm -rf ~/Library/Application\ Support/Recall/profiles/*/db/` |
> | Linux | `rm -rf ~/.config/recall/profiles/*/db/` |
> | Windows | `Remove-Item -Recurse "$env:AppData\Recall\profiles\*\db\"` |

Two workflows exist depending on your platform:

| Workflow | Platforms | Entry point |
|---|---|---|
| `task dev` — Wails hot-reload | macOS, Debian/Ubuntu | Native WebKit/WebKitGTK window; Vite HMR on `:5173`, Wails IPC on `:34115`, Go rebuilt on save |
| Server mode — headless HTTP | any (macOS, Linux, container, etc.) | `go run -tags serveronly . --server`; open `http://127.0.0.1:7000` in any browser |

Supported dev platforms are **macOS**, **Debian/Ubuntu** (apt-based), and **Windows via WSL2 Ubuntu** — see [Windows (via WSL2)](#windows-via-wsl2) below. Other Linux distros work via server mode but `task dev` won't have its package list automated.

### Quick start (macOS + Debian/Ubuntu)

The toolchain is managed by [mise](https://mise.jdx.dev): Go, Node, the Wails v3 CLI (`wails3`), `task` itself, and every linter are pinned in `mise.toml`, so you don't install them by hand. You only need Homebrew (macOS) or `curl` (Debian) for the bootstrap, then one command takes care of the rest:

```sh
./initialize.sh        # then:  task init  (once task is on PATH)
```

The script is idempotent and detects the platform: on macOS it runs `brew bundle` (mise + the system-only packages — Tesseract, Podman, pipx, cloc); on Debian it apt-installs those plus the WebKitGTK dev headers and installs the pinned mise release with `scripts/install-mise.sh`, which checks its SHA-256 first. Both paths then run `mise install` (provisioning the whole pinned toolchain from `mise.toml`), `cd frontend && npm ci`, and `lefthook install` to wire the git hooks.

After setup, activate mise in your shell so the toolchain + project env (`RECALL_DATA_DIR`, the version pins) load automatically on `cd` — add `eval "$(mise activate zsh)"` (or `bash`) to your shell rc. This replaces the old direnv/`.envrc` setup.

Macs need `xcode-select --install` first (interactive accept; the script can't do this for you).

For non-Debian Linux (RHEL/Fedora/Arch/etc.) or if you'd rather run the steps manually, the detailed per-platform sections below document what `initialize.sh` does step-by-step. Windows contributors run inside [WSL2 Ubuntu](#windows-via-wsl2) and follow the Debian path.

If you don't want to install the toolchain locally, the next section sets you up in a container instead.

### Dev Container (any host, zero install)

The repo ships a [Dev Container](https://containers.dev/) at `.devcontainer/devcontainer.json` that mirrors the Brewfile tooling on a Debian base. Open the project in VS Code (Command Palette → **Dev Containers: Reopen in Container**) or [GitHub Codespaces](https://github.com/features/codespaces) and the `.devcontainer/postCreate.sh` script installs everything for you.

**Host prerequisites by OS** (install on the host where VS Code runs — Codespaces users can skip this entirely):

- **macOS** — [Docker Desktop for Mac](https://docs.docker.com/desktop/install/mac-install/) (or [Colima](https://github.com/abiosoft/colima)) + [VS Code](https://code.visualstudio.com/) + the [Dev Containers extension](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers).
- **Debian / Ubuntu** — `sudo apt install docker.io` then `sudo usermod -aG docker $USER` and re-login (or follow [Docker Engine](https://docs.docker.com/engine/install/)) + VS Code + the Dev Containers extension.
- **Windows** — [Docker Desktop](https://docs.docker.com/desktop/install/windows-install/) with **Use the WSL 2 based engine** ticked in *Settings → General* + VS Code + the Dev Containers extension. Works whether you open the repo from `C:\…` (Dev Containers handles the WSL2 socket bridge) or from a path inside WSL2 via the [WSL extension](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-wsl) first.

Once the prerequisites are in place, the container installs:

- Docker (Docker-in-Docker, for `task build-*` and `task swagger`)
- System packages via apt: `tesseract`, `sqlite3`, `cloc`, `pipx`
- [mise](https://mise.jdx.dev), then `mise install` — Go, Node, the Wails v3 CLI (`wails3`), `task`, and every linter (`govulncheck`, `golangci-lint`, `deadcode`, `taplo`, `sqlfluff`, `lefthook`, `trivy`, `typos`, `ruff`, `semgrep`, `schemathesis`, …) from `mise.toml`
- `cd frontend && npm ci` for the Vue/Vite toolchain
- `lefthook install` to wire the pre-commit hooks

The forwarded ports (5173, 7000, 8080, 34115) cover Vite, the Recall server, Swagger UI, and Wails IPC — all surface in the VS Code "Ports" tab.

**Caveats:**

- **The Wails desktop UI does not render inside the container** (no GUI surface). Use **server mode** there: `go run -tags serveronly . --server`, then open the forwarded port `7000` in your host browser. For the native window, fall through to the [macOS](#macos) or [Debian / Ubuntu](#debian--ubuntu) host instructions below.
- `task icon` is macOS-only (uses `sips`). The Linux container will skip it.

### macOS

> **TL;DR:** `./initialize.sh` (or `task init`) runs every step in this section automatically after you've installed Xcode CLT and Homebrew. mise handles Go/Node/the linters — you don't install those yourself. Read on if you'd rather run them manually or want to understand what the script does.
>
> **Container alternative:** the [Dev Container](#dev-container-any-host-zero-install) above runs the full Debian toolchain inside Docker — use it if you don't want to install Tesseract on the Mac itself. Wails GUI won't render inside the container; use server mode there. Native dev below is the only path to the desktop window.

**One-time prerequisites:**

```sh
xcode-select --install          # Xcode Command Line Tools (required for Wails CGo builds)
brew bundle                     # mise, go-task, Tesseract, Podman, pipx, cloc (from Brewfile)
mise trust && mise install      # Go, Node, wails3 + every linter (pinned in mise.toml)
```

Activate mise in your shell so the toolchain + `RECALL_DATA_DIR` load on `cd`
(`~/.zshrc` for zsh, `~/.bash_profile` for bash):

```sh
echo 'eval "$(mise activate zsh)"' >> ~/.zshrc && source ~/.zshrc
# or for bash:
echo 'eval "$(mise activate bash)"' >> ~/.bash_profile && source ~/.bash_profile
```

**First clone setup:**

```sh
git submodule update --init testdata/images   # parser golden-test fixture images (recall-testdata)
cd frontend && npm ci && cd ..
task dev                            # hot-reload Wails v3 dev server
```

`frontend/bindings/` is gitignored — `wails3 generate bindings` (or any build) regenerates it from Go sources; nothing imports it. API calls go over HTTP in both modes (the desktop serves the REST mux through the Wails asset server), so adding an endpoint means editing `api/openapi.yaml`, mounting the route, and running `task gen-types` to refresh the generated client under `frontend/src/client/` — devs who only run server mode (devcontainer, CI, remote box) stay in sync without ever booting the GUI. Only the native-dialog methods still dispatch by FQN via `@wailsio/runtime`'s `Call.ByName` (see `frontend/src/api-platform.ts`).

**Day-to-day:**

```sh
task dev        # hot-reload Wails desktop app
task lint       # all linters before pushing
task fmt        # format Go source
wails3 doctor   # verify toolchain at any time
```

### Debian / Ubuntu

`task dev` runs natively here — the apt path installs GTK4 + WebKitGTK 6.0 dev libraries and the same `wails3` CLI macOS gets. Vite HMR + live Go rebuild work the same as on macOS; only the native window chrome differs (GTK vs Cocoa).

> **TL;DR:** `./initialize.sh` (or `task init`) runs every step in this section automatically once Go 1.26+ and Node 22+ are on PATH. Read on if you're on a non-apt distro (the script bails fast on those) or want to understand what it installs.
>
> **Container alternative:** the [Dev Container](#dev-container-any-host-zero-install) above gives you the same Debian environment without touching the host — handy on a non-apt distro (Fedora, Arch, NixOS, …), or to keep a workstation toolchain-free. Wails GUI won't render inside the container; use server mode for headless work.

**One-time prerequisites** (Debian/Ubuntu — adapt for other distros):

```sh
# Wails v3 native build deps: GTK4 + WebKitGTK 6.0 (the default v3 Linux
# webview). System libraries mise can't manage; Go + Node come from mise below.
# No pkg-config shims and no webkit2_4_1 build tag — those were a v2 workaround
# for webkit2gtk-4.0/4.1; v3 links webkitgtk-6.0 directly (Debian trixie /
# Ubuntu 24.04+).
sudo apt install -y \
  libgtk-4-dev libwebkitgtk-6.0-dev \
  pkg-config build-essential

# System tools mise can't manage
sudo apt install -y tesseract-ocr sqlite3 cloc pipx docker.io  # or podman

# mise — provisions Go, Node, the Wails v3 CLI (wails3), task, and every linter
# (golangci-lint, taplo, sqlfluff, yamllint, trivy,
# typos, ruff, gosec, semgrep, schemathesis, …) from mise.toml.
bash scripts/install-mise.sh   # the mise release CI pins, SHA-256-checked
export PATH="$HOME/.local/bin:$PATH"
mise trust && mise install

# Activate mise in your shell so the toolchain + RECALL_DATA_DIR load on cd.
echo 'eval "$(mise activate bash)"' >> ~/.bashrc && source ~/.bashrc
```

**First clone setup:**

```sh
git submodule update --init testdata/images   # parser golden-test fixture images (recall-testdata)
cd frontend && npm ci && cd ..
task dev                            # generates Wails bindings + opens GTK window
```

**Day-to-day:**

```sh
task dev                         # hot-reload Wails desktop app
task lint                        # all linters before pushing
task fmt                         # format Go source
wails doctor                     # verify toolchain at any time
```

For headless work (CI, container shell, remote box without a display) use server mode:

```sh
go run -tags serveronly . --server   # browse http://127.0.0.1:7000
```

`task build-windows` (the shipped app) is a **native** cross-compile (v3's WebView2 loader is pure Go) — no Docker, but it needs `wails3` + node + `makensis` on PATH.

### Windows (via WSL2)

Windows is the *ship* target (release builds a NSIS installer + the raw self-update exe) but not a native dev OS — the toolchain assumes a POSIX shell (`bash` `scripts/*.sh`, `shellcheck`/`shfmt`, GNU `find`/`xargs`, `lefthook` hooks that shell out) and PowerShell/CMD won't carry it. The maintained dev flow is **WSL2 Ubuntu**, which drops you into the same Debian/Ubuntu environment covered above; `task dev` there runs the frontend against a GTK shell via WSLg (identical UI — only the native window differs from the shipped WebView2 build).

> **Container alternative:** the [Dev Container](#dev-container-any-host-zero-install) above also works on Windows — VS Code talks to Docker Desktop's WSL2 backend and skips most of this section. Tradeoff: no GUI for `task dev` (use server mode). The WSL2 native flow below is recommended if you want the Wails window via WSLg.

**1. Install WSL2 with Ubuntu.**

```powershell
# In PowerShell — one-time
wsl --install   # installs Ubuntu 22.04+ by default; reboot if prompted
```

The default distro matches the apt branch in [`initialize.sh`](initialize.sh), so [`task init`](#debian--ubuntu) bootstraps unchanged.

**2. Run `task` from the WSL2 bash prompt, not PowerShell or Git Bash.** The Taskfile, lefthook hooks, and every `scripts/*.sh` assume bash with POSIX `find`/`xargs`/`grep` semantics. Open the *Ubuntu* terminal app (or `wsl` from any Windows shell), `cd` into your clone, and run `task` commands there.

**3. `task dev` and `task test-e2e`.**

- `task dev` works on Windows 11 (and Windows 10 22H2+) via [WSLg](https://github.com/microsoft/wslg), which forwards the GTK window natively — no X server setup needed.
- **Edit in VS Code on the Windows host, run `task dev` in the WSL terminal — same directory both sides.** Install the [WSL extension](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-wsl) on Windows, then from your cloned directory inside WSL2 run `code .`. VS Code reopens against the WSL filesystem, the integrated terminal lands inside WSL automatically, and `task dev` from that terminal launches Wails with WSLg forwarding the GTK window to the Windows desktop. **Clone into WSL's native FS (e.g. `~/recall`), not `/mnt/c/…`** — file-watcher latency on the Windows-mount path is bad enough to make Vite HMR feel broken.
- Older Windows 10 has no WSLg. Use server mode instead: `go run -tags serveronly . --server` and open `http://127.0.0.1:7000` in a Windows browser.
- `task test-e2e` runs Playwright headless against a built `serveronly` binary on `127.0.0.1:7099` (per [`e2e.yml`](.github/workflows/e2e.yml)). No X11 or WSLg needed; works on every Windows version that supports WSL2.

**4. Install Tesseract inside WSL2, not on the Windows side.**

```sh
sudo apt install tesseract-ocr
```

That puts the binary at `/usr/bin/tesseract`, which Recall auto-detects on first launch. The shipped Windows `.exe` uses the Tesseract its installer bundles (pinned in [`third_party/tesseract/packages.yaml`](third_party/tesseract/packages.yaml)); the WSL2 dev binary is a Linux build and needs its own.

**5. Point Recall at your Overwatch screenshots — they live on the Windows side.** Overwatch on Windows writes to `C:\Users\<you>\Documents\Overwatch\ScreenShots\Overwatch\`. From WSL2 that path is mounted at `/mnt/c/Users/<you>/Documents/Overwatch/ScreenShots/Overwatch/` — use the `/mnt/c/...` form in Recall's *Settings → Screenshots*. The `/mnt/c` reads are slower than the WSL2 native filesystem but fine for the watcher's per-image cadence.

## Building

Recall ships a **Windows desktop app only**. There are two build tags:

| Flavor | What it is | Shipped? |
|---|---|---|
| **Wails app** | Native desktop window (WebView2) | **Yes** — the Windows installer + raw self-update exe |
| **Server** (`-tags serveronly`) | Headless HTTP server (default `127.0.0.1:7000`, override with `RECALL_SERVER_ADDR`) | No — pure-Go dev/test tool: headless dev + the Playwright e2e harness |

### Wails desktop app

```sh
task build-windows      # Windows/amd64 app + NSIS installer + raw exe → dist/windows/ (native, shipped)
task build-mac          # macOS arm64 .app → dist/mac/  (local dev only; macOS host required, never released)
```

`build-windows` is a **native** cross-compile from any OS — v3's WebView2 loader
is pure Go (`CGO_ENABLED=0`), so no Docker/mingw; it needs `wails3` + node +
`makensis` on PATH. `build-mac` exists only so the maintainer can build/test the
app locally on macOS (`task dev`'s companion); it is not part of the release.

### Server binary (dev/test)

The `-tags serveronly` binary has no Wails or WebView dependency — it is pure Go.
It is not a shipped product; it powers headless dev and the e2e harness. Build it
ad-hoc the way `e2e.yml` does:

```sh
go build -tags serveronly -o recall-server .   # then: ./recall-server --server
```

### Other build commands

```sh
task clean              # remove dist/, build/bin/, frontend/dist, frontend/node_modules
go build ./...          # compile-check Wails variant
go build -tags serveronly ./...  # compile-check server variant
```

## Maintenance

```sh
task fmt            # format all Go source files (golangci-lint fmt — gci import groups + gofmt -s)
task lint           # all linters: golangci-lint (both build tags), ESLint, Stylelint, HTMLHint, yamllint, Spectral, taplo (TOML), sqlfluff (SQL), Biome (JSON)
task lint-yaml      # yamllint only
task lint-openapi   # Spectral only (api/openapi.yaml)
task tools-install  # the npm CLIs pinned in tools/package.json into tools/node_modules
task test           # Go unit tests (-race) + Vitest frontend tests (parser golden-file tests skip unless RECALL_FIXTURE_DIR is set)
task cover          # Go + frontend coverage reports (umbrella; both gate on thresholds)
task cover-go       # Go coverage; fails when total < GO_COVERAGE_MIN (default in Taskfile.yml vars)
task cover-frontend # JS/TS coverage; fails when below the thresholds in vitest.config.ts
task typecheck      # TS 7.1 + the Vue content mapper (frontend/typecheck/) — covers .ts files and <script lang="ts"> Vue SFCs; allowJs: false enforces no JS
task gen-types      # regenerate frontend/src/client from api/openapi.yaml (run after every spec edit)
task update-deps    # update Go modules (go get -u + mod tidy) and npm packages
task trivy          # vulnerability scan — fails on HIGH/CRITICAL findings
task dead-code      # whole-program dead Go code (serveronly) + unused TS exports (knip)
task dead-code-go   # Go only: deadcode -tags serveronly ./...
task dead-code-ts   # TypeScript only: knip (unused exports, files, deps)
task cloc           # line counts: tracked repo, production Go + TypeScript, test-to-production ratios
task icon           # resync build/appicon.png from assets/icon.png (macOS only; run after updating the icon)
```

**Running `npx vitest` / `npm run *` directly?** Do it from `frontend/`, not the repo root — Vite resolves `vitest.config.ts` from cwd, so running from elsewhere fails with a misleading "Install @vitejs/plugin-vue to handle .vue files" even though the plugin IS installed. Use `cd frontend && …` or `npm --prefix frontend run …`. The `task` targets above handle cwd automatically.

`trivy` is pinned in `mise.toml`, so `mise install` provides it.

### Test stability

Zero tolerance for flaky tests. Three rules enforce this:

1. **No retries.** `frontend/playwright.config.ts` sets `retries: 0` everywhere — CI and local — so a flake fails the build immediately. If a test is racy or carries a brittle assertion, fix the test (tighten the wait, scope the locator, widen a pixel tolerance with a documented reason). Retries are not a workaround.
2. **No flake-suppression skips.** Every `t.Skip` in `pkg/` must appear in `scripts/ci/test-skips-allow.txt` with a one-line "why" comment. `scripts/ci/check-test-skips.sh` (run by both lefthook `pre-push.test-skips` and CI) diffs the live grep against the allow-list and fails on drift. The allow-list is for documented environment gates (OS-conditional probe tests, `-short`-mode tesseract integration) — not for hiding races. No frontend test should use `.skip()` / `.only()` / `.fixme()`.
3. **Playwright smoke subset on demand.** `task verify` (and `scripts/ci/check-playwright-smoke.sh` directly) rebuilds `frontend/dist` + the serveronly binary, then runs a `--grep`-filtered Playwright subset against the same harness as `task test-e2e`. The full suite gates in CI on every push.
The scan covers Go module dependencies and npm packages.

Project environment variables (`RECALL_DATA_DIR` + the tool-version pins) live in `mise.toml`'s `[env]` table and load automatically once mise is activated (`eval "$(mise activate zsh)"`). To set an additional override, add it to `[env]` in `mise.toml` (or export it in your shell). This replaces the old direnv/`.envrc` flow.

### Tool pins and the mise lockfile

Every `[tools]` entry in `mise.toml` is an exact release, and the committed `mise.lock` records each tool's download URL and checksum for linux-x64, linux-arm64, macos-arm64 and macos-x64 (Go-module and pipx tools are recorded by version only). CI installs mise through `.github/actions/setup-mise`, which pins the mise version and the SHA-256 of its binary, and runs `mise install --locked`: a tool missing from the lock, or without a URL for the runner's platform, fails the job instead of being resolved on the spot.

- **Bump the tools:** `task update-mise` runs `mise upgrade --bump --local`, which `minimum_release_age = "7d"` limits to releases at least a week old, then `mise lock`. It leaves out the pins that move only as their own change: `go` (with `go.mod`), golangci-lint (with the sweep its new checks need), gobco (a coverage re-baseline) and the wails3 CLI (in lockstep with `go.mod` and `@wailsio/runtime`). Sync `.node-version` with `[tools] node` and any matching `[env]` version string, run `task check-deps`, and commit `mise.toml` and `mise.lock` together.
- **taplo's checksums:** taplo publishes none, so `mise lock` records only its URLs, and the four `checksum` lines in `mise.lock` were hashed from the release assets by hand. `mise lock` keeps them, but a taplo bump writes URL-only entries, and `task update-mise` fails until each has its SHA-256 again.
- **Add or change one tool:** edit `mise.toml`, then run `mise install` (`lockfile = true` keeps `mise.lock` current) or `mise lock`.
- **Bump mise itself:** the version lives in four places that move in one commit: `version` and `sha256` in `.github/actions/setup-mise/action.yml` (the `./mise-vX.Y.Z-linux-x64` line of that release's `SHASUMS256.txt`), `MISE_VERSION` and the linux-x64 and linux-arm64 hashes in `scripts/install-mise.sh`, `min_version` in `mise.toml`, and `mise.lock`, regenerated with that exact mise binary. mise 2026.9.3 through 2026.9.6 read only lockfile version 1, while newer releases write version 2 for a new lockfile, so download the pinned release for your platform, check its SHA-256 against `SHASUMS256.txt`, and run `mise lock` with it rather than with a newer local mise.
- `mise.local.lock` (written by `mise lock --local` for a personal `mise.local.toml`) is gitignored.
- **The gate:** `task check-tool-pins` (also in `task lint` and CI's `lint` job) fails when any of this drifts: a `[tools]` or `[env]` `*_VERSION` value that is not an exact release, a `mise.lock` that disagrees with `mise.toml` or has uncommitted changes, `.node-version` off `[tools] node`, a `go install` literal off its pin, `jdx/mise-action` called outside `setup-mise`, the mise version or hash differing between the four places above, `@latest` or an on-demand package fetch (`npx <pkg>@<version>`, `npx --yes`, `pnpm dlx`, `uvx`, …) in a workflow, Taskfile, hook or script, or a range in `tools/package.json`. Each failure names the file and line.

### npm supply-chain cooldown

`frontend/.npmrc` and `tools/.npmrc` set `min-release-age=7` so every `npm install` into `frontend/` or `tools/` rejects npm package versions younger than seven days. This catches the typical hijacked-publish → npm-unpublish window — Shai-Hulud, the 2025 worm wave, and the recent compromises of `@ctrl/tinycolor` et al. were all detected and pulled inside 72 h. Dependabot honors `.npmrc` when it builds the updated tree, so a malicious publish that lands during its weekly window won't generate a PR until the cooldown elapses (by which point npm has usually pulled it).

Requires npm ≥ 11.0; CI (`actions/setup-node` with Node 26) ships npm 11 already. `npm ci` is unaffected — it installs exact versions from the lockfile without re-resolving — so checkouts and CI builds remain reproducible.

**Emergency CVE override** (when a same-day patch needs to land before the cooldown elapses):

```sh
npm --prefix frontend install <pkg> --min-release-age=0
npm --prefix tools install <pkg> --min-release-age=0   # the lint and docs CLIs
```

Bypasses the cooldown for that one invocation only. Commit the lockfile change with a `fix:` or `chore(security):` prefix and call out the override in the commit body so future readers understand why a fresh version landed inside the window.

### Git hooks (lefthook)

[Lefthook](https://github.com/evilmartians/lefthook) is configured in `lefthook.yml` with three hook stages. Hooks run in parallel and auto-fix where possible.

**One-time install:**

```sh
mise install            # installs lefthook itself (pinned in mise.toml)
lefthook install        # wires the hooks into .git/hooks/{pre-commit,pre-push,commit-msg}
```

**`pre-commit`** — runs on every `git commit` against **staged files only**. Fast feedback loop; CI re-runs the full lint pass against the whole tree regardless.

| Hook | Glob | Tool(s) it invokes |
|---|---|---|
| `golangci-lint-fmt` | `*.go`                          | `golangci-lint fmt` (gci import groups + `gofmt -s` — from `mise install`) |
| `golangci-lint`     | `*.go`                          | `golangci-lint run --fix` (linters — from `mise install`) |
| `eslint`            | `frontend/src/**/*.{ts,vue}`    | `eslint` + `typescript-eslint` (auto-installed by `cd frontend && npm ci`) |
| `stylelint`         | `frontend/src/**/*.{css,vue}`   | `stylelint`          (auto-installed by `cd frontend && npm ci`) |
| `spectral`          | `api/openapi.yaml`              | `spectral lint --fail-severity=warn`, what `task lint-openapi` runs (from `task tools-install`; the hook fails with a pointer to it rather than installing) |
| `gen-types`         | `api/openapi.yaml`              | `task gen-types` — regenerates `frontend/src/client` and auto-stages it so the generated client is never out of sync with the spec. |
| `yamllint`          | `*.{yml,yaml}` (excl. openapi)  | `yamllint`           (from `mise install`) |
| `zizmor`            | `.github/workflows/*`, `.github/actions/*/action.*`, `.github/dependabot.yml`, `.github/zizmor.yml` | `zizmor --offline` — workflow + composite-action security audit (from `mise install`; CI's `lint` job runs it online) |
| `taplo`             | `*.toml`                        | `taplo fmt` — formats + re-stages (from `mise install`) |
| `sqlfluff`          | `*.sql`                         | `sqlfluff lint` (dialect sqlite — from `mise install`) |
| `biome-json`        | `*.json`                        | `biome check --write` — formats/lints + re-stages (from `task tools-install`; the hook fails with a pointer to it rather than installing) |
| `gitleaks`          | *(all staged files)*            | `gitleaks git --staged` — blocks a commit that adds a secret (config `.gitleaks.toml`; from `mise install`). `task secrets` and CI's `secrets` job scan every commit reachable from HEAD. |

**`pre-push`** — runs on `git push`: the **fast core only** (~25s) — the checks most likely to turn a push into a red CI round-trip. Everything heavier still gates in CI and is bundled into **`task verify`** when you want the full battery locally before pushing.

| Hook | Glob | Tool(s) it invokes |
|---|---|---|
| `unit-go`        | `*.go`, `go.mod`, `go.sum`      | `go test -race -short ./...` — the same set CI's `test-unit` job runs |
| `unit-frontend`  | `frontend/**`                   | `npx vitest run` (no coverage instrumentation — the coverage *gate* runs in CI + `task verify`) |
| `gen-types-drift`| `api/openapi.yaml`, `src/client/**` | regenerates the client and fails if the committed output drifts from the spec |
| `test-skips`     | `pkg/**/*_test.go`              | `scripts/ci/check-test-skips.sh` — every `t.Skip` must be on the allow-list |
| `actionlint`     | `.github/workflows/*`           | `actionlint` + the SHA-pin policy check |

Moved to CI-only (and `task verify`): the coverage gate, bundle-size budget, Playwright smoke subset, schemathesis API-drift fuzz, complexity report, Go deadcode, and the whole-project golangci/ESLint/type-check sweeps. Semgrep and knip are NOT in that list — both are in `task lint`: semgrep always was, and knip joined it in 2026-08 because it needs 1.7s and no build, so there was never a reason for it to share a bucket with the two gates that genuinely require one. **Ratchet policy** (unchanged): every release is a chance to bump `GO_COVERAGE_MIN` upward by `floor(current) - 2` to lock in new coverage — the gate now lives in CI's coverage jobs + `task verify`.

If a tool isn't installed, the corresponding hook fails — install it (or skip the hook for one push/commit, see below).

**`commit-msg`** — runs on every `git commit`. Validates the subject line format (no file glob — always runs). The rule lives in `scripts/ci/check-commit-subjects.sh`, and CI's `commit-lint` job runs the same script over every non-merge commit a pull request adds, so a subject that skipped the hook, or was written in GitHub's web UI (Copilot Autofix, "Apply suggestions from code review", the Revert button), cannot merge until it is reworded:

Subject must match `<type>(<scope>)?(!)?: <description>`. Allowed types:

```text
feat fix chore docs refactor test perf build ci revert style
```

Example valid messages (single scope only — `feat(parser,app):` is rejected by the commit-msg hook; split the change into two commits, or pick the primary scope):

```text
feat(parser): add Suravasa map alias
fix: rename brand-grey CSS var to brand-gray
feat!: bump min Go to 1.27
chore(deps): bump trivy-action to v0.36.0
```

The format isn't cosmetic — `release-please` (next section) reads it to compute version bumps and regenerate `CHANGELOG.md`.

**Body style — follow the [Linux kernel commit guidelines](https://www.kernel.org/doc/html/latest/process/submitting-patches.html#describe-your-changes).** The Conventional Commits prefix lives on top of those rules; they govern everything after the subject. Quick checklist:

- **Subject** ≤ 72 chars (≤ 50 preferred), imperative mood ("add" / "fix" / "rename", not "added" / "adds"), no trailing period.
- **Blank line** between subject and body.
- **Wrap body at 72 chars.** No exceptions for prose; URLs and code snippets may exceed but should sit on their own lines.
- **Explain *why*, not *what*.** The diff already shows what; the body's job is the motivation, the alternatives considered, and the user-visible consequence.
- **Imperative mood in the body too**, where it reads naturally.
- **Reference issues, regressions, and prior commits with kernel-style trailers** (one per line, at the bottom of the body, no trailing blank line before the sign-off):
  - `Fixes: <12-char-sha> ("<subject of the buggy commit>")` when fixing a regression
  - `Reported-by: Name <email>` when crediting a bug reporter
  - `Reviewed-by:`, `Tested-by:`, `Suggested-by:`, `Acked-by:` as appropriate
  - `Co-Authored-By: Name <email>` for shared work
  - `Closes #N` / `Refs #N` for GitHub issue references
- **`Signed-off-by:` (DCO)** is encouraged via `git commit -s`. Confirms you have the right to submit the change under the project license.

Example combining the layers:

```text
fix(parser): handle italic-font OCR letter→digit confusion on PERSONAL

The OW italic stat font renders "0" close enough to "O" that Tesseract
returns "5O" instead of "50" for the WEAPON ACCURACY card on Lucio.
parsePersonalStatCell already coerces O/Q/I/l/L → digits but ran the
substitution after the value-extraction regex, so the misread digit
was lost. Move the digitize() call upstream of the regex.

Fixes: a511b6b1d1df ("fix hero percentage when only 1 hero is played")
Reported-by: Jacob Delgado <jacob.delgado@gmail.com>
Signed-off-by: Jacob Delgado <jacob.delgado@gmail.com>
```

Atomicity matters: each commit should describe **one** logical change. If the subject needs an "and" to be accurate, split the commit. A bug fix doesn't need surrounding refactors; a feature doesn't need stylistic cleanups bundled in.

**Bypasses** (use sparingly):

```sh
LEFTHOOK=0 git commit -m "wip"                              # skip all pre-commit hooks
LEFTHOOK_EXCLUDE=conventional git commit -m "fixup"         # skip just commit-msg
LEFTHOOK_EXCLUDE='conventional,golangci-lint' git commit …  # skip multiple
LEFTHOOK_EXCLUDE='deadcode,knip' git push                   # skip pre-push dead-code scan
LEFTHOOK_EXCLUDE=coverage git push                          # skip pre-push coverage gate
```

Hooks bypassed locally will still fail in CI on push — bypass is for in-flight WIP commits, not a way around the rules.

### Preparing frontend/dist in CI jobs

`assets.go` has `//go:embed all:frontend/dist`, so any CI job that loads the root Go package — `go build`, `go list`, `gosec`, `deadcode`, schemathesis's server build, etc. — needs `frontend/dist/` to exist. The `.github/actions/prepare-frontend-dist` composite action handles both shapes:

```yaml
- name: Prepare frontend/dist (real Vite build)
  uses: ./.github/actions/prepare-frontend-dist
  with:
    real-assets: "true"      # ~30s; needed for e2e, coverage, bundle-size
```

```yaml
- name: Prepare frontend/dist (stub for //go:embed)
  uses: ./.github/actions/prepare-frontend-dist
  with:
    real-assets: "false"     # cheap stub; for gosec, deadcode, CodeQL Go
```

Don't open-code `mkdir -p frontend/dist && touch frontend/dist/index.html` or `cd frontend && npm ci && npm run build` in new workflow steps — call the composite. It SHA-pins its own `setup-node` dependency and is covered by `scripts/ci/check-action-pins.sh`.

### Pinning GitHub Actions

Every third-party action referenced from `.github/workflows/` is pinned by **40-character commit SHA** with a trailing `# vX.Y.Z` version comment. Tag-pinned refs (e.g. `actions/checkout@v4`) are rejected by `scripts/ci/check-action-pins.sh`, which runs in the `lint` job + the lefthook `actionlint` pre-push hook + `task lint-actions`.

Format:

```yaml
- uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1  # v7.0.1
```

The SHA is the source of truth; the comment is for humans. **Two spaces before the `#`** to keep yamllint happy. Name the **exact** release tag the SHA resolves to (`# v7.0.1`, never `# v7`): a major tag moves on every upstream release, so a major-only comment soon names a different commit than the pin.

**Why:** a tag can be silently re-pointed to a malicious commit by a compromised maintainer account or stolen token. Pinning by SHA freezes the exact code that runs. This has happened in the wild — see `tj-actions/changed-files` (March 2025).

**Adding a new action:** resolve the tag to a SHA with `gh api repos/<owner>/<repo>/commits/<tag> --jq .sha`, then paste into `uses:` with the `# vX.Y.Z` comment. The CI guard fails the build if you forget.

**Bumping an action:** Dependabot (configured in `.github/dependabot.yml`) understands the SHA + version-comment format and updates both fields on its weekly run. Most bumps will arrive as a Dependabot PR.

**Composite-action bumps are merged by hand.** The actions under `.github/actions/` set up the release toolchain (`setup-mise` wraps `jdx/mise-action`, and `wails-build-env` runs it for the release build), so Dependabot proposes their bumps from a separate update entry, in `actions-composite` / `actions-composite-major` PRs labeled `release-toolchain`. Never auto-merge one: read the upstream release notes and diff, check the CI run, then merge it yourself. Everything else arrives together: minor and patch bumps for Go, both npm trees and the workflow pins under `.github/workflows/` ride one weekly `weekly-deps` PR. Majors stay out of that PR and arrive in their own `*-major` PR per ecosystem, from a majors-only twin entry (Dependabot ignores per-entry groups inside the combined group, so the twin is how they get split out).

**First-party composite actions** (`./.github/actions/foo`) are exempt — they live in the same repo as the workflow.

**Allowed third-party actions:** zizmor's `forbidden-uses` audit (config in `.github/zizmor.yml`) fails any `uses:` whose owner or repository is not on its allow list, which mirrors the repository's Settings → Actions → General allowed-actions list. A new third-party action needs an entry in `.github/zizmor.yml` in the same PR, and the maintainer adds `owner/repo@*` to that repository setting before it merges.

### Tagging and releasing

Moved to its own doc — see [RELEASES.md](RELEASES.md). It covers:

- the release-please → `v*` tag → `release.yml` flow (with a `mermaid` diagram and a stable-vs-prerelease comparison table),
- approving the `release` deployment that signs every release, and what to check first,
- the update signing key: custody, rotation, loss, and the first signed release,
- `task release-fire TAG=…` for the rare case where `release.yml` doesn't auto-fire,
- one-time repo setup (workflow permissions, the `release` environment and its secret),
- recovery procedures (emergency manual tag, skipping/pausing release-please).

The 30-second version for prereleases:

```sh
# 1. Add a "Release-As: 0.0.13-beta.0" footer to a commit that changes a file,
#    and merge its PR (Rebase and merge drops an empty commit).
# 2. Merge the Release PR release-please opens.
# 3. Actions -> the Release run -> Review deployments -> release -> Approve and deploy.
# 4. Publish the draft prerelease it creates.
# Only if no Release run appeared after step 2:
task release-fire TAG=v0.0.13-beta.0
```

## Test-only APIs

A handful of symbols across `pkg/` exist **only** for the test suite —
they're exported because the test files live in sibling packages, but
no production code calls them and the surface is **not stable**. If
you're writing new tests, you can call them; if you're writing new
production code, treat them as if they didn't exist.

| Symbol | Why it exists |
|---|---|
| `app.NewWithStore(s db.Store) *App` | `app.New()` wires the real SQLite store; tests want a fake. `NewWithStore` swaps in any `db.Store` implementation. Production always uses `New()`. |
| `parser.ToGolden(r *MatchResult) any` | Maps the parser's untyped `MatchResult` onto the per-type golden-file shapes (`SummaryGolden` etc.) so `integration_test.go`'s diff assertions only see the fields the matching parser actually populates. Not called outside the test corpus. |
| `pkg/db/dbtest/Fake` | In-memory `db.Store` for handler + app-level tests. Implements every method on the `Store` interface but never touches SQLite. Used by `pkg/cmd/server_*_test.go` and `pkg/app/screenshot_handler_test.go`. |
| `pkg/app/fixtures.go::GenerateMatchFixture` | Builds synthetic `MatchRecord` rows for e2e route mocks. Production parses real screenshots; the fixture path keeps tests deterministic. |

**Rules of the road.** Adding a new test-only symbol is fine; document
it in this table. Renaming or removing one of these is also fine — no
deprecation cycle, no SemVer cycle, no public API contract. If you
catch a production import of any of these symbols outside the test
files, that's a bug — refactor it out before merging.

## Bug-report bundles

Users send in a `.zip` from the **Export bundle…** affordance on the Matches view's bulk-action bar. The bundle packages the matches the user ticked plus (optionally) every hidden / unknown match into one archive suitable for triaging a regression you can't reproduce. Two maintainer workflows ship alongside it: a validator CLI and an in-app import.

### What's in a bundle

Three pieces at the ZIP root (schema in `pkg/app/export_bundle.go`):

- `manifest.json` — `recall-bundle/v1` envelope: provenance (`exported_at`, `recall_version`), `match_count`, `screenshot_count`, the include-toggle state, and the screenshot ↔ `match_key` map for sanity-checking after extract.
- `data.json` — the same `recall-export/v1` shape `GET /api/v1/exports` already produces, restricted to the included matches. **Deliberately omits `screenshots_dirs`** — that map carries the user's absolute filesystem path and would leak PII on every bug report. Restored rows land with `ScreenshotsDirID = 0` (use configured dir).
- `screenshots/<filename>` — the source-file bytes for every included match. Missing-on-disk files are silently skipped at export time (the row still ships in `data.json` so a re-parse can fill the gap).

### Validating a bundle (`recall-bug-finder`)

First move when a bundle lands in your inbox. The CLI cross-validates the three pieces above and reports any drift between them.

```sh
task bug-finder
build/bin/recall-bug-finder path/to/user-bundle.zip
```

A consistent bundle prints `✓ … internally consistent` and exits 0. A bundle with discrepancies prints one `[kind] message` line per issue and exits 1; bad CLI input (missing arg, unreadable file, malformed ZIP) exits 2.

The issue kinds are stable string constants in `pkg/app/bundle_validate.go` so a scripted wrapper can grep on them without re-parsing the message. The 11 kinds today: `missing_manifest`, `missing_data`, `wrong_manifest_schema`, `wrong_data_schema`, `match_count_mismatch`, `screenshot_count_mismatch`, `manifest_missing_screenshot_file`, `orphan_screenshot_file`, `manifest_key_not_in_data`, `data_file_not_in_manifest`, `screenshots_dirs_leak`.

The tool is maintainer-only — it's not in `task build-all`, not published to GitHub releases, and not surfaced from the UI. Built locally on demand. The validator logic lives in `pkg/app/bundle_validate.go`; the CLI in `cmd/bug-finder/main.go` is a thin shell over it.

### Importing a bundle into the running app

Once the validator is happy, load the bundle into a running Recall instance to inspect the user's matches in the real UI:

1. Boot the app — `task dev` (Wails) or the server binary + a browser.
2. **Settings → Backup & Restore → Import Backup → Choose File…** and pick the bundle `.zip`. `ImportData` (`pkg/app/export.go`) sniffs the magic bytes — bundles look like a ZIP, the ZIP branch resolves `data.json` against the `recall-export/v1` schema, and every row lands in your local SQLite under the active profile.

**Caveat — the `screenshots/` folder is not auto-extracted.** The import flow only reads `data.json`; the bundled screenshot bytes stay in the ZIP. To make the lightbox + per-row previews work for the imported matches, manually copy the bundle's `screenshots/*` files into your configured screenshots folder (Settings → Folders → Screenshots folder, or `<profile>/settings.json::screenshots_dir`). That works because every row imported from a bundle carries `ScreenshotsDirID = 0`, and `pkg/app/screenshot_handler.go` falls back to `a.settings.ScreenshotsDir` whenever the dir-id is 0.

Use a throwaway profile (masthead chip → **+ New profile**) for triage so the user's matches don't pollute your real history; switch back to your normal profile when done.

## API specification

The HTTP REST + SSE surface exposed by the server binary (and the Wails app's `--server` mode) is hand-documented in [`api/openapi.yaml`](api/openapi.yaml) — OpenAPI 3.1.0.

Treat the spec as the published contract:

- When you **add or remove a route** in `pkg/cmd/server.go`, mirror the change in the spec.
- When you **change a response shape** in `pkg/app/app.go` or `pkg/parser/parser.go`, update the relevant `components.schemas.*` entry.
- When you **add a field to an existing Go struct** (not a new method), the update is a 2-step follow-up: (1) update the struct + OpenAPI schema, (2) `task gen-types` to refresh the generated client under `frontend/src/client/`. `frontend/bindings/` is a gitignored build artifact regenerated by `wails3 generate bindings` that nothing imports; `api.ts` consumes the generated SDK's types over the single fetch transport, so there's no second file to keep in sync.

```sh
task swagger        # serve the spec via Swagger UI in a container (default :8080)
task lint-openapi   # lint the spec with Spectral (spectral:oas + .spectral.yaml)
```

`task lint-openapi` runs Spectral with `--fail-severity=warn`. The `spectral:oas` ruleset emits most useful issues (missing descriptions, inconsistent naming, undocumented responses) as warnings rather than errors, so promoting warnings to CI-blocking is deliberate. Override individual rule severities in `.spectral.yaml` if a rule turns out to be too strict.

`task swagger` honors the `DOCKER` env var (`DOCKER=podman task swagger` works). Override the port with `SWAGGER_PORT=9090 task swagger`.

The spec also feeds the frontend's typed API client (`frontend/src/api.ts`). After editing `api/openapi.yaml`:

```sh
task gen-types     # regenerate frontend/src/client
task typecheck     # confirm api.ts still type-checks against the new shape
```

CI runs both and additionally fails if `frontend/src/client` is out of sync with the spec — so commit the regenerated client alongside any spec change.
