package daemon

import (
	"os"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func (d *Daemon) persist(status plugin.Status) {
	status.SchemaVersion = plugin.SchemaVersion
	d.mu.Lock()
	d.status = status
	d.mu.Unlock()
	if d.skipStateWrite {
		return
	}
	if d.cfg == nil || d.cfg.Paths.StateDir == "" {
		return
	}
	// A `run` may have started after this `once` did; its state file stays.
	if !d.running && ownedByAnotherRun(d.cfg.Paths.StateDir) {
		return
	}
	if err := plugin.WriteStatus(d.cfg.Paths.StateDir, status); err != nil {
		d.log.Error("write status file failed",
			"phase", "status_write",
			"error_code", "status_write",
			"reason", safeOSReason(err),
			"state_path", plugin.StatusPath(d.cfg.Paths.StateDir),
		)
	}
}

// ownedByAnotherRun reports whether the state file belongs to a live `run` in
// another process. The lock is probed only after the file says so, because the
// probe takes a free lock for a moment and a `run` starting then would fail.
func ownedByAnotherRun(stateDir string) bool {
	saved, err := plugin.ReadStatus(stateDir)
	if err != nil || !saved.EffectiveRunning() || saved.Details.PID == os.Getpid() {
		return false
	}
	_, held := plugin.LockHeld(stateDir)
	return held
}
