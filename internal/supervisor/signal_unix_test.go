//go:build !windows

package supervisor

import (
	"os"
	"syscall"
	"testing"
	"time"
)

var stopSignals = []os.Signal{syscall.SIGTERM}

// The user stops the program in the moment it asks for a restart.
func TestStopDuringHandoffExitsClean(t *testing.T) {
	f := newFixture(t, "signal", false)
	done := make(chan int, 1)
	go func() { done <- Run(f.opts) }()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(f.script + ".ready"); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("program did not start")
		}
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if got := <-done; got != 0 {
		t.Fatalf("internal exit code leaked: %d", got)
	}
}
