package cli

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// loginFixture is a fake captive portal whose login handler calls onLogin while
// the login request is in flight, with credentials set in the environment.
func loginFixture(t *testing.T, onLogin http.HandlerFunc) (configPath, stateDir string) {
	t.Helper()
	isolateEnvironment(t)
	t.Setenv("GSBWIFI_TC_KIMLIK", validTestTC())
	t.Setenv("GSBWIFI_SIFRE", "secret")
	stubPortal(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/j_spring_security_check" {
			onLogin(w, r)
			return
		}
		http.Redirect(w, r, "/login", http.StatusFound)
	})
	configPath = emptyConfig(t)
	cfg, err := config.Load(config.LoadOptions{ConfigFile: configPath})
	if err != nil {
		t.Fatal(err)
	}
	return configPath, cfg.Paths.StateDir
}

// liveRunStatus is the snapshot of a running `run`; this test process plays it.
func liveRunStatus(checkedAt time.Time) plugin.Status {
	st := plugin.NewStatus("live-run")
	st.Running = true
	st.State = plugin.StateConnected
	st.LastCheckAt = checkedAt.Format(time.RFC3339)
	st.Details.InternetOnline = true
	return st
}

func readStatusJSON(t *testing.T, configPath string) plugin.Status {
	t.Helper()
	code, out, errOut := runCLI("status", "--json", "--config", configPath)
	var st plugin.Status
	if err := json.Unmarshal([]byte(out), &st); code != exitOK || err != nil {
		t.Errorf("status --json: exit %d, err %v, stderr %q", code, err, errOut)
	}
	return st
}

func TestStatusShowsLoginNextToRunningRun(t *testing.T) {
	for _, args := range [][]string{{"once"}, {"check", "--test-login"}} {
		t.Run(args[0], func(t *testing.T) {
			var configPath, stateDir string
			var before, during, later plugin.Status
			var logins int
			first := liveRunStatus(time.Now().Add(-time.Minute))
			second := liveRunStatus(time.Now())
			second.State, second.LastError = plugin.StateDisconnected, "timeout"
			second.Details.InternetOnline = false

			configPath, stateDir = loginFixture(t, func(w http.ResponseWriter, _ *http.Request) {
				logins++
				during = readStatusJSON(t, configPath)
				// run finishes its own check while the other login is in flight.
				if err := plugin.WriteStatus(stateDir, second); err != nil {
					t.Error(err)
				}
				later = readStatusJSON(t, configPath)
				w.WriteHeader(http.StatusUnauthorized)
			})
			if err := os.MkdirAll(stateDir, 0o700); err != nil {
				t.Fatal(err)
			}
			lock, err := plugin.AcquireLock(stateDir)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = lock.Release() }()
			if err := plugin.WriteStatus(stateDir, first); err != nil {
				t.Fatal(err)
			}
			if before = readStatusJSON(t, configPath); before.State != plugin.StateConnected {
				t.Fatalf("state before the login = %q", before.State)
			}

			runCLI(append(args, "--config", configPath)...)

			if logins != 1 {
				t.Fatalf("login requests = %d, want 1", logins)
			}
			for name, got := range map[string]plugin.Status{first.LastCheckAt: during, second.LastCheckAt: later} {
				if got.State != plugin.StateLoginInProgress || got.LastError != "" || got.Details.InternetOnline || got.Details.Stale {
					t.Errorf("status during the login: %+v", got)
				}
				if !got.Running || got.Version != "live-run" || got.Details.PID != os.Getpid() || got.LastCheckAt != name || got.SchemaVersion != 1 {
					t.Errorf("fields of the running run changed: %+v", got)
				}
			}
			after := readStatusJSON(t, configPath)
			if after.State != second.State || after.LastError != second.LastError || after.LastCheckAt != second.LastCheckAt {
				t.Errorf("status after the login = %+v, want the run snapshot", after)
			}
		})
	}
}

func TestStatusShowsTestLoginWithoutRun(t *testing.T) {
	var configPath string
	var during plugin.Status
	configPath, stateDir := loginFixture(t, func(w http.ResponseWriter, _ *http.Request) {
		during = readStatusJSON(t, configPath)
		w.WriteHeader(http.StatusUnauthorized)
	})
	runCLI("check", "--test-login", "--config", configPath)
	if during.State != plugin.StateLoginInProgress || during.Running || during.Details.Stale {
		t.Fatalf("status during the login: %+v", during)
	}
	if _, err := os.Stat(plugin.StatusPath(stateDir)); !os.IsNotExist(err) {
		t.Fatalf("check must not write the state file, err=%v", err)
	}
	if after := readStatusJSON(t, configPath); after.State != plugin.StateDisconnected {
		t.Fatalf("state after the login = %q", after.State)
	}
}

func TestOnceKeepsStateOfRunStartedMeanwhile(t *testing.T) {
	var stateDir string
	var lock *plugin.Lock
	run := liveRunStatus(time.Now())
	run.Details.PID = os.Getppid() // a live process other than `once`
	configPath, stateDir := loginFixture(t, func(w http.ResponseWriter, _ *http.Request) {
		var err error
		if lock, err = plugin.AcquireLock(stateDir); err != nil {
			t.Error(err)
		}
		if err := plugin.WriteStatus(stateDir, run); err != nil {
			t.Error(err)
		}
		w.WriteHeader(http.StatusUnauthorized)
	})
	defer func() { _ = lock.Release() }()

	runCLI("once", "--config", configPath)

	got, err := plugin.ReadStatus(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Running || got.Version != run.Version || got.Details.PID != run.Details.PID || got.State != run.State {
		t.Fatalf("state file of the running run was overwritten: %+v", got)
	}
}
