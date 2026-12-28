package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/wiktrek/file-explorer/internal/archive"
	"github.com/wiktrek/file-explorer/internal/filesystem"
	"github.com/wiktrek/file-explorer/internal/platform"

	tea "github.com/charmbracelet/bubbletea"
)

func (m *model) browse(path string) tea.Cmd {
	op := &operation{verb: "listing", label: filepath.Base(path)}
	return m.startOp(op, func() opDoneMsg {
		result := opDoneMsg{archive: path}
		e := archive.Walk(op.ctx, path, func(name string, _ os.FileMode, _ io.Reader) error {
			if len(result.entries) >= archive.EntryLimit(m.config.MaxExtractEntries) {
				return fmt.Errorf("archive too large to list")
			}
			result.entries = append(result.entries, name)
			return nil
		})
		if e != nil {
			result.failed = true
			result.status = e.Error()
		}
		return result
	})
}

func (m *model) extract(choice string) tea.Cmd {
	path := m.target
	out := filepath.Join(m.currentDir, freeName(m.currentDir, filepath.Base(path)+".extracted"))
	op := &operation{verb: "extracting", label: filepath.Base(path)}
	return m.startOp(op, func() opDoneMsg {
		if e := os.Mkdir(out, 0700); e != nil {
			return opDoneMsg{failed: true, status: e.Error()}
		}
		budget := archive.NewBudget(m.config.MaxExtractBytes, m.config.MaxExtractEntries, platform.FreeBytes(out))
		e := archive.Walk(op.ctx, path, func(name string, mode os.FileMode, r io.Reader) error {
			if choice != "" && name != choice && !(strings.HasSuffix(choice, "/") && strings.HasPrefix(name, choice)) {
				return nil
			}
			if err := budget.Entry(); err != nil {
				return err
			}
			rel := filepath.FromSlash(name)
			if !filepath.IsLocal(rel) || (!mode.IsDir() && !mode.IsRegular()) {
				return fmt.Errorf("unsafe archive entry: %q", name)
			}
			dst := filepath.Join(out, rel)
			if mode.IsDir() {
				return os.MkdirAll(dst, 0700)
			}
			if e := os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
				return e
			}
			f, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				return e
			}
			e = budget.Copy(filesystem.ProgressWriter{Ctx: op.ctx, W: f}, r)
			ce := f.Close()
			if e != nil {
				return e
			}
			return ce
		})
		if e != nil {
			os.RemoveAll(out)
			return opDoneMsg{failed: true, status: e.Error()}
		}
		return opDoneMsg{status: "extracted " + filepath.Base(out), selectName: filepath.Base(out), undo: []change{record(out, "")}}
	})
}
