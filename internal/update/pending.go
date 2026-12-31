package update

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

const (
	pendingName   = "update-pending.json"
	blacklistName = "failed-updates.json"
	applyLockName = "update.lock"
	applyLockWait = 3 * time.Second
	// maxStarts is how often a new version may start without staying up for
	// the health window before it is undone without a supervisor.
	maxStarts = 2
)

// healthPoll is how often a version waiting for a connection looks again; a
// variable for the tests.
var healthPoll = time.Second

// ErrBusy means another process is installing an update.
var ErrBusy = errors.New("başka bir güncelleme sürüyor")

// ErrSuperseded means another update replaced the one to undo.
var ErrSuperseded = errors.New("bu arada başka bir sürüm kuruldu")

// Pending describes an installed update that has not proven itself yet. It is
// written before the program file changes, so an interrupted update can always
// be undone.
type Pending struct {
	From   string `json:"from_version"`
	To     string `json:"to_version"`
	Binary string `json:"binary"`
	Backup string `json:"backup"`
	Starts int    `json:"starts"`
}

type failedUpdate struct {
	Version  string    `json:"version"`
	FailedAt time.Time `json:"failed_at"`
	Reason   string    `json:"reason"`
}

// LoadPending returns the update that still has to prove itself.
func LoadPending(stateDir string) (Pending, bool) {
	var p Pending
	ok := readState(stateDir, pendingName, &p)
	return p, ok && p.To != "" && p.Binary != "" && p.Backup != "" && validBackupPath(p.Binary, p.Backup)
}

func removePending(stateDir string) { _ = os.Remove(filepath.Join(stateDir, pendingName)) }

// RecordStart counts a start of a new version that no supervisor watches (for
// example after a reboot), before anything else can fail. When the version
// already failed maxStarts times it is undone; undone reports that, and the
// caller must exit. err means it had to be undone and could not. While another
// process installs an update the record belongs to that one and stays as it is.
func RecordStart(stateDir, current string) (p Pending, undone bool, err error) {
	if _, ok := LoadPending(stateDir); !ok {
		return Pending{}, false, nil
	}
	lock, err := lockApply(context.Background(), stateDir, time.Second)
	if err != nil {
		return Pending{}, false, nil
	}
	defer func() { _ = lock.Release() }()
	p, ok := LoadPending(stateDir)
	switch {
	case !ok:
		return p, false, nil
	case p.From == current:
		// The swap never happened, or the user put the old file back. But this
		// process may also have started just before the swap: then the record
		// is the only way back.
		if !p.swapped() {
			removePending(stateDir)
		}
		return p, false, nil
	case p.To != current:
		return p, false, nil
	case p.Starts >= maxStarts:
		err = rollbackLocked(stateDir, p, fmt.Sprintf("%d kez açılıp %s dolmadan kapandı", p.Starts, healthWindow))
		return p, err == nil, err
	}
	p.Starts++
	_ = writeState(stateDir, pendingName, p)
	return p, false, nil
}

// swapped reports whether the program file differs from its backup.
func (p Pending) swapped() bool {
	backup, err := os.ReadFile(p.Backup)
	if err != nil {
		return !errors.Is(err, os.ErrNotExist)
	}
	program, err := os.ReadFile(p.Binary)
	return err != nil || !bytes.Equal(program, backup)
}

// ForgetStart takes back one RecordStart after an exit that says nothing
// against the version, such as closing the program early.
func ForgetStart(stateDir, current string) {
	changeStarts(stateDir, current, func(n int) int { return max(n-1, 0) })
}

func changeStarts(stateDir, current string, change func(int) int) {
	if p, ok := LoadPending(stateDir); !ok || p.To != current {
		return
	}
	lock, err := lockApply(context.Background(), stateDir, applyLockWait)
	if err != nil {
		return
	}
	defer func() { _ = lock.Release() }()
	if p, ok := LoadPending(stateDir); ok && p.To == current && change(p.Starts) != p.Starts {
		p.Starts = change(p.Starts)
		_ = writeState(stateDir, pendingName, p)
	}
}

// HealthWindow is how long a new version must stay up; an error after it is
// not blamed on the update.
func HealthWindow() time.Duration { return healthWindow }

// ConfirmWhenHealthy blocks until this version has been up for the health
// window and isHealthy reports a working connection, then drops the way back.
// Without a connection the way back stays, but the start no longer counts as a
// failed one. It returns false when there was nothing to confirm or ctx ended
// first.
func ConfirmWhenHealthy(ctx context.Context, stateDir, current string, isHealthy func() bool) bool {
	if p, ok := LoadPending(stateDir); !ok || p.To != current {
		return false
	}
	if !waitContext(ctx, healthWindow) {
		return false
	}
	changeStarts(stateDir, current, func(int) int { return 0 })
	for !isHealthy() {
		if !waitContext(ctx, healthPoll) {
			return false
		}
	}
	lock, err := lockApply(ctx, stateDir, applyTimeout)
	if err != nil {
		return false
	}
	defer func() { _ = lock.Release() }()
	// Read again: `update --apply` may have installed the next version.
	p, ok := LoadPending(stateDir)
	if !ok || p.To != current {
		return false
	}
	removePending(stateDir)
	removeLeftovers(p.Binary)
	return true
}

func waitContext(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

// Rollback restores the previous program and blacklists the failed version. It
// waits for a running installation; when that one replaced p, nothing is
// restored and the error is ErrSuperseded. After any error the update stays
// pending and nothing is lost.
func Rollback(ctx context.Context, stateDir string, p Pending, reason string) error {
	lock, err := lockApply(ctx, stateDir, applyTimeout)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Release() }()
	if now, ok := LoadPending(stateDir); !ok || now.To != p.To || now.From != p.From {
		return ErrSuperseded
	}
	return rollbackLocked(stateDir, p, reason)
}

// rollbackLocked needs the apply lock. The record goes last, so an interruption
// never leaves a changed program without it. A blacklist that cannot be written
// does not undo the restore.
func rollbackLocked(stateDir string, p Pending, reason string) error {
	if err := restore(p); err != nil {
		return err
	}
	var list []failedUpdate
	readState(stateDir, blacklistName, &list)
	list = append(list, failedUpdate{Version: p.To, FailedAt: time.Now().UTC(), Reason: reason})
	_ = writeState(stateDir, blacklistName, list)
	removePending(stateDir)
	return nil
}

func isBlacklisted(stateDir, tag string) bool {
	var list []failedUpdate
	readState(stateDir, blacklistName, &list)
	for _, f := range list {
		if f.Version == tag {
			return true
		}
	}
	return false
}

func lockApply(ctx context.Context, stateDir string, wait time.Duration) (*plugin.Lock, error) {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, err
	}
	lock, err := plugin.AcquireFile(ctx, filepath.Join(stateDir, applyLockName), wait)
	var busy *plugin.AlreadyRunningError
	if errors.As(err, &busy) {
		return nil, ErrBusy
	}
	return lock, err
}

func writeState(stateDir, name string, v any) error {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(filepath.Join(stateDir, name), data, 0o600)
}
