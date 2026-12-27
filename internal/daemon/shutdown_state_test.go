package daemon

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// A state file left by a killed run whose PID was reused looks like a live
// run's. The closing run holds the lock itself and must still write its end.
func TestShutdownWritesStateOverReusedPID(t *testing.T) {
	dir := t.TempDir()
	lock, err := plugin.AcquireLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Release() }()

	stale := plugin.NewStatus("old")
	stale.Running = true
	stale.Details.PID = os.Getppid()
	if err := plugin.WriteStatus(dir, stale); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{Paths: config.Paths{StateDir: dir}}
	d := &Daemon{cfg: cfg, log: slog.New(slog.NewTextHandler(io.Discard, nil)), running: true}
	d.status = plugin.NewStatus("new")
	d.shutdown(time.Now(), context.Background())

	saved, err := plugin.ReadStatus(dir)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Running || saved.Details.PID != os.Getpid() {
		t.Fatalf("state not replaced: running=%v pid=%d", saved.Running, saved.Details.PID)
	}
}
