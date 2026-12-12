//go:build !windows && !darwin && !linux

// Package open launches the platform file manager for a directory or file.
package open

import "errors"

// Open reports that launching a file manager is not supported on this OS.
func Open(string) error {
	return errors.New("bu işletim sisteminde dosya yöneticisi açma desteklenmiyor")
}
