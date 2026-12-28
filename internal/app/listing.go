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

	loading bool
	wanted  string
}
type listedMsg struct {
	next       tea.Cmd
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

	gen := l.generation + 1
	*l = listing{files: files, generation: gen, loading: len(entries) == firstPage}
	if !l.loading {
		f.Close()
		return files, nil
	}
	ctx, cancel := context.WithCancel(context.Background())

	all := files
	size := 2048
	var next tea.Cmd
	next = func() tea.Msg {
		entries, err := f.ReadDir(size)
		if ctx.Err() != nil {
			f.Close()
			return nil
		}
		if err != nil && err != io.EOF {
			cancel()
			f.Close()
			return listedMsg{generation: gen, passive: passive, err: err}
		}
		// Each published slice stays immutable while the next page is sorted.
		if len(entries) > 0 {
			page := entryFiles(dir, entries, opts, ignored)
			combined := make([]File, 0, len(all)+len(page))
			all = append(append(combined, all...), page...)
			sortFiles(all, opts.sortBy, opts.reverse)
		}
		msg := listedMsg{generation: gen, passive: passive, files: all}
		if len(entries) == size {
			msg.next = next
			size = min(size*2, 65536)
		} else {
			cancel()
			f.Close()
		}
		return msg
	}
	l.pending = next
	l.cancel = func() { cancel(); f.Close() }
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
	l.pending = msg.next
	l.loading = msg.next != nil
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
		l.wanted = selected
	}
}
