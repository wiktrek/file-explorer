package app

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wiktrek/file-explorer/internal/filesystem"
)

type pair struct {
	src, dst  string
	overwrite bool
}
type transfer struct {
	sources            []string
	dir, conflict, all string
	cut                bool
	plan               []pair
	reserved           map[string]bool
}

func (m *model) paste() tea.Cmd {
	if m.busy() {
		return nil
	}
	if len(m.clipboard.paths) == 0 {
		m.setStatus("nothing to paste")
		return nil
	}
	m.pending = &transfer{reserved: map[string]bool{}, sources: slices.Clone(m.clipboard.paths), dir: m.currentDir, cut: m.clipboard.cut}
	return m.resolve("")
}

func (m *model) resolve(key string) tea.Cmd {
	t := m.pending
	if t.conflict != "" && !slices.Contains([]string{"o", "s", "r", "O", "S", "R"}, key) {
		return nil
	}
	if key != strings.ToLower(key) {
		t.all = strings.ToLower(key)
	}
	action := strings.ToLower(key)
	for len(t.sources) > 0 {
		src := t.sources[0]
		dst := filepath.Join(t.dir, filepath.Base(src))
		if t.cut && src == dst {
			t.sources = t.sources[1:]
			continue
		}
		overwrite := false
		if pathExists(dst) || t.reserved[dst] {
			if action == "" {
				t.conflict = dst
				return m.prompt("conflict", "")
			}
			switch action {
			case "s":
				t.sources = t.sources[1:]
				action = t.all
				continue
			case "o":
				if sameFile(src, dst) || isInside(src, dst) || isProtected(dst) {
					m.panel = ""
					m.pending = nil
					m.setError(fmt.Errorf("unsafe overwrite: %s", dst))
					return nil
				}
				overwrite = true
			case "r":
				dst = filepath.Join(t.dir, availableName(t.dir, filepath.Base(src), t.reserved))
			}
		}
		t.reserved[dst] = true
		t.plan = append(t.plan, pair{src, dst, overwrite})
		t.sources = t.sources[1:]
		action = t.all
	}
	m.panel = ""
	m.pending = nil
	if len(t.plan) == 0 {
		m.setStatus("nothing transferred")
		return nil
	}
	op := &operation{verb: "copying", label: fmt.Sprintf("%d items", len(t.plan)), bytes: !t.cut}
	if t.cut {
		op.verb = "moving"
		op.total.Store(int64(len(t.plan)))
	}
	return m.startOp(op, func() opDoneMsg { return t.run(op) })
}

func (t *transfer) run(op *operation) opDoneMsg {
	var res opDoneMsg
	for _, p := range t.plan {
		if e := op.ctx.Err(); e != nil {
			res.failed = true
			res.status = e.Error()
			return res
		}
		if e := t.one(op, p, &res); e != nil {
			res.failed = true
			res.status = e.Error()
			return res
		}
		if t.cut {
			op.done.Add(1)
		}
		res.selectName = filepath.Base(p.dst)
	}
	res.status = "transferred " + op.label
	for _, p := range t.plan {
		if p.overwrite {
			res.status += " · previous versions kept as .tfe-backup files"
			break
		}
	}
	return res
}

func (t *transfer) one(op *operation, p pair, res *opDoneMsg) error {
	realDir, e := filepath.EvalSymlinks(t.dir)
	if e != nil {
		return e
	}
	realSrc, e := filepath.EvalSymlinks(p.src)
	if e == nil && isInside(realDir, realSrc) {
		return fmt.Errorf("cannot transfer into itself")
	}
	if p.overwrite {
		backup := filepath.Join(t.dir, availableName(t.dir, filepath.Base(p.dst)+".tfe-backup", t.reserved))
		if e := moveFile(p.dst, backup, nil); e != nil {
			return e
		}
		res.undo = append(res.undo, record(backup, p.dst))
	}
	var snapshot string
	original := ""
	if t.cut {
		original = p.src
		e = moveFile(p.src, p.dst, nil, op.ctx)
	} else {
		snapshot, e = filesystem.Copy(op.ctx, p.src, p.dst, &op.done)
	}
	if e != nil {
		if p.overwrite {
			last := len(res.undo) - 1
			if err := res.undo[last].restore(context.Background()); err != nil {
				return fmt.Errorf("%w; restore failed: %v; previous version: %s", e, err, res.undo[last].Path)
			} else {
				res.undo = res.undo[:last]
			}
		}
		return e
	}
	if t.cut {
		res.undo = append(res.undo, record(p.dst, original))
	} else {
		var c change
		c.Path = p.dst
		c.Snapshot = snapshot
		res.undo = append(res.undo, c)
	}
	return nil
}
