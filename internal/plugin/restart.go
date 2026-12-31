package plugin

import (
	"os"
	"path/filepath"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
)

// restartWindow is how long a restart mark counts; an old one belongs to a
// program that was killed in the middle of an update.
const restartWindow = 15 * time.Second

func restartPath(stateDir string) string {
	return filepath.Join(stateDir, LockFileName+".restart")
}

// BeginRestart marks that run.lock is about to be free for a moment because an
// update restarts the program. `stop` must not read that gap as "stopped".
func BeginRestart(stateDir string) {
	_ = fsutil.WriteFileAtomic(restartPath(stateDir), nil, 0o600)
	now := time.Now()
	_ = os.Chtimes(restartPath(stateDir), now, now)
}

// EndRestart removes the mark: the next version holds the lock, or none will.
func EndRestart(stateDir string) { _ = os.Remove(restartPath(stateDir)) }

// Restarting reports whether an update restart is under way.
func Restarting(stateDir string) bool {
	info, err := os.Stat(restartPath(stateDir))
	return err == nil && time.Since(info.ModTime()).Abs() < restartWindow
}
