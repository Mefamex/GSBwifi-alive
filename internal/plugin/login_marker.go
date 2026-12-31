package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
)

// A process that logs in without owning state.json (`once` next to `run`,
// `check --test-login`) announces it in its own file, login-<pid>.json, and
// `status` merges it on read. One file per process means no writer ever touches
// another writer's data, so the snapshot of a running `run` stays as it is.
const (
	loginMarkerPrefix = "login-"
	loginMarkerSuffix = ".json"
	// loginMarkerMaxAge is above the longest possible login round. It only
	// matters when a killed process left its file and the PID was reused.
	loginMarkerMaxAge = 5 * time.Minute

	loginMarkerRemoveAttempts = 8
	loginMarkerRemoveDelay    = 15 * time.Millisecond
)

type loginMarker struct {
	PID       int       `json:"pid"`
	StartedAt time.Time `json:"started_at"`
}

// BeginLogin announces that this process is logging in to the portal. The
// returned function withdraws the announcement and is never nil. The marker of
// a killed process stops counting once the system has reaped that process.
func BeginLogin(stateDir string) (end func(), err error) {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return func() {}, fmt.Errorf("create state directory: %w", err)
	}
	now := time.Now()
	for _, path := range loginMarkerPaths(stateDir) {
		if !loginMarkerActive(path, now) {
			_ = os.Remove(path) // left by a killed process
		}
	}
	pid := os.Getpid()
	data, err := json.Marshal(loginMarker{PID: pid, StartedAt: now})
	if err != nil {
		return func() {}, fmt.Errorf("encode login marker: %w", err)
	}
	path := filepath.Join(stateDir, loginMarkerPrefix+strconv.Itoa(pid)+loginMarkerSuffix)
	if err := fsutil.WriteFileAtomic(path, data, 0o600); err != nil {
		return func() {}, fmt.Errorf("write login marker: %w", err)
	}
	return func() { removeLoginMarker(path, os.Remove) }, nil
}

// removeLoginMarker retries, because Windows refuses to delete a file that a
// polling `status` has open at that moment.
func removeLoginMarker(path string, remove func(string) error) {
	for attempt := 1; ; attempt++ {
		err := remove(path)
		if err == nil || errors.Is(err, os.ErrNotExist) || attempt == loginMarkerRemoveAttempts {
			return
		}
		time.Sleep(loginMarkerRemoveDelay)
	}
}

// LoginActive reports whether a live process has announced a login.
func LoginActive(stateDir string, now time.Time) bool {
	for _, path := range loginMarkerPaths(stateDir) {
		if loginMarkerActive(path, now) {
			return true
		}
	}
	return false
}

func loginMarkerPaths(stateDir string) []string {
	entries, err := os.ReadDir(stateDir)
	if err != nil {
		return nil
	}
	var paths []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, loginMarkerPrefix) && strings.HasSuffix(name, loginMarkerSuffix) {
			paths = append(paths, filepath.Join(stateDir, name))
		}
	}
	return paths
}

func loginMarkerActive(path string, now time.Time) bool {
	data, err := fsutil.ReadFileBounded(path, 64*1024)
	if err != nil {
		return false
	}
	var marker loginMarker
	if json.Unmarshal(data, &marker) != nil {
		return false
	}
	// Abs: after the clock was set back, a marker must not stay valid for long.
	return now.Sub(marker.StartedAt).Abs() < loginMarkerMaxAge && ProcessAlive(marker.PID)
}
