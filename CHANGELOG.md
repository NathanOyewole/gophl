# Changelog

All notable changes to gophl are documented here. The format follows the spirit
of [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased] — 2026-12-15

### Added

- **Offline embedded curriculum** — all 85 Go by Example lessons load from
  embedded files in their original order, with curated stages grouping them
  into ten learning areas.
- **Curated teaching content** — every lesson now has an introduction, key
  concepts, an explanation, a common mistake, and a practice exercise with a
  prompt, requirements, and a hint.
- **Expected-output parser** — extracts commands (`$ ...`) and output from the
  bundled lesson shell scripts as plain text, ignores comments, preserves
  indentation and blank lines, detects `...` abbreviations, and never executes
  scripts.
- **Honest output caveats** — dynamic or sample output (random values,
  timestamps, addresses, scheduling, OS-dependent listings, network responses)
  is labelled; lessons without output scripts are called out.
- **Responsive centered menu** — paginated lesson catalogue (up to 12 per page,
  fewer on short terminals), active selection, completion checkmarks, progress
  bar and summary, current-lesson resume, and stage label.
- **Interactive lesson reader** — syntax-highlighted Go source with line
  numbers, side-by-side source and expected output on wide terminals, stacked
  scrollable layout on narrow terminals, and a resize notice below 36×12.
- **Reader panes** — Output, Lesson Notes, Practice, and Run Result views with
  `Tab`/`Shift+Tab`, direct `E` and `R` shortcuts, scroll position indicators,
  and scroll clamping.
- **Local progress tracking** — atomic, human-readable JSON in the user config
  directory (`~/.config/gophl/progress.json`, fallback `~/.gophl/progress.json`,
  `GOPHL_PROGRESS_FILE` override) tracking completed lessons, exercise
  completion, and the current lesson. Corrupt files are backed up instead of
  crashing. Explicit completion toggles (`M`, `X`) and menu reset confirmation
  (`X`, then `y`).
- **Isolated example runner** — copies each lesson (source and supporting
  files) into a fresh temporary directory, creates a minimal `go.mod`, isolates
  `TMPDIR`/`TMP`/`TEMP`, disables workspace/toolchain downloads, and runs only
  Go source via the local Go toolchain.
- **Run configuration overrides** — correct handling for demo arguments,
  flags, stdin, temporary fixtures, network examples, signal handling, test
  lessons (`go test -v`), and non-zero exits (`exit`, `panic`).
- **Manual example explanations** — `http-server`, `tcp-server`, and `context`
  are not launched automatically and clearly explain what they need.
- **Run Result pane** — displays command, exit status, duration, timeout,
  stdout and stderr separately, manual-example notices, and runtime errors.
- **Documentation** — `README.md`, `CONTRIBUTING.md`, and this changelog,
  including Go by Example attribution and CC BY 3.0 licensing notice.
- **Tests** — unit tests for lesson loading/metadata, output parsing, progress
  persistence and corruption handling, highlighting, layout dimensions,
  wrapping, boxes, scrolling, menu navigation, reader panes, run result
  rendering, stale result rejection, and runner behavior; plus an opt-in
  integration test that runs every automatically runnable example.

### Changed

- Replaced the previous menu and lesson UI with a Bubble Tea v1.3.10
  fullscreen application using Lip Gloss and Chroma token highlighting in a
  restrained dark palette.
- Rebuilt the entry point to load lessons and progress up front, own shared
  app state, and route window-size and async run-result messages.
- Improved display and handling of non-zero `go run` exit statuses by reporting
  the program's own exit code when available.
- Upgraded module dependencies (`bubbletea`, `lipgloss`, `chroma/v2`,
  `x/ansi`) and tidied `go.mod`.
- Reset confirmation now treats `y` as the only confirming key so stray keys
  or `Enter` cannot clear progress accidentally.
- Removed the stale, broken duplicate entry point under `cmd/lessons.go` and
  the old terminal helper code.

### Fixed

- Lesson lookup for titles containing apostrophes (`Exec'ing Processes` now
  resolves to the `execing-processes` directory), restoring all 85 lessons.
- Lesson scripts without a matching `<slug>.go` or `<slug>.sh` name fall back
  to bundled test/source files, fixing `testing-and-benchmarking`.
- Narrow reader layouts now scroll directly to the newly selected pane instead
  of leaving the user at the top of the source code.
- Long lines and small terminals stay within the canvas, with scroll bounds
  clamped so overflow cannot swallow key presses.

### Verification

- `go test ./...` passes, including all 85 embedded lessons.
- `go vet ./cmd/gophl` passes.
- `GOPHL_INTEGRATION=1 go test ./cmd/gophl -run TestRunAllExamples -v
  -timeout 5m` executes every non-manual lesson successfully (85 subtests,
  including manual-example checks).
- PTY smoke test confirms alternate-screen startup, truecolor output, menu
  navigation, lesson opening, practice completion, progress persistence, and
  clean exit.
