package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func openSearch(t *testing.T, app *App) {
	t.Helper()
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	if app.search == nil || !app.search.active {
		t.Fatal("search did not open")
	}
}

func typeSearch(app *App, query string) {
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(query)})
}

func TestSearchMatchesTitlesConceptsAndStages(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 100, 30)
	openSearch(t, app)

	if len(app.search.results) != len(lessons) {
		t.Fatalf("empty search shows %d lessons, want %d", len(app.search.results), len(lessons))
	}
	typeSearch(app, "channel")
	if len(app.search.results) == 0 {
		t.Fatal("channel search returned no results")
	}
	first := lessons[app.search.results[0].LessonIndex]
	if !strings.Contains(strings.ToLower(first.Title+" "+strings.Join(first.Concepts, " ")), "channel") {
		t.Fatalf("unexpected first channel result: %s", first.Title)
	}
	view := ansi.Strip(app.View())
	if !strings.Contains(view, "SEARCH") {
		t.Fatalf("search overlay not rendered:\n%s", view)
	}

	// Clear and search by stage.
	app.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	typeSearch(app, "concurrency")
	if len(app.search.results) < 10 {
		t.Fatalf("concurrency stage search returned %d results", len(app.search.results))
	}
	for _, result := range app.search.results {
		if lessons[result.LessonIndex].Stage != "Concurrency" {
			t.Fatalf("concurrency search included %s (%s)", lessons[result.LessonIndex].Title, lessons[result.LessonIndex].Stage)
		}
	}

	// Search a concept phrase that is not in any title.
	app.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	typeSearch(app, "comma-ok")
	found := false
	for _, result := range app.search.results {
		if lessons[result.LessonIndex].Dir == "maps" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("concept search did not find maps/comma-ok")
	}
}

func TestSearchNavigationAndOpen(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 110, 32)
	openSearch(t, app)
	typeSearch(app, "channel")
	if len(app.search.results) < 2 {
		t.Fatalf("need at least two results, got %d", len(app.search.results))
	}
	first := app.search.results[0].LessonIndex
	app.Update(tea.KeyMsg{Type: tea.KeyDown})
	if app.search.selected != 1 {
		t.Fatalf("search selection = %d, want 1", app.search.selected)
	}
	app.Update(tea.KeyMsg{Type: tea.KeyUp})
	if app.search.selected != 0 {
		t.Fatalf("search selection = %d, want 0", app.search.selected)
	}
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if app.search != nil {
		t.Fatal("search should close after opening a result")
	}
	if app.screen != screenLesson || app.lesson.Index() != first {
		t.Fatalf("opened lesson %d, want %d", app.lesson.Index(), first)
	}
}

func TestSearchEscapeRestoresPreviousState(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	resizeApp(app, 100, 30)

	// Menu selection survives opening and cancelling search.
	app.menu.SelectIndex(6)
	openSearch(t, app)
	typeSearch(app, "channel")
	app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if app.search != nil {
		t.Fatal("esc should close search")
	}
	if app.screen != screenMenu || app.menu.selected != 6 {
		t.Fatalf("menu state changed after search: screen=%v selected=%d", app.screen, app.menu.selected)
	}

	// Reader state survives opening and cancelling search.
	sendKey(app, "enter")
	readerIndex := app.lesson.Index()
	openSearch(t, app)
	typeSearch(app, "maps")
	app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if app.screen != screenLesson || app.lesson.Index() != readerIndex {
		t.Fatalf("reader state changed after search: screen=%v lesson=%d want=%d", app.screen, app.lesson.Index(), readerIndex)
	}

	// Opening a search result from the reader switches the lesson in place.
	openSearch(t, app)
	typeSearch(app, "maps")
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if app.screen != screenLesson || app.lessons[app.lesson.Index()].Dir != "maps" {
		t.Fatalf("search from reader did not open maps: %s", app.lessons[app.lesson.Index()].Dir)
	}
}

func TestSearchLayoutAcrossSizes(t *testing.T) {
	lessons := testLessons(t)
	store := testStore(t)
	app := newApp(lessons, store)
	for _, size := range [][2]int{{120, 40}, {80, 24}, {60, 20}, {40, 12}, {36, 12}, {20, 5}} {
		resizeApp(app, size[0], size[1])
		openSearch(t, app)
		typeSearch(app, "go")
		view := app.View()
		assertCanvas(t, view, size[0], size[1])
		app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}
}

func TestHighlightMatches(t *testing.T) {
	styled := highlightMatches("Concurrency", stText, stSearchMatch, []string{"conc"})
	plain := ansi.Strip(styled)
	if plain != "Concurrency" {
		t.Fatalf("highlight changed text: %q", plain)
	}
	marks := matchPositions("Concurrency", []string{"conc"})
	if len(marks) != len([]rune("Concurrency")) {
		t.Fatalf("mark count = %d", len(marks))
	}
	for i := 0; i < 4; i++ {
		if !marks[i] {
			t.Fatalf("rune %d should be marked: %v", i, marks)
		}
	}
	if marks[4] {
		t.Fatalf("unmatched rune should not be marked: %v", marks)
	}
}

func TestFuzzyScore(t *testing.T) {
	if _, _, ok := fuzzyScore("Hello World", "hlo"); !ok {
		t.Fatal("subsequence should match")
	}
	if _, _, ok := fuzzyScore("Hello World", "xyz"); ok {
		t.Fatal("unrelated query should not match")
	}
	sub, _, _ := fuzzyScore("Concurrency", "concurrency")
	fuzzy, _, _ := fuzzyScore("Concurrency", "cncrrncy")
	if sub <= fuzzy {
		t.Fatalf("substring score %d should beat subsequence %d", sub, fuzzy)
	}
}
