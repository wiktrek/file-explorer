package app

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wiktrek/file-explorer/internal/display"
)

// operation is a copy, move or delete running in the background
type operation struct {
	ctx    context.Context
	cancel context.CancelFunc
	verb   string // "copying"
	label  string // "notes.txt" or "3 items"
	// bytes means done/total count bytes, otherwise items
	bytes       bool
	done, total atomic.Int64
}

func (o *operation) String() string {
	s := o.verb + " " + o.label
	done, total := o.done.Load(), o.total.Load()
	switch {
	case o.bytes && total > 0:
		s += fmt.Sprintf(" · %d%% (%s / %s)", min(100, done*100/total), display.Size(done), display.Size(total))
	case o.bytes:
		s += " · " + display.Size(done)
	case !o.bytes && total > 1:
		s += fmt.Sprintf(" · %d/%d", done, total)
	}
	return s + "…"
}

type opTickMsg struct{}

type opDoneMsg struct {
	reverting  bool
	archive    string
	entries    []string
	undo       []change
	selectName string
	status     string
	failed     bool
}

func opTick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return opTickMsg{} })
}

func (m *model) startOp(op *operation, run func() opDoneMsg) tea.Cmd {
	op.ctx, op.cancel = context.WithCancel(context.Background())
	m.op = op
	m.quitArmed = false
	m.setStatus(op.String())
	return tea.Batch(func() tea.Msg { return run() }, opTick())
}

func (m *model) finishOp(msg opDoneMsg) tea.Cmd {
	m.op.cancel()
	m.op = nil
	if msg.archive != "" {
		if msg.failed {
			m.setError(fmt.Errorf("%s", msg.status))
			return nil
		}
		if m.panel != "" || m.viewState != viewDefault || m.searching || filepath.Join(m.currentDir, m.selectedName()) != msg.archive {
			m.setStatus("archive listing dismissed")
			return nil
		}
		m.entries = msg.entries
		m.target = msg.archive
		m.setStatus("")
		return m.prompt("a", "")
	}
	if msg.reverting {
		batch := m.undo[len(m.undo)-1]
		for i := len(batch) - 1; i >= len(msg.undo); i-- {
			c := batch[i]
			if c.Original != "" && c.InfoPath == "" {
				m.relocateVisits(c.Path, c.Original)
			}
		}
		m.undo = m.undo[:len(m.undo)-1]
		if len(msg.undo) > 0 {
			m.undo = append(m.undo, msg.undo)
		}
	} else {
		m.pushUndo(msg.undo)
	}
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
		var changes []change
		ok := 0
		for _, p := range paths {
			if e := op.ctx.Err(); e != nil {
				err = e
				break
			}
			var c change
			if e := deletePath(p, permanent, &c); e != nil {
				err = e
			} else {
				if c.Path != "" {
					changes = append(changes, c)
				}
				ok++
			}
			op.done.Add(1)
		}
		return opDoneMsg{undo: changes, status: result(past, ok, paths, err), failed: err != nil}
	})
}
