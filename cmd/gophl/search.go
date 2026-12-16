package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// SearchResult is one lesson matched by the search palette, with a short
// context string explaining why it matched.
type SearchResult struct {
	LessonIndex int
	Score       int
	Context     string
}

type searchIntent struct {
	open  bool
	index int
	close bool
}

// SearchModel is a modal fuzzy finder over the full curriculum. It never
// mutates the menu or reader underneath it, so Esc can restore them exactly.
type SearchModel struct {
	lessons  []Lesson
	store    *ProgressStore
	active   bool
	width    int
	height   int
	query    []rune
	results  []SearchResult
	selected int
	scroll   int
}

func newSearchModel(lessons []Lesson, store *ProgressStore, width, height int) *SearchModel {
	m := &SearchModel{
		lessons: lessons,
		store:   store,
		width:   width,
		height:  height,
	}
	m.refresh()
	return m
}

func (m *SearchModel) Resize(width, height int) {
	m.width = width
	m.height = height
	m.ensureVisible()
}

func (m *SearchModel) Query() string {
	return string(m.query)
}

func (m *SearchModel) Update(msg tea.Msg) (searchIntent, bool) {
	if !m.active {
		return searchIntent{}, false
	}
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return searchIntent{}, true
	}

	switch key.String() {
	case "esc":
		return searchIntent{close: true}, true
	case "enter":
		if len(m.results) > 0 {
			return searchIntent{open: true, index: m.results[m.selected].LessonIndex}, true
		}
		return searchIntent{}, true
	case "up", "ctrl+p":
		m.move(-1)
		return searchIntent{}, true
	case "down", "ctrl+n":
		m.move(1)
		return searchIntent{}, true
	case "pgup":
		m.move(-m.resultRows())
		return searchIntent{}, true
	case "pgdown":
		m.move(m.resultRows())
		return searchIntent{}, true
	case "home":
		m.selected = 0
		m.ensureVisible()
		return searchIntent{}, true
	case "end":
		m.selected = max(0, len(m.results)-1)
		m.ensureVisible()
		return searchIntent{}, true
	case "backspace", "ctrl+h":
		if len(m.query) > 0 {
			m.query = m.query[:len(m.query)-1]
			m.refresh()
		}
		return searchIntent{}, true
	case "ctrl+u":
		m.query = nil
		m.refresh()
		return searchIntent{}, true
	case "tab":
		m.move(1)
		return searchIntent{}, true
	case "shift+tab":
		m.move(-1)
		return searchIntent{}, true
	}

	if key.Type == tea.KeyRunes && len(key.Runes) > 0 {
		for _, r := range key.Runes {
			if r == 0 || unicode.IsControl(r) {
				continue
			}
			if len(m.query) < 80 {
				m.query = append(m.query, r)
			}
		}
		m.refresh()
	}
	return searchIntent{}, true
}

func (m *SearchModel) move(delta int) {
	if len(m.results) == 0 {
		m.selected = 0
		m.scroll = 0
		return
	}
	m.selected = clampInt(m.selected+delta, 0, len(m.results)-1)
	m.ensureVisible()
}

func (m *SearchModel) resultRows() int {
	_, _, rows, _ := m.layout()
	return rows
}

func (m *SearchModel) ensureVisible() {
	rows := m.resultRows()
	if rows < 1 {
		rows = 1
	}
	if m.selected < m.scroll {
		m.scroll = m.selected
	}
	if m.selected >= m.scroll+rows {
		m.scroll = m.selected - rows + 1
	}
	m.scroll = clampInt(m.scroll, 0, max(0, len(m.results)-rows))
}

func (m *SearchModel) layout() (boxWidth, boxHeight, resultRows, innerWidth int) {
	boxWidth = m.width - 2
	if boxWidth > 78 {
		boxWidth = 78
	}
	if boxWidth < 20 {
		boxWidth = max(1, m.width)
	}
	if boxWidth > m.width {
		boxWidth = max(1, m.width)
	}

	boxHeight = m.height - 2
	if boxHeight > 18 {
		boxHeight = 18
	}
	if boxHeight < 6 {
		boxHeight = max(1, m.height)
	}
	if boxHeight > m.height {
		boxHeight = max(1, m.height)
	}

	innerWidth = max(1, boxWidth-4)
	innerHeight := max(1, boxHeight-2)
	resultRows = innerHeight - 5
	if resultRows < 1 {
		resultRows = 1
	}
	return boxWidth, boxHeight, resultRows, innerWidth
}

func (m *SearchModel) refresh() {
	m.selected = 0
	m.scroll = 0
	m.results = searchLessons(m.lessons, m.store, m.Query())
}

func searchLessons(lessons []Lesson, store *ProgressStore, query string) []SearchResult {
	tokens := searchTokens(query)
	results := make([]SearchResult, 0, len(lessons))

	if len(tokens) == 0 {
		for i, lesson := range lessons {
			results = append(results, SearchResult{
				LessonIndex: i,
				Context:     defaultSearchContext(lesson, store),
			})
		}
		return results
	}

	for i, lesson := range lessons {
		score, context, ok := scoreLesson(lesson, store, tokens)
		if !ok {
			continue
		}
		results = append(results, SearchResult{
			LessonIndex: i,
			Score:       score,
			Context:     context,
		})
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].LessonIndex < results[j].LessonIndex
		}
		return results[i].Score > results[j].Score
	})
	return results
}

func searchTokens(query string) []string {
	fields := strings.Fields(strings.ToLower(query))
	return fields
}

type searchField struct {
	text   string
	weight int
	label  string
}

func searchFields(lesson Lesson) []searchField {
	fields := []searchField{
		{text: lesson.Title, weight: 100, label: "TITLE"},
		{text: lesson.Stage, weight: 55, label: "STAGE"},
		{text: strings.Join(lesson.Concepts, " "), weight: 70, label: "CONCEPT"},
		{text: lesson.Intro, weight: 40, label: "INTRO"},
		{text: lesson.Exercise.Prompt, weight: 35, label: "EXERCISE"},
	}
	for _, line := range lesson.Explanation {
		fields = append(fields, searchField{text: line, weight: 25, label: "NOTES"})
	}
	fields = append(fields, searchField{text: lesson.Source, weight: 10, label: "SOURCE"})
	return fields
}

func scoreLesson(lesson Lesson, store *ProgressStore, tokens []string) (int, string, bool) {
	fields := searchFields(lesson)
	total := 0
	bestWeight := -1
	bestContext := ""

	for _, token := range tokens {
		tokenScore := -1
		tokenField := -1
		for i, field := range fields {
			score, _, ok := fuzzyScore(field.text, token)
			if !ok {
				continue
			}
			weighted := field.weight + score
			if weighted > tokenScore {
				tokenScore = weighted
				tokenField = i
			}
		}
		if tokenField < 0 {
			return 0, "", false
		}
		total += tokenScore
		if fields[tokenField].weight > bestWeight {
			bestWeight = fields[tokenField].weight
			bestContext = contextField(lesson, fields[tokenField], token)
		}
	}

	if bestContext == "" {
		bestContext = defaultSearchContext(lesson, store)
	}
	// Completed lessons are slightly less urgent than matching new material,
	// but the score remains dominated by the match quality.
	if store != nil && store.IsComplete(lesson.Dir) {
		total -= 8
	}
	return total, bestContext, true
}

func contextField(lesson Lesson, field searchField, token string) string {
	switch field.label {
	case "TITLE":
		return defaultSearchContext(lesson, nil)
	case "SOURCE":
		for _, line := range strings.Split(field.text, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			if _, _, ok := fuzzyScore(trimmed, token); ok {
				return "source: " + trimmed
			}
		}
		return "source match"
	default:
		return strings.TrimSpace(field.text)
	}
}

func defaultSearchContext(lesson Lesson, store *ProgressStore) string {
	parts := []string{lesson.Stage}
	if len(lesson.Concepts) > 0 {
		parts = append(parts, strings.Join(lesson.Concepts, " · "))
	}
	if store != nil && store.IsBookmarked(lesson.Dir) {
		parts = append(parts, "bookmarked")
	}
	return strings.Join(parts, "  ·  ")
}

// fuzzyScore ranks substring matches above subsequence matches. It returns the
// matched rune positions so the renderer can highlight them.
func fuzzyScore(text, token string) (score int, positions []int, ok bool) {
	if token == "" {
		return 0, nil, true
	}
	hay := []rune(strings.ToLower(text))
	needle := []rune(strings.ToLower(token))
	if len(needle) == 0 {
		return 0, nil, true
	}

	if idx := indexRunes(hay, needle); idx >= 0 {
		score = 500 + len(needle)*12 - idx*2
		if idx == 0 {
			score += 120
		} else if idx > 0 && isWordBoundary(hay, idx) {
			score += 60
		}
		positions = make([]int, len(needle))
		for i := range needle {
			positions[i] = idx + i
		}
		return score, positions, true
	}

	positions = make([]int, 0, len(needle))
	hi := 0
	gaps := 0
	last := -2
	for _, want := range needle {
		found := -1
		for hi < len(hay) {
			if hay[hi] == want {
				found = hi
				hi++
				break
			}
			hi++
		}
		if found < 0 {
			return 0, nil, false
		}
		if last >= 0 {
			gaps += found - last - 1
		}
		if last >= 0 && found == last+1 {
			score += 8
		}
		last = found
		positions = append(positions, found)
	}
	score += 160 - gaps*6
	if positions[0] == 0 {
		score += 80
	} else if isWordBoundary(hay, positions[0]) {
		score += 40
	}
	return score, positions, true
}

func indexRunes(hay, needle []rune) int {
	if len(needle) == 0 {
		return 0
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		match := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func isWordBoundary(text []rune, idx int) bool {
	if idx <= 0 || idx >= len(text) {
		return false
	}
	prev := text[idx-1]
	return !unicode.IsLetter(prev) && !unicode.IsDigit(prev)
}

// matchPositions marks the runes of text matched by any query token.
func matchPositions(text string, tokens []string) []bool {
	runes := []rune(text)
	marks := make([]bool, len(runes))
	for _, token := range tokens {
		_, positions, ok := fuzzyScore(text, token)
		if !ok {
			continue
		}
		for _, pos := range positions {
			if pos >= 0 && pos < len(marks) {
				marks[pos] = true
			}
		}
	}
	return marks
}

func highlightMatches(text string, base, match lipgloss.Style, tokens []string) string {
	if len(tokens) == 0 {
		return base.Render(text)
	}
	marks := matchPositions(text, tokens)
	runes := []rune(text)
	var b strings.Builder
	for i := 0; i < len(runes); {
		j := i + 1
		for j < len(runes) && marks[j] == marks[i] {
			j++
		}
		style := base
		if marks[i] {
			style = match
		}
		b.WriteString(style.Render(string(runes[i:j])))
		i = j
	}
	return b.String()
}

func (m *SearchModel) View() string {
	boxWidth, boxHeight, resultRows, innerWidth := m.layout()
	tokens := searchTokens(m.Query())

	content := make([]string, 0, boxHeight-2)
	query := string(m.query)
	queryStyled := stAccent.Render("/ ")
	if query == "" {
		queryStyled += stFaint.Render("Search titles, concepts, stages, keywords")
	} else {
		queryStyled += stText.Render(query)
	}
	queryStyled += stSearchCursor.Render(" ")
	content = append(content, padTo(truncateANSI(queryStyled, innerWidth), innerWidth))
	content = append(content, stFaint.Render(strings.Repeat("─", innerWidth)))

	start := m.scroll
	end := min(start+resultRows, len(m.results))
	if len(m.results) == 0 {
		content = append(content, padTo(stMuted.Render("No matches. Try another word or stage."), innerWidth))
	}
	for i := start; i < end; i++ {
		content = append(content, m.resultLine(m.results[i], i == m.selected, innerWidth, tokens))
	}
	for len(content) < 2+resultRows {
		content = append(content, bgSpaces(innerWidth))
	}

	content = append(content, stFaint.Render(strings.Repeat("─", innerWidth)))
	if len(m.results) > 0 && m.selected < len(m.results) {
		context := m.results[m.selected].Context
		if context == "" {
			context = defaultSearchContext(m.lessons[m.results[m.selected].LessonIndex], m.store)
		}
		contextStyled := stFaint.Render("MATCH  ") +
			highlightMatches(context, stMuted, stSearchMatch, tokens)
		content = append(content, padTo(truncateANSI(contextStyled, innerWidth), innerWidth))
	} else {
		content = append(content, padTo(stFaint.Render("No lesson selected"), innerWidth))
	}
	hints := []keyHint{
		{"↑↓", "Move"},
		{"Enter", "Open"},
		{"Esc", "Close"},
	}
	content = append(content, renderHints(hints, innerWidth)...)

	suffix := fmt.Sprintf("%d MATCHES", len(m.results))
	if len(tokens) == 0 {
		suffix = fmt.Sprintf("%d LESSONS", len(m.results))
	} else if len(m.results) == 1 {
		suffix = "1 MATCH"
	}
	return strings.Join(renderBoxTitled("SEARCH", suffix, content, boxWidth, boxHeight), "\n")
}

func (m *SearchModel) resultLine(result SearchResult, selected bool, width int, tokens []string) string {
	lesson := m.lessons[result.LessonIndex]
	base := stText
	match := stSearchMatch
	prefixStyle := stFaint
	marker := "  "
	if selected {
		base = stSelected
		match = stSearchMatchSelected
		prefixStyle = stSelectedAccent
		marker = "› "
	}

	bookmark := ""
	if m.store != nil && m.store.IsBookmarked(lesson.Dir) {
		bookmark = " ★"
	}

	title := highlightMatches(lesson.Title+bookmark, base, match, tokens)
	prefix := prefixStyle.Render(marker) + stFaint.Render(fmt.Sprintf("%02d", lesson.Index)) + "  "
	if selected {
		prefix = stSelectedAccent.Render(marker) + stSelectedMuted.Render(fmt.Sprintf("%02d", lesson.Index)) + stSelected.Render("  ")
	}

	stage := "  ·  " + lesson.Stage
	row := prefix + title
	if ansi.StringWidth(row)+ansi.StringWidth(stage) <= width {
		stageStyled := highlightMatches(stage, stFaint, stSearchMatch, tokens)
		if selected {
			stageStyled = highlightMatches(stage, stSelectedMuted, stSearchMatchSelected, tokens)
		}
		row += stageStyled
	}
	row = truncateANSI(row, width)
	if selected {
		if w := ansi.StringWidth(row); w < width {
			row += stSelected.Render(spaces(width - w))
		}
		return row
	}
	return padTo(row, width)
}
