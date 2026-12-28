//go:build !unix && !windows

package filesystem

import "os"

func identity(_ string, st os.FileInfo) (string, error) { return "", nil }
