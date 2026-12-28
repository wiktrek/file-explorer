//go:build linux || darwin || freebsd

package platform

import (
	"golang.org/x/sys/unix"

	"github.com/wiktrek/file-explorer/internal/display"
)

func Available(dir string) string {
	var st unix.Statfs_t
	if unix.Statfs(dir, &st) != nil {
		return ""
	}
	return display.Size(int64(st.Bavail) * int64(st.Bsize))
}
