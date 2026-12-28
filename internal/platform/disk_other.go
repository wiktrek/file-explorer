//go:build !linux && !darwin && !windows && !freebsd

package platform

func FreeBytes(string) int64 { return -1 }
