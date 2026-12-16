# gophl

`gophl` is an offline, terminal-based companion for learning Go with the
[Go by Example](https://gobyexample.com) curriculum. It bundles all 85 lessons
into the binary, presents them in a centered responsive interface, and lets you
read the highlighted source and expected output side by side, work through
notes and practice exercises, track progress locally, and run examples safely
in isolated temporary directories.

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
- **Local progress** — completion, exercise status, and your current lesson are
  saved as readable JSON in your user config directory. Opening a lesson does
  not mark it complete.
- **Isolated execution** — run any Go example with `R`. gophl copies the lesson
  files into a fresh temporary directory, runs only the Go source with the Go
  toolchain, captures stdout/stderr/exit status, and cleans up afterwards.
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
with `✓`, and the header shows overall progress.

| Key | Action |
| --- | --- |
| `↑` / `↓` (or `k` / `j`) | Move selection |
| `Enter` | Open the selected lesson |
| `N` / `P` (or `→` / `←`) | Next / previous page |
| `Home` / `End` (or `g` / `G`) | Jump to the first / last lesson |
| `X` | Reset all progress (`y` confirms; any other key cancels) |
| `Q` | Quit |

The menu resumes on your saved current lesson.

### Lesson reader

On wide terminals the highlighted source code and the right-hand pane appear
side by side. On narrower terminals they are stacked and scroll together.

The right-hand pane has three views cycled with `Tab` / `Shift+Tab`; using `E`
or `R` jumps directly to Practice or Run Result:

- **Expected output** — commands from the lesson script shown as `$ command`
  followed by their expected output, with caveats for sample or abbreviated
  output.
- **Lesson notes** — concepts, explanation, and common mistake.
- **Practice** — task prompt, requirements, hint, and completion status.

| Key | Action |
| --- | --- |
| `↑` / `↓` (or `k` / `j`) | Scroll one line |
| `PgUp` / `PgDn` (or `Ctrl+B` / `Ctrl+F`) | Scroll one page |
| `Home` / `End` (or `g` / `G`) | Jump to the top / bottom |
| `Tab` / `Shift+Tab` | Cycle Output → Notes → Practice |
| `E` | Open the Practice pane (press again to return to Output) |
| `R` | Run the example and show the Run Result pane |
| `M` | Toggle lesson completion |
| `X` | In the Practice pane, toggle exercise completion (also marks the lesson complete) |
| `N` / `P` (or `→` / `←`) | Next / previous lesson |
| `B` / `Esc` / `Q` | Return to the menu |
| `Ctrl+C` | Quit immediately |

`M` is an explicit checkbox: reading a lesson or opening it never marks it
complete on its own.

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
  that create files cannot touch your filesystem outside it.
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
  "version": 1,
  "completed_lessons": {
    "hello-world": true
  },
  "completed_exercises": {
    "hello-world": true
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
gofmt -l cmd/gophl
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
  menu.go          paginated lesson catalogue
  lesson.go        lesson reader, panes, scrolling, and actions
  content.go       embedded lesson filesystem
  content_parse.go expected-output script parser
  lessons.go       lesson loader
  curriculum.go    stages, teaching metadata, run overrides, output notes
  models.go        lesson, run, and progress types
  progress.go      local JSON progress store
  runner.go        isolated Go example execution
  renderer.go      ANSI-aware layout, boxes, wrapping, canvas
  styles.go        palette, Lip Gloss styles, Chroma highlighting
  content/         embedded Go by Example lesson files (85 lessons)
```

## Attribution and license

Lesson content, source code, and shell scripts under `cmd/gophl/content` come
from **Go by Example** by Mark McGranaghan
(<https://gobyexample.com>), licensed under
[Creative Commons Attribution 3.0 Unported (CC BY 3.0)](https://creativecommons.org/licenses/by/3.0/).
The original lesson files are preserved unmodified in this repository and are
embedded in the binary for offline use. The surrounding application code,
teaching notes, exercises, and interface are provided for use with that
curriculum; see the repository for any additional license terms.
