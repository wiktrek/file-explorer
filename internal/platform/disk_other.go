//go:build !linux && !darwin && !windows && !freebsd

package platform

func Available(string) string { return "" }
