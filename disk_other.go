//go:build !linux && !darwin && !windows && !freebsd

package main

func available(string) string { return "" }
