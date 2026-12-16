package main

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type paneMode int

const (
	paneOutput paneMode = iota
	paneNotes
	panePractice
	paneRun
)

type lessonIntent struct {
	back bool
	quit bool
}

// LessonModel is the interactive lesson reader.
type LessonModel struct {
	lessons     []Lesson
	lesson      Lesson
	index       int
	store       *ProgressStore
	drafts      map[string]string
	width       int
	height      int
	sourceLines []string
	pane        paneMode
	scroll      int
	running     bool
	runSeq      int
	runResult   *RunResult
	validating  bool
	validateSeq int
	validation  *ValidationResult
	notice      string
	editorMode  bool
	editorDirty bool
	editor      *TextEditor
}

func newLessonModel(lessons []Lesson, index int, store *ProgressStore, drafts map[string]string, width, height int) *LessonModel {
	if index < 0 {
		index = 0
	}
	if index >= len(lessons) {
		index = len(lessons) - 1
	}
	if drafts == nil {
		drafts = make(map[string]string)
	}
	m := &LessonModel{
		lessons: lessons,
		index:   index,
		store:   store,
		drafts:  drafts,
		width:   width,
		height:  height,
		pane:    paneOutput,
	}
	m.loadCurrent()
	return m
}

func (m *LessonModel) loadCurrent() {
	m.lesson = m.lessons[m.index]
	m.sourceLines = highlightGo(m.currentSource())
	m.editor = newTextEditor(m.currentSource())
	m.editorMode = false
	m.scroll = 0
	m.pane = paneOutput
	m.running = false
	m.runResult = nil
	m.runSeq++
	m.validating = false
	m.validation = nil
	m.validateSeq++
	m.notice = ""
	if m.store != nil {
		if err := m.store.SetCurrent(m.lesson.Dir); err != nil {
			m.notice = "Could not save progress: " + err.Error()
		}
	}
}

func (m *LessonModel) currentSource() string {
	if m.drafts != nil {
		if source, ok := m.drafts[m.lesson.Dir]; ok {
			return source
		}
	}
	return m.lesson.Source
}

func sameSource(a, b string) bool {
	return strings.TrimRight(a, "\n") == strings.TrimRight(b, "\n")
}

func (m *LessonModel) hasDraft() bool {
	return !sameSource(m.currentSource(), m.lesson.Source)
}

func (m *LessonModel) setDraft(source string) {
	if sameSource(source, m.lesson.Source) {
		delete(m.drafts, m.lesson.Dir)
	} else {
		m.drafts[m.lesson.Dir] = source
	}
	m.sourceLines = highlightGo(m.currentSource())
}

func (m *LessonModel) Index() int {
	return m.index
}

func (m *LessonModel) Resize(width, height int) {
	m.width = width
	m.height = height
	if m.editor != nil {
		m.editor.SetSize(m.editorWidth(), m.editorHeight())
	}
	m.clampScroll()
}

func (m *LessonModel) openIndex(index int) {
	if index < 0 || index >= len(m.lessons) {
		return
	}
	m.index = index
	m.loadCurrent()
}

func (m *LessonModel) HandleRunResult(msg runResultMsg) {
	if msg.seq != m.runSeq || msg.result.LessonDir != m.lesson.Dir {
		return
	}
	m.running = false
	result := msg.result
	m.runResult = &result
	m.pane = paneRun
	m.revealActivePane()
}

func (m *LessonModel) HandleValidationResult(msg validationResultMsg) {
	if msg.seq != m.validateSeq || msg.result.LessonDir != m.lesson.Dir {
		return
	}
	m.validating = false
	result := msg.result
	m.validation = &result
	m.pane = panePractice
	m.revealActivePane()
	if result.Passed && m.store != nil {
		if err := m.store.SetExerciseComplete(m.lesson.Dir, true); err != nil {
			m.notice = "Could not save progress: " + err.Error()
		} else if err := m.store.SetComplete(m.lesson.Dir, true); err != nil {
			m.notice = "Could not save progress: " + err.Error()
		} else {
			m.notice = ""
		}
	} else if !result.Passed && m.store != nil && m.hasDraft() {
		// A changed copy that no longer validates should not keep claiming a
		// passing exercise. Lesson completion is a separate milestone.
		if m.store.IsExerciseComplete(m.lesson.Dir) {
			if err := m.store.SetExerciseComplete(m.lesson.Dir, false); err != nil {
				m.notice = "Could not save progress: " + err.Error()
			}
		}
	}
}

// revealActivePane brings the reading pane into view. In the wide layout both
// panels are always visible, so it simply returns to the top. In the stacked
// layout it scrolls to the pane below the source code.
func (m *LessonModel) revealActivePane() {
	layout := m.buildLayout()
	if layout.tooSmall {
		m.scroll = 0
		return
	}
	if layout.sideBySide {
		m.scroll = 0
		return
	}
	m.scroll = clampInt(layout.codeBoxH+1, 0, layout.maxScroll())
}

func (m *LessonModel) Update(msg tea.Msg) (tea.Cmd, lessonIntent) {
	switch msg := msg.(type) {
	case runResultMsg:
		m.HandleRunResult(msg)
		return nil, lessonIntent{}
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return nil, lessonIntent{}
}

func (m *LessonModel) handleKey(key tea.KeyMsg) (tea.Cmd, lessonIntent) {
	if m.editorMode {
		return m.handleEditorKey(key)
	}

	switch key.String() {
	case "ctrl+e":
		m.openEditor()
		return nil, lessonIntent{}

	case "b", "B", "esc", "q", "Q":
		return nil, lessonIntent{back: true}

	case "ctrl+c":
		return nil, lessonIntent{quit: true}

	case "ctrl+n":
		if index, ok := recommendedIndex(m.lessons, m.store, m.index); ok {
			m.openIndex(index)
		}
		return nil, lessonIntent{}

	case "n", "N", "right":
		if m.index < len(m.lessons)-1 {
			m.openIndex(m.index + 1)
		}
		return nil, lessonIntent{}

	case "p", "P", "left":
		if m.index > 0 {
			m.openIndex(m.index - 1)
		}
		return nil, lessonIntent{}

	case "tab":
		m.cyclePane(1)
		return nil, lessonIntent{}

	case "shift+tab":
		m.cyclePane(-1)
		return nil, lessonIntent{}

	case "e", "E":
		if m.pane == panePractice {
			m.pane = paneOutput
		} else {
			m.pane = panePractice
		}
		m.revealActivePane()
		return nil, lessonIntent{}

	case "r", "R":
		return m.startRun()

	case "v", "V":
		return m.startValidation()

	case "s", "S":
		if m.store != nil {
			bookmarked, err := m.store.ToggleBookmark(m.lesson.Dir)
			if err != nil {
				m.notice = "Could not save bookmark: " + err.Error()
			} else if bookmarked {
				m.notice = "Bookmarked " + m.lesson.Title + "."
			} else {
				m.notice = "Removed bookmark from " + m.lesson.Title + "."
			}
		}
		return nil, lessonIntent{}

	case "m", "M":
		if m.store != nil {
			if _, err := m.store.ToggleComplete(m.lesson.Dir); err != nil {
				m.notice = "Could not save progress: " + err.Error()
			} else {
				m.notice = ""
			}
		}
		return nil, lessonIntent{}
	}

	layout := m.buildLayout()
	if layout.tooSmall {
		return nil, lessonIntent{}
	}
	page := layout.pageStep()
	switch key.String() {
	case "up", "k":
		m.scroll--
	case "down", "j":
		m.scroll++
	case "pgup", "ctrl+b":
		m.scroll -= page
	case "pgdown", "ctrl+f":
		m.scroll += page
	case "home", "g":
		m.scroll = 0
	case "end", "G":
		m.scroll = layout.maxScroll()
	}
	m.scroll = clampInt(m.scroll, 0, layout.maxScroll())
	return nil, lessonIntent{}
}

func (m *LessonModel) openEditor() {
	m.editorMode = true
	m.editorDirty = false
	m.editor.SetText(m.currentSource())
	m.editor.SetSize(m.editorWidth(), m.editorHeight())
	m.pane = panePractice
	m.notice = ""
}

func (m *LessonModel) closeEditor() {
	if m.editorDirty {
		m.setDraft(m.editor.String())
	}
	m.editorDirty = false
	m.editorMode = false
}

func (m *LessonModel) resetDraft() {
	m.setDraft(m.lesson.Source)
	m.editor.SetText(m.lesson.Source)
	m.editorDirty = false
	m.notice = "Playground reset to the original example."
}

func (m *LessonModel) handleEditorKey(key tea.KeyMsg) (tea.Cmd, lessonIntent) {
	switch key.String() {
	case "ctrl+e", "esc":
		m.closeEditor()
		return nil, lessonIntent{}
	case "ctrl+r":
		m.resetDraft()
		return nil, lessonIntent{}
	case "ctrl+g", "f5":
		m.closeEditor()
		return m.startRun()
	case "ctrl+c":
		return nil, lessonIntent{quit: true}
	}
	changed, _ := m.editor.Update(key)
	if changed {
		m.editorDirty = true
		m.setDraft(m.editor.String())
	}
	return nil, lessonIntent{}
}

func (m *LessonModel) startRun() (tea.Cmd, lessonIntent) {
	if m.running {
		return nil, lessonIntent{}
	}
	source := m.currentSource()
	playground := m.hasDraft()
	m.running = true
	m.runResult = nil
	m.pane = paneRun
	m.revealActivePane()
	m.runSeq++
	seq := m.runSeq
	lesson := m.lesson
	cmd := func() tea.Msg {
		result := runLessonSource(lesson, source)
		result.Playground = playground
		return runResultMsg{seq: seq, result: result}
	}
	return cmd, lessonIntent{}
}

func (m *LessonModel) startValidation() (tea.Cmd, lessonIntent) {
	if m.validating {
		return nil, lessonIntent{}
	}
	source := m.currentSource()
	m.validating = true
	m.validation = nil
	m.pane = panePractice
	m.notice = ""
	m.revealActivePane()
	m.validateSeq++
	seq := m.validateSeq
	lesson := m.lesson
	cmd := func() tea.Msg {
		return validationResultMsg{seq: seq, result: validateExercise(lesson, source)}
	}
	return cmd, lessonIntent{}
}

func (m *LessonModel) editorWidth() int {
	width := m.width - 6
	if width > 96 {
		width = 96
	}
	return max(20, width)
}

func (m *LessonModel) editorHeight() int {
	height := m.height - 8
	if height > 24 {
		height = 24
	}
	return max(3, height)
}

// EditorView renders the playground editor as a modal box.
func (m *LessonModel) EditorView() []string {
	width := m.editorWidth()
	codeHeight := m.editorHeight()
	m.editor.SetSize(width-2, codeHeight)
	content := m.editor.ViewLines()
	content = append(content, stFaint.Render(strings.Repeat("─", max(1, width-2))))
	hints := []keyHint{
		{"Ctrl+G", "Run"},
		{"Ctrl+R", "Reset"},
		{"Esc", "Close"},
	}
	content = append(content, renderHints(hints, max(1, width-2))...)
	title := "PLAYGROUND · " + strings.ToUpper(m.lesson.Title)
	return renderBoxTitled(title, "TEMPORARY COPY", content, width, len(content)+2)
}

func (m *LessonModel) cyclePane(direction int) {
	order := []paneMode{paneOutput, paneNotes, panePractice}
	current := -1
	for i, p := range order {
		if p == m.pane {
			current = i
			break
		}
	}
	if current == -1 {
		m.pane = paneOutput
	} else {
		current = (current + direction + len(order)) % len(order)
		m.pane = order[current]
	}
	m.revealActivePane()
}

func (m *LessonModel) clampScroll() {
	layout := m.buildLayout()
	if layout.tooSmall {
		m.scroll = 0
		return
	}
	m.scroll = clampInt(m.scroll, 0, layout.maxScroll())
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		hi = lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (m *LessonModel) sourceTitle() string {
	if m.hasDraft() {
		return "SOURCE CODE · PLAYGROUND"
	}
	return "SOURCE CODE"
}

func (m *LessonModel) paneTitle() string {
	switch m.pane {
	case paneNotes:
		return "LESSON NOTES"
	case panePractice:
		return "PRACTICE"
	case paneRun:
		if m.running {
			return "RUNNING..."
		}
		return "RUN RESULT"
	default:
		return "EXPECTED OUTPUT"
	}
}

type readerLayout struct {
	tooSmall     bool
	width        int
	height       int
	contentWidth int
	headerLines  []string
	footerLines  []string
	bodyHeight   int
	sideBySide   bool
	leftWidth    int
	rightWidth   int
	innerHeight  int
	codeLines    []string
	paneLines    []string
	codeBoxH     int
	paneBoxH     int
}

func (l readerLayout) maxScroll() int {
	if l.tooSmall {
		return 0
	}
	if l.sideBySide {
		total := max(len(l.codeLines), len(l.paneLines))
		return max(0, total-l.innerHeight)
	}
	total := l.codeBoxH + 1 + l.paneBoxH
	return max(0, total-l.bodyHeight)
}

func (l readerLayout) pageStep() int {
	viewport := l.bodyHeight
	if l.sideBySide {
		viewport = l.innerHeight
	}
	step := viewport - 2
	if step < 1 {
		step = 1
	}
	return step
}

func (m *LessonModel) buildLayout() readerLayout {
	l := readerLayout{width: m.width, height: m.height}
	if tooSmall(m.width, m.height) {
		l.tooSmall = true
		return l
	}

	cw := m.width - 2
	if cw > 132 {
		cw = 132
	}
	if cw < 1 {
		cw = 1
	}
	l.contentWidth = cw

	fullHeader := m.headerLines(cw, false)
	compactHeader := m.headerLines(cw, true)
	footerHints := m.hintLines(cw)

	buildFrame := func(header, footer []string, headerBlank, footerBlank bool) ([]string, []string, int) {
		h := append([]string{}, header...)
		if headerBlank {
			h = append(h, bgSpaces(cw))
		}
		f := append([]string{}, footer...)
		if footerBlank {
			f = append([]string{bgSpaces(cw)}, f...)
		}
		return h, f, m.height - len(h) - len(f)
	}

	header, footer, bodyH := buildFrame(fullHeader, footerHints, true, true)
	if bodyH < 5 {
		if h, f, bh := buildFrame(compactHeader, footerHints, true, true); bh > bodyH {
			header, footer, bodyH = h, f, bh
		}
	}
	if bodyH < 4 {
		if h, f, bh := buildFrame(compactHeader, footerHints, false, false); bh > bodyH {
			header, footer, bodyH = h, f, bh
		}
	}
	if bodyH < 3 {
		minimal := m.minimalHintLines(cw)
		if h, f, bh := buildFrame(compactHeader, minimal, false, false); bh > bodyH {
			header, footer, bodyH = h, f, bh
		}
	}
	if bodyH < 1 {
		bodyH = 1
	}

	// If the title/intro itself is too tall for this height, trim the header
	// rather than rendering past the bottom of the screen.
	for len(header)+len(footer)+bodyH > m.height && len(header) > 1 {
		header = header[:len(header)-1]
		bodyH = m.height - len(header) - len(footer)
		if bodyH < 1 {
			bodyH = 1
			break
		}
	}

	l.headerLines = header
	l.footerLines = footer
	l.bodyHeight = bodyH
	l.sideBySide = cw >= 96 && bodyH >= 8

	codeInner := cw - 4
	paneInner := cw - 4
	if l.sideBySide {
		usable := cw - 2
		l.leftWidth = usable * 55 / 100
		l.rightWidth = usable - l.leftWidth
		if l.rightWidth < 30 {
			l.rightWidth = 30
			l.leftWidth = usable - l.rightWidth
		}
		l.innerHeight = bodyH - 2
		codeInner = l.leftWidth - 4
		paneInner = l.rightWidth - 4
	}
	l.codeLines = buildCodeLines(m.sourceLines, max(4, codeInner))
	pane := m.buildPaneLines(max(4, paneInner))
	l.paneLines = pane

	if l.sideBySide {
		l.codeBoxH = bodyH
		l.paneBoxH = bodyH
	} else {
		l.codeBoxH = len(l.codeLines) + 2
		l.paneBoxH = len(l.paneLines) + 2
	}
	return l
}

func (m *LessonModel) hintLines(cw int) []string {
	hints := []keyHint{
		{"↑↓", "Scroll"},
		{"Tab", "Pane"},
		{"R", "Run"},
		{"Ctrl+E", "Edit"},
		{"V", "Validate"},
		{"S", "Star"},
		{"M", "Complete"},
		{"Ctrl+N", "Next"},
		{"B", "Back"},
	}
	return renderHints(hints, cw)
}

func (m *LessonModel) minimalHintLines(cw int) []string {
	hints := []keyHint{
		{"Tab", "Pane"},
		{"R", "Run"},
		{"Ctrl+E", "Edit"},
		{"V", "Validate"},
		{"B", "Back"},
	}
	return renderHints(hints, cw)
}

func (m *LessonModel) headerLines(cw int, compact bool) []string {
	var lines []string

	if !compact {
		meta := fmt.Sprintf("LESSON %02d / %d  ·  %s", m.lesson.Index, len(m.lessons), strings.ToUpper(m.lesson.Stage))
		lines = append(lines, centerWrapLines(stFaint.Render(meta), cw)...)
	}

	title := fmt.Sprintf("%02d — %s", m.lesson.Index, strings.ToUpper(m.lesson.Title))
	titleStyled := stTitle.Render(title)
	if m.store != nil && m.store.IsComplete(m.lesson.Dir) {
		titleStyled += "  " + stSuccess.Render("✓")
	}
	lines = append(lines, centerWrapLines(titleStyled, cw)...)

	if m.lesson.Intro != "" {
		introWidth := cw
		if introWidth > 96 {
			introWidth = 96
		}
		lines = append(lines, centerWrapLines(stMuted.Render(m.lesson.Intro), introWidth)...)
	}

	if !compact && len(m.lesson.Concepts) > 0 {
		concepts := stSection.Render("CONCEPTS") + stMuted.Render("  "+strings.Join(m.lesson.Concepts, "  ·  "))
		lines = append(lines, centerWrapLines(concepts, cw)...)
	}

	return lines
}

func (m *LessonModel) buildPaneLines(width int) []string {
	switch m.pane {
	case paneNotes:
		return m.buildNotesLines(width)
	case panePractice:
		return m.buildPracticeLines(width)
	case paneRun:
		return m.buildRunLines(width)
	default:
		return m.buildOutputLines(width)
	}
}

func (m *LessonModel) buildOutputLines(width int) []string {
	var out []string
	if len(m.lesson.Output) == 0 {
		out = append(out, wrapANSI(stMuted.Render("No expected output is provided for this example."), width)...)
	}

	for i, step := range m.lesson.Output {
		if i > 0 {
			out = append(out, "")
		}
		command := stAccent.Render("$") + " " + stMuted.Render(step.Command)
		cmdLines := wrapHard(command, width, true)
		for j, line := range cmdLines {
			if j == 0 {
				out = append(out, line)
			} else {
				out = append(out, bgSpaces(2)+line)
			}
		}
		for _, outputLine := range step.Output {
			if outputLine == "" {
				out = append(out, "")
				continue
			}
			rendered := stOutput.Render(expandTabs(outputLine))
			out = append(out, wrapHard(rendered, width, true)...)
		}
	}

	if m.lesson.OutputNote != "" {
		out = append(out, "")
		out = append(out, wrapANSI(stWarning.Render(m.lesson.OutputNote), width)...)
	}
	return out
}

func (m *LessonModel) buildNotesLines(width int) []string {
	var out []string
	addHeading := func(title string, style lipgloss.Style) {
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(out, style.Render(strings.ToUpper(title)))
	}

	if len(m.lesson.Concepts) > 0 {
		addHeading("You'll learn", stSection)
		out = append(out, renderList(m.lesson.Concepts, width, false)...)
	}
	if len(m.lesson.Explanation) > 0 {
		addHeading("How it works", stSection)
		out = append(out, renderList(m.lesson.Explanation, width, false)...)
	}
	if m.lesson.Mistake != "" {
		addHeading("Common mistake", stWarningBold)
		out = append(out, wrapANSI(stText.Render(m.lesson.Mistake), width)...)
	}
	if len(out) == 0 {
		out = append(out, stMuted.Render("No extra notes are available for this lesson."))
	}
	return out
}

func (m *LessonModel) buildPracticeLines(width int) []string {
	var out []string
	ex := m.lesson.Exercise

	out = append(out, stSection.Render("TASK"))
	if ex.Prompt != "" {
		out = append(out, wrapANSI(stText.Render(ex.Prompt), width)...)
	} else {
		out = append(out, wrapANSI(stText.Render("Write a small variation of this example on your own."), width)...)
	}

	if len(ex.Requirements) > 0 {
		out = append(out, "")
		out = append(out, stSection.Render("REQUIREMENTS"))
		out = append(out, renderNumberedList(ex.Requirements, width)...)
	}
	if ex.Hint != "" {
		out = append(out, "")
		out = append(out, stSection.Render("HINT"))
		out = append(out, wrapANSI(stMuted.Render(ex.Hint), width)...)
	}

	out = append(out, "")
	out = append(out, stSection.Render("HOW TO PRACTISE"))
	out = append(out, wrapANSI(stMuted.Render("Press Ctrl+E to edit a temporary copy. Run it with R, then press V to validate. Your edits stay in memory while you move between panes."), width)...)

	out = append(out, "")
	out = append(out, stSection.Render("STATUS"))
	lessonDone := m.store != nil && m.store.IsComplete(m.lesson.Dir)
	exerciseDone := m.store != nil && m.store.IsExerciseComplete(m.lesson.Dir)
	out = append(out, statusCheckLine("Lesson", lessonDone))
	out = append(out, statusCheckLine("Exercise", exerciseDone))
	if m.hasDraft() {
		out = append(out, stBadge.Render("● Playground copy modified"))
	}

	out = append(out, "")
	if m.validating {
		out = append(out, stAccent.Render("Validating your playground copy..."))
		return out
	}
	if m.validation != nil {
		out = append(out, renderValidation(*m.validation, width)...)
	} else {
		note := "Validation is explicit: gophl compiles your changed copy and applies this lesson's checks. Opening the exercise never marks it complete."
		out = append(out, wrapANSI(stMuted.Render(note), width)...)
	}
	return out
}

func renderValidation(result ValidationResult, width int) []string {
	var out []string
	header := stSection.Render("VALIDATION")
	out = append(out, header+stMuted.Render("  ·  "+result.Strategy))
	if result.Passed {
		out = append(out, stSuccess.Render("✓ Exercise validated"))
	} else {
		out = append(out, stError.Render("✗ Exercise not validated"))
	}
	if result.Note != "" {
		out = append(out, wrapANSI(stMuted.Render(result.Note), width)...)
	}
	out = append(out, "")
	for _, check := range result.Checks {
		mark := stSuccess.Render("✓")
		if !check.Passed {
			mark = stError.Render("✗")
		}
		line := mark + " " + stText.Render(check.Name)
		if check.Detail != "" && !check.Passed {
			line += stMuted.Render("  —  " + check.Detail)
		}
		out = append(out, wrapANSI(line, width)...)
	}
	if result.Expected != "" || result.Actual != "" {
		out = append(out, "")
		out = append(out, stSection.Render("EXPECTED VS ACTUAL"))
		if result.Passed && !sameText(result.Expected, result.Actual) {
			out = append(out, stSuccess.Render("The expected lines appear in the output."))
			out = append(out, wrapHard(stDiffContext.Render("  "+expandTabs(result.Actual)), width, true)...)
		} else {
			out = append(out, renderDiff(result, width)...)
		}
	}
	if result.Output != "" {
		out = append(out, "")
		out = append(out, stSection.Render("COMPILER / TEST OUTPUT"))
		for _, line := range strings.Split(result.Output, "\n") {
			out = append(out, wrapHard(stErrorSoft.Render(expandTabs(line)), width, true)...)
		}
	}
	return out
}

func renderDiff(result ValidationResult, width int) []string {
	if len(result.Diff) == 0 {
		if result.Expected == "" && result.Actual == "" {
			return []string{stMuted.Render("Both expected and actual output are empty.")}
		}
		return []string{
			stDiffRemove.Render("- expected: ") + stOutput.Render(result.Expected),
			stDiffAdd.Render("+ actual:   ") + stOutput.Render(result.Actual),
		}
	}
	var out []string
	for _, line := range result.Diff {
		switch line.Kind {
		case -1:
			out = append(out, wrapHard(stDiffRemove.Render("- "+expandTabs(line.Text)), width, true)...)
		case 1:
			out = append(out, wrapHard(stDiffAdd.Render("+ "+expandTabs(line.Text)), width, true)...)
		default:
			out = append(out, wrapHard(stDiffContext.Render("  "+expandTabs(line.Text)), width, true)...)
		}
	}
	return out
}

func statusCheckLine(label string, done bool) string {
	if done {
		return stSuccess.Render("✓ " + label + " complete")
	}
	return stMuted.Render("○ " + label + " not marked complete")
}

func (m *LessonModel) buildRunLines(width int) []string {
	if m.running {
		out := []string{
			stAccent.Render("Running example..."),
			"",
		}
		out = append(out, wrapANSI(stMuted.Render("Executing in an isolated temporary directory."), width)...)
		if m.lesson.Run.Note != "" {
			out = append(out, "")
			out = append(out, wrapANSI(stMuted.Render(m.lesson.Run.Note), width)...)
		}
		return out
	}

	if m.runResult == nil {
		return []string{stMuted.Render("Press R to run this example.")}
	}

	res := m.runResult
	var out []string

	if res.Manual {
		out = append(out, stWarningBold.Render("MANUAL EXAMPLE"))
		out = append(out, "")
		out = append(out, wrapANSI(stText.Render(res.Note), width)...)
		out = append(out, "")
		out = append(out, wrapANSI(stMuted.Render("gophl did not execute this example automatically."), width)...)
		return out
	}

	command := stAccent.Render("$") + " " + stMuted.Render(res.Command)
	cmdLines := wrapHard(command, width, true)
	out = append(out, cmdLines...)
	out = append(out, "")

	switch {
	case res.ErrorText != "":
		out = append(out, stError.Render("Could not run this example"))
		out = append(out, wrapANSI(stError.Render(res.ErrorText), width)...)
	case res.TimedOut:
		out = append(out, stError.Render("Timed out after "+formatDuration(res.Duration)))
	case res.ExitCode == 0:
		out = append(out, stSuccess.Render("✓ Finished in "+formatDuration(res.Duration)))
	default:
		status := fmt.Sprintf("✗ Exited with status %d", res.ExitCode)
		if res.ExitCode < 0 {
			status = "✗ Exited with an error"
		}
		out = append(out, stError.Render(status)+stMuted.Render("  ·  "+formatDuration(res.Duration)))
	}

	if res.Note != "" {
		out = append(out, "")
		out = append(out, wrapANSI(stMuted.Render(res.Note), width)...)
	}
	if res.Playground {
		out = append(out, "")
		out = append(out, wrapANSI(stBadge.Render("Ran your playground copy — the bundled example was not changed."), width)...)
	}

	stdout := normalizeOutput(res.Stdout)
	stderr := normalizeOutput(res.Stderr)
	if stdout == "" && stderr == "" {
		if res.ErrorText == "" {
			out = append(out, "")
			out = append(out, stMuted.Render("(no output)"))
		}
		return out
	}

	if stdout != "" {
		out = append(out, "")
		out = append(out, stSection.Render("STDOUT"))
		for _, line := range strings.Split(stdout, "\n") {
			if line == "" {
				out = append(out, "")
				continue
			}
			out = append(out, wrapHard(stOutput.Render(expandTabs(line)), width, true)...)
		}
	}

	if stderr != "" {
		out = append(out, "")
		if res.ExitCode == 0 {
			out = append(out, stWarningBold.Render("STDERR"))
		} else {
			out = append(out, stError.Render("STDERR"))
		}
		lineStyle := stText
		if res.ExitCode != 0 {
			lineStyle = stErrorSoft
		}
		for _, line := range strings.Split(stderr, "\n") {
			if line == "" {
				out = append(out, "")
				continue
			}
			out = append(out, wrapHard(lineStyle.Render(expandTabs(line)), width, true)...)
		}
	}
	return out
}

func (m *LessonModel) View() string {
	layout := m.buildLayout()
	if layout.tooSmall {
		return renderCanvas(tooSmallLines(m.width, m.height, "B / Esc  Back    Ctrl+C  Quit"), m.width, m.height)
	}

	var body []string
	if layout.sideBySide {
		innerH := layout.innerHeight
		total := max(len(layout.codeLines), len(layout.paneLines))
		scrollSuffix := ""
		if total > innerH {
			end := min(m.scroll+innerH, total)
			scrollSuffix = fmt.Sprintf("%d-%d/%d", m.scroll+1, end, total)
		}
		left := sliceWindow(layout.codeLines, m.scroll, innerH)
		right := sliceWindow(layout.paneLines, m.scroll, innerH)
		leftBox := renderBoxTitled(m.sourceTitle(), scrollSuffix, left, layout.leftWidth, layout.bodyHeight)
		rightBox := renderBoxTitled(m.paneTitle(), scrollSuffix, right, layout.rightWidth, layout.bodyHeight)
		body = make([]string, 0, layout.bodyHeight)
		for i := 0; i < layout.bodyHeight; i++ {
			body = append(body, leftBox[i]+bgSpaces(2)+rightBox[i])
		}
	} else {
		docTotal := layout.codeBoxH + 1 + layout.paneBoxH
		scrollSuffix := ""
		if docTotal > layout.bodyHeight {
			end := min(m.scroll+layout.bodyHeight, docTotal)
			scrollSuffix = fmt.Sprintf("%d-%d/%d", m.scroll+1, end, docTotal)
		}
		codeBox := renderBoxTitled(m.sourceTitle(), scrollSuffix, layout.codeLines, layout.contentWidth, layout.codeBoxH)
		paneBox := renderBoxTitled(m.paneTitle(), scrollSuffix, layout.paneLines, layout.contentWidth, layout.paneBoxH)
		doc := make([]string, 0, layout.codeBoxH+1+layout.paneBoxH)
		doc = append(doc, codeBox...)
		doc = append(doc, bgSpaces(layout.contentWidth))
		doc = append(doc, paneBox...)
		visible := sliceWindow(doc, m.scroll, layout.bodyHeight)
		body = make([]string, layout.bodyHeight)
		for i := 0; i < layout.bodyHeight; i++ {
			if i < len(visible) {
				body[i] = visible[i]
			} else {
				body[i] = bgSpaces(layout.contentWidth)
			}
		}
	}

	lines := make([]string, 0, m.height)
	lines = append(lines, layout.headerLines...)
	lines = append(lines, body...)
	lines = append(lines, layout.footerLines...)

	if m.notice != "" && len(lines) > 0 {
		lines[len(lines)-1] = centerInWidth(stWarning.Render(m.notice), layout.contentWidth)
	}
	return renderCanvas(lines, m.width, m.height)
}

func buildCodeLines(highlighted []string, width int) []string {
	if len(highlighted) == 0 {
		return []string{""}
	}
	digits := len(strconv.Itoa(len(highlighted)))
	gutter := digits + 2
	codeWidth := max(4, width-gutter)
	var out []string
	for i, line := range highlighted {
		parts := wrapHard(line, codeWidth, true)
		for j, part := range parts {
			if j == 0 {
				out = append(out, stFaint.Render(fmt.Sprintf("%*d", digits, i+1))+bgSpaces(2)+part)
			} else {
				out = append(out, bgSpaces(gutter)+part)
			}
		}
	}
	return out
}

func renderList(items []string, width int, bullet bool) []string {
	markers := make([]string, len(items))
	markerW := 1
	for i := range items {
		if bullet {
			markers[i] = "•"
		} else {
			markers[i] = fmt.Sprintf("%d.", i+1)
			if len(markers[i]) > markerW {
				markerW = len(markers[i])
			}
		}
	}
	textWidth := max(4, width-markerW-1)
	var out []string
	for i, item := range items {
		wrapped := wrapPlainText(item, textWidth)
		for j, line := range wrapped {
			if j == 0 {
				pad := markerW - ansi.StringWidth(markers[i])
				out = append(out, stAccent.Render(markers[i]+spaces(pad))+" "+stText.Render(line))
			} else {
				out = append(out, bgSpaces(markerW+1)+stText.Render(line))
			}
		}
	}
	return out
}

func renderNumberedList(items []string, width int) []string {
	return renderList(items, width, false)
}

func expandTabs(s string) string {
	return strings.ReplaceAll(s, "\t", "    ")
}

func normalizeOutput(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimRight(s, "\n")
	return s
}
