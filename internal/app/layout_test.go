package app

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestCompactLayout(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "long-file-name-for-preview.txt"), "example")
	m := testModel(t, dir)
	for _, width := range []int{32, 60, 78, 100, 140} {
		m.width = width
		for _, key := range []string{"", "|", "ctrl+w", "|", "T", "esc"} {
			if key != "" {
				m = send(t, m, key)
			}
			view := m.View()
			if lipgloss.Height(view) != m.height || lipgloss.Width(view) > width || strings.Contains(promptView(m), "\n") {
				t.Fatalf("width %d after %q: %dx%d\n%s", width, key, lipgloss.Width(view), lipgloss.Height(view), view)
			}
		}
	}
}
