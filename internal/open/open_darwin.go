//go:build darwin

// Package open launches the platform file manager for a directory or file.
package open

import "os/exec"

// Open opens path in macOS Finder.
func Open(path string) error {
	return exec.Command("open", path).Start()
}
