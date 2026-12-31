package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	case <-time.After(15 * time.Second):
		t.Fatalf("run did not stop; stderr: %s", r.stderr.String())
		return -1
	}
}

// waitForInstance waits until a run has written its instance metadata and a
// first cycle status, and returns the metadata.
func waitForInstance(t *testing.T, stateDir, notID string) plugin.InstanceMeta {
	t.Helper()
	return waitForRunInstance(t, nil, stateDir, notID)
}

func (r *runResult) waitForInstance(t *testing.T, stateDir, notID string) plugin.InstanceMeta {
	t.Helper()
	return waitForRunInstance(t, r, stateDir, notID)
}

func waitForRunInstance(t *testing.T, r *runResult, stateDir, notID string) plugin.InstanceMeta {
	t.Helper()
	// Exceed the 15 s replace-lock timeout so a slow CI runner finishes starting.
	deadline := time.Now().Add(20 * time.Second)
	var lastMetaErr, lastStatusErr error
	var lastMeta plugin.InstanceMeta
	var lastRunning bool
	for time.Now().Before(deadline) {
		if meta, err := plugin.ReadMeta(stateDir); err == nil && meta.InstanceID != "" && meta.InstanceID != notID {
			lastMeta, lastMetaErr = meta, nil
			if st, stErr := plugin.ReadStatus(stateDir); stErr == nil {
				lastStatusErr, lastRunning = nil, st.Running
				if st.Running {
					return meta
				}
			} else {
				lastStatusErr = stErr
			}
		} else {
			lastMeta, lastMetaErr = meta, err
		}
		if r != nil {
			select {
			case <-r.done:
				t.Fatalf("run exited early with code %d; stderr: %s", r.code, r.stderr.String())
			default:
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	stderr := ""
	if r != nil {
		stderr = r.stderr.String()
	}
	t.Fatalf("run instance did not start in time (notID=%q meta=%+v metaErr=%v statusErr=%v running=%v stderr=%s)",
		notID, lastMeta, lastMetaErr, lastStatusErr, lastRunning, stderr)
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
