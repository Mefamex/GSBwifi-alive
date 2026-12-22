package cli

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// lockedBuffer lets the test read output while a run goroutine writes it.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// setupRunEnvironment writes credentials and a config whose connectivity probe
// always answers 204, so every cycle ends "connected" without any portal.
func setupRunEnvironment(t *testing.T, extraConfig string) (configPath, stateDir string) {
	t.Helper()
	configHome, _ := isolateEnvironment(t)
	// Empty variables would override the .env file below.
	_ = os.Unsetenv("GSBWIFI_TC_KIMLIK")
	_ = os.Unsetenv("GSBWIFI_SIFRE")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	configDir := filepath.Join(configHome, "gsbwifi-alive")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	env := "GSBWIFI_TC_KIMLIK=" + validTestTC() + "\nGSBWIFI_SIFRE=secret\n"
	if err := os.WriteFile(filepath.Join(configDir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	configPath = filepath.Join(configDir, "config.yaml")
	cfgText := "update_check: false\nportal:\n  login_url: https://127.0.0.1:1/j_spring_security_check\n  logout_url: https://127.0.0.1:1/logout\n  test_url: " + server.URL + "\n" + extraConfig
	if err := os.WriteFile(configPath, []byte(cfgText), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(config.LoadOptions{ConfigFile: configPath})
	if err != nil {
		t.Fatal(err)
	}
	return configPath, cfg.Paths.StateDir
}

type runResult struct {
	code   int
	stderr *lockedBuffer
	done   chan struct{}
}

func startRun(args ...string) *runResult {
	r := &runResult{stderr: &lockedBuffer{}, done: make(chan struct{})}
	go func() {
		defer close(r.done)
		r.code = run(append([]string{"run"}, args...), &lockedBuffer{}, r.stderr)
	}()
	return r
}

func (r *runResult) wait(t *testing.T) int {
	t.Helper()
	select {
	case <-r.done:
		return r.code
	case <-time.After(10 * time.Second):
		t.Fatalf("run did not stop; stderr: %s", r.stderr.String())
		return -1
	}
}

// waitForInstance waits until a run has written its instance metadata and a
// first cycle status, and returns the metadata.
func waitForInstance(t *testing.T, stateDir, notID string) plugin.InstanceMeta {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		meta, err := plugin.ReadMeta(stateDir)
		if err == nil && meta.InstanceID != "" && meta.InstanceID != notID {
			if st, err := plugin.ReadStatus(stateDir); err == nil && st.Running {
				return meta
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("run instance did not start in time")
	return plugin.InstanceMeta{}
}

func requestStop(t *testing.T, stateDir, instanceID string) {
	t.Helper()
	err := plugin.WriteStopRequest(stateDir, plugin.StopRequest{
		RequestID:        "test-" + instanceID,
		TargetInstanceID: instanceID,
		RequesterPID:     os.Getpid(),
		RequestedAt:      time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRunStopsGracefullyOnStopRequest(t *testing.T) {
	configPath, stateDir := setupRunEnvironment(t, "")
	r := startRun("--config", configPath)
	meta := waitForInstance(t, stateDir, "")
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
	firstMeta := waitForInstance(t, stateDir, "")

	second := startRun("--config", configPath, "--replace")
	if code := first.wait(t); code != exitOK {
		t.Fatalf("replaced run exit %d; stderr: %s", code, first.stderr.String())
	}
	secondMeta := waitForInstance(t, stateDir, firstMeta.InstanceID)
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
	meta := waitForInstance(t, stateDir, "")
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
