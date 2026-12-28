//go:build linux || darwin || freebsd

package platform

import (
	"golang.org/x/sys/unix"
)

func FreeBytes(dir string) int64 {
	var st unix.Statfs_t
	if unix.Statfs(dir, &st) != nil {
		return -1
	}
	return int64(st.Bavail) * int64(st.Bsize)
}
