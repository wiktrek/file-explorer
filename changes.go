package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type change struct {
	path, original, infoPath string
	info                     os.FileInfo
	permissions              bool
	oldMode                  os.FileMode
}

func record(path, original string) change {
	info, _ := os.Lstat(path)
	return change{path: path, original: original, info: info}
}

func sameFile(a, b string) bool {
	f, e := os.Lstat(a)
	g, d := os.Lstat(b)
	return e == nil && d == nil && os.SameFile(f, g)
}

func (c change) restore() error {
	now, e := os.Lstat(c.path)
	if e != nil {
		return e
	}
	if c.info == nil || !os.SameFile(now, c.info) || now.Mode() != c.info.Mode() || now.Size() != c.info.Size() || !now.ModTime().Equal(c.info.ModTime()) {
		return fmt.Errorf("changed since operation: %s", c.path)
	}
	if c.permissions {
		return os.Chmod(c.path, c.oldMode)
	}
	if c.original == "" {
		return deletePath(c.path, false)
	}
	if e = moveFile(c.path, c.original, nil); e == nil && c.infoPath != "" {
		os.Remove(c.infoPath)
	}
	return e
}

func (m *model) revert() tea.Cmd {
	if len(m.undo) == 0 {
		m.setStatus("nothing to undo")
		return nil
	}
	m.setStatus("undone")
	for len(m.undo) > 0 {
		i := len(m.undo) - 1
		if e := m.undo[i].restore(); e != nil {
			m.setError(e)
			break
		}
		m.undo = m.undo[:i]
	}
	return m.refresh("")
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
	c.permissions = true
	c.oldMode = f.Mode().Perm()
	m.undo = []change{c}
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
	m.undo = nil
	for _, item := range plan {
		if e := moveFile(item.src, item.dst, nil); e != nil {
			m.setError(e)
			break
		}
		m.undo = append(m.undo, record(item.dst, item.src))
	}
	clear(m.marks)
	return m.refresh("")
}
