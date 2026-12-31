//go:build linux

// Package open launches the platform file manager for a directory or file.
package open

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// Open opens path in the Linux desktop file manager.
func Open(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if strings.HasPrefix(abs, "-") {
		return fmt.Errorf("refusing path starting with '-': %s", abs)
	}
	cmd := exec.Command("xdg-open", abs)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
