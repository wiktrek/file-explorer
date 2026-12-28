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

// Copy styles on the UI goroutine so pending previews keep their original palette.
type previewPalette struct {
	accent, muted, good, warn, bad lipgloss.Style
}

func currentPalette() previewPalette {
	return previewPalette{labelStyle.Bold(false), dimStyle, infoStyle, clipCutStyle, errorStyle}
}

func (p previewPalette) tokenStyle(t chroma.TokenType) (lipgloss.Style, bool) {
	switch {
	case t.InCategory(chroma.Comment):
		return p.muted.Italic(true), true
	case t.InSubCategory(chroma.LiteralString):
		return p.good, true
	case t.InSubCategory(chroma.LiteralNumber), t == chroma.KeywordConstant:
		return p.warn, true
	case t == chroma.KeywordType:
		return p.accent, true
	case t.InCategory(chroma.Keyword), t == chroma.OperatorWord:
		return p.accent.Bold(true), true
	case t == chroma.NameFunction, t == chroma.NameFunctionMagic:
		return p.accent, true
	case t == chroma.NameClass, t == chroma.NameNamespace:
		return p.accent, true
	case t == chroma.NameBuiltin, t == chroma.NameBuiltinPseudo, t == chroma.NameDecorator:
		return p.warn, true
	case t == chroma.NameTag:
		return p.accent, true
	case t == chroma.NameAttribute:
		return p.warn, true
	case t == chroma.GenericInserted:
		return p.good, true
	case t == chroma.GenericDeleted:
		return p.bad, true
	case t == chroma.GenericHeading, t == chroma.GenericSubheading:
		return p.accent.Bold(true), true
	case t == chroma.GenericStrong:
		return lipgloss.NewStyle().Bold(true), true
	case t == chroma.GenericEmph:
		return lipgloss.NewStyle().Italic(true), true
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
func (p previewPalette) highlight(path, text string) (lines []string, ok bool) {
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
			if style, ok := p.tokenStyle(tok.Type); ok {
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
