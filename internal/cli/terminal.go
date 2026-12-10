// Terminal detection for the CLI lives only in this file.
package cli

import (
	"os"

	"golang.org/x/term"
)

// isInteractiveTerminal reports whether both stdin and stdout are terminals
// (the no-argument double-click flow requires this).
func isInteractiveTerminal() bool {
	return stdinIsTerminal() && stdoutIsTerminal()
}

// stdoutIsTerminal reports whether standard output is a character device.
func stdoutIsTerminal() bool {
	file, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (file.Mode() & os.ModeCharDevice) != 0
}

// stdinIsTerminal reports whether standard input is attached to a terminal.
func stdinIsTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}
