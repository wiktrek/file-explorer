package filesystem

import "golang.org/x/sys/unix"

func RenameExclusive(src, dst string) error { return unix.RenamexNp(src, dst, unix.RENAME_EXCL) }
