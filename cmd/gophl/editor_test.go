package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func keyMsg(key string) tea.KeyMsg {
	switch key {
	case "left":
		return tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "home":
		return tea.KeyMsg{Type: tea.KeyHome}
	case "end":
		return tea.KeyMsg{Type: tea.KeyEnd}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case "delete":
		return tea.KeyMsg{Type: tea.KeyDelete}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
}

func editKey(e *TextEditor, key string) {
	e.Update(keyMsg(key))
}

func TestTextEditorInsertAndNavigation(t *testing.T) {
	e := newTextEditor("abc\ndef")
	e.SetSize(20, 4)

	editKey(e, "X")
	if e.String() != "Xabc\ndef\n" {
		t.Fatalf("insert at start = %q", e.String())
	}
	editKey(e, "end")
	editKey(e, "Y")
	if e.String() != "XabcY\ndef\n" {
		t.Fatalf("insert at end = %q", e.String())
	}
	editKey(e, "enter")
	editKey(e, "Z")
	if e.String() != "XabcY\nZ\ndef\n" {
		t.Fatalf("insert newline = %q", e.String())
	}
	editKey(e, "up")
	editKey(e, "home")
	editKey(e, "delete")
	if !strings.HasPrefix(e.String(), "abcY") {
		t.Fatalf("delete at start = %q", e.String())
	}
	editKey(e, "end")
	editKey(e, "backspace")
	if !strings.HasPrefix(e.String(), "abc\n") {
		t.Fatalf("backspace at end = %q", e.String())
	}
}

func TestTextEditorExpandsTabsAndSplitsPaste(t *testing.T) {
	e := newTextEditor("package main\n")
	editKey(e, "tab")
	editKey(e, "fmt.Println()")
	if !strings.Contains(e.String(), "    fmt.Println()") {
		t.Fatalf("tab was not expanded: %q", e.String())
	}
	e.SetText("one\ntwo")
	e.SetSize(10, 2)
	editKey(e, "home")
	e.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a\nb")})
	lines := strings.Split(strings.TrimSuffix(e.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("paste produced %d lines: %q", len(lines), e.String())
	}
	if lines[0] != "a" || lines[1] != "bone" || lines[2] != "two" {
		t.Fatalf("paste result = %q", e.String())
	}
}

func TestTextEditorViewFitsSize(t *testing.T) {
	e := newTextEditor("one\ntwo\nthree\nfour\nfive\nsix")
	e.SetSize(14, 3)
	lines := e.ViewLines()
	if len(lines) != 3 {
		t.Fatalf("view lines = %d, want 3", len(lines))
	}
	for i, line := range lines {
		if w := ansiWidth(line); w > 14 {
			t.Fatalf("line %d width %d > 14: %q", i, w, line)
		}
	}
}

func ansiWidth(s string) int {
	return cellWidth(s)
}
