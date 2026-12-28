package main

import "golang.org/x/sys/windows"

func available(dir string) string {
	p, e := windows.UTF16PtrFromString(dir)
	var bytes uint64
	if e != nil || windows.GetDiskFreeSpaceEx(p, &bytes, nil, nil) != nil {
		return ""
	}
	return formatSize(int64(bytes))
}
