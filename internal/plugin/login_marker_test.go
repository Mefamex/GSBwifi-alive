package plugin

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func writeLoginMarker(t *testing.T, dir string, pid int, startedAt time.Time) string {
	t.Helper()
	data, err := json.Marshal(loginMarker{PID: pid, StartedAt: startedAt})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, loginMarkerPrefix+strconv.Itoa(pid)+loginMarkerSuffix)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// deadPID returns the PID of a process that has already exited.
func deadPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	return cmd.Process.Pid
}

func TestLoginMarkerLifecycle(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if LoginActive(dir, time.Now()) {
		t.Fatal("a missing state directory has no login")
	}
	end, err := BeginLogin(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !LoginActive(dir, time.Now()) {
		t.Fatal("an announced login must be active")
	}
	end()
	if LoginActive(dir, time.Now()) || len(loginMarkerPaths(dir)) != 0 {
		t.Fatal("a finished login must leave nothing behind")
	}
}

func TestLoginMarkerExpires(t *testing.T) {
	now := time.Now()
	for name, tc := range map[string]struct {
		pid       int
		startedAt time.Time
		want      bool
	}{
		"live process":                  {os.Getpid(), now, true},
		"killed process":                {deadPID(t), now, false},
		"reused pid, old marker":        {os.Getpid(), now.Add(-loginMarkerMaxAge), false},
		"clock set back, future marker": {os.Getpid(), now.Add(loginMarkerMaxAge), false},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeLoginMarker(t, dir, tc.pid, tc.startedAt)
			if got := LoginActive(dir, now); got != tc.want {
				t.Fatalf("LoginActive = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestLoginMarkersOfOtherProcesses(t *testing.T) {
	dir := t.TempDir()
	other := writeLoginMarker(t, dir, os.Getppid(), time.Now())
	dead := writeLoginMarker(t, dir, deadPID(t), time.Now())
	corrupt := filepath.Join(dir, loginMarkerPrefix+"x"+loginMarkerSuffix)
	if err := os.WriteFile(corrupt, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}

	end, err := BeginLogin(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{dead, corrupt} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("leftover %s must be removed, err=%v", filepath.Base(path), err)
		}
	}
	end()
	if _, err := os.Stat(other); err != nil {
		t.Fatalf("the marker of another login must survive: %v", err)
	}
	if !LoginActive(dir, time.Now()) {
		t.Fatal("the other login is still in progress")
	}
}

func TestLoginMarkerRemovalRetries(t *testing.T) {
	busy := errors.New("file is open in another process")
	for name, tc := range map[string]struct {
		failures int
		err      error
		want     int
	}{
		"free":         {0, nil, 1},
		"briefly open": {2, busy, 3},
		"stays open":   {100, busy, loginMarkerRemoveAttempts},
		"already gone": {100, os.ErrNotExist, 1},
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			removeLoginMarker("marker", func(string) error {
				calls++
				if calls <= tc.failures {
					return tc.err
				}
				return nil
			})
			if calls != tc.want {
				t.Fatalf("remove calls = %d, want %d", calls, tc.want)
			}
		})
	}
}
