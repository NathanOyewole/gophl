package main

import (
	"fmt"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// TextEditor is a deliberately small code editor for the playground. It keeps
// text in memory only; the caller decides which temporary lesson file to run.
type TextEditor struct {
	lines     []string
	row       int
	col       int
	scrollRow int
	scrollCol int
	width     int
	height    int
}

func newTextEditor(source string) *TextEditor {
	e := &TextEditor{}
	e.SetText(source)
	return e
}

func (e *TextEditor) SetText(source string) {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	source = strings.ReplaceAll(source, "\r", "\n")
	source = strings.ReplaceAll(source, "\t", "    ")
	source = strings.TrimSuffix(source, "\n")
	if source == "" {
		e.lines = []string{""}
	} else {
		e.lines = strings.Split(source, "\n")
	}
	e.row = 0
	e.col = 0
	e.scrollRow = 0
	e.scrollCol = 0
}

func (e *TextEditor) String() string {
	text := strings.Join(e.lines, "\n")
	if text != "" {
		text += "\n"
	}
	return text
}

func (e *TextEditor) SetSize(width, height int) {
	e.width = max(1, width)
	e.height = max(1, height)
}

func (e *TextEditor) Cursor() (row, col int) {
	return e.row, e.col
}

func (e *TextEditor) clampCursor() {
	if len(e.lines) == 0 {
		e.lines = []string{""}
	}
	e.row = clampInt(e.row, 0, len(e.lines)-1)
	e.col = clampInt(e.col, 0, len([]rune(e.lines[e.row])))
}

func (e *TextEditor) insert(text string) {
	text = strings.ReplaceAll(text, "\t", "    ")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if text == "" {
		return
	}
	parts := strings.Split(text, "\n")
	line := []rune(e.lines[e.row])
	head := string(line[:e.col])
	tail := string(line[e.col:])
	first := head + parts[0]
	e.lines[e.row] = first
	insertAt := e.row + 1
	for _, part := range parts[1:] {
		e.lines = append(e.lines, "")
		copy(e.lines[insertAt+1:], e.lines[insertAt:])
		e.lines[insertAt] = part
		insertAt++
	}
	e.row = e.row + len(parts) - 1
	e.col = 0
	if len(parts) > 1 {
		e.col = len([]rune(parts[len(parts)-1]))
		e.lines[e.row] = parts[len(parts)-1] + tail
		e.col = len([]rune(parts[len(parts)-1]))
	} else {
		e.lines[e.row] = first + tail
		e.col = len([]rune(head + parts[0]))
	}
}

// Update applies an editing key. It reports whether the text changed and
// whether the key was handled.
func (e *TextEditor) Update(key tea.KeyMsg) (changed, handled bool) {
	switch key.String() {
	case "left":
		if e.col > 0 {
			e.col--
		} else if e.row > 0 {
			e.row--
			e.col = len([]rune(e.lines[e.row]))
		}
		return false, true
	case "right":
		lineLen := len([]rune(e.lines[e.row]))
		if e.col < lineLen {
			e.col++
		} else if e.row < len(e.lines)-1 {
			e.row++
			e.col = 0
		}
		return false, true
	case "up":
		e.row--
		e.clampCursor()
		return false, true
	case "down":
		e.row++
		e.clampCursor()
		return false, true
	case "home", "ctrl+a":
		e.col = 0
		return false, true
	case "end", "ctrl+e":
		e.col = len([]rune(e.lines[e.row]))
		return false, true
	case "pgup":
		e.row -= max(1, e.height-1)
		e.clampCursor()
		return false, true
	case "pgdown":
		e.row += max(1, e.height-1)
		e.clampCursor()
		return false, true
	case "backspace":
		line := []rune(e.lines[e.row])
		switch {
		case e.col > 0:
			e.lines[e.row] = string(line[:e.col-1]) + string(line[e.col:])
			e.col--
		case e.row > 0:
			prev := []rune(e.lines[e.row-1])
			e.col = len(prev)
			e.lines[e.row-1] = string(prev) + string(line)
			e.lines = append(e.lines[:e.row], e.lines[e.row+1:]...)
			e.row--
		default:
			return false, true
		}
		return true, true
	case "delete":
		line := []rune(e.lines[e.row])
		switch {
		case e.col < len(line):
			e.lines[e.row] = string(line[:e.col]) + string(line[e.col+1:])
		case e.row < len(e.lines)-1:
			e.lines[e.row] = string(line) + e.lines[e.row+1]
			e.lines = append(e.lines[:e.row+1], e.lines[e.row+2:]...)
		default:
			return false, true
		}
		return true, true
	case "enter":
		line := []rune(e.lines[e.row])
		indent := leadingSpaces(string(line[:e.col]))
		e.insert("\n" + indent)
		return true, true
	case "tab":
		e.insert("    ")
		return true, true
	case "ctrl+k":
		line := []rune(e.lines[e.row])
		if e.col < len(line) {
			e.lines[e.row] = string(line[:e.col])
			return true, true
		}
		return false, true
	}

	if key.Type == tea.KeyRunes && len(key.Runes) > 0 {
		var b strings.Builder
		for _, r := range key.Runes {
			if r == '\n' || r == '\t' {
				b.WriteRune(r)
				continue
			}
			if unicode.IsControl(r) {
				continue
			}
			b.WriteRune(r)
		}
		if b.Len() > 0 {
			e.insert(b.String())
			return true, true
		}
	}
	return false, true
}

func leadingSpaces(s string) string {
	for i, r := range s {
		if r != ' ' && r != '\t' {
			return strings.ReplaceAll(s[:i], "\t", "    ")
		}
	}
	return strings.ReplaceAll(s, "\t", "    ")
}

func (e *TextEditor) ensureVisible() {
	e.clampCursor()
	visibleRows := max(1, e.height)
	if e.row < e.scrollRow {
		e.scrollRow = e.row
	}
	if e.row >= e.scrollRow+visibleRows {
		e.scrollRow = e.row - visibleRows + 1
	}
	e.scrollRow = clampInt(e.scrollRow, 0, max(0, len(e.lines)-visibleRows))

	line := []rune(e.lines[e.row])
	cursorCell := cellWidth(string(line[:e.col]))
	codeWidth := e.codeWidth()
	if cursorCell < e.scrollCol {
		e.scrollCol = cursorCell
	}
	if cursorCell >= e.scrollCol+codeWidth {
		e.scrollCol = cursorCell - codeWidth + 1
	}
	e.scrollCol = max(0, e.scrollCol)
}

func (e *TextEditor) codeWidth() int {
	gutter := len(strconvItoa(len(e.lines))) + 2
	return max(1, e.width-gutter)
}

// ViewLines renders exactly e.height lines, including line numbers and a
// visible cursor. It is intentionally plain rather than Chroma-colored so the
// cursor position always maps unambiguously to the edited text.
func (e *TextEditor) ViewLines() []string {
	e.ensureVisible()
	height := max(1, e.height)
	out := make([]string, 0, height)
	digits := len(strconvItoa(len(e.lines)))
	gutter := digits + 2
	codeWidth := max(1, e.width-gutter)

	for i := 0; i < height; i++ {
		row := e.scrollRow + i
		if row >= len(e.lines) {
			out = append(out, padTo(stFaint.Render(spaces(gutter)), e.width))
			continue
		}
		lineNumber := stFaint
		if row == e.row {
			lineNumber = stAccent
		}
		prefix := lineNumber.Render(fmt.Sprintf("%*d", digits, row+1)) + bgSpaces(2)
		content := e.renderLine(row, codeWidth)
		out = append(out, padTo(prefix+content, e.width))
	}
	return out
}

func (e *TextEditor) renderLine(row, width int) string {
	runes := []rune(e.lines[row])
	visible, startRune, endRune := clipCells(string(runes), e.scrollCol, width)
	if row != e.row {
		return stText.Render(visible)
	}

	cursor := e.col - startRune
	visibleRunes := []rune(visible)
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(visibleRunes) {
		// The cursor is just beyond the visible text (for example at the end
		// of a long line). Render it as the next cell.
		return stText.Render(visible) + stEditorCursor.Render(" ")
	}

	var b strings.Builder
	b.WriteString(stText.Render(string(visibleRunes[:cursor])))
	if cursor < len(visibleRunes) {
		b.WriteString(stEditorCursor.Render(string(visibleRunes[cursor])))
		b.WriteString(stText.Render(string(visibleRunes[cursor+1:])))
	} else {
		b.WriteString(stEditorCursor.Render(" "))
	}
	_ = endRune
	return b.String()
}

func clipCells(text string, startCell, width int) (visible string, startRune, endRune int) {
	runes := []rune(text)
	cells := 0
	for startRune < len(runes) && cells < startCell {
		w := cellWidth(string(runes[startRune]))
		if cells+w > startCell {
			break
		}
		cells += w
		startRune++
	}
	used := 0
	endRune = startRune
	for endRune < len(runes) {
		w := cellWidth(string(runes[endRune]))
		if used+w > width {
			break
		}
		used += w
		endRune++
	}
	return string(runes[startRune:endRune]), startRune, endRune
}

func cellWidth(s string) int {
	return ansi.StringWidth(s)
}

func strconvItoa(n int) string {
	if n <= 0 {
		return "1"
	}
	return fmt.Sprintf("%d", n)
}
