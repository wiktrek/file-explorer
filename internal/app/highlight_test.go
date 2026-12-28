package app

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestHighlight(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI)
	defer lipgloss.SetColorProfile(termenv.Ascii)

	src := "package app\n\n/* two\nlines */\nfunc Run(version string) {\n\tprintln(\"hi\\x1b[2J\")\n}\n"
	lines, ok := currentPalette().highlight("main.go", src)
	if !ok {
		t.Fatal("no lexer for main.go")
	}
	want := strings.Split(src, "\n")
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d", len(lines), len(want))
	}
	for i, line := range lines {
		if got := ansi.Strip(line); got != sanitizeLine(want[i]) {
			t.Errorf("line %d = %q, want %q", i, got, sanitizeLine(want[i]))
		}
	}
	if !strings.Contains(lines[2], "\x1b[") || !strings.Contains(lines[3], "\x1b[") {
		t.Error("block comment lines not colored on their own")
	}
	if strings.Contains(lines[5], "\x1b[2J") {
		t.Error("escape sequence from the file got through")
	}

	if _, ok := currentPalette().highlight("notes.unknownext", "hello"); ok {
		t.Error("unknown file type was highlighted")
	}
	if _, ok := currentPalette().highlight("script", "#!/bin/sh\necho hi\n"); !ok {
		t.Error("shebang not detected")
	}
}

func TestLivePreviewTheme(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(old)
	defer applyTheme("")
	for _, file := range []struct{ name, src string }{
		{"main.go", "package app\nfunc Run(version string) {}\n"},
		{"notes.md", "# Heading\n\nSome **strong** text and `code`.\n"},
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, file.name)
		put(t, path, file.src)
		applyTheme("harbor")
		m := testModel(t, dir)
		rendered := func() string { return strings.Join(m.previews[path].highlighted, "\n") }
		original := rendered()
		m = send(t, m, "T", "right")
		if original == rendered() || ansi.Strip(original) != ansi.Strip(rendered()) {
			t.Fatalf("%s preview did not recolor cleanly: %q vs %q", file.name, original, rendered())
		}
		m = send(t, m, "esc")
		if rendered() != original {
			t.Fatalf("%s cancel did not restore preview", file.name)
		}
		m = send(t, m, "T", "left")
		if strings.Contains(rendered(), "38;") || strings.Contains(rendered(), "48;") {
			t.Fatalf("mono preview has color: %q", rendered())
		}
	}
}
