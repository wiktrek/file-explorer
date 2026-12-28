package main

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"
)

func markdownColor(style lipgloss.Style) *string {
	switch c := style.GetForeground().(type) {
	case lipgloss.AdaptiveColor:
		if lipgloss.HasDarkBackground() {
			return &c.Dark
		}
		return &c.Light
	case lipgloss.Color:
		value := string(c)
		return &value
	}
	return nil
}

func (p previewPalette) markdownStyle() ansi.StyleConfig {
	s := styles.ASCIIStyleConfig
	bold := true
	margin := uint(0)
	s.Document.Margin = &margin
	s.Heading.Bold = &bold
	s.Heading.Color = markdownColor(p.accent)
	s.Strong = ansi.StylePrimitive{Bold: &bold}
	s.Emph = ansi.StylePrimitive{Italic: &bold}
	s.Link.Color = s.Heading.Color
	s.Link.Underline = &bold
	s.LinkText.Color = s.Heading.Color
	s.BlockQuote.Color = markdownColor(p.muted)
	s.HorizontalRule.Color = s.BlockQuote.Color
	s.Code.Color = markdownColor(p.warn)
	s.CodeBlock.Color = markdownColor(p.good)
	s.Item.Color = s.Heading.Color
	return s
}

func (p previewPalette) markdown(text string, width int) []string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = sanitizeLine(line)
	}
	r, e := glamour.NewTermRenderer(glamour.WithStyles(p.markdownStyle()), glamour.WithColorProfile(lipgloss.ColorProfile()), glamour.WithWordWrap(max(10, width)))
	if e != nil {
		return nil
	}
	out, e := r.Render(strings.Join(lines, "\n"))
	if e != nil {
		return nil
	}
	return strings.Split(strings.Trim(out, "\n"), "\n")
}

func thumbnail(path string, w, h int) []string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".gif":
	default:
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	cfg, _, e := image.DecodeConfig(f)
	if e != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 16000000/cfg.Height {
		return nil
	}
	f.Seek(0, 0)
	img, _, e := image.Decode(f)
	if e != nil {
		return nil
	}
	w = max(1, min(w, h*2*cfg.Width/cfg.Height))
	h = max(1, min(h, w*cfg.Height/(2*cfg.Width)))
	rows := make([]string, h)
	for y := range rows {
		var line strings.Builder
		for x := 0; x < w; x++ {
			at := func(j int) (uint32, uint32, uint32) {
				r, g, b, _ := img.At(x*cfg.Width/w, j*cfg.Height/(2*h)).RGBA()
				return r >> 8, g >> 8, b >> 8
			}
			r, g, b := at(y * 2)
			a, c, d := at(y*2 + 1)
			fmt.Fprintf(&line, "\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm▀", r, g, b, a, c, d)
		}
		rows[y] = line.String() + "\x1b[0m"
	}
	return rows
}

func (m *model) imageViewer(path string) tea.Cmd {
	var cmd *exec.Cmd
	if os.Getenv("KITTY_WINDOW_ID") != "" {
		cmd = exec.Command("kitten", "icat", path)
	} else if os.Getenv("TERM_PROGRAM") == "iTerm.app" {
		cmd = exec.Command("imgcat", path)
	} else {
		cmd = exec.Command("chafa", path)
	}
	return tea.Exec(&viewer{cmd}, func(e error) tea.Msg { return externalEditorClosedMsg{e} })
}

type viewer struct{ *exec.Cmd }

func (v *viewer) Run() error {
	if e := v.Cmd.Run(); e != nil {
		return e
	}
	fmt.Fprint(v.Stdout, "\nEnter to return")
	var b [1]byte
	_, e := v.Stdin.Read(b[:])
	return e
}

func (v *viewer) SetStdin(r io.Reader) { v.Stdin = r }

func (v *viewer) SetStdout(w io.Writer) { v.Stdout = w }

func (v *viewer) SetStderr(w io.Writer) { v.Stderr = w }
