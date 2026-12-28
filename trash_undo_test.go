//go:build unix && !darwin

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTrashUndo(t *testing.T) {
	dir := t.TempDir()
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	p := filepath.Join(dir, "notes")
	put(t, p, "keep")
	m := initialModel(Config{defaultPath: dir})
	m = send(t, m, "d", "y")
	if pathExists(p) {
		t.Fatal(m.status)
	}
	m = send(t, m, "u")
	if !pathExists(p) {
		t.Fatal(m.status)
	}
	files, e := os.ReadDir(filepath.Join(data, "Trash", "info"))
	if e != nil || len(files) != 0 {
		t.Fatal(files, e)
	}
}
