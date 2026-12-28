package app

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/aymanbagabas/go-osc52/v2"

	"github.com/wiktrek/file-explorer/internal/icons"
	"github.com/wiktrek/file-explorer/internal/platform"
)

type preferences struct {
	Theme                string
	Columns, Ignore, Git bool
	Bindings             map[string]string
	Commands             map[string][]string
}
type jsonConfig struct {
	preferences
	DefaultPath string
	HidePath    bool
	Keybinds    bool
	ShowHidden  bool
}
type Config struct {
	preferences
	defaultPath string
	hidePath    bool
	keybinds    bool
	showHidden  bool
}

// configPaths returns where config.json is looked up, in order
func configPaths() []string {
	paths := []string{"config.json"}
	if dir, err := os.UserConfigDir(); err == nil {
		paths = append(paths, filepath.Join(dir, "tfe", "config.json"))
	}
	return paths
}

func loadConfig() Config {
	// defaults for when there is no config file (or a field is missing)
	config := jsonConfig{preferences: preferences{Git: true}, Keybinds: true, ShowHidden: true}
	for _, p := range configPaths() {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if err := json.NewDecoder(bytes.NewBuffer(b)).Decode(&config); err != nil {
			fmt.Fprintf(os.Stderr, "invalid config %s: %v\n", p, err)
		}
		break
	}
	if isDir, _ := isDirectory(config.DefaultPath); !isDir {
		config.DefaultPath, _ = os.Getwd()
	}
	if abs, err := filepath.Abs(config.DefaultPath); err == nil {
		config.DefaultPath = abs
	}
	config.Commands = nil
	config.Bindings = nil
	if paths := configPaths(); len(paths) > 1 {
		if data, e := os.ReadFile(paths[1]); e == nil {
			var trusted preferences
			if json.Unmarshal(data, &trusted) == nil {
				config.Commands = trusted.Commands
				config.Bindings = trusted.Bindings
			}
		}
	}
	return Config{preferences: config.preferences,
		defaultPath: config.DefaultPath,
		hidePath:    config.HidePath,
		keybinds:    config.Keybinds,
		showHidden:  config.ShowHidden,
	}
}

// loadFiles lists dir with folders first, then files, sorted by opts
func loadFiles(dir string, opts listOptions) ([]File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	needInfo := opts.columns || opts.sortBy != sortName
	ignored := ignoredPaths(dir, opts.ignore, false)
	files := make([]File, 0, len(entries))
	for _, entry := range entries {
		if ignored[entry.Name()] || !opts.showHidden && platform.IsHidden(entry) {
			continue
		}
		f := File{
			path:   entry.Name(),
			isDir:  entry.IsDir(),
			isLink: entry.Type()&fs.ModeSymlink != 0,
		}
		// only links need a stat, to know whether they point to a folder
		if f.isLink {
			f.isDir, _ = isDirectory(filepath.Join(dir, entry.Name()))
		}
		if needInfo {
			if info, err := entry.Info(); err == nil {
				f.size, f.modTime = info.Size(), info.ModTime()
			}
		}
		f.icon = icons.Lookup(entry.Name(), f.isDir)
		files = append(files, f)
	}
	sortFiles(files, opts.sortBy, opts.reverse)
	return files, nil
}

// sortFiles keeps folders first. Size and date sort biggest/newest first.
func sortFiles(files []File, sortBy sortMode, reverse bool) {
	slices.SortStableFunc(files, func(a, b File) int {
		if a.isDir != b.isDir {
			if a.isDir {
				return -1
			}
			return 1
		}
		c := 0
		switch sortBy {
		case sortSize:
			// a folder's own size says nothing about its contents
			if !a.isDir {
				c = cmp.Compare(b.size, a.size)
			}
		case sortModified:
			c = b.modTime.Compare(a.modTime)
		}
		if c == 0 {
			c = cmp.Compare(strings.ToLower(a.path), strings.ToLower(b.path))
		}
		if reverse {
			return -c
		}
		return c
	})
}

func goUp(dir string) string {
	return filepath.Dir(filepath.Clean(dir))
}

const (
	maxSearchResults = 500
	maxSearchVisited = 200_000
)

type searchResultMsg struct {
	id        int
	files     []File
	truncated bool
	err       error
}

// searchRecursive walks root looking for names containing query (case insensitive).
// Paths in the result are relative to root.
func searchRecursive(ctx context.Context, id int, root, query string, showHidden bool, ignore ...bool) searchResultMsg {
	ignored := ignoredPaths(root, len(ignore) > 0 && ignore[0], true)
	query = strings.ToLower(query)
	res := searchResultMsg{id: id}
	visited := 0
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return filepath.SkipAll
		}
		if path == root {
			return nil
		}
		if err != nil {
			// unreadable folder, just skip it
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		if ignored[rel] || !showHidden && platform.IsHidden(d) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		visited++
		if visited > maxSearchVisited || len(res.files) >= maxSearchResults {
			res.truncated = true
			return filepath.SkipAll
		}
		name := d.Name()
		if fuzzy(name, query) {
			rel, _ := filepath.Rel(root, path)
			res.files = append(res.files, File{
				path:   rel,
				isDir:  d.IsDir(),
				isLink: d.Type()&fs.ModeSymlink != 0,
				icon:   icons.Lookup(name, d.IsDir()),
			})
		}
		return nil
	})
	return res
}

func isDirectory(path string) (bool, error) {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return fileInfo.IsDir(), err
}

func editorCommand(f string) *exec.Cmd {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		if runtime.GOOS == "windows" {
			editor = "notepad"
		} else {
			editor = "vim"
		}
	}
	// $EDITOR can contain arguments, e.g. "code --wait"
	args := strings.Fields(editor)
	return exec.Command(args[0], append(args[1:], f)...)
}

// openCommand opens path with the system's default app
func openCommand(path string) *exec.Cmd {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", path)
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		return exec.Command("xdg-open", path)
	}
}

func pathExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// isProtected guards against deleting something that would ruin your day:
// filesystem roots, folders right under them (/etc, /Users, C:\Windows...),
// and the home folder or anything containing it
func isProtected(path string) bool {
	path = filepath.Clean(path)
	parent := filepath.Dir(path)
	if path == parent || parent == filepath.Dir(parent) {
		return true
	}
	home, err := os.UserHomeDir()
	return err == nil && isInside(filepath.Clean(home), path)
}

// trash is a variable so tests don't fill up the real trash
var trash = moveToTrash

func deletePath(path string, permanent bool, undo ...*change) error {
	if isProtected(path) {
		return fmt.Errorf("refusing to delete %s", path)
	}
	if !permanent {
		if err := trash(path, undo...); err != nil {
			return fmt.Errorf("can't move %s to the trash (D deletes it forever): %w", filepath.Base(path), err)
		}
		return nil
	}
	return os.RemoveAll(path)
}

// moveFile renames src to dst, copying across drives. progress counts copied bytes.
func moveFile(src, dst string, progress *atomic.Int64, ctx ...context.Context) error {
	if e := checkCancel(ctx); e != nil {
		return e
	}
	if pathExists(dst) {
		return fmt.Errorf("%s already exists", filepath.Base(dst))
	}
	err := os.Rename(src, dst)
	if err != nil && platform.IsCrossDevice(err) {
		// rename doesn't work between drives, fall back to copy + delete
		if err := copyPath(src, dst, progress, ctx...); err != nil {

			return err
		}
		return os.RemoveAll(src)
	}
	return err
}

// copyPath copies a file or a whole folder. progress counts copied bytes and can be nil.
func copyPath(src, dst string, progress *atomic.Int64, ctx ...context.Context) error {
	if e := checkCancel(ctx); e != nil {
		return e
	}
	if isInside(dst, src) {
		return fmt.Errorf("can't copy a folder into itself")
	}
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	switch {
	case info.IsDir():
		if err := os.Mkdir(dst, info.Mode().Perm()); err != nil {
			return err
		}
		complete := false
		defer func() {
			if !complete {
				os.RemoveAll(dst)
			}
		}()
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyPath(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name()), progress, ctx...); err != nil {
				return err
			}
		}
		complete = true
		return nil
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(target, dst)
	case info.Mode().IsRegular():
		return copyFile(src, dst, info.Mode().Perm(), progress, ctx...)
	default:
		return fmt.Errorf("%s is not a regular file", src)
	}
}

type progressWriter struct {
	ctx      []context.Context
	w        io.Writer
	progress *atomic.Int64
}

func (p progressWriter) Write(b []byte) (int, error) {
	if e := checkCancel(p.ctx); e != nil {
		return 0, e
	}
	n, err := p.w.Write(b)
	if p.progress != nil {
		p.progress.Add(int64(n))
	}
	return n, err
}

func copyFile(src, dst string, perm os.FileMode, progress *atomic.Int64, ctx ...context.Context) error {
	if e := checkCancel(ctx); e != nil {
		return e
	}
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(progressWriter{ctx, destination, progress}, source); err != nil {
		destination.Close()
		os.Remove(dst)
		return err
	}
	return destination.Close()
}

// treeSize adds up the sizes of the regular files in paths (folders included)
func treeSize(paths []string, ctx ...context.Context) int64 {
	var total int64
	for _, p := range paths {
		filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
			if checkCancel(ctx) != nil {
				return filepath.SkipAll
			}
			if err == nil && d.Type().IsRegular() {
				if info, err := d.Info(); err == nil {
					total += info.Size()
				}
			}
			return nil
		})
	}
	return total
}

// isInside reports whether path is dir or somewhere inside of it
func isInside(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// freeName returns "name.ext", "name copy.ext", "name copy 2.ext"... whichever doesn't exist in dir yet
func freeName(dir, name string) string { return availableName(dir, name, nil) }
func availableName(dir, name string, reserved map[string]bool) string {
	if !reserved[filepath.Join(dir, name)] && !pathExists(filepath.Join(dir, name)) {
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if ext == name {
		// dotfiles like .bashrc
		base, ext = name, ""
	}
	candidate := base + " copy" + ext
	for i := 2; reserved[filepath.Join(dir, candidate)] || pathExists(filepath.Join(dir, candidate)); i++ {
		candidate = fmt.Sprintf("%s copy %d%s", base, i, ext)
	}
	return candidate
}

// createPath creates a file, or a folder when name ends with a slash
func createPath(path string, folder bool) error {
	if pathExists(path) {
		return fmt.Errorf("%s already exists", filepath.Base(path))
	}
	if folder {
		return os.MkdirAll(path, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	return f.Close()
}

// writeFileAtomic replaces path through a temporary file, so a crash
// halfway through can't leave a truncated file behind
func writeFileAtomic(path string, data []byte) error {
	// replace the file a symlink points to, not the symlink
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tfe-*")
	if err != nil {
		// the folder isn't writable but the file might be
		return os.WriteFile(path, data, info.Mode().Perm())
	}
	ok := false
	defer func() {
		if !ok {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), info.Mode().Perm()); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	ok = true
	return nil
}

const maxPreviewBytes = 64 * 1024
const maxEditorBytes = 2 * 1024 * 1024

// readText reads up to limit bytes and reports whether the file looks like text
func readText(path string, limit int64) (text string, isText bool, size int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", false, 0, err
	}
	data, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil {
		return "", false, info.Size(), err
	}
	return string(data), looksLikeText(data), info.Size(), nil
}

func looksLikeText(data []byte) bool {
	if bytes.IndexByte(data, 0) != -1 {
		return false
	}
	// the read limit can cut a multi byte rune in half
	for i := 0; i < 3 && len(data) > 0 && !utf8.Valid(data); i++ {
		data = data[:len(data)-1]
	}
	return utf8.Valid(data)
}

// syncedOutput is the program's output. Bubble Tea writes each frame with a
// single Write, so the lock keeps our own escape sequences out of its frames.
type syncedOutput struct {
	*os.File
	mu sync.Mutex
}

func (o *syncedOutput) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.File.Write(p)
}

var output = &syncedOutput{File: os.Stdout}

// copyToClipboard tries the system clipboard tools and falls back to asking
// the terminal (OSC 52). viaTerminal reports the fallback was used: it can't
// be confirmed, it only works if the terminal supports it.
func copyToClipboard(s string) (viaTerminal bool, err error) {
	var candidates [][]string
	switch runtime.GOOS {
	case "darwin":
		candidates = [][]string{{"pbcopy"}}
	case "windows":
		candidates = [][]string{{"clip"}}
	default:
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			candidates = append(candidates, []string{"wl-copy"})
		}
		candidates = append(candidates,
			[]string{"xclip", "-selection", "clipboard"},
			[]string{"xsel", "--clipboard", "--input"})
	}
	for _, c := range candidates {
		if _, err := exec.LookPath(c[0]); err != nil {
			continue
		}
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Stdin = strings.NewReader(s)
		if cmd.Run() == nil {
			return false, nil
		}
	}
	seq := osc52.New(s)
	switch {
	case os.Getenv("TMUX") != "":
		seq = seq.Tmux()
	case strings.HasPrefix(os.Getenv("TERM"), "screen"):
		seq = seq.Screen()
	}
	if _, err := seq.WriteTo(output); err != nil {
		return true, fmt.Errorf("couldn't copy to the clipboard: %w", err)
	}
	return true, nil
}

func filterFiles(files []File, search string) []File {
	search = strings.ToLower(search)
	var filtered []File
	for _, f := range files {
		if fuzzy(f.path, search) {
			filtered = append(filtered, f)
		}
	}
	return filtered
}
