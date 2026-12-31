package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func TestRunStopsGracefullyOnStopRequest(t *testing.T) {
	configPath, stateDir := setupRunEnvironment(t, "")
	r := startRun("--config", configPath)
	meta := r.waitForInstance(t, stateDir, "")
	requestStop(t, stateDir, meta.InstanceID)

	if code := r.wait(t); code != exitOK {
		t.Fatalf("run exit %d, want %d; stderr: %s", code, exitOK, r.stderr.String())
	}
	st, err := plugin.ReadStatus(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Running {
		t.Fatal("final status must be marked not running")
	}
	if _, err := plugin.ReadMeta(stateDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("instance meta must be removed on exit, err=%v", err)
	}
	if _, held := plugin.LockHeld(stateDir); held {
		t.Fatal("run lock must be released on exit")
	}
	logData, _ := os.ReadFile(filepath.Join(isolatedLogDir(t), "gsbwifi-alive.log"))
	for _, want := range []string{"phase=run_started", "phase=replace_stop", "phase=run_returned"} {
		if !strings.Contains(string(logData), want) {
			t.Errorf("log missing %q:\n%s", want, logData)
		}
	}
}

func TestRunReplaceTakesOverRunningInstance(t *testing.T) {
	configPath, stateDir := setupRunEnvironment(t, "")
	first := startRun("--config", configPath)
	firstMeta := first.waitForInstance(t, stateDir, "")

	second := startRun("--config", configPath, "--replace")
	if code := first.wait(t); code != exitOK {
		t.Fatalf("replaced run exit %d; stderr: %s", code, first.stderr.String())
	}
	secondMeta := second.waitForInstance(t, stateDir, firstMeta.InstanceID)
	requestStop(t, stateDir, secondMeta.InstanceID)
	if code := second.wait(t); code != exitOK {
		t.Fatalf("replacing run exit %d; stderr: %s", code, second.stderr.String())
	}
}

func TestRunRejectsBadFlagsAndConfig(t *testing.T) {
	isolateEnvironment(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"run", "--no-such-flag"}, &stdout, &stderr); code != exitError {
		t.Fatalf("unknown flag: exit %d, want %d", code, exitError)
	}
	if code := run([]string{"run", "--help"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("--help: exit %d, want %d", code, exitOK)
	}

	configPath, _ := setupRunEnvironment(t, "")
	stderr.Reset()
	if code := run([]string{"run", "--config", configPath, "--log-level", "loud"}, &stdout, &stderr); code != exitError {
		t.Fatalf("bad log level: exit %d, want %d; stderr: %s", code, exitError, stderr.String())
	}
}

func TestRunWithUpdateCheckStopsNotifier(t *testing.T) {
	withVersion(t, "v0.1.0")
	configPath, stateDir := setupRunEnvironment(t, "")
	// Turn the update notifier on; it waits minutes before any request, so the
	// run must still stop promptly and wait for the goroutine to finish.
	data, _ := os.ReadFile(configPath)
	data = bytes.Replace(data, []byte("update_check: false"), []byte("update_check: true"), 1)
	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	r := startRun("--config", configPath)
	meta := r.waitForInstance(t, stateDir, "")
	requestStop(t, stateDir, meta.InstanceID)
	if code := r.wait(t); code != exitOK {
		t.Fatalf("run exit %d; stderr: %s", code, r.stderr.String())
	}
}

func TestOnceKeepsLiveDaemonStatus(t *testing.T) {
	configPath, stateDir := setupRunEnvironment(t, "")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	lock, err := plugin.AcquireLock(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Release() }()
	marker := plugin.NewStatus("live-daemon")
	marker.Running = true
	if err := plugin.WriteStatus(stateDir, marker); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"once", "--config", configPath, "--json"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("once exit %d; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "durum dosyası korunacak") {
		t.Fatalf("missing live-daemon warning: %s", stderr.String())
	}
	if !strings.Contains(stdout.String(), `"state"`) {
		t.Fatalf("once --json must print a status: %s", stdout.String())
	}
	st, err := plugin.ReadStatus(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Version != "live-daemon" || !st.Running {
		t.Fatalf("once overwrote the live daemon's status: %+v", st)
	}
}

func TestReportLockErrorGeneric(t *testing.T) {
	var stderr bytes.Buffer
	reportLockError(&stderr, errors.New("disk dolu"), "/tmp/run.lock")
	if got := stderr.String(); got != "disk dolu\n" {
		t.Fatalf("generic lock error should be printed as is, got %q", got)
	}
}
