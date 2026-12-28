package app

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/wiktrek/file-explorer/internal/display"
)

type location struct {
	dir, name     string
	back, forward []string
}
type extras struct {
	workspace
	back, forward, bookmarks   []string
	travel, content, noPreview bool
	tabs                       []location // inactive tabs in display order
	tab, split, scroll         int
	panel, target              string
	git                        map[string]string
	gitGen, gitStarted         int
	free                       string
	undo                       [][]change
	visits                     map[string]int
	shared                     historyState
	clickPath                  string
	clicked                    time.Time
	pending                    *transfer
	entries                    []string
}

func fuzzy(name, q string) bool {
	q = strings.ToLower(q)
	for _, r := range strings.ToLower(name) {
		if q == "" {
			return true
		}
		if strings.HasPrefix(q, string(r)) {
			q = q[len(string(r)):]
		}
	}
	return q == ""
}

func bookmarkFile() string {
	d, e := os.UserConfigDir()
	if e != nil {
		return ""
	}
	return filepath.Join(d, "tfe", "bookmarks.json")
}

func readBookmarks() []string {
	var paths []string
	data, _ := os.ReadFile(bookmarkFile())
	json.Unmarshal(data, &paths)
	return paths
}

func (m *model) bookmark() {
	paths := slices.Clone(m.bookmarks)
	if i := slices.Index(paths, m.currentDir); i >= 0 {
		paths = slices.Delete(paths, i, i+1)
	} else {
		paths = append(paths, m.currentDir)
	}
	data, _ := json.Marshal(paths)
	p := bookmarkFile()
	e := os.MkdirAll(filepath.Dir(p), 0700)
	if e == nil {
		e = os.WriteFile(p, data, 0600)
	}
	if e != nil {
		m.setError(e)
		return
	}
	m.bookmarks = paths
	m.setStatus("bookmarks updated")
}

func (m *model) history(from, to *[]string) {
	if len(*from) == 0 {
		return
	}
	i := len(*from) - 1
	old := m.currentDir
	m.travel = true
	m.loadDir((*from)[i])
	m.travel = false
	if old != m.currentDir {
		*from = (*from)[:i]
		*to = append(*to, old)
	}
}

func (m *model) switchTab(next int, closeTab bool) {
	if next == m.tab {
		return
	}
	all := slices.Insert(slices.Clone(m.tabs), m.tab, location{m.currentDir, m.selectedName(), m.back, m.forward})
	dest := all[next]
	m.travel = true
	m.loadDir(dest.dir)
	m.travel = false
	if m.statusErr {
		return
	}
	m.back, m.forward = dest.back, dest.forward
	m.selectName(dest.name)
	all = slices.Delete(all, next, next+1)
	if closeTab {
		idx := m.tab
		if idx > next {
			idx--
		} else {
			next--
		}
		all = slices.Delete(all, idx, idx+1)
	}
	m.tabs = all
	m.tab = next
}

func (m *model) prompt(panel, value string) tea.Cmd {
	m.panel = panel
	m.scroll = 0
	m.input.SetValue(value)
	m.input.CursorEnd()
	return m.input.Focus()
}

func (m *model) extraKey(k, path string) (tea.Cmd, bool) {
	if args := m.config.Commands[k]; len(args) > 0 {
		return m.execute(args, path, m.currentDir), true
	}
	switch k {
	case "T":
		m.panel = "T"
		m.scroll = max(0, slices.Index(themeNames, m.config.Theme))
		applyTheme(themeNames[m.scroll])
		m.clearPreviews()
		m.fixOffset()
	case "|":
		if m.other == nil {
			l := m.here()
			l.back = nil
			l.forward = nil
			m.other = &l
			m.reloadOther()
		} else {
			m.closeOther()
		}
	case "ctrl+w":
		m.focusOther()
	case "z":
		m.diff = !m.diff
		m.noPreview = false
		m.closeOther()
		m.clearPreviews()
	case "alt+left":
		m.history(&m.back, &m.forward)
	case "alt+right":
		m.history(&m.forward, &m.back)
	case "t":
		m.tabs = slices.Insert(m.tabs, m.tab, location{m.currentDir, m.selectedName(), m.back, m.forward})
		m.tab++
		m.back = nil
		m.forward = nil
	case "tab":
		m.switchTab((m.tab+1)%(len(m.tabs)+1), false)
	case "shift+tab":
		m.switchTab((m.tab+len(m.tabs))%(len(m.tabs)+1), false)
	case "w":
		if len(m.tabs) > 0 {
			m.switchTab((m.tab+1)%(len(m.tabs)+1), true)
		}
	case "B":
		m.bookmark()
	case "Z", "b", "?", "J", ":":
		if k == "Z" {
			m.pruneVisits()
		}
		return m.prompt(k, ""), true
	case "F":
		cmd := m.startSearch(true)
		m.content = true
		return cmd, true
	case "v":
		if m.other != nil {
			m.closeOther()
			m.noPreview = false
		} else {
			m.noPreview = !m.noPreview
		}
	case "[", "]":
		m.clearPreviews()
		if k == "[" {
			m.split -= 5
		} else {
			m.split += 5
		}
		m.split = max(25, min(75, m.split))
	case "i", "I":
		if k == "i" {
			m.config.Columns = !m.config.Columns
		} else {
			m.config.Ignore = !m.config.Ignore
		}
		return m.refresh(m.selectedName()), true
	case "!":
		dir := m.currentDir
		if ok, _ := isDirectory(path); ok {
			dir = path
		}
		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/sh"
			if runtime.GOOS == "windows" {
				shell = "cmd.exe"
			}
		}
		return m.execute([]string{shell}, path, dir), true
	case "X":
		if m.op != nil {
			m.op.cancel()
		}
	case "U":
		if !m.busy() && len(m.undo) > 0 {
			m.panel = "discard"
			m.scroll = 0
		}
	case "u":
		if !m.busy() {
			return m.revert(), true
		}
	case "R":
		if !m.busy() && path != "" {
			m.target = path
			return m.prompt("R", ""), true
		}
	case "P":
		if path != "" && !m.busy() {
			info, e := os.Lstat(path)
			if e != nil {
				m.setError(e)
			} else {
				m.target = path
				return m.prompt("P", fmt.Sprintf("%03o", info.Mode().Perm())), true
			}
		}
	case "a":
		if path != "" && !m.busy() {
			return m.browse(path), true
		}
	case "V":
		if path != "" {
			return m.imageViewer(path), true
		}
	default:
		return nil, false
	}
	return nil, true
}

func (m model) execute(args []string, path, dir string) tea.Cmd {
	argv := slices.Clone(args)
	for i := 1; i < len(argv); i++ {
		argv[i] = strings.NewReplacer("{path}", path, "{dir}", m.currentDir).Replace(argv[i])
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return externalEditorClosedMsg{err} })
}

var moreKeys = []keybind{
	{"T", "choose theme"},
	{":", "command palette"}, {"|", "toggle dual panes"}, {"ctrl+w", "switch pane"}, {"z", "Git diff preview"},
	{"↑ ↓ / j k", "move · g G first/last · pgup pgdown scroll"},
	{"ctrl+a", "mark all"},
	{"alt+left/right", "directory history"},
	{"B / b", "toggle bookmark / jump to bookmark"},
	{"t / w", "new tab / close tab"},
	{"tab / shift+tab", "next / previous tab"},
	{"Z", "frequent directories"}, {"J", "jump to directory · tab completes"},
	{"F", "search contents with ripgrep"},
	{"v / [ ]", "toggle / resize preview"},
	{"i", "size and date columns"}, {"I", "toggle Git ignore"},
	{"!", "shell in selected folder"},
	{"X", "cancel operation"},
	{"u", "undo last operation"}, {"U", "forget newest undo entry"},
	{"R", "bulk rename marked files"},
	{"P", "properties and permissions"},
	{"a", "browse and extract archive"},
	{"V", "terminal image viewer"},
	{"?", "search help"},
	{"ctrl+q", "quit outside the editor"},
	{"ctrl+s", "save in built-in editor"},
	{"ctrl+x", "extract selected archive entry"},
	{"o / s / r", "paste conflict: overwrite, skip, rename · uppercase for all"},
}

func (m model) panelRows() []string {
	var rows []string
	q := m.input.Value()
	switch m.panel {
	case "Z":
		rows = m.frequent()
	case "b":
		rows = m.bookmarks
	case "a":
		rows = m.entries
	case "J":
		path := m.expand(q)
		dir, prefix := filepath.Split(path)
		if q == "" || strings.HasSuffix(q, string(filepath.Separator)) {
			dir = path
			prefix = ""
		}
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			if f.IsDir() && strings.HasPrefix(f.Name(), prefix) {
				rows = append(rows, filepath.Join(dir, f.Name())+string(filepath.Separator))
			}
		}
		return rows
	case "R":
		for i, p := range m.targets(m.target) {
			rows = append(rows, filepath.Base(p)+" → "+replaceName(p, q, i))
		}
		return rows
	case "P":
		if info, e := os.Lstat(m.target); e == nil {
			rows = []string{m.target, info.Mode().String(), display.Size(info.Size()), info.ModTime().String()}
		}
		return rows
	case "conflict":
		return []string{m.pending.conflict, "o overwrite · s skip · r auto-rename", "Uppercase applies to all · esc cancels"}
	}
	var result []string
	for _, row := range rows {
		if fuzzy(row, q) {
			result = append(result, row)
		}
	}
	return result
}

func (m model) expand(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		p = filepath.Join(home, strings.TrimPrefix(p, "~"))
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(m.currentDir, p)
	}
	return filepath.Clean(p)
}

func (m model) panelView() string {
	if m.panel == "discard" {
		return "Forget newest undo entry? Files stay in place. [y/N]"
	}
	if m.panel == "?" || m.panel == ":" {
		return m.helpPanel()
	}
	title := map[string]string{"Z": "Frequent directories", "b": "Bookmarks", "J": "Directory · tab completes", "P": "Permissions (octal)", "a": "Archive · enter extracts all · ctrl+x extracts selection", "R": "Rename · find=>replacement or {n}-{name}", "conflict": "Destination exists"}[m.panel]
	lines := []string{titleStyle.Render(title) + "  esc close", m.input.View()}
	rows := m.panelRows()
	h := max(1, m.height-3)
	start := max(0, m.scroll-h+1)
	for i := start; i < min(start+h, len(rows)); i++ {
		row := sanitizeLine(rows[i])
		if m.panel == "Z" {
			row = fmt.Sprintf("%4d×  %s", m.visits[rows[i]], row)
		}
		row = ansi.Truncate(row, m.width, "…")
		if i == m.scroll {
			row = cursorStyle.Render(row)
		}
		lines = append(lines, row)
	}
	if len(rows) == 0 {
		lines = append(lines, "No matches")
	}
	return strings.Join(lines, "\n")
}

func (m *model) panelKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if m.panel == "discard" {
		m.panel = ""
		if key == "y" && len(m.undo) > 0 {
			m.undo = m.undo[:len(m.undo)-1]
			m.setStatus("forgot undo entry")
		}
		return *m, nil
	}
	panel := m.panel
	if panel == "T" {
		m.themeKey(key)
		return *m, nil
	}
	if key == "esc" {
		m.panel = ""
		m.pending = nil
		m.entries = nil
		m.input.Blur()
		return *m, nil
	}
	if panel == ":" && key == "enter" {
		rows := m.helpLines()
		if m.scroll >= len(rows) {
			return *m, nil
		}
		action := rows[m.scroll].binding
		m.panel = ""
		m.input.Blur()
		m.input.SetValue("")
		return m.runAction(action.keys)
	}
	if panel == "?" || panel == ":" {
		switch key {
		case "up", "down", "pgup", "pgdown", "tab", "shift+tab":
			m.scrollHelp(key)
			return *m, nil
		}
	}
	if panel == "conflict" {
		cmd := m.resolve(key)
		return *m, cmd
	}
	switch key {
	case "up", "down", "pgup", "pgdown":
		delta := map[string]int{"up": -1, "down": 1, "pgup": -max(1, m.height-3), "pgdown": max(1, m.height-3)}[key]
		m.scroll = max(0, min(m.scroll+delta, len(m.panelRows())-1))
	case "tab", "enter", "ctrl+x":
		q := m.input.Value()
		rows := m.panelRows()
		choice := ""
		if m.scroll < len(rows) {
			choice = rows[m.scroll]
		}
		if key == "tab" {
			if panel == "J" && choice != "" {
				m.input.SetValue(choice)
				m.input.CursorEnd()
				m.scroll = 0
			}
			return *m, nil
		}
		if key == "ctrl+x" && panel != "a" {
			return *m, nil
		}
		m.panel = ""
		m.input.Blur()
		var cmd tea.Cmd
		switch panel {
		case "Z", "b":
			if choice != "" {
				m.loadDir(choice)
			}
		case "J":
			dir := m.expand(q)
			if ok, _ := isDirectory(dir); !ok && choice != "" {
				dir = choice
			}
			m.loadDir(dir)
		case "P":
			mode, e := strconv.ParseUint(q, 8, 9)
			if e != nil {
				m.setError(e)
			} else {
				cmd = m.chmod(os.FileMode(mode))
			}
		case "R":
			cmd = m.bulk(q)
		case "a":
			m.entries = nil
			if key == "enter" {
				choice = ""
			} else if choice == "" {
				return *m, nil
			}
			cmd = m.extract(choice)
		}
		return *m, cmd
	default:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		m.scroll = 0
		return *m, cmd
	}
	return *m, nil
}
