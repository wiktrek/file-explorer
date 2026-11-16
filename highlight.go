package main

import (
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/lipgloss"
)

// maxHighlightLines caps how much of a file gets tokenized, the preview pane
// never shows more than a screenful anyway
const maxHighlightLines = 500

// token styles use the 16 ANSI colors so they follow the terminal's theme,
// like the rest of the UI
var (
	hlComment  = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Italic(true)
	hlKeyword  = lipgloss.NewStyle().Foreground(lipgloss.Color("5"))
	hlType     = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	hlString   = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	hlNumber   = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	hlFunction = lipgloss.NewStyle().Foreground(lipgloss.Color("4"))
	hlBuiltin  = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	hlTag      = lipgloss.NewStyle().Foreground(lipgloss.Color("4"))
	hlAttr     = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	hlInserted = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	hlDeleted  = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	hlHeading  = lipgloss.NewStyle().Foreground(lipgloss.Color("4")).Bold(true)
	hlStrong   = lipgloss.NewStyle().Bold(true)
	hlEmph     = lipgloss.NewStyle().Italic(true)
)

func tokenStyle(t chroma.TokenType) (lipgloss.Style, bool) {
	switch {
	case t.InCategory(chroma.Comment):
		return hlComment, true
	case t.InSubCategory(chroma.LiteralString):
		return hlString, true
	case t.InSubCategory(chroma.LiteralNumber), t == chroma.KeywordConstant:
		return hlNumber, true
	case t == chroma.KeywordType:
		return hlType, true
	case t.InCategory(chroma.Keyword), t == chroma.OperatorWord:
		return hlKeyword, true
	case t == chroma.NameFunction, t == chroma.NameFunctionMagic:
		return hlFunction, true
	case t == chroma.NameClass, t == chroma.NameNamespace:
		return hlType, true
	case t == chroma.NameBuiltin, t == chroma.NameBuiltinPseudo, t == chroma.NameDecorator:
		return hlBuiltin, true
	case t == chroma.NameTag:
		return hlTag, true
	case t == chroma.NameAttribute:
		return hlAttr, true
	case t == chroma.GenericInserted:
		return hlInserted, true
	case t == chroma.GenericDeleted:
		return hlDeleted, true
	case t == chroma.GenericHeading, t == chroma.GenericSubheading:
		return hlHeading, true
	case t == chroma.GenericStrong:
		return hlStrong, true
	case t == chroma.GenericEmph:
		return hlEmph, true
	}
	return lipgloss.Style{}, false
}

// lexerFor picks a lexer by file name, then by shebang. nil means plain text
func lexerFor(path, text string) chroma.Lexer {
	lexer := lexers.Match(filepath.Base(path))
	if lexer == nil && strings.HasPrefix(text, "#!") {
		lexer = lexers.Analyse(text)
	}
	if lexer == nil {
		return nil
	}
	return chroma.Coalesce(lexer)
}

// highlight returns the first lines of text, sanitized and colored for the
// terminal. ok is false when there's no lexer for the file
func highlight(path, text string) (lines []string, ok bool) {
	lexer := lexerFor(path, text)
	if lexer == nil {
		return nil, false
	}
	if n := nthIndex(text, '\n', maxHighlightLines); n != -1 {
		text = text[:n]
	}
	it, err := lexer.Tokenise(nil, text)
	if err != nil {
		return nil, false
	}
	var line strings.Builder
	for tok := it(); tok != chroma.EOF; tok = it() {
		// tokens like block comments span lines, every line gets its own escape codes
		for i, piece := range strings.Split(tok.Value, "\n") {
			if i > 0 {
				lines = append(lines, line.String())
				line.Reset()
			}
			piece = sanitizeLine(piece)
			if piece == "" {
				continue
			}
			if style, ok := tokenStyle(tok.Type); ok {
				piece = style.Render(piece)
			}
			line.WriteString(piece)
		}
	}
	lines = append(lines, line.String())
	return lines, true
}

// nthIndex is the index of the nth c in s, or -1
func nthIndex(s string, c byte, n int) int {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			if n--; n == 0 {
				return i
			}
		}
	}
	return -1
}
