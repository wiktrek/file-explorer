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
	{"Navigation", []string{"↑ ↓ / j k", "enter", "esc", "alt+left/right", "J", "Z", "B / b"}},
	{"Search", []string{"/", "ctrl+f", "F"}},
	{"Tabs and panes", []string{"t / w", "tab / shift+tab", "|", "ctrl+w"}},
	{"Selection and clipboard", []string{"space", "ctrl+a", "ctrl+c/y", "ctrl+x/m", "ctrl+v/p", "c", "o / s / r"}},
	{"File operations", []string{"n", "f2/r", "R", "d", "D", "u", "U", "X", "P"}},
	{"Editor and apps", []string{"e", "ctrl+s", "o", "O", "!"}},
	{"Archives", []string{"a", "ctrl+x"}},
	{"View and themes", []string{"v / [ ]", "V", "i", "s/S", ".", "T"}},
	{"Git", []string{"z", "I"}},
	{"General", []string{"?", ":", "q", "ctrl+q"}},
}

// Expand grouped shortcuts into individual normal-mode actions. Context-only
// shortcuts stay in help because they require an open editor, archive or dialog.
var paletteActions = map[string][]keybind{
	"↑ ↓ / j k":       {{"up", "move up"}, {"down", "move down"}, {"g", "first item"}, {"G", "last item"}, {"pgup", "page up"}, {"pgdown", "page down"}},
	"alt+left/right":  {{"alt+left", "back in history"}, {"alt+right", "forward in history"}},
	"B / b":           {{"B", "toggle bookmark"}, {"b", "jump to bookmark"}},
	"t / w":           {{"t", "new tab"}, {"w", "close tab"}},
	"tab / shift+tab": {{"tab", "next tab"}, {"shift+tab", "previous tab"}},
	"v / [ ]":         {{"v", "toggle preview"}, {"[", "shrink list"}, {"]", "grow list"}},
	"s/S":             {{"s", "sort"}, {"S", "reverse sort"}},
	"space":           {{" ", "mark"}},
	"f2/r":            {{"f2", "rename"}},
	"ctrl+c/y":        {{"ctrl+c", "copy"}},
	"ctrl+x/m":        {{"ctrl+x", "cut"}},
	"ctrl+v/p":        {{"ctrl+v", "paste"}},
	"ctrl+s":          nil, "ctrl+x": nil, "o / s / r": nil, ":": nil, "ctrl+q": nil,
}

func displayKey(k string) string {
	if k == " " {
		return "space"
	}
	return k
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
	exactCategory := slices.ContainsFunc(helpGroups, func(g helpGroup) bool { return strings.EqualFold(g.title, query) })
	add := func(title string, b keybind) {
		if exactCategory && !strings.EqualFold(title, query) {
			return
		}
		if fuzzy(title, query) || fuzzy(displayKey(b.keys)+" "+b.description, query) {
			lines = append(lines, helpLine{title, b})
		}
	}
	for _, group := range helpGroups {
		for _, key := range group.keys {
			if m.panel != ":" {
				add(group.title, lookup[key])
				continue
			}
			actions, ok := paletteActions[key]
			if !ok {
				actions = []keybind{lookup[key]}
			}
			for _, action := range actions {
				if len(m.config.Commands[action.keys]) == 0 {
					add(group.title, action)
				}
			}
		}
	}
	var custom []keybind
	for k, v := range m.config.Bindings {
		if m.panel == ":" {
			continue
		}
		custom = append(custom, keybind{k, "→ " + v})
	}
	for k, v := range m.config.Commands {
		if len(v) == 0 {
			continue
		}
		custom = append(custom, keybind{k, strings.Join(v, " ")})
	}
	slices.SortFunc(custom, func(a, b keybind) int { return strings.Compare(a.keys, b.keys) })
	for _, b := range custom {
		if m.panel == ":" {
			add("Custom commands", b)
		} else {
			add("Custom shortcuts", b)
		}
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
	if m.panel == ":" {
		title = titleStyle.Render("Commands") + "  " + dimStyle.Render("Enter run · Tab / Shift+Tab categories · Esc close")
	}
	input := m.input
	input.Placeholder = "Search categories, keys or commands"
	out := []string{ansi.Truncate(title, m.width, "…"), ansi.Truncate(input.View(), m.width, "…")}
	if len(rows) == 0 {
		out = append(out, dimStyle.Render("No matches"))
	}
	previous := ""
	start := min(m.scroll, len(rows))
	if m.panel == ":" && start < len(rows) {
		// Include the selected command and its heading when scrolling.
		used := 2
		for start > 0 {
			cost := 1
			if rows[start-1].category != rows[start].category {
				cost++
			}
			if used+cost > m.height-2 {
				break
			}
			used += cost
			start--
		}
	}
	for i, row := range rows[start:] {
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
		line := fmt.Sprintf("  %-16s %s", sanitizeLine(displayKey(b.keys)), sanitizeLine(b.description))
		line = ansi.Truncate(line, m.width, "…")
		if m.panel == ":" && start+i == m.scroll {
			line = cursorStyle.Render("›" + strings.TrimPrefix(line, " "))
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}
