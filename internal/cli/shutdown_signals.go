package cli

import (
	"os"
	"os/signal"
	"syscall"
)

// shutdownSignals lists the signals that stop run/once gracefully. Closing the
// terminal window sends SIGHUP; without it the process died with running=true
// in state.json and no "daemon stopped" log line. A SIGHUP ignored by nohup
// stays ignored. On Windows Go reports a closed console as SIGTERM.
func shutdownSignals() []os.Signal {
	signals := []os.Signal{os.Interrupt, syscall.SIGTERM}
	if !signal.Ignored(syscall.SIGHUP) {
		signals = append(signals, syscall.SIGHUP)
	}
	return signals
}
