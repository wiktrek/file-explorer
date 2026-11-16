package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestHighlight(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI)
	defer lipgloss.SetColorProfile(termenv.Ascii)

	src := "package main\n\n/* two\nlines */\nfunc main() {\n\tprintln(\"hi\\x1b[2J\")\n}\n"
	lines, ok := highlight("main.go", src)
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

	if _, ok := highlight("notes.unknownext", "hello"); ok {
		t.Error("unknown file type was highlighted")
	}
	if _, ok := highlight("script", "#!/bin/sh\necho hi\n"); !ok {
		t.Error("shebang not detected")
	}
}
