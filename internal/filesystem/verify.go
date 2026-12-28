package filesystem

import (
	"context"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

type reader struct {
	ctx context.Context
	io.Reader
}

func (r reader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(b)
}

// Snapshot visits children before parents, matching the order in Copy.
func Snapshot(root string) (string, error) { return SnapshotContext(context.Background(), root) }
func SnapshotContext(ctx context.Context, root string) (string, error) {
	h := sha256.New()
	var visit func(string) error
	visit = func(path string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		st, e := os.Lstat(path)
		if e != nil {
			return e
		}
		if st.IsDir() {
			entries, e := os.ReadDir(path)
			if e != nil {
				return e
			}
			for _, d := range entries {
				if e = visit(filepath.Join(path, d.Name())); e != nil {
					return e
				}
			}
		}
		return writeStamp(h, root, path, st)
	}
	if e := visit(root); e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func stamp(h hash.Hash, root, path string) error {
	st, e := os.Lstat(path)
	if e != nil {
		return e
	}
	return writeStamp(h, root, path, st)
}
func writeStamp(h hash.Hash, root, path string, st os.FileInfo) error {
	rel, e := filepath.Rel(root, path)
	if e != nil {
		return e
	}
	id, err := identity(path, st)
	if err != nil {
		return err
	}
	fmt.Fprintf(h, "%q %s %d %d %d\n", rel, id, st.Mode(), st.Size(), st.ModTime().UnixNano())
	return nil
}

type verifiedEntry struct {
	path string
	info os.FileInfo
}

func digest(ctx context.Context, root string, manifest *[]verifiedEntry) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		st, err := d.Info()
		if err != nil {
			return err
		}
		if manifest != nil {
			*manifest = append(*manifest, verifiedEntry{path, st})
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%q %d ", rel, st.Mode().Type())
		switch {
		case st.IsDir():
			return nil
		case st.Mode()&os.ModeSymlink != 0:
			target, e := os.Readlink(path)
			fmt.Fprintf(h, "%q\n", target)
			return e
		case st.Mode().IsRegular():
			f, e := os.Open(path)
			if e != nil {
				return e
			}
			defer f.Close()
			fmt.Fprintf(h, "%d:", st.Size())
			n, e := io.Copy(h, reader{ctx, f})
			if e == nil && n != st.Size() {
				return fmt.Errorf("size changed: %s", path)
			}
			return e
		default:
			return fmt.Errorf("unsupported file: %s", path)
		}
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func Verify(ctx context.Context, src, dst string) error {
	return verify(ctx, src, dst, nil)
}
func verify(ctx context.Context, src, dst string, manifest *[]verifiedEntry) error {
	a, e := digest(ctx, dst, nil)
	if e != nil {
		return e
	}
	b, e := digest(ctx, src, manifest)
	if e != nil {
		return e
	}
	if a != b {
		return fmt.Errorf("source and copy differ")
	}
	return ctx.Err()
}
