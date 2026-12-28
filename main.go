package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type externalEditorClosedMsg struct{ err error }

type openedMsg struct {
	name string
	err  error
}

func initialModel(config Config) model {
	input := textinput.New()
	input.Prompt = ""
	input.Cursor.SetMode(cursor.CursorStatic)
	m := model{
		config:    config,
		viewState: viewDefault,
		input:     input,
		editor:    newEditor(),
		marks:     map[string]bool{},
		previews:  map[string]*preview{},
	}
	m.split = 40
	m.bookmarks = readBookmarks()
	m.loadDir(config.defaultPath)
	return m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tea.SetWindowTitle("TFE"), waitChange(m.watcher))
}

// Update handles msg, then starts loading the preview if the selection changed
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	nm := next.(model)
	if nm.dirty && nm.viewState == viewDefault && nm.panel == "" && nm.op == nil && !nm.recursive {
		nm.dirty = false
		refresh := nm.refresh(nm.selectedName())
		nm.reloadOther()
		cmd = tea.Batch(cmd, refresh)
	}
	if nm.currentDir != m.currentDir || nm.other != m.other || nm.gitGen != m.gitGen {
		nm.syncWatches()
	}
	if nm.other != nil && nm.listOptions() != m.listOptions() {
		nm.reloadOther()
	}
	if nm.config.Git && nm.gitStarted != nm.gitGen {
		nm.gitStarted = nm.gitGen
		gen, dir := nm.gitGen, nm.currentDir
		cmd = tea.Batch(cmd, func() tea.Msg { return gitMsg{gen, gitTags(dir)} })
	}
	if pcmd := nm.previewCmd(); pcmd != nil {
		cmd = tea.Batch(cmd, pcmd)
	}
	return nm, cmd
}

func (m model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case changedMsg:
		m.dirty = true
		return m, waitChange(m.watcher)
	case gitMsg:
		if msg.gen == m.gitGen {
			m.git = msg.tags
		}
		return m, nil
	case tea.WindowSizeMsg:
		m.clearPreviews()
		m.height = msg.Height
		m.width = msg.Width
		m.editor.SetWidth(m.width)
		m.editor.SetHeight(max(1, m.height-2))
		m.fixOffset()
		return m, nil
	case searchResultMsg:
		if msg.id == m.searchID && m.recursive && m.search != "" {
			if msg.err != nil {
				m.setError(msg.err)
				return m, nil
			}
			m.files = msg.files
			m.setCursor(m.cursor)
			m.setStatus(fmt.Sprintf("%d found", len(msg.files)))
			if msg.truncated {
				m.setStatus(fmt.Sprintf("%d found (stopped early, try a longer query)", len(msg.files)))
			}
		}
		return m, nil
	case externalEditorClosedMsg:
		cmd := m.refresh(m.selectedName())
		if msg.err != nil {
			m.setError(msg.err)
		}
		return m, cmd
	case openedMsg:
		if msg.err != nil {
			m.setError(msg.err)
		} else {
			m.setStatus("opened " + msg.name)
		}
		return m, nil
	case previewMsg:
		m.gotPreview(msg)
		return m, nil
	case opTickMsg:
		// keeps the progress redrawing while an operation runs
		if m.op != nil {
			return m, opTick()
		}
		return m, nil
	case opDoneMsg:
		return m, m.finishOp(msg)
	case tea.KeyMsg:
		if m.panel != "" {
			return m.panelKey(msg)
		}
		if msg.String() == "ctrl+q" && m.viewState != viewEditor {
			return m.quit()
		}
		switch m.viewState {
		case viewDefault:
			if m.searching {
				return m.updateSearch(msg)
			}
			return m.updateDefault(msg)
		case viewNew, viewRename:
			return m.updateInput(msg)
		case viewConfirmDelete:
			return m.updateConfirmDelete(msg)
		case viewEditor:
			return m.updateEditor(msg)
		}
	}
	return m, nil
}

// quit asks first when an operation would be cut off halfway
func (m model) quit() (tea.Model, tea.Cmd) {
	if m.op != nil && !m.quitArmed {
		m.quitArmed = true
		m.setError(fmt.Errorf("%s %s is still running, quitting now leaves it half done. Press again to quit anyway", m.op.verb, m.op.label))
		return m, nil
	}
	return m, tea.Quit
}

func (m model) updateDefault(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if alt := m.config.Bindings[key]; alt != "" {
		key = alt
	}
	return m.runAction(key)
}
func (m model) runAction(key string) (tea.Model, tea.Cmd) {
	if key != "q" && key != "ctrl+q" {
		m.quitArmed = false
	}
	m.status = ""
	m.statusErr = false
	file, hasFile := m.selected()
	path := ""
	if hasFile {
		path = filepath.Join(m.currentDir, file.path)
	}

	if cmd, ok := m.extraKey(key, path); ok {
		return m, cmd
	}
	switch key {
	case "q":
		return m.quit()
	case "up", "k":
		m.moveCursor(-1, true)
	case "down", "j":
		m.moveCursor(1, true)
	case "pgup", "ctrl+u":
		m.moveCursor(-m.listHeight(), false)
	case "pgdown", "ctrl+d":
		m.moveCursor(m.listHeight(), false)
	case "home", "g":
		m.setCursor(0)
	case "end", "G":
		m.setCursor(len(m.files) - 1)
	case "esc", "backspace", "left", "h":
		if m.search != "" {
			m.clearSearch()
			return m, m.refresh(m.selectedName())
		}
		if key == "esc" && len(m.marks) > 0 {
			clear(m.marks)
			m.setStatus("cleared marks")
			return m, nil
		}
		from := filepath.Base(m.currentDir)
		m.loadDir(goUp(m.currentDir))
		m.selectName(from)
	case "enter", "right", "l":
		if !hasFile {
			return m, nil
		}
		if file.isDir {
			m.loadDir(path)
			return m, nil
		}
		if key == "enter" {
			// text goes to $EDITOR, images, PDFs and the like to their own app
			if text, isText, _, err := readText(path, 8*1024); err == nil && !isText && text != "" {
				return m, openDefault(path)
			}
			return m, m.openExternal(path)
		}
	case "o":
		if hasFile {
			return m, m.openExternal(path)
		}
	case "O":
		if hasFile {
			return m, openDefault(path)
		}
	case "e":
		if hasFile && !file.isDir {
			return m, m.openEditor(path)
		}
	case " ":
		if hasFile {
			if m.marks[path] {
				delete(m.marks, path)
			} else {
				m.marks[path] = true
			}
			m.moveCursor(1, false)
		}
	case "ctrl+a":
		// mark everything shown, or unmark it when it's all marked already
		all := true
		for _, f := range m.files {
			all = all && m.marks[filepath.Join(m.currentDir, f.path)]
		}
		for _, f := range m.files {
			if all {
				delete(m.marks, filepath.Join(m.currentDir, f.path))
			} else {
				m.marks[filepath.Join(m.currentDir, f.path)] = true
			}
		}
	case "s":
		m.sortBy = (m.sortBy + 1) % 3
		m.setStatus("sorted by " + m.sortBy.String())
		return m, m.refresh(m.selectedName())
	case "S":
		m.reverse = !m.reverse
		return m, m.refresh(m.selectedName())
	case "/":
		return m, m.startSearch(false)
	case "ctrl+f":
		return m, m.startSearch(true)
	case "d", "delete", "D", "shift+delete":
		if targets := m.targets(path); len(targets) > 0 && !m.busy() {
			m.viewState = viewConfirmDelete
			m.deleteTargets = targets
			m.deletePermanent = key == "D" || key == "shift+delete"
			m.confirmYes = false
		}
	case "f2", "r":
		if hasFile && !m.busy() {
			m.viewState = viewRename
			m.input.SetValue(filepath.Base(file.path))
			m.input.CursorEnd()
			return m, m.input.Focus()
		}
	case "ctrl+n", "n":
		if m.busy() {
			return m, nil
		}
		m.viewState = viewNew
		m.input.SetValue("")
		return m, m.input.Focus()
	case "ctrl+c", "y", "ctrl+x", "m":
		if targets := m.targets(path); len(targets) > 0 {
			cut := key == "ctrl+x" || key == "m"
			m.clipboard = Clipboard{paths: targets, cut: cut}
			clear(m.marks)
			verb := "copied "
			if cut {
				verb = "cut "
			}
			m.setStatus(verb + itemsLabel(targets) + ", ctrl+v to paste")
		}
	case "ctrl+v", "p":
		return m, m.paste()
	case "c":
		if hasFile {
			viaTerminal, err := copyToClipboard(path)
			switch {
			case err != nil:
				m.setError(err)
			case viaTerminal:
				m.setStatus("sent path to the terminal clipboard (needs OSC 52 support) " + path)
			default:
				m.setStatus("copied path " + path)
			}
		}
	case ".":
		m.config.showHidden = !m.config.showHidden
		return m, m.refresh(m.selectedName())
	}
	return m, nil
}

// targets are the marked files, or the selected one when nothing is marked
func (m model) targets(selected string) []string {
	if len(m.marks) == 0 {
		if selected == "" {
			return nil
		}
		return []string{selected}
	}
	paths := slices.Collect(maps.Keys(m.marks))
	slices.Sort(paths)
	return paths
}

func (m model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.clearSearch()
		return m, m.refresh(m.selectedName())
	case "enter":
		m.searching = false
		m.input.Blur()
		if m.search == "" {
			m.recursive = false
			m.content = false
		}
		return m, nil
	case "up", "ctrl+p":
		m.moveCursor(-1, true)
		return m, nil
	case "down", "ctrl+n":
		m.moveCursor(1, true)
		return m, nil
	case "tab":
		if m.content {
			return m, nil
		}
		m.recursive = !m.recursive
		return m, m.applySearch()
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != m.search {
		m.search = m.input.Value()
		m.cursor = 0
		return m, tea.Batch(cmd, m.applySearch())
	}
	return m, cmd
}

// updateInput handles the rename and new file prompts
func (m model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.closeInput()
		return m, nil
	case "enter":
		name := strings.TrimSpace(m.input.Value())
		state := m.viewState
		m.closeInput()
		if name == "" {
			return m, nil
		}
		if state == viewNew {
			return m, m.create(name)
		}
		return m, m.rename(name)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) updateConfirmDelete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "left", "right", "h", "l", "tab":
		m.confirmYes = !m.confirmYes
		return m, nil
	case "y":
		m.confirmYes = true
	case "n", "esc", "q":
		m.confirmYes = false
	case "enter":
	default:
		return m, nil
	}
	m.viewState = viewDefault
	targets := m.deleteTargets
	m.deleteTargets = nil
	if !m.confirmYes {
		return m, nil
	}
	for _, p := range targets {
		if isProtected(p) {
			m.setError(fmt.Errorf("refusing to delete %s", p))
			return m, nil
		}
	}
	return m, m.deletePaths(targets, m.deletePermanent)
}

func (m *model) closeInput() {
	m.viewState = viewDefault
	m.input.Blur()
	m.input.SetValue("")
}

func (m *model) create(name string) tea.Cmd {
	folder := strings.HasSuffix(name, "/") || strings.HasSuffix(name, string(filepath.Separator))
	if err := createPath(filepath.Join(m.currentDir, name), folder); err != nil {
		m.setError(err)
		return nil
	}
	// "a/b/c.txt" shows up as "a" in the current folder
	first := strings.Split(filepath.ToSlash(filepath.Clean(name)), "/")[0]
	m.undo = []change{record(filepath.Join(m.currentDir, name), "")}
	m.setStatus("created " + name)
	m.clearSearch()
	return m.refresh(first)
}

func (m *model) rename(name string) tea.Cmd {
	file, ok := m.selected()
	if !ok {
		return nil
	}
	src := filepath.Join(m.currentDir, file.path)
	dst := filepath.Join(filepath.Dir(src), name)
	if src == dst {
		return nil
	}
	var err error
	if strings.EqualFold(src, dst) && sameFile(src, dst) {
		// only the case changed, on case insensitive filesystems dst "already exists"
		err = os.Rename(src, dst)
	} else {
		err = moveFile(src, dst, nil)
	}
	if err != nil {
		m.setError(err)
		return nil
	}
	m.undo = []change{record(dst, src)}
	for i, p := range m.clipboard.paths {
		if p == src {
			m.clipboard.paths[i] = dst
		}
	}
	if m.marks[src] {
		delete(m.marks, src)
		m.marks[dst] = true
	}
	rel, _ := filepath.Rel(m.currentDir, dst)
	return m.refresh(rel)
}

func (m *model) openExternal(path string) tea.Cmd {
	return tea.ExecProcess(editorCommand(path), func(err error) tea.Msg {
		return externalEditorClosedMsg{err}
	})
}

// openDefault opens path with the system's default app, without waiting for it
func openDefault(path string) tea.Cmd {
	return func() tea.Msg {
		// no stdout/stderr, so the app's messages don't land on top of the UI
		cmd := openCommand(path)
		if err := cmd.Start(); err != nil {
			return openedMsg{err: err}
		}
		go cmd.Wait()
		return openedMsg{name: filepath.Base(path)}
	}
}

// loadDir switches to dir, clearing any search
func (m *model) loadDir(dir string) {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	files, err := loadFiles(dir, m.listOptions())
	if err != nil {
		m.setError(err)
		return
	}
	m.clearSearch()
	if m.currentDir != "" && dir != m.currentDir && !m.travel {
		m.back = append(m.back, m.currentDir)
		m.forward = nil
	}
	m.currentDir = dir
	m.clearPreviews()
	m.metadata()
	m.files = files
	m.cursor = 0
	m.offset = 0
}

// refresh reloads the current folder (or reruns the search) and tries to keep
// selectName under the cursor
func (m *model) refresh(selectName string) tea.Cmd {
	m.clearPreviews()
	m.metadata()
	if m.recursive && m.search != "" {
		return m.applySearch()
	}
	files, err := loadFiles(m.currentDir, m.listOptions())
	if err != nil {
		m.setError(err)
		// the folder is gone, go up until something exists
		for !pathExists(m.currentDir) && m.currentDir != goUp(m.currentDir) {
			m.currentDir = goUp(m.currentDir)
		}
		files, _ = loadFiles(m.currentDir, m.listOptions())
	}
	if m.search != "" {
		files = filterFiles(files, m.search)
	}
	m.files = files
	if !m.selectName(selectName) {
		m.setCursor(m.cursor)
	}
	return nil
}

func (m *model) startSearch(recursive bool) tea.Cmd {
	m.clearSearch()
	m.searching = true
	m.recursive = recursive
	m.input.SetValue("")
	return m.input.Focus()
}

func (m *model) applySearch() tea.Cmd {
	if m.cancelSearch != nil {
		m.cancelSearch()
		m.cancelSearch = nil
	}
	if !m.recursive || m.search == "" {
		m.status = ""
		files, _ := loadFiles(m.currentDir, m.listOptions())
		m.files = filterFiles(files, m.search)
		m.setCursor(m.cursor)
		return nil
	}
	m.files = nil
	m.setCursor(0)
	m.searchID++
	ctx, cancel := context.WithCancel(context.Background())
	m.cancelSearch = cancel
	id, root, query, hidden := m.searchID, m.currentDir, m.search, m.config.showHidden
	m.setStatus("searching...")
	return func() tea.Msg {
		if m.content {
			return grep(ctx, id, root, query, hidden, m.config.Ignore)
		}
		return searchRecursive(ctx, id, root, query, hidden, m.config.Ignore)
	}
}

func (m *model) clearSearch() {
	if m.cancelSearch != nil {
		m.cancelSearch()
		m.cancelSearch = nil
	}
	m.content = false
	m.search = ""
	m.searching = false
	m.recursive = false
	m.input.Blur()
	m.input.SetValue("")
}

func (m model) selected() (File, bool) {
	if m.cursor < 0 || m.cursor >= len(m.files) {
		return File{}, false
	}
	return m.files[m.cursor], true
}

func (m model) selectedName() string {
	f, _ := m.selected()
	return f.path
}

func (m *model) selectName(name string) bool {
	if name == "" {
		return false
	}
	for i, f := range m.files {
		if f.path == name {
			m.setCursor(i)
			return true
		}
	}
	return false
}

// moveCursor moves by delta, wrap makes it jump to the other end of the list
func (m *model) moveCursor(delta int, wrap bool) {
	n := len(m.files)
	if n == 0 {
		return
	}
	c := m.cursor + delta
	if wrap {
		c = (c%n + n) % n
	}
	m.setCursor(c)
}

func (m *model) setCursor(i int) {
	m.cursor = max(0, min(i, len(m.files)-1))
	m.fixOffset()
}

// fixOffset scrolls the list so the cursor is visible
func (m *model) fixOffset() {
	h := m.listHeight()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+h {
		m.offset = m.cursor - h + 1
	}
	m.offset = max(0, min(m.offset, len(m.files)-h))
}

func (m *model) setStatus(s string) {
	m.status = s
	m.statusErr = false
}

func (m *model) setError(err error) {
	m.status = err.Error()
	m.statusErr = true
}

func (m model) View() string {
	if m.width == 0 {
		return "Loading..."
	}
	if m.viewState == viewEditor {
		return editorView(m)
	}
	if m.panel != "" && m.panel != "T" {
		return m.panelView()
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		headerView(m),
		m.panesView(),
		promptView(m),
		helpView(m),
	)
}
