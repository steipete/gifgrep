# Changelog

## 0.4.9 - Unreleased

## 0.4.8 - 2026-12-22

**Highlights:** A blank `--output` no longer overwrites `still.png` or `sheet.png`. Previews no longer hang at startup when the terminal cannot time out a Kitty graphics query.

- Extraction: reject blank GIF and output paths before reading the source or overwriting a default PNG.
- Previews: avoid hanging on startup when the terminal cannot time out a Kitty graphics query.
- Search and TUI: reject blank cache directories and nonpositive result limits instead of using defaults.
- Dependencies: update go-runewidth to 0.0.34.

## 0.4.7 - 2026-12-21

**Highlights:** Search skips unused thumbnail downloads in ANSI terminals. Release binaries include Go security fixes for HTTP and JSON handling.

- Search: skip unnecessary thumbnail downloads in ANSI terminals, where only the TUI renders images.
- Security: build release binaries with Go 1.27.5, which includes fixes in `net/http` and `encoding/json`.
- Dependencies: update the CLI parser and terminal libraries while retaining Go 1.26 source compatibility.

## 0.4.6 - 2026-10-23

**Highlights:** Security hardening bounds GIF preview decoding before frame allocation to prevent memory exhaustion from crafted GIFs.

- Decoding: enforce preview frame caps before allocating GIF frames, including malformed tails, while preserving complete-animation extraction. Thanks @SebTardif (#40).

## 0.4.5 - 2026-10-20

**Highlights:** Fix certificate validation vulnerability GO-2026-6809 in release binaries.

- Security: build with Go 1.27.3 to fix certificate validation vulnerability GO-2026-6809.
- Move macOS CI and release verification to Xcode 27 runners, retain the macOS 13 binary minimum, and smoke-test Intel archives under Rosetta.
- Use patched Go 1.27.2 and compatible lint tooling, retain Go 1.26 source support, and add non-publishing shared release dry runs.

## 0.4.4 - 2026-09-22

**Highlights:** Safer terminal output and bounded image reads, with frame extraction that follows the original GIF timeline.

- Terminal output: show control characters in provider text, URLs, and TUI fields as visible escapes, preventing terminal-command injection while preserving raw JSON fields.
- CLI: escape terminal controls in error messages, including malformed arguments and input filenames, while preserving readable Unicode diagnostics.
- Images: enforce the 20 MiB input limit while reading extraction inputs and previews, preventing oversized files or streaming responses from being buffered without a bound.
- Extraction: preserve long GIF frame delays so `still --at` and contact-sheet sampling select frames from the source timeline.

## 0.4.3 - 2026-09-14

**Highlights:** macOS downloads are signed and notarized.

- Release binaries for macOS are now Developer ID signed and notarized, so direct downloads pass Gatekeeper.

## 0.4.2 - 2026-09-13

**Highlights:** TUI selection, Escape, and download handling are fixed; API keys never leak into transport errors.

- TUI: keep selection visible in small terminals, show the serving provider after fallback, and isolate saved/prefetched files by asset URL so reveal cannot open an unrelated download.
- TUI: exit on closed input, handle standalone Escape, and cancel background downloads when replacing results or quitting.
- Search: keep API keys and queries out of transport errors, and return failure when buffered stdout cannot be written.
- Extraction: use the complete GIF, include every frame when requested, reject invalid timestamps, and validate image/sheet dimensions before allocation (40-million-pixel sheet limit).
- Docs: correct search formats, thumbnail flags and protocol help, optional JSON fields, and terminal preview behavior; keep the generated site in sync.
- Compatibility: source builds now require Go 1.26, the oldest maintained Go line, for the updated terminal/system dependencies; prebuilt binary usage is unchanged.
- Dependencies: update x/term to 0.46.0, x/sys to 0.48.0, and Playwright to 1.63.0; test Linux/macOS, the minimum Go line, race detection, built CLI commands, and generated docs in CI.

## 0.4.1 - 2026-09-11

### Highlights

Type and edit Unicode search queries in the TUI without losing accented letters, CJK text, or emoji.

### Fixes

- TUI: accept UTF-8 search input and remove complete Unicode code points with Backspace instead of dropping or corrupting non-ASCII text.

### Dependencies

- Update go-runewidth to 0.0.30 and the CI formatter to gofumpt 0.12.0, retaining Go 1.25 as the minimum supported version.

## 0.4.0 - 2026-09-07

### Highlights

Reuse downloaded GIFs across CLI and TUI sessions with an opt-in persistent cache.

### Features

- Downloads: add `--cache` / `GIFGREP_CACHE` with a configurable location, seven-day expiry, and a 100 MiB size budget; keep explicit saves in `~/Downloads`. Thanks @grabear (#10).

### Fixes

- Downloads: reserve filenames atomically so simultaneous saves cannot overwrite each other.

## 0.3.2 - 2026-09-05

### Highlights

Search queries containing `q` now work in the TUI without quitting.

### Fixes

- TUI: allow search queries containing `q` without quitting; keep `q` to quit while browsing and Ctrl-C to quit from either mode.

### Dependencies

- Update the Go toolchain to 1.27.1 and go-runewidth to 0.0.29, retaining Go 1.25 as the minimum supported version.

## 0.3.1 - 2026-08-28

### Highlights

Fixes TUI clipboard-copy hangs on Linux and lets you copy loaded previews before full-resolution downloads finish.

### Fixes

- TUI: fix clipboard copy hanging on background clipboard owners, prefer `wl-copy` on Wayland while preserving `xclip` on X11, and allow copying loaded previews before prefetch completes. Thanks @kikeijuu (#9).

### Docs

- Rewrite the README around installation, first use, and links to the full documentation.
- Replace the GitHub Pages landing page with a generated docs site.
- Sync the generated installation and development docs, and correct the source-build example.
- Refresh the TUI screenshot with a Ghostty capture from a macOS Crabbox.
- Add the Ghostty capture video to the homepage.
- Move the homepage demo video above the command sample.
- Fold the homepage `gifgrep` title into the hero to avoid duplicate intro copy.
- Highlight the homepage command sample.

### Dependencies

- Update Go dependencies and the Go 1.27.0 toolchain, and refresh Playwright with an npm lockfile.

### Dev

- Update CI tools and GitHub Actions.

## 0.3.0 - 2026-05-10

### Changes

- Search: replace the Tenor API backend with KLIPY. `--source tenor` remains as a compatibility alias,
  `--source klipy` is available directly, and `KLIPY_API_KEY` is now required for that provider.
  Thanks @ZeterMordio.
- TUI: add `c` to copy the selected GIF to the clipboard. Thanks @erazemk.
- TUI/search thumbs: add Sixel inline image support for Windows Terminal, WezTerm, and other Sixel-capable terminals.
  Thanks @cabiamdos.
- TUI: add a truecolor ANSI preview fallback for Windows/remote terminals where Sixel is unavailable.

### Fixes

- Search: let `auto` fall back to KLIPY when a configured Giphy key fails.
- TUI: improve bottom hint label contrast for Solarized dark and similar themes.
- TUI: decode GIF frames for Sixel/ANSI software playback instead of leaving the preview blank.
- TUI: fall back to `COLUMNS`/`LINES` when terminal size probing fails under Windows `mintty`.

### Docs

- Document `auto` provider fallback from Giphy to KLIPY.

### Dev

- E2E: make terminal capability checks deterministic by default, with real GUI app checks opt-in.
- E2E: harden the Ghostty web snapshot helper and verify the KLIPY TUI renders.

## 0.2.3 - 2026-02-04
### Fixes
- TUI: after download, preview reloads from the saved full-res GIF.
- TUI: prefetch full-res GIFs in the background (<=10MB) so selection swaps to high-res.

## 0.2.2 - 2026-01-22

### Docs
- Help: add explicit Tenor `--source` example.

## 0.2.1 - 2026-01-04

### Fixes
- iTerm2 CLI `--thumbs`: animated GIFs (send raw bytes), correct title/URL alignment, wrap URLs, and add spacing between results.

### Docs
- iTerm2 protocol notes: document raw byte sending and aspect-ratio behavior for CLI vs TUI.

## 0.2.0 - 2026-01-01

### Features
- Inline previews: add iTerm2 support (OSC 1337) for TUI preview and CLI `--thumbs`.
- Inline detection: robust Kitty graphics probing (a=q), plus `GIFGREP_INLINE=kitty|iterm|none`.

### Fixes
- TUI: `f` (reveal) now auto-downloads the selected GIF if needed, then reveals it.
- TUI: avoid emitting Kitty graphics sequences on unsupported terminals (no more base64 spew).
- TUI: when inline images aren’t supported, exit with a helpful “supported terminals / protocol” message.
- TUI: hint row centering (wide glyphs).
- iTerm2: keep animated previews running after UI redraws (don’t clear preview every render).
- iTerm2: clear previous preview when re-sending (avoid “stacked” images after reveal/resize).
- iTerm2: fix repaint artifacts when preview size changes (gap clean + row erases + hard clear on shrink).
- TUI: show download/reveal transient status in the header (no “sticky” status row spam).
- TUI: clearer iTerm send pipeline when resizing/moving preview rect.

### Dev
- Replace pnpm workflow with `make` + npm (`make snap`, `make gifgrep ...`).
- Drop Node `run-go` wrapper; Go-only runner.
- Add macOS terminal capability e2e smoke: `make termcaps-e2e`.
- Tests: add iTerm2 redraw regression for inline previews.
- Make: `--` passthrough (`make gifgrep -- --version`), `gifgrek` alias, always rebuild `make gifgrep ...`.

### Docs
- Add `docs/kitty.md` and `docs/iterm.md` (protocol notes).

## 0.1.0 - 2025-12-31

First public release of gifgrep — GIF search for terminals: scriptable CLI output plus a TUI with inline previews.

### Highlights
- Fast CLI search (`gifgrep <query...>` / `gifgrep search`) with Tenor + Giphy sources.
- Output formats for humans and pipes: plain (TTY default), URL-only, TSV, Markdown, and comment style (plus JSON).
- Inline previews:
  - TUI browser with inline preview + animation (Kitty graphics, with Ghostty software fallback).
  - Optional inline thumbnails in search output (`--thumbs`) that render into scrollback.
- Stills: extract a single PNG frame or a sampled “contact sheet” PNG from any GIF (file or URL).
- Convenience: download/reveal in file manager (`--download`/`--reveal` in CLI, `d`/`f` in TUI), plus rich color help/output.

### Feature overview
- **Global flags**
  - `--color/--no-color` for rich TTY output.
  - `--quiet/--verbose` for stderr logging.
  - `--reveal` to reveal output files in the OS file manager.

- **CLI search**
  - `gifgrep search --source auto|tenor|giphy --max N <query...>` (bare `gifgrep <query...>` is an alias).
  - `--format auto|plain|tsv|md|url|comment|json` and `--json` for structured output.
  - `--thumbs auto|always|never` for Kitty thumbnails in plain output (TTY-only).
  - `--download` to save results to `~/Downloads` (combine with `--reveal`).

- **Interactive TUI**
  - `gifgrep tui [query...]` with arrow-key navigation, quick search editing (`/`), and key hints.
  - Aspect-ratio-aware inline preview; animated playback via Kitty image protocol or software redraw.
  - `d` downloads the current selection to `~/Downloads`; `f` reveals the last download.

- **Stills & sheets**
  - `gifgrep still <gif> --at <time> -o <file|->` (single frame PNG).
  - `gifgrep sheet <gif> --frames N --cols N --padding N -o <file|->` (sampled PNG grid).

- **Providers**
  - Tenor search (defaults to the public demo key; `TENOR_API_KEY` optional).
  - Giphy search (`GIPHY_API_KEY` required); `--source auto` prefers Giphy when keyed.
