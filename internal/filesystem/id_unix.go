//go:build unix

package filesystem

import (
	"fmt"
	"os"
	"syscall"
)

func identity(_ string, st os.FileInfo) (string, error) {
	s := st.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d:%d", s.Dev, s.Ino), nil
}
