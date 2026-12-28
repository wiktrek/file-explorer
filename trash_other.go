//go:build !unix && !windows

package main

import "errors"

func moveToTrash(string, ...*change) error {
	return errors.New("no trash on this system")
}
