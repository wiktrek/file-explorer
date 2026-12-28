package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wiktrek/file-explorer/internal/operations"
)

type change struct{ operations.Record }

func record(path, original string) change { return change{operations.Capture(path, original)} }
func sameFile(a, b string) bool {
	f, e := os.Lstat(a)
	g, d := os.Lstat(b)
	return e == nil && d == nil && os.SameFile(f, g)
}

func (c change) restore(ctx context.Context) error {
	if err := c.CheckContext(ctx); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var e error
	if c.Permissions {
		return os.Chmod(c.Path, c.OldMode)
	}
	if c.Original == "" {
		return deletePath(c.Path, false)
	}
	if e = moveFile(c.Path, c.Original, nil, ctx); e == nil && c.InfoPath != "" {
		os.Remove(c.InfoPath)
	}
	return e
}

func (m *model) revert() tea.Cmd {
	if len(m.undo) == 0 {
		m.setStatus("nothing to undo")
		return nil
	}
	batch := m.undo[len(m.undo)-1]
	op := &operation{verb: "undoing", label: fmt.Sprintf("%d changes", len(batch))}
	op.total.Store(int64(len(batch)))
	return m.startOp(op, func() opDoneMsg {
		for i := len(batch) - 1; i >= 0; i-- {
			err := op.ctx.Err()
			if err == nil {
				err = batch[i].restore(op.ctx)
			}
			if err != nil {
				return opDoneMsg{reverting: true, undo: batch[:i+1], failed: true, status: err.Error()}
			}
			op.done.Add(1)
		}
		return opDoneMsg{reverting: true, status: "undone"}
	})
}

func (m *model) chmod(mode os.FileMode) tea.Cmd {
	f, e := os.Lstat(m.target)
	if e == nil && f.Mode()&os.ModeSymlink != 0 {
		e = fmt.Errorf("cannot change link permissions")
	}
	if e == nil {
		e = os.Chmod(m.target, mode)
	}
	if e != nil {
		m.setError(e)
		return nil
	}
	c := record(m.target, "")
	c.Permissions = true
	c.OldMode = f.Mode().Perm()
	m.pushUndo([]change{c})
	return m.refresh(m.selectedName())
}

func replaceName(p, q string, index int) string {
	name := filepath.Base(p)
	if find, repl, ok := strings.Cut(q, "=>"); ok && find != "" {
		return strings.ReplaceAll(name, find, repl)
	}
	if q == "" {
		return name
	}
	n := index + 1
	return strings.NewReplacer("{n}", fmt.Sprint(n), "{name}", name).Replace(q)
}

func (m *model) bulk(q string) tea.Cmd {
	paths := m.targets(m.target)
	seen := map[string]bool{}
	var plan []pair
	for i, p := range paths {
		name := replaceName(p, q, i)
		dst := filepath.Join(filepath.Dir(p), name)
		if p == dst {
			continue
		}
		if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." || seen[dst] || pathExists(dst) || isProtected(p) {
			m.setError(fmt.Errorf("invalid or occupied destination: %s", name))
			return nil
		}
		seen[dst] = true
		plan = append(plan, pair{src: p, dst: dst})
	}
	if len(plan) == 0 {
		return nil
	}
	var batch []change
	for _, item := range plan {
		if e := moveFile(item.src, item.dst, nil); e != nil {
			m.setError(e)
			break
		}
		batch = append(batch, record(item.dst, item.src))
	}
	m.pushUndo(batch)
	clear(m.marks)
	return m.refresh("")
}
