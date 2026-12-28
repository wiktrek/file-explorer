package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestWatchRefresh(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "b"), "old")
	m := testModel(t, dir)
	w, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	m.watcher = w
	m.syncWatches()
	received := make(chan any, 1)
	go func() { received <- waitChange(w)() }()
	put(t, filepath.Join(dir, "a"), "new")
	put(t, filepath.Join(dir, "b"), "updated")
	select {
	case msg := <-received:
		m.watcher = nil
		next, cmd := m.Update(msg)
		m = run(next.(model), cmd)
		if len(m.files) != 2 || m.selectedName() != "b" || !strings.Contains(m.View(), "updated") {
			t.Fatal(m.View())
		}
	case <-time.After(4 * time.Second):
		t.Fatal("no filesystem event")
	}
}

func TestPalettePanesAndSession(t *testing.T) {
	dir := t.TempDir()
	child := filepath.Join(dir, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "item"), "hello")
	m := testModel(t, dir)
	m = send(t, m, ":", "new tab", "enter", ":", "dual", "enter", "enter", "ctrl+w")
	if len(m.tabs) != 1 || m.other == nil || m.other.dir != child || m.currentDir != dir || !m.right {
		t.Fatal(m.View())
	}
	m = send(t, m, "j", "y", "ctrl+w", "p", "]", "ctrl+w")
	if !pathExists(filepath.Join(child, "item")) {
		t.Fatal(m.View())
	}
	path := filepath.Join(t.TempDir(), "state.json")
	if err := m.saveSession(path); err != nil {
		t.Fatal(err)
	}
	restored := testModel(t, child)
	restored.restoreSession(path)
	if restored.tab != 1 || len(restored.tabs) != 1 || restored.selectedName() != "item" || restored.split != 45 || !restored.right || restored.other == nil || restored.other.dir != child {
		t.Fatal(restored.View())
	}
	if err := os.RemoveAll(child); err != nil {
		t.Fatal(err)
	}
	restored = testModel(t, dir)
	restored.restoreSession(path)
	if restored.other != nil || restored.currentDir != dir {
		t.Fatal(restored.View())
	}
}

func TestDiffPreview(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	git("init", "-q")
	path := filepath.Join(dir, "file[1]")
	put(t, path, "old\n")
	git("add", ".")
	git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "--no-gpg-sign", "-qm", "initial")
	put(t, path, "staged\n")
	git("add", ".")
	put(t, path, "changed\n")
	m := testModel(t, dir)
	m.selectName("file[1]")
	m = send(t, m, "z")
	if !strings.Contains(m.View(), "-old") || !strings.Contains(m.View(), "+changed") {
		t.Fatal(m.View())
	}
	m = send(t, m, "z")
	if strings.Contains(m.View(), "-old") {
		t.Fatal("diff cache leaked")
	}
}
