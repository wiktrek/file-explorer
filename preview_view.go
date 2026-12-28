package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/x/ansi"
)

// preview is what the preview pane shows for one path, loaded in the background
type preview struct {
	path string
	err  error
	// info is from Lstat, so links describe themselves
	info       fs.FileInfo
	linkTarget string
	isDir      bool
	// folders
	files []File
	// files
	text   string
	isText bool
	// highlighted holds colored lines when the file's language is known
	highlighted []string
}

type previewMsg struct {
	gen int
	p   *preview
}

func (palette previewPalette) loadPreview(path string, opts listOptions, dims ...int) *preview {
	p := &preview{path: path}
	p.info, p.err = os.Lstat(path)
	if p.err != nil {
		return p
	}
	if p.info.Mode()&fs.ModeSymlink != 0 {
		p.linkTarget, _ = os.Readlink(path)
	}
	p.isDir, _ = isDirectory(path)
	if p.isDir {
		p.files, p.err = loadFiles(path, opts)
	} else {
		p.text, p.isText, _, p.err = readText(path, maxPreviewBytes)
		if p.err == nil && p.isText {
			if len(dims) == 2 && strings.EqualFold(filepath.Ext(path), ".md") {
				p.highlighted = palette.markdown(p.text, dims[0])
			} else {
				p.highlighted, _ = palette.highlight(path, p.text)
			}
		} else if p.err == nil && len(dims) == 2 {
			p.highlighted = thumbnail(path, dims[0], dims[1])
		}
	}
	return p
}

// previewCmd loads the preview for the selected file unless it's cached or on its way
func (m *model) previewCmd() tea.Cmd {
	if m.viewState == viewEditor || m.other != nil {
		return nil
	}
	if _, w := m.paneWidths(); w == 0 {
		return nil
	}
	file, ok := m.selected()
	if !ok {
		return nil
	}
	path := filepath.Join(m.currentDir, file.path)
	if m.previews[path] != nil || m.previewLoading == path {
		return nil
	}
	m.previewLoading = path
	_, w := m.paneWidths()
	h := m.paneHeight()
	gen, opts := m.previewGen, m.listOptions()
	palette := currentPalette()
	diff := m.diff
	return func() tea.Msg {
		if diff {
			return previewMsg{gen: gen, p: diffPreview(path)}
		}
		return previewMsg{gen: gen, p: palette.loadPreview(path, opts, max(1, w-4), max(1, h-6))}
	}
}

func (m *model) gotPreview(msg previewMsg) {
	if msg.gen != m.previewGen {
		return
	}
	if m.previewLoading == msg.p.path {
		m.previewLoading = ""
	}
	if len(m.previews) > 256 {
		clear(m.previews)
	}
	m.previews[msg.p.path] = msg.p
}

// clearPreviews forgets cached previews, after files changed
func (m *model) clearPreviews() {
	m.previews = map[string]*preview{}
	m.previewGen++
	m.previewLoading = ""
}

func previewView(m model, width, height int) string {
	file, ok := m.selected()
	if !ok {
		return ""
	}
	path := filepath.Join(m.currentDir, file.path)
	lines := []string{labelStyle.Render(ansi.Truncate(filepath.Base(file.path), width, "…"))}
	p := m.previews[path]
	if p == nil {
		lines = append(lines, dimStyle.Render("loading…"))
		return strings.Join(lines, "\n")
	}
	if p.info != nil {
		for _, d := range p.details() {
			lines = append(lines, dimStyle.Render(ansi.Truncate(d, width, "…")))
		}
	}
	lines = append(lines, "")

	switch {
	case p.err != nil:
		lines = append(lines, errorStyle.Render(p.err.Error()))
	case p.isDir:
		if len(p.files) == 0 {
			lines = append(lines, dimStyle.Render("empty folder"))
		}
		for _, f := range p.files {
			row := ansi.Truncate(f.icon+" "+f.path, width, "…")
			if f.isDir {
				row = dirStyle.Render(row)
			}
			lines = append(lines, row)
			if len(lines) > height {
				break
			}
		}
	case !p.isText && p.highlighted == nil:
		lines = append(lines, dimStyle.Render("binary file"))
	case p.text == "" && p.highlighted == nil:
		lines = append(lines, dimStyle.Render("empty file"))
	case p.highlighted != nil:
		for _, line := range p.highlighted {
			if m.diff {
				line = colorDiffLine(line)
			}
			lines = append(lines, ansi.Truncate(line, width, "…"))
			if len(lines) > height {
				break
			}
		}
	default:
		for _, line := range strings.Split(p.text, "\n") {
			lines = append(lines, ansi.Truncate(sanitizeLine(line), width, "…"))
			if len(lines) > height {
				break
			}
		}
	}
	if len(lines) > height {
		lines = lines[:height]
		lines[height-1] = dimStyle.Render("…")
	}
	return strings.Join(lines, "\n")
}

// details are the lines under the name: size or item count, date, permissions, link target
func (p *preview) details() []string {
	first := formatSize(p.info.Size())
	if p.isDir && p.err == nil {
		first = fmt.Sprintf("%d items", len(p.files))
		if len(p.files) == 1 {
			first = "1 item"
		}
	}
	lines := []string{first + " · " + p.info.ModTime().Format("2006-01-02 15:04") + " · " + p.info.Mode().String()}
	if p.linkTarget != "" {
		lines = append(lines, "→ "+p.linkTarget)
	}
	return lines
}

// sanitizeLine makes file contents safe to draw: tabs become spaces and
// control characters (including escape sequences) are dropped
func sanitizeLine(line string) string {
	line = strings.ReplaceAll(line, "\t", "    ")
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, line)
}

func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}
