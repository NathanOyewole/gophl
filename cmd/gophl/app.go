package main

import tea "github.com/charmbracelet/bubbletea"

type appScreen int

const (
	screenMenu appScreen = iota
	screenLesson
)

// App is the root Bubble Tea model. It owns shared state and routes messages
// between the menu and the lesson reader.
type App struct {
	lessons []Lesson
	store   *ProgressStore
	width   int
	height  int
	screen  appScreen
	menu    *MenuModel
	lesson  *LessonModel
}

type runResultMsg struct {
	seq    int
	result RunResult
}

func newApp(lessons []Lesson, store *ProgressStore) *App {
	app := &App{
		lessons: lessons,
		store:   store,
		width:   80,
		height:  24,
		screen:  screenMenu,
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
		return a, nil

	case runResultMsg:
		if a.screen == screenLesson && a.lesson != nil {
			a.lesson.HandleRunResult(msg)
		}
		return a, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return a, tea.Quit
		}
	}

	if a.screen == screenLesson && a.lesson != nil {
		cmd, intent := a.lesson.Update(msg)
		if intent.back {
			index := a.lesson.Index()
			a.screen = screenMenu
			a.menu.SelectIndex(index)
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

func (a *App) openLesson(index int) {
	if index < 0 || index >= len(a.lessons) {
		return
	}
	a.lesson = newLessonModel(a.lessons, index, a.store, a.width, a.height)
	a.screen = screenLesson
}

func (a *App) View() string {
	if a.screen == screenLesson && a.lesson != nil {
		return a.lesson.View()
	}
	return a.menu.View()
}
