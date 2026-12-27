package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// stopTestState points every per-user folder at a temp dir and returns the
// state dir `stop` will look at.
func stopTestState(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "XDG_STATE_HOME"} {
		t.Setenv(key, filepath.Join(dir, key))
	}
	t.Setenv("GSBWIFI_CONFIG", "")
	paths, err := resolvePaths("")
	if err != nil {
		t.Fatal(err)
	}
	return paths.StateDir
}

func runStop(args ...string) (int, string) {
	var out, errOut bytes.Buffer
	code := run(append([]string{"stop"}, args...), &out, &errOut)
	return code, out.String() + errOut.String()
}

func TestStopWithNothingRunning(t *testing.T) {
	stopTestState(t)
	code, output := runStop()
	if code != exitNotRunning || !strings.Contains(output, "çalışmıyor") {
		t.Fatalf("exit %d: %s", code, output)
	}
}

func TestStopStopsTheHolder(t *testing.T) {
	stateDir := stopTestState(t)
	lock, err := plugin.AcquireLock(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	meta := plugin.NewInstanceMeta()
	if err := plugin.WriteMeta(stateDir, meta); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	released := make(chan struct{})
	go plugin.WatchStop(ctx, stateDir, meta.InstanceID, 20*time.Millisecond, func() {
		_ = lock.Release()
		close(released)
	})

	code, output := runStop()
	if code != exitOK || !strings.Contains(output, "durduruldu") {
		t.Fatalf("exit %d: %s", code, output)
	}
	select {
	case <-released:
	case <-time.After(5 * time.Second):
		t.Fatal("the holder never got the stop request")
	}
	if _, held := plugin.LockHeld(stateDir); held {
		t.Fatal("lock still held after stop")
	}
}

func TestStopGivesUpOnAHolderThatIgnoresIt(t *testing.T) {
	stateDir := stopTestState(t)
	old := stopTimeout
	stopTimeout = 300 * time.Millisecond
	defer func() { stopTimeout = old }()
	lock, err := plugin.AcquireLock(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Release() }()
	if err := plugin.WriteMeta(stateDir, plugin.NewInstanceMeta()); err != nil {
		t.Fatal(err)
	}
	code, output := runStop()
	if code != exitError || !strings.Contains(output, "durdurulamadı") {
		t.Fatalf("exit %d: %s", code, output)
	}
	if _, held := plugin.LockHeld(stateDir); !held {
		t.Fatal("stop must never take the lock away")
	}
}
