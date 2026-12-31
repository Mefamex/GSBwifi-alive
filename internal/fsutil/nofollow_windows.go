//go:build windows

package fsutil

import (
	"fmt"
	"os"
)

// OpenNoFollow opens path after checking that it is not a symlink or reparse point.
func OpenNoFollow(path string, flag int, perm os.FileMode) (*os.File, error) {
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("refusing symlink %s", path)
		}
	}
	return os.OpenFile(path, flag, perm)
}

func syncDir(string) {}
