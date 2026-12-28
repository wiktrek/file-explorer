package app

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestSharedHistory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	newSession := func() model {
		m := initialModel(Config{defaultPath: dir})
		m.shared.path = path
		m.visits = map[string]int{}
		if e := m.readHistory(path); e != nil {
			t.Fatal(e)
		}
		return m
	}
	a, b := newSession(), newSession()
	a.visits[dir] = 2
	b.visits[dir] = 3
	a.create("one")
	b.create("two")
	done := make(chan error, 2)
	for _, m := range []*model{&a, &b} {
		go func() { done <- m.saveShared() }()
	}
	for range 2 {
		if e := <-done; e != nil {
			t.Fatal(e)
		}
	}
	c := newSession()
	if c.visits[dir] != 5 || len(c.undo) != 2 {
		t.Fatal(c.visits, c.undo)
	}
	c.undo = c.undo[:1]
	if e := c.saveShared(); e != nil {
		t.Fatal(e)
	}
	if e := a.saveShared(); e != nil {
		t.Fatal(e)
	}
	if a.visits[dir] != 5 || len(a.undo) != 1 {
		t.Fatal(a.visits, a.undo)
	}
	if e := withHistory(path, func(h *historyData) error { *h = historyData{Epoch: 1}; return nil }); e != nil {
		t.Fatal(e)
	}
	if e := a.saveShared(); e != nil || len(a.visits)+len(a.undo) != 0 {
		t.Fatal(e, a.visits, a.undo)
	}
}
func TestHistoryRename(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	write(t, filepath.Join(a, "sub", "f"), "")
	m := testModel(t, root)
	m.visits[a] = 7
	m.visits[filepath.Join(a, "sub")] = 3
	m.rename("b")
	if m.visits[b] != 7 || m.visits[filepath.Join(b, "sub")] != 3 {
		t.Fatal(m.visits)
	}
	m = send(t, m, "u")
	if m.visits[a] != 7 {
		t.Fatal(m.visits)
	}
	m.visits[b] = 9
	m = send(t, m, "Z")
	if m.visits[b] != 0 {
		t.Fatal(m.visits)
	}
}
func TestMultipleListingPages(t *testing.T) {
	dir := t.TempDir()
	for i := range 2700 {
		write(t, filepath.Join(dir, fmt.Sprint(i)), "")
	}
	var l listing
	if _, e := l.open(dir, listOptions{}, false); e != nil {
		t.Fatal(e)
	}
	page := l.pending().(listedMsg)
	if page.next == nil || len(page.files) != 2560 {
		t.Fatal(len(page.files))
	}
	final := page.next().(listedMsg)
	if final.next != nil || len(final.files) != 2700 {
		t.Fatal(len(final.files))
	}
}
func TestExternalGitStage(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatal(e, string(out))
		}
	}
	git("init", "-q")
	sub := filepath.Join(dir, "sub")
	write(t, filepath.Join(sub, "a"), "x")
	m := testModel(t, sub)
	m.config.Git = true
	m.gitDir = gitDirectory(sub)
	w, e := fsnotify.NewWatcher()
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	m.watcher = w
	m.syncWatches()
	events := make(chan any, 1)
	go func() { events <- waitChange(w)() }()
	git("add", "sub/a")
	select {
	case msg := <-events:
		m.watcher = nil
		next, cmd := m.Update(msg)
		m = run(next.(model), cmd)
		if m.git["a"] != "A" {
			t.Fatal(m.git)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("index change missed")
	}
}
