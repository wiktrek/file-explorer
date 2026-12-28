//go:build linux || darwin || freebsd

package main

import "golang.org/x/sys/unix"

func available(dir string) string {
	var st unix.Statfs_t
	if unix.Statfs(dir, &st) != nil {
		return ""
	}
	return formatSize(int64(st.Bavail) * int64(st.Bsize))
}
