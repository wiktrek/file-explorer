package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// operation is a copy, move or delete running in the background
type operation struct {
	verb  string // "copying"
	label string // "notes.txt" or "3 items"
	// bytes means done/total count bytes, otherwise items
	bytes       bool
	done, total atomic.Int64
}

func (o *operation) String() string {
	s := o.verb + " " + o.label
	done, total := o.done.Load(), o.total.Load()
	switch {
	case o.bytes && total > 0:
		s += fmt.Sprintf(" · %d%% (%s / %s)", min(100, done*100/total), formatSize(done), formatSize(total))
	case !o.bytes && total > 1:
		s += fmt.Sprintf(" · %d/%d", done, total)
	}
	return s + "…"
}

type opTickMsg struct{}

type opDoneMsg struct {
	selectName string
	status     string
	failed     bool
}

func opTick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return opTickMsg{} })
}

func (m *model) startOp(op *operation, run func() opDoneMsg) tea.Cmd {
	m.op = op
	m.quitArmed = false
	m.setStatus(op.String())
	return tea.Batch(func() tea.Msg { return run() }, opTick())
}

func (m *model) finishOp(msg opDoneMsg) tea.Cmd {
	m.op = nil
	m.quitArmed = false
	// forget marks and clipboard entries that don't exist anymore
	for p := range m.marks {
		if !pathExists(p) {
			delete(m.marks, p)
		}
	}
	m.clipboard.paths = slices.DeleteFunc(m.clipboard.paths, func(p string) bool { return !pathExists(p) })
	if len(m.clipboard.paths) == 0 {
		m.clipboard = Clipboard{}
	}
	cmd := m.refresh(msg.selectName)
	m.status, m.statusErr = msg.status, msg.failed
	return cmd
}

// busy refuses to start a file operation while another one runs
func (m *model) busy() bool {
	if m.op != nil {
		m.setError(fmt.Errorf("wait for %s to finish", m.op.verb+" "+m.op.label))
		return true
	}
	return false
}

func itemsLabel(paths []string) string {
	if len(paths) == 1 {
		return filepath.Base(paths[0])
	}
	return fmt.Sprintf("%d items", len(paths))
}

// result builds the message shown when an operation over several paths ends
func result(verb string, ok int, paths []string, err error) string {
	if err == nil {
		return verb + " " + itemsLabel(paths)
	}
	if len(paths) == 1 {
		return err.Error()
	}
	return fmt.Sprintf("%s %d of %d · %v", verb, ok, len(paths), err)
}

func (m *model) paste() tea.Cmd {
	srcs := slices.Clone(m.clipboard.paths)
	if len(srcs) == 0 {
		m.setStatus("nothing to paste, copy something with ctrl+c or cut it with ctrl+x")
		return nil
	}
	if m.busy() {
		return nil
	}
	dir := m.currentDir
	if m.clipboard.cut {
		srcs = slices.DeleteFunc(srcs, func(src string) bool { return filepath.Dir(src) == dir })
		if len(srcs) == 0 {
			m.clipboard = Clipboard{}
			return nil
		}
		for _, src := range srcs {
			if isInside(dir, src) {
				m.setError(fmt.Errorf("can't move %s into itself", filepath.Base(src)))
				return nil
			}
		}
		op := &operation{verb: "moving", label: itemsLabel(srcs)}
		op.total.Store(int64(len(srcs)))
		return m.startOp(op, func() opDoneMsg {
			var err error
			ok, last := 0, ""
			for _, src := range srcs {
				name := filepath.Base(src)
				if e := moveFile(src, filepath.Join(dir, name), nil); e != nil {
					err = e
				} else {
					ok++
					last = name
				}
				op.done.Add(1)
			}
			return opDoneMsg{selectName: last, status: result("moved", ok, srcs, err), failed: err != nil}
		})
	}

	op := &operation{verb: "copying", label: itemsLabel(srcs), bytes: true}
	return m.startOp(op, func() opDoneMsg {
		op.total.Store(treeSize(srcs))
		var err error
		ok, last := 0, ""
		for _, src := range srcs {
			name := freeName(dir, filepath.Base(src))
			dst := filepath.Join(dir, name)
			if e := copyPath(src, dst, &op.done); e != nil {
				// don't leave half a copy behind
				// (unless dst appeared in the meantime, then it isn't ours)
				if !errors.Is(e, fs.ErrExist) {
					os.RemoveAll(dst)
				}
				err = e
			} else {
				ok++
				last = name
			}
		}
		return opDoneMsg{selectName: last, status: result("pasted", ok, srcs, err), failed: err != nil}
	})
}

func (m *model) deletePaths(paths []string, permanent bool) tea.Cmd {
	if m.busy() {
		return nil
	}
	verb, past := "moving to trash", "trashed"
	if permanent {
		verb, past = "deleting", "deleted"
	}
	op := &operation{verb: verb, label: itemsLabel(paths)}
	op.total.Store(int64(len(paths)))
	return m.startOp(op, func() opDoneMsg {
		var err error
		ok := 0
		for _, p := range paths {
			if e := deletePath(p, permanent); e != nil {
				err = e
			} else {
				ok++
			}
			op.done.Add(1)
		}
		return opDoneMsg{status: result(past, ok, paths, err), failed: err != nil}
	})
}
