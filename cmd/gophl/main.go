package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	lessons, err := loadLessons()
	if err != nil {
		fmt.Fprintln(os.Stderr, "gophl: could not load lessons:", err)
		os.Exit(1)
	}

	store := loadProgressStore()
	app := newApp(lessons, store)

	program := tea.NewProgram(app, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "gophl:", err)
		os.Exit(1)
	}
}
