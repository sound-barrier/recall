# Recall

[![CI](https://github.com/sound-barrier/recall/actions/workflows/ci.yml/badge.svg)](https://github.com/sound-barrier/recall/actions/workflows/ci.yml)
[![E2E](https://github.com/sound-barrier/recall/actions/workflows/e2e.yml/badge.svg)](https://github.com/sound-barrier/recall/actions/workflows/e2e.yml)
[![Golden corpus](https://github.com/sound-barrier/recall/actions/workflows/golden-corpus.yml/badge.svg)](https://github.com/sound-barrier/recall/actions/workflows/golden-corpus.yml)
[![Release](https://github.com/sound-barrier/recall/actions/workflows/release.yml/badge.svg)](https://github.com/sound-barrier/recall/actions/workflows/release.yml)
[![Pages](https://github.com/sound-barrier/recall/actions/workflows/pages.yml/badge.svg)](https://github.com/sound-barrier/recall/actions/workflows/pages.yml)
[![CodeQL](https://github.com/sound-barrier/recall/actions/workflows/codeql.yml/badge.svg)](https://github.com/sound-barrier/recall/actions/workflows/codeql.yml)
[![Scorecard](https://github.com/sound-barrier/recall/actions/workflows/scorecard.yml/badge.svg)](https://github.com/sound-barrier/recall/actions/workflows/scorecard.yml)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/sound-barrier/recall/badge)](https://scorecard.dev/viewer/?uri=github.com/sound-barrier/recall)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/14677/badge)](https://www.bestpractices.dev/projects/14677)
[![Latest release](https://img.shields.io/github/v/release/sound-barrier/recall)](https://github.com/sound-barrier/recall/releases/latest)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue](https://img.shields.io/badge/vue-3-4FC08D?logo=vuedotjs&logoColor=white)](https://vuejs.org/)
[![Docs](https://img.shields.io/badge/docs-sound--barrier.github.io%2Frecall-7B36ED?logo=gitbook&logoColor=white)](https://sound-barrier.github.io/recall/)
[![API](https://img.shields.io/badge/API-Swagger%20UI-85EA2D?logo=swagger&logoColor=black)](https://sound-barrier.github.io/recall/api/)
[![Conventional Commits](https://img.shields.io/badge/commits-Conventional-fe5196?logo=conventionalcommits&logoColor=white)](https://www.conventionalcommits.org/en/v1.0.0/)
[![Code of Conduct](https://img.shields.io/badge/code%20of%20conduct-defined-purple)](CODE_OF_CONDUCT.md)
[![Security policy](https://img.shields.io/badge/security-policy-critical)](SECURITY.md)
[![Backlog](https://img.shields.io/badge/backlog-public-orange)](TECHNICAL_DEBT.md)

**Recall** turns your Overwatch match history into a clear picture of how you're
actually playing — on your own machine, with no account and nothing uploaded.
Point it at the folder where your post-match screenshots land and it reads each
game (result, map, heroes, eliminations/deaths, rank, SR) into a private,
searchable history. Don't want to screenshot every game? Type a match in by hand.
Then explore your win rate, SR trend, hero pool, and exactly what you're strong
and weak at — by hero, map, role, time of day, however you want to slice it.

Curious how it works under the hood? See
**[ARCHITECTURE.md](ARCHITECTURE.md)**.

## What it looks like

<table>
<tr>
<th align="left">Matches view</th>
<th align="left">Match detail panel</th>
</tr>
<tr>
<td valign="top" width="50%">
<a href="docs/screenshots/matches-view.png"><img src="docs/screenshots/matches-view.png" alt="Recall Matches tab — dossier headline with W/L/D + top maps/heroes, Campaign Log heatmap, and the compact leaf-row list below" width="100%"></a>
<sub>The Matches tab is a *set workspace*: a customizable dossier at the top (W/L/D, win rate, top maps/heroes, active-clause chips — drag to reorder, remove, or re-add any KPI/breakdown widget), the full-width Campaign Log heatmap + Geography (Map × Role) band below it, and the compact leaf-row list at the bottom. The left-side **Filter matches** panel consolidates every filter dimension into one place.</sub>
</td>
<td valign="top" width="50%">
<a href="docs/screenshots/match-detail-panel.png"><img src="docs/screenshots/match-detail-panel.png" alt="Recall right-side detail panel — Match Journal annotation, Match Stats grid, Heroes Played, source screenshots" width="100%"></a>
<sub>Click a row (or press <code>e</code>) to slide in the per-match dossier: leaver + thrower choosers, Match Stats grid, Rank Update card, Match Journal (notes / replay code / group / tags), Heroes Played, and the source screenshots. <code>←/→</code> paginate; <code>Esc</code> closes.</sub>
</td>
</tr>
</table>

📚 **Full documentation:** [sound-barrier.github.io/recall](https://sound-barrier.github.io/recall/) — the Windows install guide and the [API reference](https://sound-barrier.github.io/recall/api/). Auto-deployed from `main` on every doc change.

## Table of Contents

**Getting started**

- [Quick start](#quick-start)
- [Installation](#installation)
  - [Verifying downloads](#verifying-downloads)
  - [Windows install guide](docs/install-windows.md)
- [Capturing matches](#capturing-matches)
- [Troubleshooting](#troubleshooting)

**Project**

- [Architecture](ARCHITECTURE.md) — how the pipeline works under the hood (OCR → SQLite → UI)
- [Technical debt](TECHNICAL_DEBT.md) — the outstanding-work ledger: what is owed, accepted, and out of scope (feature ideas live in [FEATURES.md](FEATURES.md))
- [Contributing](#contributing)
- [License](#license)

## Quick start

The desktop app is the simplest way to use Recall. Five steps from zero to your first match record:

1. **Install Recall** — grab `recall-{version}-windows-amd64-installer.exe` from [GitHub Releases](https://github.com/sound-barrier/recall/releases) and run it. Full step-by-step in the [Windows install guide](docs/install-windows.md).
2. **Install Tesseract OCR 5.x** — Recall uses it to read your screenshots. Download the **5.x** installer from [UB-Mannheim](https://github.com/UB-Mannheim/tesseract/wiki) and run it with the default options. Older 3.x / 4.x builds are detected and flagged with a warning — parsing may misread.
3. **Launch Recall and pick a screenshots folder.** The first-run Settings screen surfaces a four-card picker for the canonical Windows capture sources — **Nvidia Overlay**, **OW PrntScn default**, **Win Snip tool**, and **Steam install** — each with a status dot showing whether the path exists on your machine. One click on a found card sets it as the watched folder. A "Pick a different folder…" tile under the grid covers everything else.
4. **Capture screenshots in Overwatch** with your screenshot key after each match — see [Capturing matches](#capturing-matches) for which post-match tabs to screenshot. Recall recognizes Nvidia Overlay, OW's default PrntScn, Windows Snip, and Steam in-game F12 filename shapes automatically (full list of supported formats below step 5).
5. **Click *Parse → Run Parse*** to scan the folder, or flip on *Parse → Watch Folder* to auto-parse as new screenshots land. Parsed matches appear under the **Matches** tab.

Recall recognizes four capture-tool filename shapes automatically: **Nvidia Overlay** (`Overwatch 2 Screenshot YYYY.MM.DD - HH.MM.SS.ff.png`), **OW's default PrntScn** (`ScreenShot_YY-MM-DD_HH-MM-SS-fff.jpg`), **Windows Snip** (`Screenshot YYYY-MM-DD HHMMSS.png`), and **Steam's in-game F12** (`YYYYMMDDHHMMSS_N.jpg`).

**About Recall** (the ⋮ menu) compares your installed Recall against the latest release on GitHub, installs a newer release in place once it has checked the release's signature, AND surfaces any new heroes / maps / capture-tool grammars added since your build shipped — apply them in-place without reinstalling. The app also shows a quiet "you haven't checked in a while" banner roughly every 90 days so a stale install gets nudged. See [Updates & game data](docs/settings-reference.md#updates--game-data) for the full flow.

That's all most users need. (Trends over time — SR, win-rate, per-match stats — now live right in the Matches tab.)

## Installation

Pre-built binaries for every tagged release are on the [GitHub Releases](https://github.com/sound-barrier/recall/releases) page. Recall is a Windows 10/11 (x64) desktop app.

| Platform | Desktop app |
|---|---|
| **Windows** | `recall-{version}-windows-amd64-installer.exe` |

For setup details (SmartScreen bypass, Tesseract install, data paths), see the [Windows install guide](docs/install-windows.md).

### Verifying downloads

Every release binary ships with a `.sha256` checksum file. On Windows, PowerShell:

```powershell
(Get-FileHash recall-{version}-windows-amd64-installer.exe).Hash -eq `
  (Get-Content recall-{version}-windows-amd64-installer.exe.sha256).Split()[0].ToUpper()
```

`True` means the file is intact; `False` means re-download.

A checksum proves only that the file arrived intact, not who made it.
For that, the release files carry a [SLSA provenance](https://slsa.dev/)
attestation from GitHub's Sigstore integration, and from the first
signed release on, the installer and the updater exe each also carry a
`.sig` signature from Recall's release key (the same signature the
in-app updater checks). Verify the attestation with the
[GitHub CLI](https://cli.github.com/) 2.68.0 or newer:

```powershell
gh attestation verify recall-{version}-windows-amd64-installer.exe `
  --repo sound-barrier/recall `
  --signer-workflow sound-barrier/recall/.github/workflows/release.yml `
  --source-ref refs/tags/v{version}
```

The [Windows install guide](docs/install-windows.md#verifying-your-download)
walks through all three checks, including the OpenSSL signature check.

Every release also includes `recall-{version}-sbom.spdx.json` — a
software bill of materials listing every dependency. From the first
signed release on, it also includes `recall-{version}.intoto.jsonl`,
the attestation bundle for verifying without signing in to GitHub.

## Capturing matches

Recall reads four kinds of post-match screenshots from Overwatch. Three are required for a complete match record; the fourth is optional but recommended for competitive play.

| Screenshot | Required? | What it provides |
|---|---|---|
| **SUMMARY** | ✅ Required | Match result (victory/defeat/draw), final score, map, mode, date, game length, and the list of heroes played with playtime percentages. |
| **TEAMS** (scoreboard) | ✅ Required | Eliminations, assists, deaths, damage, healing, mitigation. The in-game scoreboard (Tab key, mid-match) works as a fallback for the post-match tab. |
| **PERSONAL** | ✅ Required (one per hero played) | Per-hero detailed stats: weapon accuracy, ult charges, role-specific cards. If you played multiple heroes in a single match, take one PERSONAL screenshot for each. |
| **RANK** | ⭕ Optional (competitive only) | SR value, rank tier, rank change. Only appears after competitive matches. If it's missing but the SR change is captured, Recall infers the win/loss from the SR delta. |

Overwatch's own screenshot key is **Print Screen** by default (rebindable under *Options → Controls*); Steam's overlay uses **F12**, and the Nvidia overlay and Snipping Tool have their own shortcuts. After a match ends, cycle through the post-match tabs and press your screenshot key on each. Recall stitches the screenshots into a single match record using the timestamps in their filenames — taking them within a couple of minutes of each other is enough.

**Mark each new match.** Press **Alt+F7** in game once you've captured a match's screens (or as the next match loads), or click **New match** in the header. Recall never puts screenshots from either side of a press in the same match, and while the folder watcher runs the header shows which screens the current match has so far. Rebind it in **Settings → Desktop**, and keep your screenshot tool on its own key. Got a second screen? Click **⧉** on the header strip to pop the checklist out into a small always-on-top window.

Overwatch saves screenshots to `Documents\Overwatch\ScreenShots\Overwatch\` on Windows by default — but the Settings first-run picker also supports **Nvidia Overlay** (`~\Videos\NVIDIA\Overwatch 2`), **Win Snip tool** (`~\Pictures\Screenshots`), and **Steam-installed OW** (`<SteamInstall>\userdata\<id>\760\remote\<OW-app-id>\screenshots`). Point Recall at whichever you use; the watcher (enabled under **Parse → Watch Folder**) auto-parses any new `.png` / `.jpg` that lands in it.

> **Capture quality matters.** For the most reliable parsing, prefer a **high-quality PNG** source and keep Overwatch's **default UI colors**:
>
> - **PNG over JPG.** PNG is lossless and parses most reliably. The **Nvidia overlay** and **Windows Snipping Tool** save PNG; the **Overwatch PrntScn default** and **Steam's F12** save JPG, whose compression blurs the small stat numbers and can misread them or land a record in the **Unknown** tab. If you can, capture with a PNG tool. (Recall's Steam filename pattern matches only Steam's `.jpg` captures.)
> - **Default colors only.** The parser is tuned to Overwatch's **stock color scheme** — it keys off specific colors (your scoreboard row's blue highlight, and the blue and red team rows it counts to tell the queue type). Non-default **colorblind palettes** recolor these and can break detection. Only the default colors are known to work.

**What if a screenshot type is missing?** Each match row has a *Data Coverage* strip in the detail panel (click any row to open) that flags which of the four screenshot types were captured. Required-but-missing types are highlighted with a warning chip; the optional RANK is shown greyed out when absent. Screenshots Recall couldn't match to a known map collect in the **Unknown** tab for triage — alongside any record whose hero or map text didn't match the canonical roster shipped with this release (see [Reference data gaps](docs/unknown-screenshots.md#reference-data-gaps) for what to do).

### Bulk-set play mode + queue type

The Matches list has per-row checkboxes (left column). Tick one or more rows and a sticky toolbar appears at the top of the list: **Select all (N)** / **Clear** / **Set play mode ▾** (Quickplay / Competitive / Clear) / **Set queue ▾** (Role Queue / Open Queue / Clear). Each menu pick fires a single bulk write across every selected row — fast even on hundreds of matches at once. Your annotations / hidden flags / reviews all key on `match_key`, so bulk-set never disturbs the user-curated metadata.

### Multiple accounts (profiles)

Got more than one Overwatch account? Each profile in Recall is a fully separate workspace — its own screenshots folder, settings, and SQLite database. The chip in the upper right of the masthead lists every profile, switches between them in one click, and supports inline create + rename so you can name them whatever you want (`SilentStorm`, `Jokester`, `Manny`). Switching profiles re-loads every data surface (dossier, heatmap, Archive) against that profile's history.

If you accidentally ingest a smurf game into the wrong profile, the Matches view's bulk-select supports a **Move to…** action that transfers the ticked matches (plus their annotations and hidden flags) into another profile in one shot. No manual SQL needed.

Each screenshot belongs to one profile: the first one that parses it. Profiles that share a screenshots folder skip each other's screenshots, so switching profiles never copies your history into the other account. Moving a match hands its screenshots to the profile it moved to; deleting the match, or dismissing a screenshot, lets another profile parse them again. If a profile ended up with screenshots that belong elsewhere, the Parse tab offers **Move them here…**, which moves those screenshots and their matches over. Switching away while screenshots are still unparsed asks first, because whichever profile parses them next gets them.

You can also scope a single launch to a specific profile via `--profile=<name>` on the app binary — useful for opening an alt account once without changing the persisted default. The full [data layout is documented under *How it works → Where things live on disk*](docs/how-it-works.md#where-things-live-on-disk).

### What each screenshot type looks like

Real examples from Recall's parser-regression fixture set. The same PNG files live under `testdata/` in this repo and are the inputs `TestParseScreenshot_GoldenFiles` runs against on every change. Click any image for the full-resolution source.

<table>
<tr>
<th align="left">SUMMARY</th>
<th align="left">TEAMS screen</th>
</tr>
<tr>
<td valign="top" width="50%">
<a href="testdata/Overwatch%202%20Screenshot%202026.05.24%20-%2022.36.31.03.png"><img src="testdata/Overwatch%202%20Screenshot%202026.05.24%20-%2022.36.31.03.png" alt="SUMMARY tab — Antarctic Peninsula, Juno, comp victory" width="100%"></a>
<sub>Antarctic Peninsula · comp victory 2-1. The map name + game type + heroes-played list + per-10-min averages all come from this tab.</sub>
</td>
<td valign="top" width="50%">
<a href="testdata/Overwatch%202%20Screenshot%202026.05.24%20-%2022.36.33.04.png"><img src="testdata/Overwatch%202%20Screenshot%202026.05.24%20-%2022.36.33.04.png" alt="Post-match TEAMS screen with both teams' stats" width="100%"></a>
<sub>Same match. Eliminations / assists / deaths / damage / healing / mitigation all come from the highlighted row + the right-hand stat panel.</sub>
</td>
</tr>
<tr>
<th align="left" colspan="2">PERSONAL (one per hero played)</th>
</tr>
<tr>
<td valign="top" width="50%">
<a href="testdata/Overwatch%202%20Screenshot%202026.05.24%20-%2022.36.34.50.png"><img src="testdata/Overwatch%202%20Screenshot%202026.05.24%20-%2022.36.34.50.png" alt="PERSONAL tab — Juno hero-specific stats" width="100%"></a>
<sub>Juno's PERSONAL tab. The 3×3 grid populates hero-specific stats (pulsar torpedoes damage, orbital ray healing, players saved, weapon accuracy).</sub>
</td>
<td valign="top" width="50%">
<a href="testdata/Overwatch%202%20Screenshot%202026.05.24%20-%2022.36.36.31.png"><img src="testdata/Overwatch%202%20Screenshot%202026.05.24%20-%2022.36.36.31.png" alt="PERSONAL tab — Mizuki hero-specific stats from a hero-swap match" width="100%"></a>
<sub>Mizuki's PERSONAL tab from the same match — the player swapped from Juno (67% played) to Mizuki (33% played). Recall captures one PERSONAL per hero and merges them into the same match record.</sub>
</td>
</tr>
<tr>
<th align="left" colspan="2">RANK (competitive progress)</th>
</tr>
<tr>
<td valign="top" width="50%">
<a href="testdata/Overwatch%202%20Screenshot%202026.05.10%20-%2021.30.19.95.png"><img src="testdata/Overwatch%202%20Screenshot%202026.05.10%20-%2021.30.19.95.png" alt="RANK screen — Platinum 5 competitive victory" width="100%"></a>
<sub>A win — Platinum 5, +21% rank progress, Lúcio SR 2697 (+45). Tier, level, progress %, modifiers (expected · victory), and per-hero SR all come from this screen.</sub>
</td>
<td valign="top" width="50%">
<a href="testdata/Overwatch%202%20Screenshot%202026.06.12%20-%2020.16.45.68.png"><img src="testdata/Overwatch%202%20Screenshot%202026.06.12%20-%2020.16.45.68.png" alt="RANK screen — Gold 1 loss with demotion protection" width="100%"></a>
<sub>A loss under <strong>demotion protection</strong> — Gold 1, -19% rank progress, Lúcio SR 2733. Recall reads the negative progress and the demotion shield.</sub>
</td>
</tr>
</table>

## Troubleshooting

First-run friction tends to land in one of a handful of spots. The deep-links go to the platform install guides where the exact commands live.

<details>
<summary><strong>Tesseract isn't found / parse fails immediately</strong></summary>

Recall shells out to Tesseract 5.x to read screenshot text. If the Engine row in **Settings → Engine** shows a red "Not found" chip, or the Parse button stays disabled with "Tesseract required":

1. Install Tesseract 5.x — see the [Windows install guide](docs/install-windows.md#4-install-tesseract-5x) (UB-Mannheim installer).
2. Click **Settings → Engine → Detect** — Recall walks the default install locations + `PATH` looking for a working 5.x binary.
3. If Detect comes up empty, click **Locate Tesseract…** and point Recall at the binary directly (`C:\Program Files\Tesseract-OCR\tesseract.exe`).
4. Tesseract **3.x / 4.x predate the OW post-match font** and misread reliably — the Engine row flags older versions but the parse-accuracy hit is the real reason to upgrade.

</details>

<details>
<summary><strong>"Cannot access folder" / screenshots folder permission denied</strong></summary>

The watcher and Parse-run both need read access to the directory you picked in **Settings → Directories**. If you see "Cannot access X. Check that you have read access or try a different folder.":

- **Windows OneDrive sync** — `Documents\Overwatch\…` or `Pictures\Screenshots\…` under OneDrive can flip to *Files On-Demand* (cloud-only placeholders). Right-click the Overwatch screenshots subfolder → **Always keep on this device**, or move your OW screenshot output to a non-synced path.
- The picked folder must be a **directory** (not a file or device); the Settings probe surfaces "Not a directory" when this is wrong.

</details>

<details>
<summary><strong>Reset Recall's database</strong></summary>

To start fresh, recover from a corrupted database, or recover after a **schema-changing update** (Recall has no migrations pre-1.0, so an old database can become incompatible — wipe it and Recall rebuilds an empty one and re-parses your screenshots). Close Recall first, then:

| Wipe one profile's matches | Wipe everything |
|---|---|
| `Remove-Item -Recurse "$env:AppData\Recall\profiles\<name>\db\"` | `Remove-Item -Recurse "$env:AppData\Recall"` |

**Windows — guided script (backs up first):** double-click `%LocalAppData%\Programs\Recall\Reset-Database.bat` (it ships with the installer), or download `recall-{version}-Reset-Database.bat` from [Releases](https://github.com/sound-barrier/recall/releases). It backs the database up before deleting and asks to confirm — handy when a schema-changing update left the app unable to open. Steps + what's lost vs. kept: [Resetting your database](docs/install-windows.md#resetting-your-database-no-migrations-yet).

A softer in-app option exists too (when the app still opens): **Settings → Advanced → Clear Database** wipes the active profile's matches but keeps its settings + the ignored-screenshots suppress list (tick the opt-out checkbox to also clear that list). The two-step arm/confirm prevents accidental wipes.
</details>

<details>
<summary><strong>Port conflict / "address already in use"</strong></summary>

One `localhost`-only port matters:

- **`:9245` (Vite dev server, dev only)** — only used by `task dev` (`wails3 dev`); the production app uses an OS-allocated port. If it errors with "bind: address already in use", another `wails3 dev` is already running — kill it.

The Wails desktop app does NOT open any externally-visible port by default — the IPC bridge is in-process between the Go runtime and the embedded WebView2 window.
</details>

If none of the above match, the [Windows install guide](docs/install-windows.md) carries the long form, and [CONTRIBUTING.md → Bug-report bundles](CONTRIBUTING.md#bug-report-bundles) describes how to ship a reproducible payload to a bug report.

## Contributing

Bug reports, feature requests, and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, build instructions, coding conventions, and [git hook requirements](CONTRIBUTING.md#git-hooks-lefthook). The release/tagging process — automated via [release-please](https://github.com/googleapis/release-please), with a `task release-fire` shortcut for when a release doesn't start on its own — is documented in [RELEASES.md](RELEASES.md). Commits on `main` follow [Conventional Commits](https://www.conventionalcommits.org/).

By participating in this project — opening an issue, filing a PR, commenting on a discussion — you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md). Short version: be kind, and remember that Recall is given away free of charge and maintained in spare time, so no demands and no expectations of timely replies, bug fixes, or feature requests.

## License

Licensed under the [Apache License, Version 2.0](LICENSE).

Third-party dependency attribution is in [NOTICE](NOTICE). A full software bill of materials (SPDX) is attached to each [GitHub Release](https://github.com/sound-barrier/recall/releases).
