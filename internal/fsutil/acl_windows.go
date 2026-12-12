//go:build windows

package fsutil

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// HardenPrivateFileACL restricts path on Windows using icacls so only the
// current user has read/write access and inherited ACEs are removed.
func HardenPrivateFileACL(path string) error {
	args, err := ICACLSArgs(path, os.Getenv("USERNAME"))
	if err != nil {
		return err
	}
	out, err := exec.Command("icacls", args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("icacls failed: %w (%s)", err, msg)
		}
		return fmt.Errorf("icacls failed: %w", err)
	}
	return nil
}
