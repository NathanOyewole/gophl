# gophl

`gophl` is an offline, terminal-based companion for learning Go with the
[Go by Example](https://gobyexample.com) curriculum. It bundles all 85 lessons
into the binary, presents them in a centered responsive interface, and lets you
read the highlighted source and expected output side by side, search the whole
curriculum, work through notes and practice exercises in an editable temporary
playground, validate exercises explicitly, bookmark lessons, track progress
locally, and run examples in isolated temporary directories.

## Highlights

- **Offline curriculum** — all 85 Go by Example lessons are embedded in the
  binary in their original order.
- **Responsive centered layout** — adapts to terminal size, shows source and
  expected output side by side on wide terminals, stacks them in a scrollable
  view on narrower ones, and shows a compact notice when the terminal is too
  small.
- **Syntax-highlighted reader** — Go source is rendered with line numbers and
  a restrained dark Chroma-based palette.
- **Honest expected output** — commands and output are parsed from the bundled
  shell scripts as text only. Scripts are never executed, and sample/dynamic
  output is labelled instead of being presented as deterministic.
- **Learning material** — every lesson includes an introduction, key concepts,
  an explanation, a common mistake, and a hands-on exercise.
- **Fuzzy search** — press `/` anywhere to search titles, concepts, stages,
  notes, exercises, and source lines. Matches are highlighted and ranked; `Esc`
  returns to exactly where you were.
- **Playground editing** — `Ctrl+E` opens a temporary-copy editor. Run your
  changes, read compiler and runtime errors, and reset to the original example
  without ever modifying the embedded curriculum.
- **Explicit validation** — `V` compiles your changed exercise and applies the
  lesson's validation strategy: expected output, custom tests, required
  signatures, or compilation. Passing is the only thing that completes an
  exercise.
- **Bookmarks and filters** — star lessons, then filter the menu by all,
  incomplete, completed, or bookmarked status and by curriculum stage.
- **Next recommended lesson** — `Ctrl+N` follows curriculum order and stages,
  preferring incomplete material.
- **Local progress** — completion, exercise validation, bookmarks, and your
  current lesson are saved as readable JSON in your user config directory.
  Opening a lesson does not mark it complete.
- **Temporary-copy execution** — run any Go example with `R`. gophl copies the
  lesson files into a fresh temporary directory, runs only the Go source with
  the Go toolchain, captures stdout/stderr/exit status, and cleans up
  afterwards. This is a tidy workspace, not a security sandbox.
- **Cross-platform terminal handling** — uses Bubble Tea's alternate screen and
  window-size messages rather than platform-specific terminal commands.

## Requirements

- A terminal with truecolor or 256-color support (colors degrade gracefully).
- A Go toolchain on `PATH` to run examples. The module targets the Go version
  declared in `go.mod` (currently Go 1.27.5).

## Build and install

From the repository root:

```sh
go build -o ~/.local/bin/gophl ./cmd/gophl
```

Make sure `~/.local/bin` is on your `PATH`, then launch:

```sh
gophl
```

You can also run it directly without installing:

```sh
go run ./cmd/gophl
```

## Using gophl

### Main menu

The menu lists lessons in the original Go by Example order, 12 per page when
vertical space allows (fewer on short terminals). Completed lessons are marked
with `✓`, bookmarked lessons with `★`, and the header shows overall progress.
The footer shows the active status and stage filters.

| Key | Action |
| --- | --- |
| `/` | Search the curriculum |
| `↑` / `↓` (or `k` / `j`) | Move selection |
| `Enter` | Open the selected lesson |
| `Ctrl+N` | Open the next recommended lesson |
| `N` / `P` (or `→` / `←`) | Next / previous page |
| `Home` / `End` (or `g` / `G`) | Jump to the first / last lesson |
| `F` | Cycle status filter: all → incomplete → completed → bookmarked |
| `S` | Cycle curriculum stage filter |
| `B` | Bookmark or unbookmark the selected lesson |
| `X` | Reset all progress (`y` confirms; any other key cancels) |
| `Q` | Quit |

The menu resumes on your saved current lesson and keeps it selected while you
change filters whenever it still matches.

### Lesson reader

On wide terminals the highlighted source code and the right-hand pane appear
side by side. On narrower terminals they are stacked and scroll together.

The right-hand pane has Output, Lesson Notes, Practice, and Run Result views
cycled with `Tab` / `Shift+Tab`; using `E` or `R` jumps directly to Practice or
Run Result:

- **Expected output** — commands from the lesson script shown as `$ command`
  followed by their expected output, with caveats for sample or abbreviated
  output.
- **Lesson notes** — concepts, explanation, and common mistake.
- **Practice** — task prompt, requirements, hint, validation strategy, and
  completion status.
- **Run Result** — command, exit status, duration, stdout, stderr, and whether
  the run used a playground copy.

| Key | Action |
| --- | --- |
| `/` | Search the curriculum |
| `↑` / `↓` (or `k` / `j`) | Scroll one line |
| `PgUp` / `PgDn` (or `Ctrl+B` / `Ctrl+F`) | Scroll one page |
| `Home` / `End` (or `g` / `G`) | Jump to the top / bottom |
| `Tab` / `Shift+Tab` | Cycle Output → Notes → Practice |
| `E` | Open the Practice pane (press again to return to Output) |
| `Ctrl+E` | Open the temporary-copy playground editor |
| `R` | Run the current source (your playground copy if one exists) |
| `V` | Validate the changed exercise |
| `S` | Bookmark or unbookmark this lesson |
| `Ctrl+N` | Open the next recommended lesson |
| `M` | Toggle lesson completion |
| `N` / `P` (or `→` / `←`) | Next / previous lesson |
| `B` / `Esc` / `Q` | Return to the menu |
| `Ctrl+C` | Quit immediately |

In the playground editor, type normally and use `Ctrl+G` to run, `Ctrl+R` to
reset to the bundled source, and `Esc` (or `Ctrl+E`) to close while keeping your
edits in memory. `Tab` inserts four spaces; arrow keys, `Home`/`End`,
`PgUp`/`PgDn`, `Backspace`, `Delete`, and `Ctrl+K` edit the current line.

`M` is an explicit completion checkbox. Exercise completion is different: it
requires a passing `V` validation, which compiles your changed copy and applies
the lesson's checks. Reading a lesson or opening an exercise never marks it
complete on its own.

## Exercise validation

Validation strategy is chosen per lesson and always starts by compiling your
changed playground copy:

- **Expected output** — runs the program and compares stdout line by line,
  showing a compact expected-vs-actual diff.
- **Custom tests** — runs a focused Go test against your copy.
- **Signatures** — checks the structs, methods, interfaces, or functions the
  exercise asked for while the compiler checks that they are valid.
- **Compilation fallback** — for open-ended tasks without a deterministic
  result, the changed source must compile.

Dynamic output (timestamps, random values, addresses, scheduling, OS-specific
formatting) is never used for exact output matching. Failed checks show the
compiler or test output instead.

## Curriculum

Lessons keep Go by Example's published order and are grouped into ten stages
shown in the reader header and menu footer:

1. Go fundamentals
2. Variables and data types
3. Control flow
4. Collections
5. Functions
6. Structs and methods
7. Interfaces
8. Errors
9. Concurrency
10. Advanced Go concepts

## Expected output

Expected output comes from the `*.sh` files bundled with each lesson. gophl
only parses those files as text:

- `#` comment lines are skipped.
- A line beginning with `$ ` starts a command step; the following lines are its
  expected output.
- Indentation is kept, consecutive blank lines collapse to one, and leading or
  trailing blank lines are trimmed per step.

No shell command from a lesson script is ever executed. When a script
abbreviates output with `...`, or when output is inherently dynamic (random
numbers, addresses, timestamps, scheduling order), the Output pane shows a
caveat. Output for lessons that need external interaction is still shown as
expected output, while pressing `R` explains why the example is not launched
automatically.

## Running examples

Pressing `R` executes only the lesson's Go source in a fresh temporary
directory:

- Supporting files (such as `folder/single_file.txt` for `embed-directive`)
  are copied, while lesson `.sh` scripts and metadata hashes are skipped.
- A temporary `go.mod` is generated using the local Go version, and
  `GOTOOLCHAIN=local` / `GOWORK=off` keep builds self-contained.
- `TMPDIR`, `TMP`, and `TEMP` point inside the isolated directory so examples
  that use Go's temporary-file APIs write there instead of your default temp
  directory.
- This isolation keeps runs tidy; it is **not** a security sandbox. Lesson
  programs run with your user permissions, so only run source you trust.
- `testing-and-benchmarking` runs with `go test -v`.
- Lessons that rely on stdin, arguments, flags, or input files get the same
  demo inputs shown in their scripts (for example `line-filters` receives two
  demo lines and `reading-files` gets a temporary `dat` file).
- `signals` is built as a binary and sent an interrupt after a short delay.
- Output, error output, exit status, and duration are shown. Non-zero exits
  such as `exit` and `panic` are displayed as results, not as app failures.
- Each run has a timeout and its temporary directory is removed when finished.

Some examples are intentionally **manual** because they need a second
terminal, a separate client, or manual interruption: `http-server`,
`tcp-server`, and `context`. Pressing `R` on those shows the explanation rather
than starting a server. The `http-client` example makes a real network request
and therefore needs internet access.

## Progress storage

Progress is stored as human-readable JSON:

- `$XDG_CONFIG_HOME/gophl/progress.json` or `~/.config/gophl/progress.json`
  (via `os.UserConfigDir()`), with `~/.gophl/progress.json` as a fallback.
- Set `GOPHL_PROGRESS_FILE=/path/to/progress.json` to override the location.

Example:

```json
{
  "version": 2,
  "completed_lessons": {
    "hello-world": true
  },
  "completed_exercises": {
    "hello-world": true
  },
  "bookmarked_lessons": {
    "channels": true
  },
  "current_lesson": "hello-world"
}
```

Writes are atomic. If the file is unreadable or corrupt, gophl starts with
empty progress and keeps a `.bak` copy of the unreadable file instead of
crashing or silently overwriting it. Progress can be reset from the menu with
`X`.

## Development

```sh
gofmt -l cmd/gophl/*.go
go test ./cmd/gophl
go vet ./cmd/gophl
```

An opt-in integration test runs every automatically runnable example through
the real runner (about 90 seconds):

```sh
GOPHL_INTEGRATION=1 go test ./cmd/gophl -run TestRunAllExamples -v -timeout 5m
```

The embedded lesson examples live under `cmd/gophl/content/examples` and are
also visible to the Go tool as packages when using `./...`. Use
`go vet ./cmd/gophl` for the application package (some intentional lesson code,
such as the `panic` example, triggers vet warnings if checked as app code).
`go test ./...` also passes.

See [CONTRIBUTING.md](CONTRIBUTING.md) for architecture, content guidelines,
and the manual QA checklist, and [CHANGELOG.md](CHANGELOG.md) for recent work.

## Project layout

```text
cmd/gophl/
  main.go          entry point
  app.go           root Bubble Tea model and routing
  menu.go          paginated lesson catalogue, filters, bookmarks
  lesson.go        lesson reader, panes, scrolling, and actions
  search.go        fuzzy search palette and match highlighting
  editor.go        small in-memory code editor for the playground
  validation.go    explicit exercise validation strategies and diffs
  content.go       embedded lesson filesystem
  content_parse.go expected-output script parser
  lessons.go       lesson loader
  curriculum.go    stages, teaching metadata, run overrides, output notes
  models.go        lesson, run, validation, and progress types
  progress.go      local JSON progress store
  runner.go        temporary-copy Go example execution
  renderer.go      ANSI-aware layout, boxes, wrapping, canvas
  styles.go        palette, Lip Gloss styles, Chroma highlighting
  content/         embedded Go by Example lesson files (85 lessons)
```

## Attribution and license

The gophl application code, interface, and teaching metadata are released under
the [MIT License](LICENSE).

Lesson content, source code, and shell scripts under `cmd/gophl/content` come
from **Go by Example** by Mark McGranaghan
(<https://gobyexample.com>), licensed under
[Creative Commons Attribution 3.0 Unported (CC BY 3.0)](https://creativecommons.org/licenses/by/3.0/).
The original lesson files are preserved unmodified in this repository and are
embedded in the binary for offline use.
