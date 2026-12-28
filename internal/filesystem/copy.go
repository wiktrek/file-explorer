package filesystem

import (
	"context"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

// Copy copies a file or a whole folder. progress counts copied bytes and can be nil.
func Copy(ctx context.Context, src, dst string, progress *atomic.Int64) (string, error) {
	h := sha256.New()
	err := copyNode(ctx, src, dst, progress, dst, h)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func copyNode(ctx context.Context, src, dst string, progress *atomic.Int64, root string, h hash.Hash) (err error) {
	defer func() {
		if err == nil {
			err = stamp(h, root, dst)
		}
	}()

	if e := ctx.Err(); e != nil {
		return e
	}
	if Inside(dst, src) {
		return fmt.Errorf("can't copy a folder into itself")
	}
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	switch {
	case info.IsDir():
		if err := os.Mkdir(dst, 0700); err != nil {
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
			if err := copyNode(ctx, filepath.Join(src, e.Name()), filepath.Join(dst, e.Name()), progress, root, h); err != nil {
				return err
			}
		}
		if err := os.Chmod(dst, info.Mode().Perm()); err != nil {
			return err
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
		return copyFile(src, dst, info.Mode().Perm(), progress, ctx)
	default:
		return fmt.Errorf("%s is not a regular file", src)
	}
}

type ProgressWriter struct {
	Ctx      context.Context
	W        io.Writer
	Progress *atomic.Int64
}

func (p ProgressWriter) Write(b []byte) (int, error) {
	if e := p.Ctx.Err(); e != nil {
		return 0, e
	}
	n, err := p.W.Write(b)
	if p.Progress != nil {
		p.Progress.Add(int64(n))
	}
	return n, err
}

func copyFile(src, dst string, perm os.FileMode, progress *atomic.Int64, ctx context.Context) error {
	if e := ctx.Err(); e != nil {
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
	if _, err := io.Copy(ProgressWriter{ctx, destination, progress}, source); err != nil {
		destination.Close()
		os.Remove(dst)
		return err
	}
	if err := destination.Close(); err != nil {
		os.Remove(dst)
		return err
	}
	return nil
}

// Inside reports whether path is dir or somewhere inside of it
func Inside(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
