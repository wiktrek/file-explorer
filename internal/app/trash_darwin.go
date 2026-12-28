package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/wiktrek/file-explorer/internal/filesystem"
)

// moveToTrash uses the system trash command (macOS 15+), which supports
// "Put Back" in Finder. Older systems get a plain move into ~/.Trash.
func moveToTrash(path string, undo ...*change) error {
	const trashCmd = "/usr/bin/trash"
	if _, err := os.Stat(trashCmd); err == nil {
		out, err := exec.Command(trashCmd, path).CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if i := strings.LastIndex(msg, "Error"); i != -1 {
				msg = msg[i:]
			}
			return fmt.Errorf("%s", msg)
		}
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".Trash")
	return filesystem.RenameExclusive(path, filepath.Join(dir, freeName(dir, filepath.Base(path))))
}
