package operations

import (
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
func (r Record) Check() error {
	if r.Snapshot == "" {
		return fmt.Errorf("incomplete undo snapshot: %s", r.Path)
	}
	now, e := filesystem.Snapshot(r.Path)
	if e != nil {
		return e
	}
	if now != r.Snapshot {
		return fmt.Errorf("changed since operation: %s", r.Path)
	}
	return nil
}
