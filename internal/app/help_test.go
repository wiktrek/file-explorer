package app

import (
	"strings"
	"testing"
)

func TestHelpCategories(t *testing.T) {
	m := send(t, testModel(t, t.TempDir()), "?")
	seen := map[string]bool{}
	for _, line := range m.helpLines() {
		k := line.binding.keys
		if k == "" || seen[k] {
			t.Fatalf("missing or duplicate shortcut %q", k)
		}
		seen[k] = true
	}
	if len(seen) != len(keybinds)+len(moreKeys) {
		t.Fatal("uncategorized shortcut")
	}
	m = send(t, m, "tab")
	if m.helpLines()[m.scroll].category != "Search" {
		t.Fatal(m.View())
	}
	m = send(t, m, "shift+tab", "shift+tab")
	if m.helpLines()[m.scroll].category != "General" {
		t.Fatal(m.View())
	}
	m = send(t, m, "archives")
	if m.scroll != 0 || !strings.Contains(m.View(), "ctrl+x") || strings.Contains(m.View(), "Navigation") {
		t.Fatal(m.View())
	}
	m = send(t, m, "esc")
	m.config.Commands = map[string][]string{"f8": {"custom-tool"}}
	m = send(t, m, "?", "custom")
	if !strings.Contains(m.View(), "custom-tool") {
		t.Fatal(m.View())
	}
}
