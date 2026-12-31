package update

import (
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

// ErrBusy means another process is installing an update.
var ErrBusy = errors.New("başka bir güncelleme sürüyor")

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
	return p, ok && p.To != "" && p.Binary != "" && p.Backup != ""
}

func removePending(stateDir string) { _ = os.Remove(filepath.Join(stateDir, pendingName)) }

// RecordStart counts a start of a new version that no supervisor watches (for
// example after a reboot), before anything else can fail. When the version
// already failed maxStarts times it is undone; undone reports that, and the
// caller must exit. err means it had to be undone and could not.
func RecordStart(stateDir, current string) (p Pending, undone bool, err error) {
	p, ok := LoadPending(stateDir)
	if !ok {
		return p, false, nil
	}
	if p.From == current {
		// The swap never happened, or the user put the old file back.
		removePending(stateDir)
		return p, false, nil
	}
	if p.To != current {
		return p, false, nil
	}
	if p.Starts >= maxStarts {
		err = Rollback(stateDir, p, fmt.Sprintf("%d kez açılıp %s dolmadan kapandı", p.Starts, healthWindow))
		return p, err == nil, err
	}
	p.Starts++
	_ = writeState(stateDir, pendingName, p)
	return p, false, nil
}

// ForgetStart takes back one RecordStart after a clean exit, so closing the
// program early never counts against a healthy version.
func ForgetStart(stateDir, current string) {
	if p, ok := LoadPending(stateDir); ok && p.To == current && p.Starts > 0 {
		p.Starts--
		_ = writeState(stateDir, pendingName, p)
	}
}

// ConfirmWhenHealthy blocks until this version has been up for the health
// window, then drops the way back. It returns false when there was nothing to
// confirm or ctx ended first.
func ConfirmWhenHealthy(ctx context.Context, stateDir, current string) bool {
	if p, ok := LoadPending(stateDir); !ok || p.To != current {
		return false
	}
	select {
	case <-ctx.Done():
		return false
	case <-time.After(healthWindow):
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

// Rollback restores the previous program and blacklists the failed version.
// After an error the update stays pending and nothing is lost. A blacklist that
// cannot be written does not undo the restore.
func Rollback(stateDir string, p Pending, reason string) error {
	if err := restore(p); err != nil {
		return err
	}
	removePending(stateDir)
	var list []failedUpdate
	readState(stateDir, blacklistName, &list)
	list = append(list, failedUpdate{Version: p.To, FailedAt: time.Now().UTC(), Reason: reason})
	_ = writeState(stateDir, blacklistName, list)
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
