package main

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func spaces(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(" ", n)
}

func bgSpaces(n int) string {
	if n <= 0 {
		return ""
	}
	return stBG.Render(spaces(n))
}

// truncateANSI cuts a styled string to fit width cells.
func truncateANSI(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= width {
		return s
	}
	return ansi.Truncate(s, width, "")
}

// padTo fills a styled line to exactly width cells, preserving ANSI styling.
func padTo(s string, width int) string {
	if width <= 0 {
		return ""
	}
	w := ansi.StringWidth(s)
	if w > width {
		s = truncateANSI(s, width)
		w = width
	}
	return s + bgSpaces(width-w)
}

// centerInWidth centers a styled line within width cells and pads both sides
// with the canvas background.
func centerInWidth(s string, width int) string {
	if width <= 0 {
		return ""
	}
	w := ansi.StringWidth(s)
	if w > width {
		s = truncateANSI(s, width)
		w = width
	}
	left := (width - w) / 2
	right := width - w - left
	return bgSpaces(left) + s + bgSpaces(right)
}

// wrapANSI wraps styled text to width cells at word boundaries. It always
// returns at least one line.
func wrapANSI(s string, width int) []string {
	width = max(1, width)
	if s == "" {
		return []string{""}
	}
	if ansi.StringWidth(s) <= width {
		return []string{s}
	}
	wrapped := ansi.Wrap(s, width, " ")
	lines := strings.Split(wrapped, "\n")
	// Guard against any line that still exceeds the width.
	var out []string
	for _, line := range lines {
		if ansi.StringWidth(line) <= width {
			out = append(out, line)
			continue
		}
		out = append(out, strings.Split(ansi.Hardwrap(line, width, true), "\n")...)
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

// wrapHard wraps a single styled line without preferring word boundaries; used
// for code and preformatted output where spaces are meaningful.
func wrapHard(s string, width int, preserveSpace bool) []string {
	width = max(1, width)
	if s == "" {
		return []string{""}
	}
	if ansi.StringWidth(s) <= width {
		return []string{s}
	}
	wrapped := ansi.Hardwrap(s, width, preserveSpace)
	lines := strings.Split(wrapped, "\n")
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

// wrapPlainText wraps unstyled text on word boundaries and returns plain lines.
func wrapPlainText(s string, width int) []string {
	width = max(1, width)
	if s == "" {
		return []string{""}
	}
	return strings.Split(ansi.Wrap(s, width, " "), "\n")
}

// renderCanvas places a block of lines on a full-screen dark canvas, centered
// horizontally and vertically. Every cell is painted so the interface stays
// consistent regardless of the terminal's own background.
func renderCanvas(lines []string, width, height int) string {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	blank := bgSpaces(width)
	out := make([]string, height)
	for i := range out {
		out[i] = blank
	}

	top := 0
	if len(lines) < height {
		top = (height - len(lines)) / 2
	}

	for i, line := range lines {
		row := top + i
		if row >= height {
			break
		}
		w := ansi.StringWidth(line)
		if w > width {
			line = truncateANSI(line, width)
			w = width
		}
		left := (width - w) / 2
		right := width - w - left
		out[row] = bgSpaces(left) + line + bgSpaces(right)
	}
	return strings.Join(out, "\n")
}

// boxTitle renders the top border of a rounded box containing a title and an
// optional right-aligned suffix such as a scroll position.
func boxTitle(title, suffix string, width int) string {
	if width < 4 {
		return stBorder.Render(strings.Repeat("─", max(0, width)))
	}

	// "╭─ title ───...───╮" has 5 fixed cells around the title.
	if suffix != "" {
		maxSuffix := width - 13
		if maxSuffix >= 4 {
			suffixText := truncateANSI(stFaint.Render(suffix), maxSuffix)
			suffixW := ansi.StringWidth(suffixText)
			maxTitle := width - 9 - suffixW
			if maxTitle >= 4 {
				titleText := truncateANSI(stAccent.Render(title), maxTitle)
				titleW := ansi.StringWidth(titleText)
				dashes := max(1, width-8-titleW-suffixW)
				return stBorder.Render("╭─ ") + titleText +
					stBorder.Render(" "+strings.Repeat("─", dashes)+" ") +
					suffixText + stBorder.Render(" ─╮")
			}
		}
	}

	maxTitle := width - 5
	if maxTitle < 1 {
		maxTitle = 1
	}
	titleText := truncateANSI(stAccent.Render(title), maxTitle)
	titleW := ansi.StringWidth(titleText)
	dashes := max(0, width-5-titleW)
	return stBorder.Render("╭─ ") + titleText + stBorder.Render(" "+strings.Repeat("─", dashes)+"╮")
}

// renderBox renders a bordered panel with exact dimensions. Content is padded
// or clipped to the inner height; callers pass already-wrapped lines.
func renderBox(title string, content []string, width, height int) []string {
	return renderBoxTitled(title, "", content, width, height)
}

func renderBoxTitled(title, suffix string, content []string, width, height int) []string {
	if width < 6 {
		width = 6
	}
	if height < 2 {
		height = 2
	}
	innerWidth := width - 4
	innerHeight := height - 2

	out := make([]string, 0, height)
	out = append(out, boxTitle(title, suffix, width))

	for i := 0; i < innerHeight; i++ {
		line := ""
		if i < len(content) {
			line = content[i]
		}
		out = append(out, stBorder.Render("│")+" "+padTo(line, innerWidth)+" "+stBorder.Render("│"))
	}

	out = append(out, stBorder.Render("╰"+strings.Repeat("─", width-2)+"╯"))
	return out
}

// scrollBounds clamps an offset for a list of total lines in a window.
func scrollBounds(offset, total, window int) int {
	maxOffset := total - window
	if maxOffset < 0 {
		maxOffset = 0
	}
	if offset < 0 {
		return 0
	}
	if offset > maxOffset {
		return maxOffset
	}
	return offset
}

func sliceWindow(lines []string, offset, window int) []string {
	offset = scrollBounds(offset, len(lines), window)
	if offset >= len(lines) {
		return nil
	}
	end := offset + window
	if end > len(lines) {
		end = len(lines)
	}
	return lines[offset:end]
}

// renderModal places an opaque block of lines on top of an already-rendered
// full-screen canvas. The base is preserved around the modal, while the modal
// itself must provide its own background.
func renderModal(base []string, modal []string, width, height int) string {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}

	rows := make([]string, height)
	for i := range rows {
		if i < len(base) {
			rows[i] = padTo(base[i], width)
		} else {
			rows[i] = bgSpaces(width)
		}
	}
	if len(modal) == 0 {
		return strings.Join(rows, "\n")
	}

	modalWidth := 0
	for _, line := range modal {
		if w := ansi.StringWidth(line); w > modalWidth {
			modalWidth = w
		}
	}
	if modalWidth > width {
		modalWidth = width
	}
	top := max(0, (height-len(modal))/2)
	left := max(0, (width-modalWidth)/2)

	for i, line := range modal {
		row := top + i
		if row >= height {
			break
		}
		line = padTo(truncateANSI(line, modalWidth), modalWidth)
		prefix := truncateANSI(rows[row], left)
		if w := ansi.StringWidth(prefix); w < left {
			prefix += bgSpaces(left - w)
		}
		right := width - left - modalWidth
		if right < 0 {
			right = 0
		}
		rows[row] = prefix + line + bgSpaces(right)
	}
	return strings.Join(rows, "\n")
}
