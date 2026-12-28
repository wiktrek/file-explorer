package platform

import (
	"golang.org/x/sys/windows"

	"github.com/wiktrek/file-explorer/internal/display"
)

func Available(dir string) string {
	p, e := windows.UTF16PtrFromString(dir)
	var bytes uint64
	if e != nil || windows.GetDiskFreeSpaceEx(p, &bytes, nil, nil) != nil {
		return ""
	}
	return display.Size(int64(bytes))
}
