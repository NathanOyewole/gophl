package main

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/lipgloss"
)

// Dark, restrained terminal palette. All text styles include the canvas
// background so the interface stays cohesive even on light terminals.
const (
	colorBg        = "#0E1117"
	colorSurface   = "#151A23"
	colorSelection = "#1E2A3A"
	colorText      = "#E7EAF0"
	colorMuted     = "#8B95A7"
	colorFaint     = "#5F6B7E"
	colorAccent    = "#7DD3FC"
	colorTeal      = "#86D6CE"
	colorGreen     = "#9FD3A8"
	colorRed       = "#E58B8B"
	colorAmber     = "#E3C08D"
	colorBorder    = "#2C3646"
)

var (
	bgColor = lipgloss.Color(colorBg)

	stBase = lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorText)).
		Background(bgColor)

	stTitle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorAccent)).
		Background(bgColor).
		Bold(true)

	stAccent = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorAccent)).
			Background(bgColor)

	stText = lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorText)).
		Background(bgColor)

	stMuted = lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorMuted)).
		Background(bgColor)

	stFaint = lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorFaint)).
		Background(bgColor)

	stSuccess = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorGreen)).
			Background(bgColor)

	stError = lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorRed)).
		Background(bgColor)

	stWarning = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorAmber)).
			Background(bgColor)

	stTeal = lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorTeal)).
		Background(bgColor)

	stSection = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorAccent)).
			Background(bgColor).
			Bold(true)

	stWarningBold = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorAmber)).
			Background(bgColor).
			Bold(true)

	stOutput = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D5DEEA")).
			Background(bgColor)

	stErrorSoft = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D9A7A7")).
			Background(bgColor)

	stBorder = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorBorder)).
			Background(bgColor)

	stSearchMatch = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorAmber)).
			Background(bgColor).
			Bold(true).
			Underline(true)

	stSearchMatchSelected = lipgloss.NewStyle().
				Foreground(lipgloss.Color(colorAmber)).
				Background(lipgloss.Color(colorSelection)).
				Bold(true).
				Underline(true)

	stSearchCursor = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorBg)).
			Background(lipgloss.Color(colorAccent))

	stDiffAdd = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorGreen)).
			Background(bgColor)

	stDiffRemove = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorRed)).
			Background(bgColor)

	stDiffContext = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorMuted)).
			Background(bgColor)

	stEditorCursor = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorBg)).
			Background(lipgloss.Color(colorAccent)).
			Bold(true)

	stBadge = lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorAmber)).
		Background(bgColor)

	stSelected = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorText)).
			Background(lipgloss.Color(colorSelection)).
			Bold(true)

	stSelectedMuted = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorMuted)).
			Background(lipgloss.Color(colorSelection))

	stSelectedAccent = lipgloss.NewStyle().
				Foreground(lipgloss.Color(colorAccent)).
				Background(lipgloss.Color(colorSelection)).
				Bold(true)

	stBG = lipgloss.NewStyle().Background(bgColor)

	stCodeKeyword = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorAccent)).
			Background(bgColor).
			Bold(true)

	stCodeType = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorTeal)).
			Background(bgColor)

	stCodeFunction = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorAmber)).
			Background(bgColor)

	stCodeString = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorGreen)).
			Background(bgColor)

	stCodeNumber = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorAmber)).
			Background(bgColor)

	stCodeComment = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorFaint)).
			Background(bgColor).
			Italic(true)

	stCodeOperator = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A9BCD0")).
			Background(bgColor)

	stCodePunctuation = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#B7C0CE")).
				Background(bgColor)
)

// tokenStyle maps Chroma token categories to the restrained gophl palette.
// The actual tokenization is done by Chroma's Go lexer.
func tokenStyle(t chroma.TokenType) lipgloss.Style {
	switch {
	case t.InCategory(chroma.Comment):
		return stCodeComment
	case t == chroma.KeywordType:
		return stCodeType
	case t.InCategory(chroma.Keyword):
		return stCodeKeyword
	case t == chroma.NameFunction || t == chroma.NameFunctionMagic:
		return stCodeFunction
	case t == chroma.NameBuiltin || t == chroma.NameBuiltinPseudo:
		return stCodeType
	case t.InCategory(chroma.LiteralString):
		return stCodeString
	case t.InCategory(chroma.LiteralNumber):
		return stCodeNumber
	case t.InCategory(chroma.Operator):
		return stCodeOperator
	case t.InCategory(chroma.Punctuation):
		return stCodePunctuation
	default:
		return stText
	}
}

// highlightGo returns one ANSI-styled string per source line. Tabs are expanded
// to four spaces so line numbers and wrapping stay aligned.
func highlightGo(source string) []string {
	expanded := strings.ReplaceAll(source, "\t", "    ")
	expanded = strings.TrimSuffix(expanded, "\n")
	if expanded == "" {
		return nil
	}

	lexer := lexers.Get("go")
	if lexer == nil {
		return strings.Split(expanded, "\n")
	}

	iterator, err := chroma.Coalesce(lexer).Tokenise(nil, expanded)
	if err != nil {
		return strings.Split(expanded, "\n")
	}

	lines := []string{""}
	for token := iterator(); token != chroma.EOF; token = iterator() {
		parts := strings.Split(token.Value, "\n")
		style := tokenStyle(token.Type)
		for i, part := range parts {
			if i > 0 {
				lines = append(lines, "")
			}
			if part == "" {
				continue
			}
			lines[len(lines)-1] += style.Render(part)
		}
	}
	return lines
}
