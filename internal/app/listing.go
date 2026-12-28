package app

import (
	"context"
	"io"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

const firstPage = 512

type listing struct {
	files      []File
	generation int
	pending    tea.Cmd
	cancel     context.CancelFunc
	stream     *os.File
	loading    bool
	wanted     string
}
type listedMsg struct {
	generation int
	passive    bool
	files      []File
	err        error
}

// Read a small first page synchronously. The command owns the remaining stream.
func (l *listing) open(dir string, opts listOptions, passive bool) ([]File, error) {
	f, e := os.Open(dir)
	if e != nil {
		return nil, e
	}
	entries, e := f.ReadDir(firstPage)
	if e != nil && e != io.EOF {
		f.Close()
		return nil, e
	}
	ignored := ignoredPaths(dir, opts.ignore, false)
	files := entryFiles(dir, entries, opts, ignored)
	sortFiles(files, opts.sortBy, opts.reverse)
	if l.cancel != nil {
		l.cancel()
	}
	if l.pending != nil {
		l.stream.Close()
	}
	gen := l.generation + 1
	*l = listing{files: files, generation: gen, loading: len(entries) == firstPage}
	if !l.loading {
		f.Close()
		return files, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	l.cancel = cancel
	l.stream = f
	l.pending = func() tea.Msg {
		defer cancel()
		defer f.Close()
		all := append([]File(nil), files...)
		for {
			if ctx.Err() != nil {
				return nil
			}
			entries, err := f.ReadDir(2048)
			if err == io.EOF {
				break
			}
			if err != nil {
				return listedMsg{generation: gen, passive: passive, err: err}
			}
			all = append(all, entryFiles(dir, entries, opts, ignored)...)
		}
		sortFiles(all, opts.sortBy, opts.reverse)
		return listedMsg{gen, passive, all, nil}
	}
	return files, nil
}
func (m *model) listed(msg listedMsg) {
	l := &m.activeList
	if msg.passive {
		l = &m.passiveList
	}
	if msg.generation != l.generation {
		return
	}
	l.loading = false
	if msg.err != nil {
		m.setError(msg.err)
		return
	}
	l.files = msg.files
	if msg.passive {
		if m.other != nil {
			m.otherFiles = msg.files
		}
		return
	}
	if m.recursive && m.search != "" {
		return
	}
	selected := l.wanted
	if selected == "" {
		selected = m.selectedName()
	}
	m.files = l.files
	if m.search != "" {
		m.files = filterFiles(m.files, m.search)
	}
	if !m.selectName(selected) {
		m.setCursor(m.cursor)
	}
}
