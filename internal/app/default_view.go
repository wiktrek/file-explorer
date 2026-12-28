package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/wiktrek/file-explorer/internal/display"
)

// paneHeight is the outer height (with borders) of the list and preview panes
func (m model) paneHeight() int {
	// Header and footer share one row each.
	return max(3, m.height-2)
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
	if len(m.marks) > 0 && m.status != "" {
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
		path = sanitizeLine(m.currentDir)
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
	if previewW > 0 {
		if m.right {
			style = style.BorderLeft(true).PaddingLeft(1)
		} else {
			style = style.BorderRight(true).PaddingRight(1)
		}
	}
	list := style.Width(listW - style.GetHorizontalBorderSize()).Height(h).Render(listView(m, listW-4, h-2))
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
		other := paneStyle.Width(previewW).Height(h).Render(body)
		if m.right {
			return lipgloss.JoinHorizontal(lipgloss.Top, other, list)
		}
		return lipgloss.JoinHorizontal(lipgloss.Top, list, other)
	}
	preview := paneStyle.Width(previewW).Height(h).Render(previewView(m, previewW-4, h-2))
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
		if m.config.Git || len(m.git) > 0 {
			tag := m.git[file.path]
			field := fmt.Sprintf("%-2s", tag)
			if i != m.cursor && tag != "" {
				field = gitStyle(tag).Render(field)
			}
			gutter += field + " "
		}
		suffix := ""
		if m.config.Columns && width >= 32 && !file.modTime.IsZero() {
			suffix = fmt.Sprintf(" %9s %s", display.Size(file.size), file.modTime.Format("2006-01-02"))
		}
		room := width - ansi.StringWidth(suffix)
		row := ansi.Truncate(gutter+file.icon+strings.Repeat(" ", max(1, 2-ansi.StringWidth(file.icon)))+sanitizeLine(name), room, "…")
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
	if m.panel == "T" {
		return m.themeBar()
	}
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
		return statusBar(m)
	}
	return ansi.Truncate(s, m.width, "…")
}

// Keep shortcuts on one line. Drop lower-priority hints as space runs out.
func statusBar(m model) string {
	summary := dimStyle.Render(m.summary())
	if !m.config.keybinds {
		return ansi.Truncate(summary, m.width, "…")
	}
	var hints string
	for _, item := range []keybind{{"?", "help"}, {":", "commands"}, {"/", "search"}, {"T", "theme"}} {
		next := labelStyle.Render(item.keys) + " " + dimStyle.Render(item.description)
		if hints != "" {
			next = hints + "   " + next
		}
		if ansi.StringWidth(summary)+ansi.StringWidth(next)+3 > m.width {
			break
		}
		hints = next
	}
	gap := m.width - ansi.StringWidth(summary) - ansi.StringWidth(hints)
	if gap < 1 {
		return ansi.Truncate(summary, m.width, "…")
	}
	return summary + strings.Repeat(" ", gap) + hints
}
