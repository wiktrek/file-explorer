//go:build !unix && !windows

package app

import "errors"

func moveToTrash(string, ...*change) error {
	return errors.New("no trash on this system")
}
