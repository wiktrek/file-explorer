package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func walkArchive(ctx context.Context, path string, visit func(string, os.FileMode, io.Reader) error) error {
	lower := strings.ToLower(path)
	if strings.HasSuffix(lower, ".zip") {
		z, e := zip.OpenReader(path)
		if e != nil {
			return e
		}
		defer z.Close()
		for _, f := range z.File {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			r, e := f.Open()
			if e != nil {
				return e
			}
			e = visit(f.Name, f.Mode(), r)
			r.Close()
			if e != nil {
				return e
			}
		}
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(lower, ".gz") || strings.HasSuffix(lower, ".tgz") {
		g, e := gzip.NewReader(f)
		if e != nil {
			return e
		}
		defer g.Close()
		r = g
	}
	tr := tar.NewReader(r)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		h, e := tr.Next()
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
		if e = visit(h.Name, h.FileInfo().Mode(), tr); e != nil {
			return e
		}
	}
}

func (m *model) browse(path string) tea.Cmd {
	op := &operation{verb: "listing", label: filepath.Base(path)}
	return m.startOp(op, func() opDoneMsg {
		result := opDoneMsg{archive: path}
		e := walkArchive(op.ctx, path, func(name string, _ os.FileMode, _ io.Reader) error {
			if len(result.entries) >= 100000 {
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
		e := walkArchive(op.ctx, path, func(name string, mode os.FileMode, r io.Reader) error {
			if choice != "" && name != choice && !(strings.HasSuffix(choice, "/") && strings.HasPrefix(name, choice)) {
				return nil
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
			_, e = io.Copy(progressWriter{ctx: []context.Context{op.ctx}, w: f}, r)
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
