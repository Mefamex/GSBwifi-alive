//go:build !windows

package fsutil

import "os"

// RenameReplace atomically replaces newPath with oldPath.
func RenameReplace(oldPath, newPath string) error {
	return renameReplace(oldPath, newPath)
}

func renameReplace(oldPath, newPath string) error {
	return os.Rename(oldPath, newPath)
}
