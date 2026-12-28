package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestStatusAlignment(t *testing.T) {
	m := testModel(t, t.TempDir())
	m.config.Git = true
	m.files = []File{{path: "clean", icon: "x"}, {path: "modified", icon: "x"}, {path: "untracked", icon: "x"}, {path: "both", icon: "x"}}
	m.git = map[string]string{"modified": "M", "untracked": "??", "both": "MM"}
	m.marks[filepath.Join(m.currentDir, "modified")] = true
	rows := strings.Split(ansi.Strip(listView(m, 40, 4)), "\n")
	for i, row := range rows {
		prefix, _, found := strings.Cut(row, m.files[i].path)
		if !found || ansi.StringWidth(prefix) != 6 {
			t.Fatalf("misaligned %q", row)
		}
	}
}

func TestThemePicker(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses XDG_CONFIG_HOME")
	}
	t.Cleanup(func() { applyTheme("") })
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Chdir(dir)
	path := configPaths()[1]
	write(t, path, `{"Commands":{"x":["echo","hello"]},"Extra":123,"Theme":"harbor"}`)
	m := testModel(t, dir)
	m = send(t, m, "T", "right")
	if m.panel != "T" || !strings.Contains(m.View(), "‹fern›") {
		t.Fatal(m.View())
	}
	m = send(t, m, "esc")
	if m.config.Theme != "" || m.panel != "" || loadConfig().Theme != "harbor" {
		t.Fatal("cancel changed settings")
	}
	m = send(t, m, ":", "choose theme", "enter", "left", "enter")
	data, err := os.ReadFile(path)
	var fields map[string]any
	if err != nil || json.Unmarshal(data, &fields) != nil || fields["Extra"] != float64(123) || loadConfig().Theme != "mono" || len(loadConfig().Commands["x"]) != 2 {
		t.Fatal(string(data), err)
	}
	put(t, path, "invalid")
	if saveTheme("fern") == nil {
		t.Fatal("overwrote invalid config")
	}
}
