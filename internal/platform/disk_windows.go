package platform

import (
	"golang.org/x/sys/windows"
)

func FreeBytes(dir string) int64 {
	p, e := windows.UTF16PtrFromString(dir)
	var bytes uint64
	if e != nil || windows.GetDiskFreeSpaceEx(p, &bytes, nil, nil) != nil {
		return -1
	}
	return int64(bytes)
}
