package operations

import (
	"context"
	"fmt"
	"os"

	"github.com/wiktrek/file-explorer/internal/filesystem"
)

type Record struct {
	Path, Original, InfoPath, Snapshot string
	Permissions                        bool
	OldMode                            os.FileMode
}

func Capture(path, original string) Record {
	digest, _ := filesystem.Snapshot(path)
	return Record{Path: path, Original: original, Snapshot: digest}
}
func (r Record) Check() error { return r.CheckContext(context.Background()) }
func (r Record) CheckContext(ctx context.Context) error {
	if r.Snapshot == "" {
		return fmt.Errorf("incomplete undo snapshot: %s", r.Path)
	}
	now, e := filesystem.SnapshotContext(ctx, r.Path)
	if e != nil {
		return e
	}
	if now != r.Snapshot {
		return fmt.Errorf("changed since operation: %s", r.Path)
	}
	return nil
}
