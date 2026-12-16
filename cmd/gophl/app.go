package main

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type appScreen int

const (
	screenMenu appScreen = iota
	screenLesson
)

// App is the root Bubble Tea model. It owns shared state and routes messages
// between the menu, lesson reader, search palette, and playground editor.
type App struct {
	lessons []Lesson
	store   *ProgressStore
	width   int
	height  int
	screen  appScreen
	menu    *MenuModel
	lesson  *LessonModel
	search  *SearchModel
	drafts  map[string]string
}

type runResultMsg struct {
	seq    int
	result RunResult
}

type validationResultMsg struct {
	seq    int
	result ValidationResult
}

func newApp(lessons []Lesson, store *ProgressStore) *App {
	app := &App{
		lessons: lessons,
		store:   store,
		width:   80,
		height:  24,
		screen:  screenMenu,
		drafts:  make(map[string]string),
	}
	app.menu = newMenuModel(lessons, store, app.width, app.height)
	return app
}

func (a *App) Init() tea.Cmd {
	return nil
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.menu.Resize(msg.Width, msg.Height)
		if a.lesson != nil {
			a.lesson.Resize(msg.Width, msg.Height)
		}
		if a.search != nil {
			a.search.Resize(msg.Width, msg.Height)
		}
		return a, nil

	case runResultMsg:
		if a.screen == screenLesson && a.lesson != nil {
			a.lesson.HandleRunResult(msg)
		}
		return a, nil

	case validationResultMsg:
		if a.screen == screenLesson && a.lesson != nil {
			a.lesson.HandleValidationResult(msg)
		}
		return a, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return a, tea.Quit
		}
		if a.search != nil && a.search.active {
			intent, _ := a.search.Update(msg)
			switch {
			case intent.close:
				a.search.active = false
				a.search = nil
			case intent.open:
				a.openSearchResult(intent.index)
			}
			return a, nil
		}
		if msg.Type == tea.KeyRunes && len(msg.Runes) > 0 &&
			msg.Runes[0] == '/' && !a.editorActive() {
			a.search = newSearchModel(a.lessons, a.store, a.width, a.height)
			a.search.active = true
			if len(msg.Runes) > 1 {
				// Fast typing or a paste may arrive as one rune sequence.
				a.search.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: msg.Runes[1:]})
			}
			return a, nil
		}
	}

	if a.screen == screenLesson && a.lesson != nil {
		cmd, intent := a.lesson.Update(msg)
		if intent.back {
			index := a.lesson.Index()
			a.screen = screenMenu
			a.menu.SelectIndex(index)
			a.menu.normalizeSelection()
			return a, cmd
		}
		if intent.quit {
			return a, tea.Quit
		}
		return a, cmd
	}

	cmd, intent := a.menu.Update(msg)
	if intent.quit {
		return a, tea.Quit
	}
	if intent.open {
		a.openLesson(intent.index)
	}
	return a, cmd
}

func (a *App) editorActive() bool {
	return a.screen == screenLesson && a.lesson != nil && a.lesson.editorMode
}

func (a *App) openSearchResult(index int) {
	a.search = nil
	if a.screen == screenLesson && a.lesson != nil {
		a.lesson.openIndex(index)
		return
	}
	a.openLesson(index)
}

func (a *App) openLesson(index int) {
	if index < 0 || index >= len(a.lessons) {
		return
	}
	a.lesson = newLessonModel(a.lessons, index, a.store, a.drafts, a.width, a.height)
	a.screen = screenLesson
}

func (a *App) View() string {
	base := a.menu.View()
	if a.screen == screenLesson && a.lesson != nil {
		base = a.lesson.View()
	}
	if a.screen == screenLesson && a.lesson != nil && a.lesson.editorMode {
		return renderModal(strings.Split(base, "\n"), a.lesson.EditorView(), a.width, a.height)
	}
	if a.search != nil && a.search.active {
		return renderModal(strings.Split(base, "\n"), strings.Split(a.search.View(), "\n"), a.width, a.height)
	}
	return base
}
