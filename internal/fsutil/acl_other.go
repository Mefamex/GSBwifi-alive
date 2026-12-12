//go:build !windows

package fsutil

import "os"

// HardenPrivateFileACL ensures owner-only 0600 permissions on POSIX systems.
func HardenPrivateFileACL(path string) error {
	return os.Chmod(path, 0o600)
}
