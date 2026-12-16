package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type menuIntent struct {
	open  bool
	index int
	quit  bool
}

// MenuModel is the interactive lesson catalogue.
type MenuModel struct {
	lessons      []Lesson
	store        *ProgressStore
	width        int
	height       int
	selected     int
	confirmReset bool
	notice       string
}

func newMenuModel(lessons []Lesson, store *ProgressStore, width, height int) *MenuModel {
	m := &MenuModel{
		lessons: lessons,
		store:   store,
		width:   width,
		height:  height,
	}
	if store != nil && store.Data.CurrentLesson != "" {
		for i, lesson := range lessons {
			if lesson.Dir == store.Data.CurrentLesson {
				m.selected = i
				break
			}
		}
	}
	return m
}

func (m *MenuModel) Resize(width, height int) {
	m.width = width
	m.height = height
	if m.selected >= len(m.lessons) {
		m.selected = max(0, len(m.lessons)-1)
	}
}

func (m *MenuModel) SelectIndex(index int) {
	if index < 0 {
		index = 0
	}
	if index >= len(m.lessons) {
		index = len(m.lessons) - 1
	}
	m.selected = index
	m.confirmReset = false
	m.notice = ""
}

func menuContentWidth(width int) int {
	cw := width - 2
	if cw > 76 {
		cw = 76
	}
	if cw < 1 {
		cw = 1
	}
	return cw
}

func tooSmall(width, height int) bool {
	return width < 36 || height < 12
}

// menuLayout computes the menu dimensions and footer without rendering the
// whole view. It is shared by Update and View so pagination always matches
// what is on screen.
func (m *MenuModel) menuLayout() (cw, perPage int, hasTagline bool, footer []string) {
	cw = menuContentWidth(m.width)
	hasTagline = m.height >= 22

	// Footer height is needed before we know how many lessons fit, so build
	// the footer first. Its content does not depend on perPage.
	footer = m.footerLines(cw)
	fixed := 8 + len(footer)
	if hasTagline {
		fixed += 2
	}
	available := m.height - fixed
	if available < 1 {
		available = 1
	}
	perPage = available
	if perPage > 12 {
		perPage = 12
	}
	if perPage < 1 {
		perPage = 1
	}
	return cw, perPage, hasTagline, footer
}

func (m *MenuModel) perPage() int {
	_, perPage, _, _ := m.menuLayout()
	return perPage
}

func (m *MenuModel) Update(msg tea.Msg) (tea.Cmd, menuIntent) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return nil, menuIntent{}
	}
	k := key.String()

	if m.confirmReset {
		if k == "y" || k == "Y" {
			if m.store == nil {
				m.notice = "Progress storage is unavailable."
			} else if err := m.store.Reset(); err != nil {
				m.notice = "Could not reset progress: " + err.Error()
			} else {
				m.notice = ""
			}
		}
		// Any other key cancels, so Enter or a stray key can never wipe
		// progress by accident.
		m.confirmReset = false
		return nil, menuIntent{}
	}

	perPage := m.perPage()
	total := len(m.lessons)
	if total == 0 {
		if k == "q" || k == "Q" {
			return nil, menuIntent{quit: true}
		}
		return nil, menuIntent{}
	}

	switch k {
	case "q", "Q":
		return nil, menuIntent{quit: true}
	case "up", "k":
		if m.selected > 0 {
			m.selected--
		} else {
			m.selected = total - 1
		}
	case "down", "j":
		if m.selected < total-1 {
			m.selected++
		} else {
			m.selected = 0
		}
	case "n", "N", "right", "l":
		page := m.selected / perPage
		totalPages := (total + perPage - 1) / perPage
		if page < totalPages-1 {
			m.selected = (page + 1) * perPage
		}
	case "p", "P", "left", "h":
		page := m.selected / perPage
		if page > 0 {
			m.selected = (page - 1) * perPage
		}
	case "home", "g":
		m.selected = 0
	case "end", "G":
		m.selected = total - 1
	case "enter":
		return nil, menuIntent{open: true, index: m.selected}
	case "x", "X":
		m.confirmReset = true
	}
	return nil, menuIntent{}
}

func (m *MenuModel) completedCount() int {
	if m.store == nil {
		return 0
	}
	count := 0
	for _, lesson := range m.lessons {
		if m.store.IsComplete(lesson.Dir) {
			count++
		}
	}
	return count
}

func (m *MenuModel) footerLines(cw int) []string {
	if m.confirmReset {
		text := stWarning.Render("Reset all progress? Press y to confirm, any other key cancels.")
		return centerWrapLines(text, cw)
	}
	hints := []keyHint{
		{"↑↓", "Navigate"},
		{"Enter", "Open"},
		{"N/P", "Page"},
		{"X", "Reset"},
		{"Q", "Quit"},
	}
	return renderHints(hints, cw)
}

func (m *MenuModel) View() string {
	if tooSmall(m.width, m.height) || len(m.lessons) == 0 {
		return renderCanvas(tooSmallLines(m.width, m.height, "Q  Quit"), m.width, m.height)
	}

	cw, perPage, hasTagline, footer := m.menuLayout()
	total := len(m.lessons)
	page := m.selected / perPage
	totalPages := (total + perPage - 1) / perPage
	start := page * perPage
	end := min(start+perPage, total)

	lines := make([]string, 0, m.height)
	lines = append(lines, centerInWidth(stTitle.Render("GOPHL"), cw))
	lines = append(lines, centerInWidth(stAccent.Render("LEARN GO BY EXAMPLE"), cw))
	if hasTagline {
		lines = append(lines, centerInWidth(stMuted.Render("Your interactive Go companion."), cw))
		lines = append(lines, bgSpaces(cw))
	}

	completed := m.completedCount()
	pct := 0
	if total > 0 {
		pct = completed * 100 / total
	}
	progress := fmt.Sprintf("%d / %d complete (%d%%)", completed, total, pct)
	if cw >= 56 {
		barWidth := 18
		filled := 0
		if total > 0 {
			filled = completed * barWidth / total
		}
		bar := stAccent.Render(strings.Repeat("█", filled)) +
			stFaint.Render(strings.Repeat("░", barWidth-filled))
		progressLine := stMuted.Render("PROGRESS  ") + bar + stMuted.Render("  "+progress)
		lines = append(lines, centerInWidth(progressLine, cw))
	} else {
		lines = append(lines, centerInWidth(stMuted.Render("PROGRESS  "+progress), cw))
	}

	innerWidth := cw - 4
	rows := make([]string, 0, perPage)
	for i := start; i < end; i++ {
		lesson := m.lessons[i]
		isDone := m.store != nil && m.store.IsComplete(lesson.Dir)
		num := fmt.Sprintf("%02d", i+1)

		if i == m.selected {
			marker := stSelectedAccent.Render("›")
			check := stSelectedMuted.Render(" ")
			if isDone {
				check = stSelectedAccent.Render("✓")
			}
			rest := stSelected.Render(" " + num + "  " + lesson.Title)
			row := marker + " " + check + rest
			row = truncateANSI(row, innerWidth)
			if w := ansi.StringWidth(row); w < innerWidth {
				row += stSelected.Render(spaces(innerWidth - w))
			}
			rows = append(rows, row)
		} else {
			marker := " "
			check := " "
			if isDone {
				check = stSuccess.Render("✓")
			}
			row := marker + " " + check + " " + stFaint.Render(num) + "  " + stText.Render(lesson.Title)
			rows = append(rows, padTo(row, innerWidth))
		}
	}
	for len(rows) < perPage {
		rows = append(rows, padTo("", innerWidth))
	}

	lines = append(lines, renderBox("LESSONS", rows, cw, perPage+2)...)
	lines = append(lines, bgSpaces(cw))

	pageInfo := fmt.Sprintf("PAGE %d / %d  ·  %d LESSONS", page+1, totalPages, total)
	stage := m.lessons[m.selected].Stage
	candidate := pageInfo + "  ·  " + strings.ToUpper(stage)
	var pageLine string
	if ansi.StringWidth(candidate) <= cw {
		pageLine = stMuted.Render(pageInfo) + stMuted.Render("  ·  ") + stFaint.Render(strings.ToUpper(stage))
	} else {
		pageLine = stMuted.Render(pageInfo)
	}
	lines = append(lines, centerInWidth(pageLine, cw))

	if m.notice != "" {
		lines = append(lines, centerInWidth(stWarning.Render(m.notice), cw))
	} else {
		lines = append(lines, bgSpaces(cw))
	}

	lines = append(lines, footer...)

	return renderCanvas(lines, m.width, m.height)
}

func centerWrapLines(s string, width int) []string {
	wrapped := wrapANSI(s, width)
	out := make([]string, 0, len(wrapped))
	for _, line := range wrapped {
		out = append(out, centerInWidth(line, width))
	}
	return out
}

func tooSmallLines(width, height int, hint string) []string {
	lines := []string{
		stTitle.Render("GOPHL"),
		"",
		stWarning.Render("Terminal too small"),
		stMuted.Render(fmt.Sprintf("Need at least 36 x 12 (current %d x %d)", width, height)),
		stMuted.Render("Resize the window to continue."),
	}
	if hint != "" {
		lines = append(lines, "", stMuted.Render(hint))
	}
	return lines
}

type keyHint struct {
	key   string
	label string
}

// renderHints packs key hints into centered lines no wider than width.
func renderHints(hints []keyHint, width int) []string {
	sep := "   "
	var lines []string
	var current strings.Builder
	currentWidth := 0

	flush := func() {
		if current.Len() == 0 {
			return
		}
		lines = append(lines, centerInWidth(current.String(), width))
		current.Reset()
		currentWidth = 0
	}

	for _, hint := range hints {
		seg := stAccent.Render(hint.key) + stMuted.Render(" "+hint.label)
		segWidth := ansi.StringWidth(seg)
		add := segWidth
		if current.Len() > 0 {
			add += len(sep)
		}
		if current.Len() > 0 && currentWidth+add > width {
			flush()
			add = segWidth
		}
		if current.Len() > 0 {
			current.WriteString(sep)
		}
		current.WriteString(seg)
		currentWidth += add
	}
	flush()
	if len(lines) == 0 {
		lines = append(lines, centerInWidth("", width))
	}
	return lines
}
