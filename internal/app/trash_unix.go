//go:build unix && !darwin

package app

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/wiktrek/file-explorer/internal/filesystem"
)

// moveToTrash follows the freedesktop.org trash spec, so file managers can
// restore the file. Files on other drives go to $topdir/.Trash-$uid.
func moveToTrash(path string, undo ...*change) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dataHome = filepath.Join(home, ".local", "share")
	}
	homeTrash := filepath.Join(dataHome, "Trash")
	if err := os.MkdirAll(homeTrash, 0o700); err != nil {
		return err
	}
	if sameDevice(path, homeTrash) {
		return trashInto(homeTrash, path, path, undo...)
	}
	top := mountPoint(path)
	trash := filepath.Join(top, fmt.Sprintf(".Trash-%d", os.Getuid()))
	rel, err := filepath.Rel(top, path)
	if err != nil {
		return err
	}
	return trashInto(trash, path, rel, undo...)
}

// trashInto moves path into trash, infoPath is what the .trashinfo file records
func trashInto(trash, path, infoPath string, undo ...*change) error {
	files, info := filepath.Join(trash, "files"), filepath.Join(trash, "info")
	for _, dir := range []string{files, info} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	segments := strings.Split(filepath.ToSlash(infoPath), "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	content := fmt.Sprintf("[Trash Info]\nPath=%s\nDeletionDate=%s\n",
		strings.Join(segments, "/"), time.Now().Format("2006-01-02T15:04:05"))

	base := filepath.Base(path)
	name := base
	for i := 2; ; i++ {
		// creating the info file first reserves the name
		f, err := os.OpenFile(filepath.Join(info, name+".trashinfo"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, os.ErrExist) || err == nil && pathExists(filepath.Join(files, name)) {
			if f != nil {
				f.Close()
				os.Remove(f.Name())
			}
			name = fmt.Sprintf("%s %d", base, i)
			continue
		}
		if err != nil {
			return err
		}
		_, err = f.WriteString(content)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err == nil {
			err = filesystem.RenameExclusive(path, filepath.Join(files, name))
		}
		if err != nil {
			os.Remove(f.Name())
		} else if len(undo) > 0 {
			*undo[0] = record(filepath.Join(files, name), path)
			undo[0].InfoPath = f.Name()
		}
		return err
	}
}

func device(path string) (uint64, bool) {
	var st syscall.Stat_t
	if err := syscall.Lstat(path, &st); err != nil {
		return 0, false
	}
	return uint64(st.Dev), true
}

func sameDevice(a, b string) bool {
	da, ok1 := device(a)
	db, ok2 := device(b)
	return ok1 && ok2 && da == db
}

// mountPoint walks up from path while it stays on the same drive
func mountPoint(path string) string {
	dev, _ := device(path)
	for {
		parent := filepath.Dir(path)
		if parent == path {
			return path
		}
		if d, ok := device(parent); !ok || d != dev {
			return path
		}
		path = parent
	}
}
