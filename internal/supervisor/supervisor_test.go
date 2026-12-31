package supervisor

import (
	"encoding/json"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

// Copies of this test binary play the supervised program: every start takes the
// next word of the script file, an exit code or "signal", which waits for a stop
// signal and then exits with ExitHandoff.
const scriptEnv = "SUPERVISOR_TEST_SCRIPT"

func TestMain(m *testing.M) {
	if script := os.Getenv(scriptEnv); script != "" && Supervised() {
		data, _ := os.ReadFile(script)
		words := strings.Fields(string(data))
		if len(words) == 0 {
			os.Exit(99)
		}
		_ = os.WriteFile(script, []byte(strings.Join(words[1:], " ")), 0o600)
		if words[0] == "signal" {
			stop := make(chan os.Signal, 1)
			signal.Notify(stop, stopSignals...)
			_ = os.WriteFile(script+".ready", nil, 0o600)
			<-stop
			os.Exit(ExitHandoff)
		}
		code, err := strconv.Atoi(words[0])
		if err != nil {
			os.Exit(98)
		}
		os.Exit(code)
	}
	os.Exit(m.Run())
}

type fixture struct {
	opts     Options
	script   string
	failures []string
}

// newFixture prepares a program with the given script; pending marks it as a
// fresh update whose previous version is the same test binary.
func newFixture(t *testing.T, script string, pending bool) *fixture {
	t.Helper()
	dir := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	program, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{script: filepath.Join(dir, "script")}
	f.opts = Options{Binary: filepath.Join(dir, "program.exe"), StateDir: dir, Signals: stopSignals}
	f.opts.SettingsValid = func() bool { return false }
	f.opts.OnFailure = func(p update.Pending, reason string, err error) {
		if err != nil {
			t.Errorf("rollback: %v", err)
		}
		f.failures = append(f.failures, p.To+": "+reason)
	}
	files := map[string][]byte{f.opts.Binary: program, f.script: []byte(script)}
	if pending {
		p := update.Pending{From: "v0.1.0", To: "v0.2.0", Binary: f.opts.Binary, Backup: f.opts.Binary + ".old-0.1.0"}
		files[p.Backup] = program
		files[filepath.Join(dir, "update-pending.json")], _ = json.Marshal(p)
	}
	for path, data := range files {
		if err := os.WriteFile(path, data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv(scriptEnv, f.script)
	return f
}

func TestRunExitCodes(t *testing.T) {
	cases := []struct {
		name, script string
		pending      bool
		want         int
		rollbacks    int
	}{
		{"clean exit", "0", true, 0, 0},
		{"next update", "75 75 0", false, 0, 0},
		{"failure of a proven version", "3", false, 3, 0},
		{"early failure goes back", "2 0", true, 0, 1},
		{"another run holds the lock", "76", true, 1, 0},
		{"invalid settings", "77", true, 1, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, tc.script, tc.pending)
			if got := Run(f.opts); got != tc.want || len(f.failures) != tc.rollbacks {
				t.Fatalf("exit %d, rollbacks %v", got, f.failures)
			}
			if left, _ := os.ReadFile(f.script); len(left) != 0 {
				t.Fatalf("not every start happened: %q left", left)
			}
		})
	}
}

func TestRejectingValidSettingsGoesBack(t *testing.T) {
	f := newFixture(t, "77 0", true)
	f.opts.SettingsValid = func() bool { return true }
	if got := Run(f.opts); got != 0 || len(f.failures) != 1 {
		t.Fatalf("exit %d, rollbacks %v", got, f.failures)
	}
	// A proven version is not undone, and its code stays internal.
	f = newFixture(t, "77", false)
	f.opts.SettingsValid = func() bool { return true }
	if got := Run(f.opts); got != 1 || len(f.failures) != 0 {
		t.Fatalf("exit %d, rollbacks %v", got, f.failures)
	}
}

func TestLateFailureIsNotBlamedOnUpdate(t *testing.T) {
	orig := healthWindow
	t.Cleanup(func() { healthWindow = orig })
	healthWindow = time.Nanosecond
	f := newFixture(t, "2", true)
	if got := Run(f.opts); got != 2 || len(f.failures) != 0 {
		t.Fatalf("exit %d, rollbacks %v", got, f.failures)
	}
	if _, ok := update.LoadPending(f.opts.StateDir); !ok {
		t.Fatal("the way back must stay until the version was healthy")
	}
}

func TestProgramThatCannotStartGoesBack(t *testing.T) {
	f := newFixture(t, "0", true)
	if err := os.WriteFile(f.opts.Binary, []byte("not a program"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Run(f.opts); got != 0 || len(f.failures) != 1 {
		t.Fatalf("exit %d, rollbacks %v", got, f.failures)
	}
}

func TestPublicCode(t *testing.T) {
	for code, want := range map[int]int{0: 0, 1: 1, 2: 2, ExitHandoff: 0, ExitAlreadyRunning: 1, ExitConfig: 1} {
		if got := PublicCode(code); got != want {
			t.Errorf("PublicCode(%d) = %d, want %d", code, got, want)
		}
	}
}
