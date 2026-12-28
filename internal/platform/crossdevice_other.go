//go:build !windows

package platform

import (
	"errors"
	"syscall"
)

func IsCrossDevice(err error) bool {
	return errors.Is(err, syscall.EXDEV)
}
