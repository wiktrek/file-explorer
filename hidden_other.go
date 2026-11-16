//go:build !windows

package main

import (
	"io/fs"
	"strings"
)

func isHidden(entry fs.DirEntry) bool {
	return strings.HasPrefix(entry.Name(), ".")
}
