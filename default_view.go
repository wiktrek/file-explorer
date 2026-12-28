package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	borderColor   = lipgloss.Color("8")
	accentColor   = lipgloss.Color("12")
	paneStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(borderColor).Padding(0, 1)
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(accentColor).Padding(0, 1)
	dirStyle      = lipgloss.NewStyle().Foreground(accentColor).Bold(true)
	cursorStyle   = lipgloss.NewStyle().Reverse(true)
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	infoStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	labelStyle    = lipgloss.NewStyle().Bold(true).Foreground(accentColor)
	buttonStyle   = lipgloss.NewStyle().Padding(0, 1)
	activeButton  = buttonStyle.Reverse(true)
	clipCutStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	clipCopyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	markStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("13")).Bold(true)
)

// paneHeight is the outer height (with borders) of the list and preview panes
func (m model) paneHeight() int {
	// header + prompt line + help
	return max(3, m.height-2-lipgloss.Height(helpView(m)))
}

// listHeight is how many files fit in the list pane
func (m model) listHeight() int {
	return max(1, m.paneHeight()-2)
}

func (m model) paneWidths() (list, preview int) {
	if (m.noPreview && m.other == nil) || m.width < 60 {
		return m.width, 0
	}
	list = min(m.width-24, max(26, m.width*m.split/100))
	if m.other != nil && m.right {
		return m.width - list, list
	}
	return list, m.width - list
}

func headerView(m model) string {
	title := titleStyle.Render("TFE")
	if m.other != nil {
		if m.right {
			title += " R"
		} else {
			title += " L"
		}
	} else if m.diff && !m.noPreview {
		title += " Δ Git"
	}
	if len(m.tabs) > 0 {
		title += fmt.Sprintf(" %d/%d", m.tab+1, len(m.tabs)+1)
	}
	var parts []string
	if m.sortBy != sortName || m.reverse {
		arrow := "↓"
		if m.reverse {
			arrow = "↑"
		}
		parts = append(parts, dimStyle.Render(m.sortBy.String()+" "+arrow))
	}
	if len(m.marks) > 0 {
		parts = append(parts, markStyle.Render(fmt.Sprintf("● %d marked", len(m.marks))))
	}
	if len(m.clipboard.paths) > 0 {
		label := itemsLabel(m.clipboard.paths)
		if m.clipboard.cut {
			parts = append(parts, clipCutStyle.Render("✂ "+label))
		} else {
			parts = append(parts, clipCopyStyle.Render("⧉ "+label))
		}
	}
	right := strings.Join(parts, "  ")
	path := ""
	if !m.config.hidePath {
		path = m.currentDir
		room := m.width - lipgloss.Width(title) - lipgloss.Width(right) - 3
		if w := ansi.StringWidth(path); w > room {
			path = ansi.TruncateLeft(path, w-room+1, "…")
		}
	}
	left := title + " " + path
	gap := max(1, m.width-lipgloss.Width(left)-lipgloss.Width(right))
	return ansi.Truncate(left+strings.Repeat(" ", gap)+right, m.width, "")
}

func (m model) panesView() string {
	listW, previewW := m.paneWidths()
	h := m.paneHeight()
	style := paneStyle
	if m.other != nil {
		style = style.BorderForeground(accentColor)
	}
	list := style.Width(listW - 2).Height(h - 2).Render(listView(m, listW-4, h-2))
	if previewW == 0 {
		return list
	}
	if m.other != nil {
		passive := m
		passive.currentDir, passive.files, passive.git = m.other.dir, m.otherFiles, nil
		passive.cursor, passive.offset = 0, 0
		passive.search = ""
		passive.selectName(m.other.name)
		passive.fixOffset()
		passive.cursor = -1
		label := "Inactive"
		if !m.config.hidePath {
			label = sanitizeLine(passive.currentDir)
		}
		body := dimStyle.Render(ansi.TruncateLeft(label, max(0, ansi.StringWidth(label)-previewW+5), "…"))
		if h > 3 {
			body += "\n" + listView(passive, previewW-4, h-3)
		}
		other := paneStyle.Width(previewW - 2).Height(h - 2).Render(body)
		if m.right {
			return lipgloss.JoinHorizontal(lipgloss.Top, other, list)
		}
		return lipgloss.JoinHorizontal(lipgloss.Top, list, other)
	}
	preview := paneStyle.Width(previewW - 2).Height(h - 2).Render(previewView(m, previewW-4, h-2))
	return lipgloss.JoinHorizontal(lipgloss.Top, list, preview)
}

func listView(m model, width, height int) string {
	if len(m.files) == 0 {
		switch {
		case m.recursive && m.search != "" && m.status == "searching...":
			return dimStyle.Render("searching...")
		case m.search != "":
			return dimStyle.Render("no matches")
		default:
			return dimStyle.Render("empty folder")
		}
	}
	var rows []string
	end := min(len(m.files), m.offset+height)
	for i := m.offset; i < end; i++ {
		file := m.files[i]
		name := file.path
		if file.isDir {
			name += string(filepath.Separator)
		}
		marked := m.marks[filepath.Join(m.currentDir, file.path)]
		gutter := " "
		if marked {
			gutter = "●"
		}
		if tag := m.git[file.path]; tag != "" {
			gutter += tag + " "
		}
		suffix := ""
		if m.config.Columns && width >= 32 && !file.modTime.IsZero() {
			suffix = fmt.Sprintf(" %9s %s", formatSize(file.size), file.modTime.Format("2006-01-02"))
		}
		room := width - ansi.StringWidth(suffix)
		row := ansi.Truncate(gutter+file.icon+" "+sanitizeLine(name), room, "…")
		if suffix != "" {
			row += strings.Repeat(" ", max(0, room-ansi.StringWidth(row))) + suffix
		}
		switch {
		case i == m.cursor:
			row = cursorStyle.Render(row + strings.Repeat(" ", max(0, width-ansi.StringWidth(row))))
		case marked:
			row = markStyle.Render(row)
		case file.isDir:
			row = dirStyle.Render(row)
		}
		rows = append(rows, row)
	}
	return strings.Join(rows, "\n")
}

// promptView is the line under the panes: inputs, questions and status messages
func promptView(m model) string {
	var s string
	switch m.viewState {
	case viewConfirmDelete:
		label := itemsLabel(m.deleteTargets)
		question := "Move " + label + " to the trash?"
		if m.deletePermanent {
			question = "Permanently delete " + label + "? This can't be undone."
			if len(m.deleteTargets) == 1 {
				if isDir, _ := isDirectory(m.deleteTargets[0]); isDir {
					question = "Permanently delete folder " + label + " and everything inside it?"
				}
			}
		}
		yes, no := buttonStyle.Render("Yes"), activeButton.Render("No")
		if m.confirmYes {
			yes, no = activeButton.Render("Yes"), buttonStyle.Render("No")
		}
		s = errorStyle.Render(question) + " " + yes + " " + no
	case viewRename:
		s = labelStyle.Render("Rename: ") + m.input.View() + dimStyle.Render("  enter save · esc cancel")
	case viewNew:
		s = labelStyle.Render("New: ") + m.input.View() + dimStyle.Render("  name/ for a folder · enter create · esc cancel")
	default:
		switch {
		case m.searching:
			label, other := "Search: ", "subfolders"
			if m.content {
				s = "Contents: " + m.input.View()
				break
			}
			if m.recursive {
				label, other = "Search subfolders: ", "this folder"
			}
			s = labelStyle.Render(label) + m.input.View() + dimStyle.Render(fmt.Sprintf("  tab %s · enter done · esc cancel", other))
		case m.search != "":
			s = labelStyle.Render("Filter: ") + m.search + dimStyle.Render("  esc clear")
		}
		if m.op != nil && !m.statusErr && !m.quitArmed {
			m.status = m.op.String()
		}
		if m.status != "" {
			if s != "" {
				s += "  "
			}
			if m.statusErr {
				s += errorStyle.Render(m.status)
			} else {
				s += infoStyle.Render(m.status)
			}
		}
	}
	if s == "" {
		s = m.summary()
	}
	return ansi.Truncate(s, m.width, "…")
}

func helpView(m model) string {
	if !m.config.keybinds {
		return ""
	}
	var lines []string
	line := ""
	for _, k := range append([]keybind{{"?", "help"}, {":", "commands"}}, keybinds[:6]...) {
		item := k.keys + " " + k.description
		if line != "" && ansi.StringWidth(line+" · "+item) > m.width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " · "
		}
		line += item
	}
	lines = append(lines, line)
	return dimStyle.Render(strings.Join(lines, "\n"))
}
