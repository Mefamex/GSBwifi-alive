package update

import (
	"context"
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
	if err := Rollback(stateDir, p, "test"); err == nil {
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
	if ConfirmWhenHealthy(context.Background(), stateDir, p.From) {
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
	if !ConfirmWhenHealthy(context.Background(), stateDir, p.To) {
		t.Fatal("not confirmed")
	}
	if _, ok := LoadPending(stateDir); ok {
		t.Fatal("still pending")
	}
	for _, suffix := range append(drop, ".old-0.1.5") {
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
