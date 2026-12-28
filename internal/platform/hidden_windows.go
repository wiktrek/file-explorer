package platform

import (
	"io/fs"
	"strings"
	"syscall"
)

// isHidden checks the hidden attribute too. On Windows the attributes come
// with the directory listing, so Info doesn't cost an extra call.
func IsHidden(entry fs.DirEntry) bool {
	if strings.HasPrefix(entry.Name(), ".") {
		return true
	}
	info, err := entry.Info()
	if err != nil {
		return false
	}
	attrs, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && attrs.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0
}
