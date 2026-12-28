package app

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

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
