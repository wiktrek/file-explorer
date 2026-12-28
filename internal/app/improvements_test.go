package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wiktrek/file-explorer/internal/filesystem"
)

func TestHistoryRoundTrip(t *testing.T) {
	dir := t.TempDir()
	m := testModel(t, dir)
	m.create("a")
	m.create("b")
	history := filepath.Join(t.TempDir(), "history.json")
	if err := m.writeHistory(history); err != nil {
		t.Fatal(err)
	}
	loaded := testModel(t, dir)
	if err := loaded.readHistory(history); err != nil {
		t.Fatal(err)
	}
	loaded = send(t, loaded, "u")
	if pathExists(filepath.Join(dir, "b")) || !pathExists(filepath.Join(dir, "a")) {
		t.Fatal(loaded.status)
	}
	loaded = send(t, loaded, "u")
	if pathExists(filepath.Join(dir, "a")) || len(loaded.undo) != 0 {
		t.Fatal(loaded.status)
	}
}
func TestCopiedTreeSnapshot(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "src"), filepath.Join(dir, "dst")
	write(t, filepath.Join(src, "nested", "a"), "before")
	if e := os.Chmod(src, 0555); e != nil {
		t.Fatal(e)
	}
	defer os.Chmod(src, 0755)
	defer os.Chmod(dst, 0755)
	snapshot, e := filesystem.Copy(context.Background(), src, dst, nil)
	if e != nil {
		t.Fatal(e)
	}
	c := record(dst, "")
	if c.Snapshot != snapshot || snapshot == "" {
		t.Fatal("snapshot mismatch")
	}
	if e = filesystem.Verify(context.Background(), src, dst); e != nil {
		t.Fatal(e)
	}
	write(t, filepath.Join(dst, "nested", "a"), "after!")
	if e = filesystem.Verify(context.Background(), src, dst); e == nil {
		t.Fatal("missed same-size content change")
	}
	write(t, filepath.Join(dst, "nested", "a"), "longer change")
	if c.Check() == nil {
		t.Fatal("missed descendant edit")
	}
}
func TestDirectoryPageSelection(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < firstPage+20; i++ {
		write(t, filepath.Join(dir, fmt.Sprintf("item%04d", i)), "")
	}
	m := initialModel(Config{defaultPath: dir})
	if len(m.files) != firstPage || !m.activeList.loading {
		t.Fatal("missing initial page")
	}
	m.setCursor(3)
	want := m.selectedName()
	next, cmd := m.Update(tea.WindowSizeMsg{Width: 90, Height: 25})
	m = run(next.(model), cmd)
	if len(m.files) != firstPage+20 || m.selectedName() != want || m.activeList.loading {
		t.Fatal(len(m.files), m.selectedName())
	}
	m.loadDir(t.TempDir())
	m.listed(listedMsg{generation: m.activeList.generation - 1, files: []File{{path: "stale"}}})
	if len(m.files) != 0 {
		t.Fatal("accepted stale page")
	}
}
func TestMouseAndFrequent(t *testing.T) {
	dir := t.TempDir()
	for _, s := range []string{"a", "b", "c", "d"} {
		write(t, filepath.Join(dir, s, "file"), "")
	}
	m := testModel(t, dir)
	click := func(button tea.MouseButton) {
		next, cmd := m.Update(tea.MouseMsg{X: 3, Y: 3, Button: button, Action: tea.MouseActionPress})
		m = run(next.(model), cmd)
	}
	click(tea.MouseButtonWheelDown)
	if m.cursor != 3 {
		t.Fatal(m.cursor)
	}
	click(tea.MouseButtonLeft)
	if m.selectedName() != "b" {
		t.Fatal(m.selectedName())
	}
	click(tea.MouseButtonLeft)
	if m.currentDir != filepath.Join(dir, "b") {
		t.Fatal(m.currentDir)
	}
	m = send(t, m, "Z", "enter")
	if m.currentDir != dir {
		t.Fatal(m.currentDir)
	}
}
func BenchmarkDirectoryListing(b *testing.B) {
	for _, n := range []int{10000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			dir := b.TempDir()
			for i := 0; i < n; i++ {
				if e := os.WriteFile(filepath.Join(dir, fmt.Sprintf("File-%06d.txt", i)), nil, 0600); e != nil {
					b.Fatal(e)
				}
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var l listing
				if _, e := l.open(dir, listOptions{}, false); e != nil {
					b.Fatal(e)
				}
				msg := l.pending().(listedMsg)
				for msg.next != nil {
					msg = msg.next().(listedMsg)
				}
				if msg.err != nil || len(msg.files) != n {
					b.Fatal(msg.err)
				}
			}
		})
	}
}

func TestMoveAcrossFilesystems(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux shared memory mount")
	}
	dir, err := os.MkdirTemp("/dev/shm", "tfe-move-")
	if err != nil {
		t.Skip(err)
	}
	defer os.RemoveAll(dir)
	src := filepath.Join(t.TempDir(), "source")
	dst := filepath.Join(dir, "target")
	write(t, filepath.Join(src, "nested", "data"), "content")
	if err = moveFile(src, dst, nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dst, "nested", "data"))
	if err != nil || string(data) != "content" || pathExists(src) {
		t.Fatal(err, string(data))
	}
}
func TestWatcherKeepsUnchangedPreview(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	write(t, a, "first")
	write(t, b, "second")
	m := testModel(t, dir)
	cached := m.previews[a]
	m.previews[b] = &preview{path: b}
	next, _ := m.Update(changedMsg{paths: map[string]bool{b: true}})
	m = next.(model)
	if cached == nil || m.previews[a] != cached || m.previews[b] != nil {
		t.Fatal("unexpected preview invalidation")
	}
}

func TestBlockedUndoCanBeSkipped(t *testing.T) {
	dir := t.TempDir()
	m := testModel(t, dir)
	m.create("a")
	m.create("b")
	write(t, filepath.Join(dir, "b"), "user edits")
	m = send(t, m, "u")
	if !m.statusErr || len(m.undo) != 2 {
		t.Fatal(m.status)
	}
	m = send(t, m, "U", "esc", "U", "y", "u")
	if len(m.undo) != 0 || pathExists(filepath.Join(dir, "a")) || !pathExists(filepath.Join(dir, "b")) {
		t.Fatal(m.status)
	}
}

func TestFrequentFoldersRankByOpenCount(t *testing.T) {
	root := t.TempDir()
	a, b, c := filepath.Join(root, "alpha"), filepath.Join(root, "beta"), filepath.Join(root, "charlie")
	for _, dir := range []string{a, b, c} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	m := testModel(t, root)
	for _, dir := range []string{c, b, a, c, b, root, b, root} {
		m.loadDir(dir)
	}
	m.refresh("")
	m = send(t, m, "Z")
	if got := m.panelRows(); !slices.Equal(got, []string{b, c, a}) {
		t.Fatal(got)
	}
	if !strings.Contains(m.panelView(), "3×  ") {
		t.Fatal(m.panelView())
	}
	m = send(t, m, "enter")
	if m.currentDir != b || m.visits[b] != 4 {
		t.Fatal(m.currentDir, m.visits)
	}
	m.loadDir(a)
	m.loadDir(root)
	if got := m.frequent(); !slices.Equal(got, []string{b, a, c}) {
		t.Fatal(got)
	}
}
