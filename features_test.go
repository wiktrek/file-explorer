package main

import (
	"archive/zip"
	"context"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func put(t *testing.T, p, s string) {
	t.Helper()
	if e := os.WriteFile(p, []byte(s), 0600); e != nil {
		t.Fatal(e)
	}
}

func TestNavigationAndPanels(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := t.TempDir()
	child := filepath.Join(dir, "inner")
	os.Mkdir(child, 0700)
	put(t, filepath.Join(dir, "default_view.go"), "hello")
	m := testModel(t, dir)
	m = send(t, m, "/", "dvw", "enter")
	if m.selectedName() != "default_view.go" {
		t.Fatal(m.files)
	}
	m = send(t, m, "esc", "t", "J", "inn", "tab", "enter")
	if m.currentDir != child {
		t.Fatal(m.currentDir)
	}
	m = send(t, m, "alt+left")
	if m.currentDir != dir {
		t.Fatal("back")
	}
	m = send(t, m, "alt+right", "tab")
	if m.currentDir != dir {
		t.Fatal("tab")
	}
	m = send(t, m, "w")
	if m.currentDir != child || len(m.tabs) != 0 {
		t.Fatal("close")
	}
	m = send(t, m, "?", "extract")
	if !strings.Contains(m.View(), "archive") {
		t.Fatal(m.View())
	}
}

func TestTransferUndo(t *testing.T) {
	dir := t.TempDir()
	src := t.TempDir()
	for _, name := range []string{"a", "b"} {
		put(t, filepath.Join(src, name), "new")
		put(t, filepath.Join(dir, name), "old")
	}
	m := testModel(t, dir)
	m.clipboard.paths = []string{filepath.Join(src, "a"), filepath.Join(src, "b")}
	m = send(t, m, "p", "S")
	if len(m.undo) > 0 {
		t.Fatal("skip")
	}
	m = send(t, m, "p", "O")
	for _, want := range []string{"new", "old"} {
		for _, name := range []string{"a", "b"} {
			data, _ := os.ReadFile(filepath.Join(dir, name))
			if string(data) != want {
				t.Fatal(name, want, string(data), m.status)
			}
		}
		if want == "new" {
			m = send(t, m, "u")
		}
	}
	m = send(t, m, "p", "R")
	if !pathExists(filepath.Join(dir, "b copy")) {
		t.Fatal(m.status)
	}
	put(t, filepath.Join(dir, "b copy"), "changed after copy")
	m = send(t, m, "u")
	if !m.statusErr || !pathExists(filepath.Join(dir, "b copy")) {
		t.Fatal("undo touched changed file")
	}
}

func TestBulkAndCancel(t *testing.T) {
	dir := t.TempDir()
	for _, s := range []string{"a", "b"} {
		put(t, filepath.Join(dir, s), "x")
	}
	m := testModel(t, dir)
	m = send(t, m, "ctrl+a", "R", "{n}-{name}")
	if !strings.Contains(m.View(), "2-b") {
		t.Fatal(m.View())
	}
	m = send(t, m, "enter")
	if !pathExists(filepath.Join(dir, "2-b")) {
		t.Fatal(m.status)
	}
	m = send(t, m, "u")
	if !pathExists(filepath.Join(dir, "b")) {
		t.Fatal(m.status)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := copyPath(filepath.Join(dir, "b"), filepath.Join(dir, "c"), nil, ctx); e != context.Canceled {
		t.Fatal(e)
	}
}

func TestArchives(t *testing.T) {
	for _, name := range []string{"sub/file", "../escape"} {
		dir := t.TempDir()
		p := filepath.Join(dir, "test.zip")
		f, _ := os.Create(p)
		z := zip.NewWriter(f)
		w, _ := z.Create(name)
		w.Write([]byte("ok"))
		z.Close()
		f.Close()
		m := testModel(t, dir)
		m = send(t, m, "a", "enter")
		if name == "sub/file" {
			if !pathExists(filepath.Join(p+".extracted", name)) {
				t.Fatal(m.status)
			}
		} else if !m.statusErr || pathExists(filepath.Join(dir, "escape")) {
			t.Fatal("unsafe extraction")
		}
	}
}

func TestContentSearch(t *testing.T) {
	if _, e := exec.LookPath("rg"); e != nil {
		t.Skip("no rg")
	}
	dir := t.TempDir()
	put(t, filepath.Join(dir, "a"), "needle")
	put(t, filepath.Join(dir, "b"), "other")
	m := send(t, testModel(t, dir), "F", "needle", "enter")
	if len(m.files) != 1 || m.selectedName() != "a" {
		t.Fatal(m.files, m.status)
	}
}

func TestGitAndIgnore(t *testing.T) {
	if _, e := exec.LookPath("git"); e != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	if e := exec.Command("git", "init", "-q", dir).Run(); e != nil {
		t.Fatal(e)
	}
	sub := filepath.Join(dir, "sub")
	os.Mkdir(sub, 0700)
	put(t, filepath.Join(dir, ".gitignore"), "*.tmp\n")
	put(t, filepath.Join(sub, "a.tmp"), "ignored")
	put(t, filepath.Join(sub, "b.txt"), "shown")
	if e := exec.Command("git", "-C", dir, "add", "sub/b.txt").Run(); e != nil {
		t.Fatal(e)
	}
	m := testModel(t, sub)
	m.config.Git = true
	m = send(t, m, "I")
	if len(m.files) != 1 || m.git["b.txt"] != "A" {
		t.Fatal(m.files, m.git)
	}
	if r := searchRecursive(context.Background(), 1, dir, "tmp", true, true); len(r.files) != 0 {
		t.Fatal(r.files)
	}
}

func TestBookmarkAndPermission(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses XDG_CONFIG_HOME and Unix mode bits")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "note")
	put(t, p, "hi")
	m := send(t, testModel(t, dir), "B")
	if !slices.Contains(readBookmarks(), dir) {
		t.Fatal(m.status)
	}
	m = send(t, m, "P")
	m.input.SetValue("640")
	m = send(t, m, "enter")
	info, e := os.Stat(p)
	if e != nil || info.Mode().Perm() != 0640 {
		t.Fatal(m.status, e)
	}
	m = send(t, m, "u")
	info, e = os.Stat(p)
	if e != nil || info.Mode().Perm() != 0600 {
		t.Fatal(m.status, e)
	}
}

func TestImageAndMarkdown(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sample.png")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	if e = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 4, 4))); e != nil {
		t.Fatal(e)
	}
	f.Close()
	if lines := thumbnail(p, 10, 5); len(lines) != 5 {
		t.Fatal(lines)
	}
	if lines := currentPalette().markdown("# Heading", 40); !strings.Contains(strings.Join(lines, ""), "Heading") {
		t.Fatal(lines)
	}
}
