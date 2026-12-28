package filesystem

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/wiktrek/file-explorer/internal/platform"
)

func Move(ctx context.Context, src, dst string, progress *atomic.Int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("%s already exists", filepath.Base(dst))
	} else if !os.IsNotExist(err) {
		return err
	}
	err := RenameExclusive(src, dst)
	if err == nil || !platform.IsCrossDevice(err) {
		return err
	}
	if _, err := Copy(ctx, src, dst, progress); err != nil {
		return err
	}
	var manifest []verifiedEntry
	if err := verify(ctx, src, dst, &manifest); err != nil {
		return fmt.Errorf("source retained, verify copy at %s: %w", dst, err)
	}
	return removeVerified(manifest)
}

// Remove only entries examined during verification, children first. A newly
// created child makes the parent's non-recursive removal fail safely.
func removeVerified(manifest []verifiedEntry) error {
	for i := len(manifest) - 1; i >= 0; i-- {
		entry := manifest[i]
		now, err := os.Lstat(entry.path)
		if err != nil {
			return err
		}
		old := entry.info
		if !os.SameFile(old, now) || now.Mode() != old.Mode() || (!old.IsDir() && (now.Size() != old.Size() || !now.ModTime().Equal(old.ModTime()))) {
			return fmt.Errorf("source changed, retained %s", entry.path)
		}
		if err = os.Remove(entry.path); err != nil {
			return fmt.Errorf("copy verified, source cleanup incomplete: %w", err)
		}
	}
	return nil
}
