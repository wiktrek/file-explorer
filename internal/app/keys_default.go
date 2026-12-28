package app

import (
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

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
		if m.activeList.loading {
			m.setStatus("waiting for directory listing")
			return m, nil
		}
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
