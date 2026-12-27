package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// A state file left by a killed run must not count as running just because its
// PID now belongs to another live process.
func TestStatusRunningNeedsTheRunLock(t *testing.T) {
	stateDir := stopTestState(t)
	saved := plugin.NewStatus("test")
	saved.Running = true
	saved.State = plugin.StateConnected
	saved.Details.PID = os.Getpid()
	saved.LastCheckAt = time.Now().Add(-time.Hour).Format(time.RFC3339)
	if err := plugin.WriteStatus(stateDir, saved); err != nil {
		t.Fatal(err)
	}
	read := func() plugin.Status {
		var out, errOut bytes.Buffer
		if code := run([]string{"status", "--json"}, &out, &errOut); code != exitOK {
			t.Fatalf("exit %d: %s", code, errOut.String())
		}
		var got plugin.Status
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}

	if got := read(); got.Running || !got.Details.Stale || got.State != plugin.StateDisconnected {
		t.Fatalf("without the lock: running=%v stale=%v state=%s", got.Running, got.Details.Stale, got.State)
	}
	lock, err := plugin.AcquireLock(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Release() }()
	if got := read(); !got.Running || got.Details.Stale {
		t.Fatalf("with the lock: running=%v stale=%v", got.Running, got.Details.Stale)
	}
}
