//go:build !windows

package platform

import (
	"io/fs"
	"strings"
)

func IsHidden(entry fs.DirEntry) bool {
	return strings.HasPrefix(entry.Name(), ".")
}
