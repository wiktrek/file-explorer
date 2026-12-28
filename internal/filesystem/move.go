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
	err := os.Rename(src, dst)
	if err == nil || !platform.IsCrossDevice(err) {
		return err
	}
	if _, err := Copy(ctx, src, dst, progress); err != nil {
		return err
	}
	if err := Verify(ctx, src, dst); err != nil {
		return fmt.Errorf("source retained, verify copy at %s: %w", dst, err)
	}
	return os.RemoveAll(src)
}
