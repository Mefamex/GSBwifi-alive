//go:build linux

// Package open launches the platform file manager for a directory or file.
package open

import "os/exec"

// Open opens path in the Linux desktop file manager.
func Open(path string) error {
	return exec.Command("xdg-open", path).Start()
}
