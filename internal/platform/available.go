package platform

import "github.com/wiktrek/file-explorer/internal/display"

func Available(dir string) string {
	n := FreeBytes(dir)
	if n < 0 {
		return ""
	}
	return display.Size(n)
}
