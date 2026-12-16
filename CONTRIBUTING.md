# Contributing to gophl

Thanks for helping improve gophl. This guide covers the project layout,
content rules, and checks to run before sending a change.

## Getting started

```sh
go build -o ~/.local/bin/gophl ./cmd/gophl
go test ./cmd/gophl
```

Useful development checks:

```sh
gofmt -l cmd/gophl/*.go
go vet ./cmd/gophl
go test ./...
GOPHL_INTEGRATION=1 go test ./cmd/gophl -run TestRunAllExamples -v -timeout 5m
```

The integration test is opt-in because it executes all automatically runnable
examples with the local Go toolchain and takes roughly 90 seconds.

## Architecture

gophl is a single package (`cmd/gophl`) split by responsibility:

- **`main.go` / `app.go`** — load lessons and progress, run the Bubble Tea app,
  own the active screen, and forward `WindowSizeMsg`, run results, validation
  results, and the search/editor overlays.
- **`menu.go`** — paginated lesson catalogue with status and stage filters.
  `menuLayout` is the single source of truth for how many lessons fit so
  pagination matches rendering.
- **`lesson.go`** — reader state, layout computation, source/output/notes/
  practice/run panes, playground mode, scrolling, validation, completion keys,
  and async execution commands.
- **`search.go`** — fuzzy ranking, match positions, and the modal search palette.
- **`editor.go`** — small in-memory text editor used by the temporary-copy
  playground.
- **`validation.go`** — explicit validation strategies, source checks, output
  comparison, and diffs.
- **`lessons.go` / `curriculum.go`** — load the embedded catalogue in order and
  attach stages, curated teaching metadata, validation specs, run specs, and
  output caveats.
- **`content_parse.go`** — parse expected output from lesson `.sh` files as
  plain text. Never execute anything from these scripts.
- **`runner.go`** — copy a lesson into a fresh temp directory, write a minimal
  `go.mod`, isolate temp/env settings, run only Go source (or `go test`),
  capture stdout/stderr/exit status/duration, and clean up. It can run a
  caller-supplied source override, which is how the playground and validation
  work without touching embedded files.
- **`progress.go`** — atomic JSON progress storage with bookmarks and a safe
  fallback for corrupt files.
- **`styles.go` / `renderer.go`** — restrained palette, Chroma token styles,
  ANSI-aware width/truncation/wrapping, bordered boxes, modal placement, and an
  explicit background canvas.

Keep UI code free of hardcoded terminal dimensions and platform-specific
commands such as `stty`. Bubble Tea's `WindowSizeMsg` and the alternate screen
handle resizing and terminal setup.

## Content rules

The files under `cmd/gophl/content` are embedded verbatim from Go by Example.
Treat them as read-only source material:

- Do not rewrite lesson source or shell scripts to make an example easier to
  run. Preserve original files and attribution.
- Never execute shell commands parsed from `.sh` files. The app runs only Go
  source via the Go toolchain.
- Do not invent expected output. If a lesson needs custom arguments, stdin,
  fixtures, or cannot be run automatically, express that in `runSpecOverrides`
  in `curriculum.go` and add an honest `Note` or `ManualReason`.
- If output is dynamic (random values, timestamps, addresses, scheduling, OS
  paths), add or update the caveat in `outputNotes`. Abbreviated `...` output
  is detected automatically.
- Keep the published lesson order from `content/examples.txt`. Stages in
  `stagePlan` group lessons without reordering them.

### Adding or updating teaching material

Each lesson needs an entry in `metadataByDir`: a short introduction, concepts,
an explanation of how the example works, a common mistake, and an exercise with
a prompt, requirements, and a hint. Base this on the actual source so it stays
accurate. `TestLoadLessons` fails if any lesson is missing teaching material or
a stage.

### Adding exercise validation

Every lesson gets a `ValidationSpec`, either in `validationSpecs` or as a
compile-only fallback attached by the loader. Choose the narrowest honest check:

- `output` — only when the expected stdout is deterministic and the prompt
  makes the result unambiguous. Put the exact expected text in `Expected`.
- `test` — for focused function or type behavior. Provide a small
  `TestGophlExercise` in `TestSource`.
- `signature` — for declarations such as structs, interfaces, methods, or
  specific API calls. Use regular expressions in `Required`.
- `compile` — the fallback for open-ended tasks. Validation still requires the
  source to have changed and to compile.

Never mark an exercise complete from a UI toggle. `validateExercise` is the only
path that persists completion, and it always compiles the changed copy first.
Do not add an output spec for a lesson whose output is dynamic; use signatures
or tests instead.

### Adding run behavior

Add a `RunSpec` override in `runSpecOverrides` when an example needs more than
`go run <file>`:

- `Kind: "test"` for test files.
- `Args`, `Stdin`, `Env`, or `TempFixtures` for demo inputs.
- `Kind: "manual"` with `ManualReason` for servers or interactive examples.
- `InterruptAfter` for examples waiting on a signal.

Prefer explicit notes over clever automation. A clear explanation of why an
example is manual is better than a flaky or surprising run.

## UI and copy guidelines

- Keep the dark charcoal palette and the existing accent hierarchy in
  `styles.go`; avoid adding loud colors.
- Search and the playground editor are modal overlays. Keep them over the
  current screen so `Esc` can restore the reader or menu exactly.
- Every rendered line must fit the terminal width. Use the helpers in
  `renderer.go` (`wrapANSI`, `truncateANSI`, `renderBox`, `renderModal`,
  `renderCanvas`) instead of ad-hoc padding.
- Test layouts at wide, medium, narrow, and tiny sizes. The minimum supported
  size is 36×12; below that the app shows a centered resize notice and still
  responds to quit/back keys.
- Keep footer key hints accurate when adding shortcuts, and keep them within
  the available width (they wrap automatically).
- Opening a lesson must not mark it complete. `M` toggles lesson completion;
  exercise completion requires a passing `V` validation.
- Run and validation results must be matched to the lesson that requested them
  so stale async results never appear on another lesson.
- Playground edits stay in the in-memory draft map. Never write them into
  `cmd/gophl/content`.

## Testing

Automated tests cover:

- Lesson loading, ordering, metadata completeness, stages, and run overrides.
- Validation specs (well-formed regexes, attached to every lesson, no brittle
  output matching for dynamic lessons), fallback compilation, signature
  rejection, and diff generation.
- Expected-output parsing and abbreviation detection.
- Progress persistence, bookmarks, reset, and corrupt-file handling.
- Syntax highlighting preserving source text.
- Layout dimensions, wrapping, boxes, modals, and scroll bounds across terminal
  sizes.
- Menu navigation, filters, bookmarks, next-recommended behavior, reset
  confirmation, reader panes, playground drafts, validation flow, run-result
  rendering, stale result rejection, and narrow-layout pane reveal.
- Search matching, ranking, navigation, Esc restoration, and overlay layout.
- Runner basics for `hello-world`, modified source copies, manual examples, and
  non-zero exit status.

Before submitting a change, run the unit tests, `gofmt`, `go vet
./cmd/gophl`, and the opt-in integration test if you touched the runner or
lesson content.

### Manual QA checklist

Use a real terminal (or a PTY) to verify:

1. Menu is centered and readable at 80×24, 120×40, 60×20, 40×12, and below
   36×12.
2. `↑`/`↓`, `Enter`, `N`/`P`, `/`, `F`, `S`, `B`, `Ctrl+N`, `X` reset
   confirmation (`y` confirms, any other key cancels), and `Q` behave as
   documented.
3. A wide reader shows Source and Expected Output side by side; a narrow
   reader stacks them and `Tab`/`E` scrolls to the active pane.
4. `/` from the menu and reader opens the modal search; `Enter` opens a result,
   and `Esc` restores the previous screen and selection.
5. `Ctrl+E` opens the playground. Edits survive closing and reopening the
   editor and survive switching panes; `Ctrl+R` restores the bundled source;
   `Ctrl+G` runs the modified copy.
6. `R` runs `hello-world` and shows stdout; `testing-and-benchmarking` shows
   `go test -v` output; `panic` shows stderr and a non-zero status without
   crashing the app; manual lessons explain why they are not launched.
7. `V` on an unchanged exercise fails; `V` on a valid changed copy passes,
   shows the strategy and any diff, and persists exercise and lesson
   completion. Failed validation never persists completion.
8. `M` toggles lesson completion and `B`/`S` toggles bookmarks; filters by
   status and stage preserve a still-matching selection and persist across
   restarts in `progress.json`.
9. Resizing the terminal while on any screen, modal, or editor never draws
   outside the window or leaves artifacts.
10. `Ctrl+C` exits cleanly and restores the terminal.

## Attribution

Keep the Go by Example attribution intact in documentation and embedded
content. Lesson material is by Mark McGranaghan and licensed under CC BY 3.0
(<https://creativecommons.org/licenses/by/3.0/>). The gophl application code is
MIT licensed; see `LICENSE`.
