package app

import (
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func (m model) mouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.panel != "" || m.viewState != viewDefault || m.searching || msg.Action != tea.MouseActionPress {
		return m, nil
	}
	list, other := m.paneWidths()
	y := msg.Y - 2
	if y < 0 || y >= m.listHeight() {
		return m, nil
	}
	passive := other > 0 && ((m.right && msg.X < other) || (!m.right && msg.X >= list))
	if passive {
		if m.other == nil {
			return m, nil
		}
		m.statusErr = false
		m.focusOther()
		if m.statusErr {
			return m, nil
		}
		y--
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		m.moveCursor(-3, false)
	case tea.MouseButtonWheelDown:
		m.moveCursor(3, false)
	case tea.MouseButtonLeft:
		if y < 0 || y+m.offset >= len(m.files) {
			return m, nil
		}
		m.setCursor(y + m.offset)
		path := filepath.Join(m.currentDir, m.selectedName())
		if path == m.clickPath && time.Since(m.clicked) < 400*time.Millisecond {
			m.clickPath = ""
			return m.runAction("enter")
		}
		m.clickPath, m.clicked = path, time.Now()
	}
	return m, nil
}
