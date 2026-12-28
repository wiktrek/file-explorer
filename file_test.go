package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCopyPathFolder(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "src", "a.txt"), "a")
	write(t, filepath.Join(dir, "src", "sub", "b.txt"), "b")

	if err := copyPath(filepath.Join(dir, "src"), filepath.Join(dir, "dst"), nil); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "dst", "sub", "b.txt"))
	if err != nil || string(b) != "b" {
		t.Fatalf("copied file = %q, %v", b, err)
	}
	if err := copyPath(filepath.Join(dir, "src"), filepath.Join(dir, "src", "sub", "inner"), nil); err == nil {
		t.Fatal("copying a folder into itself should fail")
	}
}

func TestFreeName(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "")
	write(t, filepath.Join(dir, "a copy.txt"), "")
	write(t, filepath.Join(dir, ".bashrc"), "")

	for name, want := range map[string]string{
		"b.txt":   "b.txt",
		"a.txt":   "a copy 2.txt",
		".bashrc": ".bashrc copy",
	} {
		if got := freeName(dir, name); got != want {
			t.Errorf("freeName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestIsInside(t *testing.T) {
	sep := string(filepath.Separator)
	cases := []struct {
		path, dir string
		want      bool
	}{
		{sep + "a", sep + "a", true},
		{sep + filepath.Join("a", "b"), sep + "a", true},
		{sep + "ab", sep + "a", false},
		{sep + "a copy", sep + "a", false},
		{sep + "..a", sep, true},
	}
	for _, c := range cases {
		if got := isInside(c.path, c.dir); got != c.want {
			t.Errorf("isInside(%q, %q) = %v", c.path, c.dir, got)
		}
	}
}

func TestDeleteProtected(t *testing.T) {
	home, _ := os.UserHomeDir()
	root := filepath.VolumeName(home) + string(filepath.Separator)
	for _, p := range []string{root, home, home + "/", filepath.Dir(home), filepath.Join(root, "etc")} {
		for _, permanent := range []bool{false, true} {
			if err := deletePath(p, permanent); err == nil {
				t.Fatalf("deletePath(%q) should refuse", p)
			}
		}
	}
	if isProtected(t.TempDir()) {
		t.Fatal("temp dir shouldn't be protected")
	}
}

func TestMoveFileExisting(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a"), "a")
	write(t, filepath.Join(dir, "b"), "b")
	if err := moveFile(filepath.Join(dir, "a"), filepath.Join(dir, "b"), nil); err == nil {
		t.Fatal("moving onto an existing file should fail")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "b")); string(b) != "b" {
		t.Fatal("existing file was overwritten")
	}
}

func TestIndentWithTabs(t *testing.T) {
	for in, want := range map[string]string{
		"        x := 1": "\t\tx := 1",
		"      y":        "\t  y",
		"z":              "z",
	} {
		if got := indentWithTabs(in); got != want {
			t.Errorf("indentWithTabs(%q) = %q", in, got)
		}
	}
}

func TestEditorRestore(t *testing.T) {
	// tabs inside lines, a space indented line in a tab indented file, crlf
	orig := "func a() {\r\n\tx\t:= 1 // a\tb\r\n    // spaces\r\n}\r\n"
	f := newEditorFile(orig, fakeInfo{})
	shown := expandTabs(strings.ReplaceAll(orig, "\r\n", "\n"))
	if got := f.restore(shown); got != orig {
		t.Fatalf("untouched file changed:\n%q\n%q", got, orig)
	}
	// a new line uses the file's tab indentation, the rest stays as it was
	edited := strings.Replace(shown, "}", "    y()\n}", 1)
	want := strings.Replace(orig, "}", "\ty()\r\n}", 1)
	if got := f.restore(edited); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

type fakeInfo struct{ os.FileInfo }

func (fakeInfo) ModTime() time.Time { return time.Time{} }
func (fakeInfo) Size() int64        { return 0 }

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.sh")
	write(t, path, "old")
	os.Chmod(path, 0o755)
	link := filepath.Join(dir, "link")
	if err := os.Symlink(path, link); err != nil {
		t.Skip("no symlinks:", err)
	}
	if err := writeFileAtomic(link, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != "new" {
		t.Fatalf("got %q", b)
	}
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("symlink was replaced by a file")
	}
	if info, _ := os.Stat(path); runtime.GOOS != "windows" && info.Mode().Perm() != 0o755 {
		t.Fatalf("permissions changed to %v", info.Mode().Perm())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 2 {
		t.Fatalf("temp file left behind: %v", entries)
	}
}

func TestSortFiles(t *testing.T) {
	now := time.Now()
	files := []File{
		{path: "b", size: 1, modTime: now},
		{path: "dir", isDir: true},
		{path: "A", size: 3, modTime: now.Add(-time.Hour)},
		{path: "c", size: 2, modTime: now.Add(time.Hour)},
	}
	names := func() string {
		var s []string
		for _, f := range files {
			s = append(s, f.path)
		}
		return strings.Join(s, ",")
	}
	for _, c := range []struct {
		by      sortMode
		reverse bool
		want    string
	}{
		{sortName, false, "dir,A,b,c"},
		{sortName, true, "dir,c,b,A"},
		{sortSize, false, "dir,A,c,b"},
		{sortModified, false, "dir,c,b,A"},
		{sortModified, true, "dir,A,b,c"},
	} {
		sortFiles(files, c.by, c.reverse)
		if got := names(); got != c.want {
			t.Errorf("sort %v reverse=%v: %s, want %s", c.by, c.reverse, got, c.want)
		}
	}
}

func TestAliasesLowercase(t *testing.T) {
	for k, v := range aliases {
		if k != strings.ToLower(k) {
			t.Errorf("alias %q can never match, names are lowercased", k)
		}
		if icons[v] == "" {
			t.Errorf("alias %q points to missing icon %q", k, v)
		}
		if icons[k] != "" {
			t.Errorf("alias %q is shadowed by an icon", k)
		}
	}
}

func TestLooksLikeText(t *testing.T) {
	if looksLikeText([]byte{'a', 0, 'b'}) {
		t.Error("NUL byte should be binary")
	}
	// a multi byte rune cut in half by the read limit is still text
	if !looksLikeText([]byte("zażółć")[:4]) {
		t.Error("truncated utf8 should be text")
	}
}

func TestSearchRecursive(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "one", "Notes.md"), "")
	write(t, filepath.Join(dir, "two", "deep", "notes.txt"), "")
	write(t, filepath.Join(dir, ".hidden", "notes"), "")
	write(t, filepath.Join(dir, "other.txt"), "")

	res := searchRecursive(context.Background(), 1, dir, "NOTES", false)
	var got []string
	for _, f := range res.files {
		got = append(got, filepath.ToSlash(f.path))
	}
	if strings.Join(got, ",") != "one/Notes.md,two/deep/notes.txt" {
		t.Fatalf("got %v", got)
	}
	if res := searchRecursive(context.Background(), 1, dir, "notes", true); len(res.files) != 3 {
		t.Fatalf("with hidden files got %d results", len(res.files))
	}
}

func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "ctrl+s":
		return tea.KeyMsg{Type: tea.KeyCtrlS}
	case "ctrl+v":
		return tea.KeyMsg{Type: tea.KeyCtrlV}
	case "ctrl+f":
		return tea.KeyMsg{Type: tea.KeyCtrlF}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// run executes cmd and feeds what it returns back into the model, like the
// program would, until nothing is left. Ticks are dropped so it can't loop.
func run(m model, cmd tea.Cmd) model {
	if cmd == nil {
		return m
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			m = run(m, c)
		}
	case nil, opTickMsg:
	default:
		next, cmd := m.Update(msg)
		m = run(next.(model), cmd)
	}
	return m
}

// send feeds keys to the model and runs the commands that come back
func send(t *testing.T, m model, keys ...string) model {
	t.Helper()
	for _, k := range keys {
		next, cmd := m.Update(key(k))
		m = run(next.(model), cmd)
		// rendering must never panic, whatever the state
		m.View()
	}
	return m
}

func testModel(t *testing.T, dir string) model {
	var trashed []string
	trash = func(p string, _ ...*change) error {
		trashed = append(trashed, p)
		return os.RemoveAll(p)
	}
	t.Cleanup(func() { trash = moveToTrash })
	m := initialModel(Config{defaultPath: dir, showHidden: true, keybinds: true})
	next, cmd := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return run(next.(model), cmd)
}

func TestModelFlow(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "docs", "readme.md"), "hello\tworld\x1b[31m\r\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n\nfunc main() {\n\tprintln()\n}\n")
	m := testModel(t, dir)

	// folders first
	if m.files[0].path != "docs" || !m.files[0].isDir {
		t.Fatalf("files = %v", m.files)
	}

	// search with no results, then moving and opening must not crash
	m = send(t, m, "/", "z", "z", "z", "down", "enter", "d", "r", "esc")
	if len(m.files) != 2 || m.search != "" {
		t.Fatalf("search not cleared: %v %q", m.files, m.search)
	}

	// new file, nested folder
	m = send(t, m, "n", "n", "e", "w", "/", "enter")
	if ok, _ := isDirectory(filepath.Join(dir, "new")); !ok {
		t.Fatal("folder not created")
	}
	if f, _ := m.selected(); f.path != "new" {
		t.Fatalf("cursor on %q after create", f.path)
	}

	// recursive search finds the nested file
	m = send(t, m, "ctrl+f", "r", "e", "a", "d")
	if len(m.files) != 1 || m.files[0].path != filepath.Join("docs", "readme.md") {
		t.Fatalf("recursive search = %v", m.files)
	}
	if !strings.Contains(m.View(), "hello    world") {
		t.Fatal("preview of search result missing or not sanitized")
	}

	// copy it from the search results and paste into the current folder
	m = send(t, m, "enter", "y", "esc", "ctrl+v")
	if !pathExists(filepath.Join(dir, "readme.md")) {
		t.Fatal("paste failed")
	}
	m = send(t, m, "ctrl+v", "r")
	if !pathExists(filepath.Join(dir, "readme copy.md")) {
		t.Fatal("second paste should get a free name")
	}

	// rename
	m.selectName("readme copy.md")
	m = send(t, m, "r", "backspace")
	m.input.SetValue("renamed.md")
	m = send(t, m, "enter")
	if !pathExists(filepath.Join(dir, "renamed.md")) {
		t.Fatal("rename failed")
	}

	// cut into a folder
	m = send(t, m, "m")
	m.selectName("new")
	m = send(t, m, "enter", "ctrl+v", "esc")
	if !pathExists(filepath.Join(dir, "new", "renamed.md")) || pathExists(filepath.Join(dir, "renamed.md")) {
		t.Fatal("move failed")
	}

	// delete: default answer is no
	m.selectName("new")
	m = send(t, m, "d", "enter")
	if !pathExists(filepath.Join(dir, "new")) {
		t.Fatal("deleted without confirming")
	}
	m = send(t, m, "d", "y")
	if pathExists(filepath.Join(dir, "new")) || m.statusErr {
		t.Fatalf("delete failed: %s", m.status)
	}

	// marks: copy two files at once, then delete both forever
	write(t, filepath.Join(dir, "m1"), "1")
	write(t, filepath.Join(dir, "m2"), "2")
	m.refresh("m1")
	m = send(t, m, " ", " ")
	if len(m.marks) != 2 {
		t.Fatalf("marks = %v", m.marks)
	}
	m.selectName("docs")
	m = send(t, m, "enter", "y", "p", "esc")
	if len(m.marks) != 0 || !pathExists(filepath.Join(dir, "docs", "m1")) || !pathExists(filepath.Join(dir, "docs", "m2")) {
		t.Fatalf("copying marked files failed: %s", m.status)
	}
	m.refresh("m1")
	m = send(t, m, " ", " ", "D", "y")
	if pathExists(filepath.Join(dir, "m1")) || pathExists(filepath.Join(dir, "m2")) {
		t.Fatalf("deleting marked files failed: %s", m.status)
	}

	// sorting by size puts the bigger file first
	m = send(t, m, "s")
	if m.files[len(m.files)-1].path != "readme.md" {
		t.Fatalf("sorted by size: %v", m.files)
	}
	m = send(t, m, "s", "s")

	// built-in editor keeps tabs and line endings
	m.selectName("main.go")
	m = send(t, m, "e", "x", "ctrl+s", "esc")
	b, _ := os.ReadFile(filepath.Join(dir, "main.go"))
	if string(b) != "xpackage main\n\nfunc main() {\n\tprintln()\n}\n" {
		t.Fatalf("saved %q", b)
	}
	m.selectName("docs")
	m = send(t, m, "enter")
	m.selectName("readme.md")
	m = send(t, m, "e")
	if m.viewState != viewDefault || !m.statusErr {
		t.Fatal("files with control characters shouldn't open in the editor")
	}
	write(t, filepath.Join(dir, "docs", "readme.md"), "hello\tworld\r\n")
	m = send(t, m, "e", "y", "esc")
	if m.viewState != viewEditor {
		t.Fatal("esc with unsaved changes should ask first")
	}
	m = send(t, m, "esc")
	if m.viewState != viewDefault {
		t.Fatal("second esc should close the editor")
	}
	b, _ = os.ReadFile(filepath.Join(dir, "docs", "readme.md"))
	if string(b) != "hello\tworld\r\n" {
		t.Fatalf("discarded edit changed the file: %q", b)
	}

	// going up selects the folder we came from
	m = send(t, m, "esc")
	if f, _ := m.selected(); f.path != "docs" {
		t.Fatalf("cursor on %q after going up", f.path)
	}
}

func TestEditorClosedReruns(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "sub", "notes.txt"), "")
	m := testModel(t, dir)
	m = send(t, m, "ctrl+f", "n", "o", "t", "enter")
	write(t, filepath.Join(dir, "sub", "notes2.txt"), "")
	next, cmd := m.Update(externalEditorClosedMsg{})
	m = run(next.(model), cmd)
	if len(m.files) != 2 || m.status == "searching..." {
		t.Fatalf("search not rerun after the editor closed: %v %q", m.files, m.status)
	}
}

func TestEditorChangedOnDisk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	write(t, path, "one\n")
	m := testModel(t, dir)
	m = send(t, m, "e", "x")
	write(t, path, "changed outside\n")
	os.Chtimes(path, time.Now().Add(time.Minute), time.Now().Add(time.Minute))
	m = send(t, m, "ctrl+s")
	if b, _ := os.ReadFile(path); string(b) != "changed outside\n" || !m.statusErr {
		t.Fatalf("overwrote a file changed on disk: %q", b)
	}
	m = send(t, m, "ctrl+s")
	if b, _ := os.ReadFile(path); string(b) != "xone\n" {
		t.Fatalf("second ctrl+s should overwrite, got %q", b)
	}
}

func TestPreviewDetails(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "hello")
	m := testModel(t, dir)
	if v := m.View(); !strings.Contains(v, "5 B") || !strings.Contains(v, "-rw-") {
		t.Fatalf("details missing from preview:\n%s", v)
	}
}
