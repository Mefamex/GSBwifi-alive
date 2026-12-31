//go:build windows

package fsutil

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// HardenPrivateFileACL restricts path on Windows using icacls so only the
// current user has read/write access and inherited ACEs are removed.
func HardenPrivateFileACL(path string) error {
	args, err := ICACLSArgs(path, os.Getenv("USERNAME"))
	if err != nil {
		return err
	}
	icacls := filepath.Join(os.Getenv("SystemRoot"), "System32", "icacls.exe")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, icacls, args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("icacls failed: %w (%s)", err, msg)
		}
		return fmt.Errorf("icacls failed: %w", err)
	}
	return nil
}
