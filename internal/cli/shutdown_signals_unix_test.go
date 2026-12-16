//go:build !windows

package cli

import (
	"context"
	"os/signal"
	"syscall"
	"testing"
	"time"
)

// Closing the terminal window sends SIGHUP; run must stop gracefully so the
// state file and the log show it.
func TestShutdownSignalsCoverClosedTerminal(t *testing.T) {
	if signal.Ignored(syscall.SIGHUP) {
		t.Skip("SIGHUP is ignored (nohup)")
	}
	ctx, stop := signal.NotifyContext(context.Background(), shutdownSignals()...)
	defer stop()
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGHUP); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("SIGHUP did not cancel the run context")
	}
}

// A run started with nohup must survive the closed terminal.
func TestShutdownSignalsRespectNohup(t *testing.T) {
	signal.Ignore(syscall.SIGHUP)
	defer signal.Reset(syscall.SIGHUP)
	for _, sig := range shutdownSignals() {
		if sig == syscall.SIGHUP {
			t.Fatal("ignored SIGHUP must stay ignored")
		}
	}
}
