package app

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/wiktrek/file-explorer/internal/display"
)

// the textarea can't hold more lines than this, anything above would be lost on save
const maxEditorLines = 9000

const tabWidth = 4

func newEditor() textarea.Model {
	ta := textarea.New()
	ta.ShowLineNumbers = true
	ta.Prompt = ""
	ta.CharLimit = 0
	// MaxHeight also limits how many lines can be added, so set it to the textarea's own maximum
	ta.MaxHeight = 10000
	ta.Cursor.SetMode(cursor.CursorStatic)
	return ta
}

// editorFile remembers how the file looked on disk so saving doesn't change it
// more than the user did. The textarea can't show tabs or \r, so tabs are
// shown as spaces and put back on save.
type editorFile struct {
	crlf bool
	// tabs means the file indents with tabs, used for lines the user changed
	tabs bool
	// original maps each line as shown in the editor to the lines it came from
	original map[string][]string
	// modTime and size spot changes made outside TFE while editing
	modTime time.Time
	size    int64
}

func expandTabs(s string) string {
	return strings.ReplaceAll(s, "\t", strings.Repeat(" ", tabWidth))
}

func newEditorFile(text string, info os.FileInfo) editorFile {
	f := editorFile{
		crlf:     strings.Contains(text, "\r\n"),
		tabs:     strings.HasPrefix(text, "\t") || strings.Contains(text, "\n\t"),
		original: map[string][]string{},
		modTime:  info.ModTime(),
		size:     info.Size(),
	}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		shown := expandTabs(line)
		f.original[shown] = append(f.original[shown], line)
	}
	return f
}

// restore turns the editor's text back into what goes on disk. Lines that
// look like a line from the file get that line back, with its own tabs.
// Only lines the user changed get their indentation guessed.
func (f editorFile) restore(text string) string {
	used := map[string]int{}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if orig := f.original[line]; used[line] < len(orig) {
			lines[i] = orig[used[line]]
			used[line]++
		} else if f.tabs {
			lines[i] = indentWithTabs(line)
		}
	}
	text = strings.Join(lines, "\n")
	if f.crlf {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}

func (m *model) openEditor(path string) tea.Cmd {
	text, isText, size, err := readText(path, maxEditorBytes+1)
	switch {
	case err != nil:
		m.setError(err)
		return nil
	case !isText:
		m.setError(fmt.Errorf("can't edit binary files"))
		return nil
	case size > maxEditorBytes:
		m.setError(fmt.Errorf("file is too big for the built-in editor (%s), use o to open it in $EDITOR", display.Size(size)))
		return nil
	case strings.ContainsFunc(text, func(r rune) bool {
		return r < 0x20 && r != '\t' && r != '\n' && r != '\r' || r == 0x7f
	}):
		// the textarea drops these, so saving would silently change the file
		m.setError(fmt.Errorf("file has control characters, use o to open it in $EDITOR"))
		return nil
	case strings.Count(text, "\n") >= maxEditorLines:
		m.setError(fmt.Errorf("file has too many lines for the built-in editor, use o to open it in $EDITOR"))
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		m.setError(err)
		return nil
	}
	m.editorFormat = newEditorFile(text, info)

	m.editor.Reset()
	m.editor.SetWidth(m.width)
	m.editor.SetHeight(max(1, m.height-2))
	m.editor.SetValue(expandTabs(strings.ReplaceAll(text, "\r\n", "\n")))
	// SetValue leaves the cursor at the end
	for m.editor.Line() > 0 {
		m.editor.CursorUp()
	}
	m.editor.CursorStart()
	m.editorPath = path
	m.editorDirty = false
	m.editorQuit = false
	m.editorOverwrite = false
	m.viewState = viewEditor
	return m.editor.Focus()
}

func (m *model) saveEditor() error {
	info, err := os.Stat(m.editorPath)
	if err != nil {
		return err
	}
	changed := !info.ModTime().Equal(m.editorFormat.modTime) || info.Size() != m.editorFormat.size
	if changed && !m.editorOverwrite {
		m.editorOverwrite = true
		return fmt.Errorf("the file changed on disk since you opened it, press ctrl+s again to overwrite it")
	}
	text := m.editorFormat.restore(m.editor.Value())
	if err := writeFileAtomic(m.editorPath, []byte(text)); err != nil {
		return err
	}
	if info, err = os.Stat(m.editorPath); err != nil {
		return err
	}
	// what's on disk now is the new original
	m.editorFormat = newEditorFile(text, info)
	m.editorOverwrite = false
	return nil
}

// indentWithTabs turns leading groups of spaces back into tabs
func indentWithTabs(line string) string {
	trimmed := strings.TrimLeft(line, " ")
	spaces := len(line) - len(trimmed)
	return strings.Repeat("\t", spaces/tabWidth) + strings.Repeat(" ", spaces%tabWidth) + trimmed
}

func (m model) updateEditor(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+s":
		if err := m.saveEditor(); err != nil {
			m.setError(err)
		} else {
			m.editorDirty = false
			m.editorQuit = false
			m.setStatus("saved")
		}
		return m, nil
	case "esc", "ctrl+q":
		if m.editorDirty && !m.editorQuit {
			m.editorQuit = true
			m.setError(fmt.Errorf("unsaved changes, press %s again to discard them or ctrl+s to save", msg.String()))
			return m, nil
		}
		m.editor.Blur()
		m.viewState = viewDefault
		m.status = ""
		if msg.String() == "ctrl+q" {
			return m, tea.Quit
		}
		return m, m.refresh(m.selectedName())
	case "tab":
		m.editor.InsertString(strings.Repeat(" ", tabWidth))
		m.editorDirty = true
		return m, nil
	}
	m.status = ""
	m.editorQuit = false
	m.editorOverwrite = false
	before := m.editor.Length()
	beforeValue := ""
	if !m.editorDirty {
		beforeValue = m.editor.Value()
	}
	var cmd tea.Cmd
	m.editor, cmd = m.editor.Update(msg)
	if !m.editorDirty && (m.editor.Length() != before || m.editor.Value() != beforeValue) {
		m.editorDirty = true
	}
	return m, cmd
}

func editorView(m model) string {
	title := titleStyle.Render("EDIT") + " " + m.editorPath
	if m.editorDirty {
		title += clipCutStyle.Render(" [modified]")
	}
	footer := dimStyle.Render("ctrl+s save · esc close")
	if m.status != "" {
		if m.statusErr {
			footer = errorStyle.Render(m.status)
		} else {
			footer = infoStyle.Render(m.status)
		}
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		ansi.Truncate(title, m.width, "…"),
		m.editor.View(),
		ansi.Truncate(footer, m.width, "…"),
	)
}
