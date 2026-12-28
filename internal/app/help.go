package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type helpGroup struct {
	title string
	keys  []string
}

var helpGroups = []helpGroup{
	{"Navigation", []string{"↑ ↓ / j k", "enter", "esc", "alt+left/right", "J", "B / b"}},
	{"Search", []string{"/", "ctrl+f", "F"}},
	{"Tabs and panes", []string{"t / w", "tab / shift+tab", "|", "ctrl+w"}},
	{"Selection and clipboard", []string{"space", "ctrl+a", "ctrl+c/y", "ctrl+x/m", "ctrl+v/p", "c", "o / s / r"}},
	{"File operations", []string{"n", "f2/r", "R", "d", "D", "u", "X", "P"}},
	{"Editor and apps", []string{"e", "ctrl+s", "o", "O", "!"}},
	{"Archives", []string{"a", "ctrl+x"}},
	{"View and themes", []string{"v / [ ]", "V", "i", "s/S", ".", "T"}},
	{"Git", []string{"z", "I"}},
	{"General", []string{"?", ":", "q", "ctrl+q"}},
}

type helpLine struct {
	category string
	binding  keybind
}

func (m model) helpLines() []helpLine {
	lookup := map[string]keybind{}
	for _, list := range [][]keybind{keybinds, moreKeys} {
		for _, b := range list {
			lookup[b.keys] = b
		}
	}
	query := strings.TrimSpace(m.input.Value())
	var lines []helpLine
	add := func(title string, b keybind) {
		if fuzzy(title, query) || fuzzy(b.keys+" "+b.description, query) {
			lines = append(lines, helpLine{title, b})
		}
	}
	for _, group := range helpGroups {
		for _, key := range group.keys {
			add(group.title, lookup[key])
		}
	}
	var custom []keybind
	for k, v := range m.config.Bindings {
		custom = append(custom, keybind{k, "→ " + v})
	}
	for k, v := range m.config.Commands {
		custom = append(custom, keybind{k, strings.Join(v, " ")})
	}
	slices.SortFunc(custom, func(a, b keybind) int { return strings.Compare(a.keys, b.keys) })
	for _, b := range custom {
		add("Custom shortcuts", b)
	}
	return lines
}

func (m *model) scrollHelp(key string) {
	lines := m.helpLines()
	if len(lines) == 0 {
		return
	}
	last := len(lines) - 1
	// Allow room for a category heading above every result.
	page := max(1, (m.height-2)/2)
	switch key {
	case "up":
		m.scroll = max(0, m.scroll-1)
	case "down":
		m.scroll = min(last, m.scroll+1)
	case "pgup":
		m.scroll = max(0, m.scroll-page)
	case "pgdown":
		m.scroll = min(last, m.scroll+page)
	case "tab", "shift+tab":
		starts := []int{0}
		for i := 1; i < len(lines); i++ {
			if lines[i].category != lines[i-1].category {
				starts = append(starts, i)
			}
		}
		i, _ := slices.BinarySearch(starts, m.scroll+1)
		if key == "shift+tab" {
			i += len(starts) - 2
		}
		m.scroll = starts[i%len(starts)]
	}
}

func (m model) helpPanel() string {
	rows := m.helpLines()
	title := titleStyle.Render("Shortcuts") + "  " + dimStyle.Render("Tab / Shift+Tab categories · Esc close")
	input := m.input
	input.Placeholder = "Search categories, keys or commands"
	out := []string{ansi.Truncate(title, m.width, "…"), ansi.Truncate(input.View(), m.width, "…")}
	if len(rows) == 0 {
		out = append(out, dimStyle.Render("No matches"))
	}
	previous := ""
	for _, row := range rows[min(m.scroll, len(rows)):] {
		if row.category != previous {
			if len(out)+2 > m.height {
				break
			}
			out = append(out, labelStyle.Render(row.category))
			previous = row.category
		}
		if len(out) >= m.height {
			break
		}
		b := row.binding
		line := fmt.Sprintf("  %-16s %s", sanitizeLine(b.keys), sanitizeLine(b.description))
		out = append(out, ansi.Truncate(line, m.width, "…"))
	}
	return strings.Join(out, "\n")
}
