package main

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func testLessons(t *testing.T) []Lesson {
	t.Helper()
	lessons, err := loadLessons()
	if err != nil {
		t.Fatalf("loadLessons: %v", err)
	}
	return lessons
}

func testStore(t *testing.T) *ProgressStore {
	t.Helper()
	return loadProgressStoreFrom(filepath.Join(t.TempDir(), "progress.json"))
}

func viewLines(view string) []string {
	return strings.Split(view, "\n")
}

// assertCanvas checks that a rendered view fills the terminal exactly and no
// line is wider than the terminal.
func assertCanvas(t *testing.T, view string, width, height int) {
	t.Helper()
	lines := viewLines(view)
	if len(lines) != height {
		t.Fatalf("view has %d lines, want %d", len(lines), height)
	}
	for i, line := range lines {
		if w := ansi.StringWidth(line); w > width {
			t.Fatalf("line %d width %d exceeds terminal width %d: %q", i, w, width, ansi.Strip(line))
		}
	}
}

func sendKey(app *App, key string) tea.Cmd {
	var msg tea.KeyMsg
	switch key {
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "up":
		msg = tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	case "tab":
		msg = tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		msg = tea.KeyMsg{Type: tea.KeyShiftTab}
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	case "pgdown":
		msg = tea.KeyMsg{Type: tea.KeyPgDown}
	case "pgup":
		msg = tea.KeyMsg{Type: tea.KeyPgUp}
	case "ctrl+e":
		msg = tea.KeyMsg{Type: tea.KeyCtrlE}
	case "ctrl+r":
		msg = tea.KeyMsg{Type: tea.KeyCtrlR}
	case "ctrl+g":
		msg = tea.KeyMsg{Type: tea.KeyCtrlG}
	case "ctrl+n":
		msg = tea.KeyMsg{Type: tea.KeyCtrlN}
	case "ctrl+u":
		msg = tea.KeyMsg{Type: tea.KeyCtrlU}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
	_, cmd := app.Update(msg)
	return cmd
}

func resizeApp(app *App, width, height int) {
	app.Update(tea.WindowSizeMsg{Width: width, Height: height})
}

func TestMenuLayoutAcrossSizes(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)

	sizes := [][2]int{{80, 24}, {120, 40}, {60, 20}, {40, 12}, {36, 12}, {20, 5}}
	for _, size := range sizes {
		resizeApp(app, size[0], size[1])
		view := app.View()
		assertCanvas(t, view, size[0], size[1])
	}

	resizeApp(app, 80, 24)
	view := ansi.Strip(app.View())
	if !strings.Contains(view, "GOPHL") {
		t.Errorf("menu missing title:\n%s", view)
	}
	if !strings.Contains(view, "PAGE 1 /") {
		t.Errorf("menu missing pagination:\n%s", view)
	}
	if !strings.Contains(view, "Hello World") {
		t.Errorf("menu missing first lesson:\n%s", view)
	}
}

func TestMenuNavigationAndPagination(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 100, 30)

	sendKey(app, "down")
	if app.menu.selected != 1 {
		t.Fatalf("down selected = %d, want 1", app.menu.selected)
	}
	sendKey(app, "up")
	if app.menu.selected != 0 {
		t.Fatalf("up selected = %d, want 0", app.menu.selected)
	}
	sendKey(app, "n")
	if app.menu.selected != app.menu.perPage() {
		t.Fatalf("next page selected = %d, want %d", app.menu.selected, app.menu.perPage())
	}
	view := ansi.Strip(app.View())
	if !strings.Contains(view, "PAGE 2 /") {
		t.Errorf("expected page 2:\n%s", view)
	}
	sendKey(app, "p")
	if app.menu.selected != 0 {
		t.Fatalf("previous page selected = %d, want 0", app.menu.selected)
	}
}

func TestOpenLessonAndReaderLayouts(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 130, 36)

	sendKey(app, "enter")
	if app.screen != screenLesson {
		t.Fatal("enter should open lesson")
	}
	if store.Data.CurrentLesson != "hello-world" {
		t.Fatalf("current lesson not saved: %q", store.Data.CurrentLesson)
	}
	if store.IsComplete("hello-world") {
		t.Fatal("opening a lesson must not mark it complete")
	}

	for _, size := range [][2]int{{130, 36}, {100, 28}, {80, 24}, {60, 18}, {40, 12}, {20, 5}} {
		resizeApp(app, size[0], size[1])
		view := app.View()
		assertCanvas(t, view, size[0], size[1])
	}

	resizeApp(app, 120, 32)
	view := ansi.Strip(app.View())
	if !strings.Contains(view, "SOURCE CODE") {
		t.Errorf("wide reader missing source panel:\n%s", view)
	}
	if !strings.Contains(view, "EXPECTED OUTPUT") {
		t.Errorf("wide reader missing output panel:\n%s", view)
	}
	if !strings.Contains(view, "hello world") {
		t.Errorf("reader missing expected output:\n%s", view)
	}
}

func TestReaderPanesAndProgress(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 120, 36)
	sendKey(app, "enter")

	// Tab cycles output -> notes -> practice.
	sendKey(app, "tab")
	if app.lesson.pane != paneNotes {
		t.Fatalf("tab pane = %v, want notes", app.lesson.pane)
	}
	view := ansi.Strip(app.View())
	if !strings.Contains(view, "HOW IT WORKS") {
		t.Errorf("notes pane missing explanation:\n%s", view)
	}
	sendKey(app, "tab")
	if app.lesson.pane != panePractice {
		t.Fatalf("tab pane = %v, want practice", app.lesson.pane)
	}
	view = ansi.Strip(app.View())
	if !strings.Contains(view, "PRACTICE") || !strings.Contains(view, "REQUIREMENTS") {
		t.Errorf("practice pane missing exercise:\n%s", view)
	}

	// M toggles completion explicitly.
	sendKey(app, "m")
	if !store.IsComplete("hello-world") {
		t.Fatal("M should mark lesson complete")
	}
	sendKey(app, "m")
	if store.IsComplete("hello-world") {
		t.Fatal("M should unmark lesson complete")
	}

	// Validation never marks an unchanged exercise complete.
	cmd := sendKey(app, "v")
	if cmd == nil {
		t.Fatal("V should start validation")
	}
	app.Update(cmd())
	if app.lesson.validation == nil || app.lesson.validation.Passed {
		t.Fatal("validating an unchanged copy should fail")
	}
	if store.IsExerciseComplete("hello-world") {
		t.Fatal("failed validation should not complete the exercise")
	}

	// A changed, valid playground copy passes validation and persists.
	app.lesson.setDraft(strings.ReplaceAll(lessons[0].Source, "\"hello world\"", "\"Hello, Bola!\""))
	cmd = sendKey(app, "v")
	if cmd == nil {
		t.Fatal("V should start validation")
	}
	app.Update(cmd())
	if app.lesson.validation == nil || !app.lesson.validation.Passed {
		t.Fatalf("valid exercise should pass: %+v", app.lesson.validation)
	}
	if !store.IsExerciseComplete("hello-world") || !store.IsComplete("hello-world") {
		t.Fatal("passing validation should complete exercise and lesson")
	}

	// Exercise completion persists across restart.
	reloaded := loadProgressStoreFrom(store.path)
	if !reloaded.IsExerciseComplete("hello-world") {
		t.Fatal("exercise completion did not persist")
	}

	// Next / previous lesson navigation.
	sendKey(app, "n")
	if app.lesson.Index() != 1 {
		t.Fatalf("next lesson index = %d, want 1", app.lesson.Index())
	}
	sendKey(app, "p")
	if app.lesson.Index() != 0 {
		t.Fatalf("previous lesson index = %d, want 0", app.lesson.Index())
	}

	// Back returns to menu on the same lesson.
	sendKey(app, "b")
	if app.screen != screenMenu {
		t.Fatal("b should return to menu")
	}
	if app.menu.selected != 0 {
		t.Fatalf("menu selection = %d, want 0", app.menu.selected)
	}
}

func TestResetProgressConfirmation(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	if err := store.SetComplete("hello-world", true); err != nil {
		t.Fatal(err)
	}
	app := newApp(lessons, store)
	resizeApp(app, 90, 26)

	sendKey(app, "x")
	if !app.menu.confirmReset {
		t.Fatal("X should ask for confirmation")
	}
	view := ansi.Strip(app.View())
	if !strings.Contains(view, "Reset all progress?") {
		t.Errorf("confirmation not shown:\n%s", view)
	}
	sendKey(app, "n")
	if app.menu.confirmReset || !store.IsComplete("hello-world") {
		t.Fatal("n should cancel reset")
	}
	sendKey(app, "x")
	sendKey(app, "enter")
	if !store.IsComplete("hello-world") || app.menu.confirmReset {
		t.Fatal("enter should cancel reset without changing progress")
	}
	sendKey(app, "x")
	sendKey(app, "y")
	if store.CompletedCount() != 0 {
		t.Fatal("y should reset progress")
	}
}

func TestMenuCurrentLessonResume(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	if err := store.SetCurrent("slices"); err != nil {
		t.Fatal(err)
	}
	app := newApp(lessons, store)
	if lessons[app.menu.selected].Dir != "slices" {
		t.Fatalf("menu should resume on slices, got %s", lessons[app.menu.selected].Dir)
	}
	resizeApp(app, 80, 24)
	assertCanvas(t, app.View(), 80, 24)
}

func TestScrollDoesNotOverflow(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 60, 16)
	// Open a long lesson (range-over-iterators is long).
	for i := 0; i < 25; i++ {
		sendKey(app, "n")
	}
	// Navigate to a known long lesson.
	app.openLesson(indexOfLesson(lessons, "testing-and-benchmarking"))
	resizeApp(app, 60, 16)

	for i := 0; i < 80; i++ {
		sendKey(app, "down")
	}
	view := app.View()
	assertCanvas(t, view, 60, 16)
	// Scrolling back up must respond immediately, proving scroll is clamped.
	before := app.lesson.scroll
	sendKey(app, "up")
	if app.lesson.scroll >= before {
		t.Fatalf("scroll did not decrease from clamped maximum: before=%d after=%d", before, app.lesson.scroll)
	}
	sendKey(app, "pgdown")
	assertCanvas(t, app.View(), 60, 16)
	sendKey(app, "end")
	assertCanvas(t, app.View(), 60, 16)
}

func TestRunPaneRendersResults(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 120, 34)
	sendKey(app, "enter")

	app.lesson.runSeq++
	app.Update(runResultMsg{
		seq: app.lesson.runSeq,
		result: RunResult{
			LessonDir: "hello-world",
			Command:   "go run hello-world.go",
			Stdout:    "hello world\n",
			ExitCode:  0,
			Duration:  420_000_000,
		},
	})
	if app.lesson.pane != paneRun || app.lesson.running {
		t.Fatal("run result should open the run pane and clear running state")
	}
	view := ansi.Strip(app.View())
	for _, want := range []string{"RUN RESULT", "go run hello-world.go", "Finished in", "STDOUT", "hello world"} {
		if !strings.Contains(view, want) {
			t.Errorf("run pane missing %q:\n%s", want, view)
		}
	}

	// A stale result for another lesson must be ignored.
	app.Update(runResultMsg{
		seq:    app.lesson.runSeq + 99,
		result: RunResult{LessonDir: "values", Command: "go run values.go", ExitCode: 0},
	})
	view = ansi.Strip(app.View())
	if strings.Contains(view, "go run values.go") {
		t.Errorf("stale run result was displayed")
	}

	// Errors and timeouts are shown clearly.
	app.lesson.runSeq++
	app.Update(runResultMsg{
		seq: app.lesson.runSeq,
		result: RunResult{
			LessonDir: "hello-world",
			Command:   "go run hello-world.go",
			Stderr:    "compile error\n",
			ExitCode:  1,
			Duration:  100_000_000,
		},
	})
	view = ansi.Strip(app.View())
	if !strings.Contains(view, "Exited with status 1") || !strings.Contains(view, "STDERR") || !strings.Contains(view, "compile error") {
		t.Errorf("error result not shown clearly:\n%s", view)
	}

	// Manual lessons explain why they are not launched.
	app.lesson.runSeq++
	app.Update(runResultMsg{
		seq:    app.lesson.runSeq,
		result: RunResult{LessonDir: "hello-world", Manual: true, Note: "Needs a separate server/client."},
	})
	view = ansi.Strip(app.View())
	if !strings.Contains(view, "MANUAL EXAMPLE") || !strings.Contains(view, "Needs a separate server/client.") {
		t.Errorf("manual result not shown clearly:\n%s", view)
	}
}

func TestNarrowLayoutRevealsActivePane(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 60, 18)
	sendKey(app, "enter")
	if app.lesson.scroll != 0 {
		t.Fatalf("lesson should open at the top, scroll=%d", app.lesson.scroll)
	}

	sendKey(app, "tab")
	if app.lesson.scroll == 0 {
		t.Fatal("switching panes in stacked layout should scroll to the pane")
	}
	if app.lesson.pane != paneNotes {
		t.Fatalf("pane = %v, want notes", app.lesson.pane)
	}
	view := ansi.Strip(app.View())
	if !strings.Contains(view, "LESSON NOTES") {
		t.Errorf("notes pane should be visible after Tab:\n%s", view)
	}

	sendKey(app, "e")
	if app.lesson.pane != panePractice {
		t.Fatalf("pane = %v, want practice", app.lesson.pane)
	}
	view = ansi.Strip(app.View())
	if !strings.Contains(view, "PRACTICE") || !strings.Contains(view, "TASK") {
		t.Errorf("practice pane should be visible after E:\n%s", view)
	}

	// Scrolling back to the top shows the source again.
	sendKey(app, "home")
	view = ansi.Strip(app.View())
	if !strings.Contains(view, "SOURCE CODE") {
		t.Errorf("home should show source box:\n%s", view)
	}
}

func indexOfLesson(lessons []Lesson, dir string) int {
	for i, l := range lessons {
		if l.Dir == dir {
			return i
		}
	}
	return 0
}
