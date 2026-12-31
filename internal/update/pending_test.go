package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// installed returns a state folder and program right after an update.
func installed(t *testing.T) (stateDir string, p Pending) {
	t.Helper()
	srv := (&fakeRelease{archive: goodArchive(t)}).serve(t)
	stateDir = t.TempDir()
	if res := Apply(context.Background(), testOptions(srv, writeTarget(t), stateDir)); res.Error != "" {
		t.Fatal(res.Error)
	}
	p, _ = LoadPending(stateDir)
	return stateDir, p
}

func TestRepeatedEarlyExitsUndoTheUpdate(t *testing.T) {
	stateDir, p := installed(t)
	for i := range maxStarts {
		if _, undone, err := RecordStart(stateDir, p.To); undone || err != nil {
			t.Fatalf("start %d: undone=%v err=%v", i+1, undone, err)
		}
	}
	if _, undone, err := RecordStart(stateDir, p.To); !undone || err != nil {
		t.Fatalf("undone=%v err=%v", undone, err)
	}
	if got := readFile(t, p.Binary); got != "old" {
		t.Fatalf("program is %q", got)
	}
	if _, ok := LoadPending(stateDir); ok || !isBlacklisted(stateDir, p.To) {
		t.Fatal("the failed version must be blacklisted and no longer pending")
	}
}

func TestCleanExitsNeverUndoTheUpdate(t *testing.T) {
	stateDir, p := installed(t)
	for range 3 * maxStarts {
		if _, undone, _ := RecordStart(stateDir, p.To); undone {
			t.Fatal("clean exits counted as failures")
		}
		ForgetStart(stateDir, p.To)
	}
}

func TestRecordStartOfOldVersionDropsRecord(t *testing.T) {
	stateDir, p := installed(t)
	if err := os.Rename(p.Backup, p.Binary); err != nil { // the user went back by hand
		t.Fatal(err)
	}
	if _, undone, err := RecordStart(stateDir, p.From); undone || err != nil {
		t.Fatal(undone, err)
	}
	if _, ok := LoadPending(stateDir); ok {
		t.Fatal("record must be gone when the old version runs")
	}
}

func TestRollbackWithoutBackupKeepsRecord(t *testing.T) {
	stateDir, p := installed(t)
	if err := os.Remove(p.Backup); err != nil {
		t.Fatal(err)
	}
	if err := Rollback(context.Background(), stateDir, p, "test"); err == nil {
		t.Fatal("want an error")
	}
	if _, ok := LoadPending(stateDir); !ok || readFile(t, p.Binary) != "new" {
		t.Fatal("a failed rollback must change nothing")
	}
}

func TestConfirmRemovesOnlyOwnLeftovers(t *testing.T) {
	orig := healthWindow
	t.Cleanup(func() { healthWindow = orig })
	healthWindow = 10 * time.Millisecond

	stateDir, p := installed(t)
	if ConfirmWhenHealthy(context.Background(), stateDir, p.From, online) {
		t.Fatal("confirmed for another version")
	}
	drop := []string{".old-0.1.2", ".old.123", ".new-0.2.0.77", ".failed-0.2.0.77"}
	keep := []string{".old", ".old-0.1.2.bak", ".old-mine", ".sig"}
	for _, suffix := range append(append([]string{}, drop...), keep...) {
		if err := os.WriteFile(p.Binary+suffix, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	other := filepath.Join(filepath.Dir(p.Binary), "other.old-0.1.2")
	if err := os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !ConfirmWhenHealthy(context.Background(), stateDir, p.To, online) {
		t.Fatal("not confirmed")
	}
	if _, ok := LoadPending(stateDir); ok {
		t.Fatal("still pending")
	}
	if readFile(t, p.Backup) != "old" {
		t.Fatal("the newest backup must stay until the next update")
	}
	for _, suffix := range drop {
		if _, err := os.Stat(p.Binary + suffix); !os.IsNotExist(err) {
			t.Errorf("%s not removed", suffix)
		}
	}
	for _, path := range []string{other, p.Binary + keep[0], p.Binary + keep[1], p.Binary + keep[2], p.Binary + keep[3], p.Binary} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("removed a file that is not ours: %v", err)
		}
	}
}

func online() bool { return true }

func TestUnhealthyVersionKeepsWayBack(t *testing.T) {
	origWindow, origPoll := healthWindow, healthPoll
	t.Cleanup(func() { healthWindow, healthPoll = origWindow, origPoll })
	healthWindow, healthPoll = 10*time.Millisecond, 10*time.Millisecond

	stateDir, p := installed(t)
	// Offline and killed again and again after the window: neither confirmed
	// nor undone.
	for range 2 * maxStarts {
		if _, undone, err := RecordStart(stateDir, p.To); undone || err != nil {
			t.Fatalf("an offline computer undid the update: %v %v", undone, err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		if ConfirmWhenHealthy(ctx, stateDir, p.To, func() bool { return false }) {
			t.Fatal("confirmed without a healthy connection")
		}
		cancel()
	}
	if _, ok := LoadPending(stateDir); !ok || readFile(t, p.Backup) != "old" {
		t.Fatal("the way back is gone")
	}
	looks := 0
	if !ConfirmWhenHealthy(context.Background(), stateDir, p.To, func() bool { looks++; return looks > 3 }) {
		t.Fatal("not confirmed after the connection came back")
	}
}

func TestStartDuringInstallKeepsRecord(t *testing.T) {
	stateDir, p := installed(t)
	lock, err := lockApply(context.Background(), stateDir, 0)
	if err != nil {
		t.Fatal(err)
	}
	// The installer has written the record but not swapped the files yet.
	if err := os.WriteFile(p.Binary, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, undone, err := RecordStart(stateDir, p.From); undone || err != nil {
		t.Fatal(undone, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := Rollback(ctx, stateDir, p, "test"); err == nil {
		t.Fatal("rollback must wait for the installer")
	}
	if _, ok := LoadPending(stateDir); !ok {
		t.Fatal("a start during the installation deleted the way back")
	}
	_ = lock.Release()

	// An old process that got the lock only after the swap must keep it too.
	if err := os.WriteFile(p.Binary, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RecordStart(stateDir, p.From); err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadPending(stateDir); !ok {
		t.Fatal("a start right after the swap deleted the way back")
	}
}

func TestRollbackOfReplacedUpdate(t *testing.T) {
	stateDir, p := installed(t)
	next := p
	next.From, next.To = p.To, "v0.3.0"
	if err := writeState(stateDir, pendingName, next); err != nil {
		t.Fatal(err)
	}
	if err := Rollback(context.Background(), stateDir, p, "test"); !errors.Is(err, ErrSuperseded) {
		t.Fatalf("want ErrSuperseded, got %v", err)
	}
	if got, _ := LoadPending(stateDir); got.To != next.To || readFile(t, p.Binary) != "new" {
		t.Fatal("the newer update was touched")
	}
}

func TestFailedSwapKeepsPreviousRecord(t *testing.T) {
	stateDir, p := installed(t)
	if err := swap(stateDir, p.Binary, filepath.Join(t.TempDir(), "missing"), p.To, "v0.3.0"); err == nil {
		t.Fatal("want an error")
	}
	if got, ok := LoadPending(stateDir); !ok || got.To != p.To {
		t.Fatalf("record of the installed version lost: %+v", got)
	}
}

func TestApplyBusyWhileAnotherInstalls(t *testing.T) {
	stateDir := t.TempDir()
	lock, err := lockApply(context.Background(), stateDir, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Release() }()
	if _, err := lockApply(context.Background(), stateDir, 0); err != ErrBusy {
		t.Fatalf("want ErrBusy, got %v", err)
	}
}

func TestRunCandidate(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		version, ok string
		valid       bool
	}{{"v0.2.0", "true", true}, {"v0.2.0", "false", false}, {"v0.2.01", "true", false}, {"v0.2", "true", false}} {
		t.Setenv("FAKE_CANDIDATE_VERSION", tc.version)
		t.Setenv("FAKE_CANDIDATE_OK", tc.ok)
		if err := runCandidate(context.Background(), exe, testTag); (err == nil) != tc.valid {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}

func TestManagedPaths(t *testing.T) {
	for path, want := range map[string]bool{
		"/usr/bin/gsbwifi-alive":                 true,
		`C:\Program Files\gsb\gsbwifi-alive.exe`: true,
		`D:\scoop\apps\gsb\gsbwifi-alive`:        true,
		"/srv/tools/gsbwifi-alive":               false,
		"/usr/local/bin/gsbwifi-alive":           false,
		`D:\Downloads\gsb\gsbwifi-alive.exe`:     false,
	} {
		if got := isManagedPath(path); got != want {
			t.Errorf("isManagedPath(%q) = %v", path, got)
		}
	}
}
