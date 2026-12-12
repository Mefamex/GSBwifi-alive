//go:build windows

// Package open launches the platform file manager for a directory or file.
package open

import "os/exec"

// Open opens path in Windows Explorer without invoking a shell.
func Open(path string) error {
	return exec.Command("explorer.exe", path).Start()
}
