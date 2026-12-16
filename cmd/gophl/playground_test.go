package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestPlaygroundEditorPreservesDraft(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 120, 36)
	sendKey(app, "enter")

	original := app.lesson.currentSource()
	sendKey(app, "ctrl+e")
	if !app.lesson.editorMode {
		t.Fatal("Ctrl+E should open the playground editor")
	}
	view := ansi.Strip(app.View())
	if !strings.Contains(view, "PLAYGROUND") || !strings.Contains(view, "TEMPORARY COPY") {
		t.Fatalf("editor modal not rendered:\n%s", view)
	}

	// Type at the start of the file, then close and reopen the editor.
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("// note\n")})
	if !app.lesson.hasDraft() {
		t.Fatal("typing should create a draft")
	}
	sendKey(app, "esc")
	if app.lesson.editorMode {
		t.Fatal("Esc should close the editor")
	}
	if !strings.Contains(app.lesson.currentSource(), "// note") {
		t.Fatal("draft was not preserved after closing the editor")
	}
	sendKey(app, "ctrl+e")
	if !strings.Contains(app.lesson.editor.String(), "// note") {
		t.Fatal("editor did not reopen with the draft")
	}

	// Reset restores the embedded source exactly.
	sendKey(app, "ctrl+r")
	if app.lesson.hasDraft() {
		t.Fatal("Ctrl+R should discard the draft")
	}
	if app.lesson.currentSource() != original {
		t.Fatalf("reset source differs:\n%q\n%q", app.lesson.currentSource(), original)
	}
	sendKey(app, "esc")
	if strings.Contains(app.lesson.currentSource(), "// note") {
		t.Fatal("reset draft leaked into the source pane")
	}

	// Opening and closing the editor without typing must not create a draft.
	sendKey(app, "ctrl+e")
	sendKey(app, "esc")
	if app.lesson.hasDraft() {
		t.Fatal("untouched editor should not create a draft")
	}
}

func TestEditorLayoutAcrossSizes(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	for _, size := range [][2]int{{120, 40}, {80, 24}, {60, 20}, {40, 12}, {36, 12}} {
		resizeApp(app, size[0], size[1])
		if app.screen != screenLesson {
			sendKey(app, "enter")
		}
		sendKey(app, "ctrl+e")
		if !app.lesson.editorMode {
			t.Fatalf("%dx%d: editor did not open", size[0], size[1])
		}
		assertCanvas(t, app.View(), size[0], size[1])
		sendKey(app, "esc")
	}
}

func TestValidationFailureShowsDiff(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 120, 40)

	// hello-world expects the exercise greeting. Keep the original output but
	// mark the copy as changed so validation reaches the output comparison.
	index := lessonIndexByDir(lessons, "hello-world")
	app.openLesson(index)
	app.lesson.setDraft(app.lesson.currentSource() + "\n// practice\n")
	cmd := sendKey(app, "v")
	if cmd == nil {
		t.Fatal("V should start validation")
	}
	app.Update(cmd())
	result := app.lesson.validation
	if result == nil || result.Passed {
		t.Fatalf("expected failed validation, got %+v", result)
	}
	if len(result.Diff) == 0 {
		t.Fatal("failed output validation should include a diff")
	}
	app.Update(tea.KeyMsg{Type: tea.KeyEnd})
	view := ansi.Strip(app.View())
	if !strings.Contains(view, "EXPECTED VS ACTUAL") {
		t.Fatalf("validation diff not rendered:\n%s", view)
	}
	if store.IsExerciseComplete("hello-world") {
		t.Fatal("failed validation must not complete the exercise")
	}
}

func TestMenuFiltersBookmarksAndStages(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 120, 40)

	// Bookmark the first lesson.
	app.menu.SelectIndex(0)
	sendKey(app, "b")
	if !store.IsBookmarked(lessons[0].Dir) {
		t.Fatal("B should bookmark the selected lesson")
	}

	// Cycle All -> Incomplete -> Completed -> Bookmarked.
	for i := 0; i < 3; i++ {
		sendKey(app, "f")
	}
	if app.menu.filter != filterBookmarked {
		t.Fatalf("filter = %v, want bookmarked", app.menu.filter)
	}
	visible := app.menu.visibleIndices()
	if len(visible) != 1 || visible[0] != 0 {
		t.Fatalf("bookmarked filter visible = %v, want [0]", visible)
	}

	// Completed filter follows the store.
	sendKey(app, "f") // back to All
	if app.menu.filter != filterAll {
		t.Fatalf("filter did not wrap to all: %v", app.menu.filter)
	}
	if err := store.SetComplete(lessons[1].Dir, true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		sendKey(app, "f")
	}
	if app.menu.filter != filterCompleted {
		t.Fatalf("filter = %v, want completed", app.menu.filter)
	}
	visible = app.menu.visibleIndices()
	if len(visible) != 1 || visible[0] != 1 {
		t.Fatalf("completed filter visible = %v, want [1]", visible)
	}

	// The stage filter keeps only lessons in the selected stage.
	app.menu.filter = filterAll
	app.menu.SelectIndex(4)
	for app.menu.stageFilter != "Concurrency" {
		sendKey(app, "s")
	}
	visible = app.menu.visibleIndices()
	if len(visible) == 0 {
		t.Fatal("concurrency stage filter returned no lessons")
	}
	for _, index := range visible {
		if lessons[index].Stage != "Concurrency" {
			t.Fatalf("stage filter leaked %s (%s)", lessons[index].Title, lessons[index].Stage)
		}
	}
}

func TestNextRecommendedLesson(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 120, 40)

	for i := 0; i < 3; i++ {
		if err := store.SetComplete(lessons[i].Dir, true); err != nil {
			t.Fatal(err)
		}
	}
	app.menu.SelectIndex(1)
	sendKey(app, "ctrl+n")
	if app.screen != screenLesson || app.lesson.Index() != 3 {
		t.Fatalf("recommended lesson = %d, want 3", app.lesson.Index())
	}

	// From the reader, Ctrl+N advances to the next incomplete lesson.
	sendKey(app, "ctrl+n")
	if app.lesson.Index() != 4 {
		t.Fatalf("reader recommended lesson = %d, want 4", app.lesson.Index())
	}

	// When everything is complete, it advances from the current lesson.
	for _, lesson := range lessons {
		if err := store.SetComplete(lesson.Dir, true); err != nil {
			t.Fatal(err)
		}
	}
	current := app.lesson.Index()
	sendKey(app, "ctrl+n")
	want := (current + 1) % len(lessons)
	if app.lesson.Index() != want {
		t.Fatalf("wrapped recommended lesson = %d, want %d", app.lesson.Index(), want)
	}
}

func lessonIndexByDir(lessons []Lesson, dir string) int {
	for i, lesson := range lessons {
		if lesson.Dir == dir {
			return i
		}
	}
	return -1
}
