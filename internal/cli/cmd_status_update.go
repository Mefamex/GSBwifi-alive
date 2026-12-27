package cli

import (
	"log/slog"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// clearDisconnectedStatus updates the state file only when no daemon owns it.
func clearDisconnectedStatus(cfg *config.Config, logger *slog.Logger) {
	status, err := plugin.ReadStatus(cfg.Paths.StateDir)
	if err != nil || status.EffectiveRunning() && !plugin.LockFree(cfg.Paths.StateDir) {
		return
	}
	status.Running = false
	status.State = plugin.StateDisconnected
	status.Details.InternetOnline = false
	status.LastCheckAt = time.Now().Format(time.RFC3339)
	if err := plugin.WriteStatus(cfg.Paths.StateDir, status); err != nil {
		logger.Warn("status file could not be updated",
			"phase", "status_write",
			"error_code", "status_write",
			"reason", "io_error",
		)
	}
}

// announceLogin makes `status` report login_in_progress while this process logs
// in, without writing the state file, which may belong to a running `run`. A
// failure is only logged: the login matters more than its announcement.
func announceLogin(cfg *config.Config, logger *slog.Logger) (end func()) {
	end, err := plugin.BeginLogin(cfg.Paths.StateDir)
	if err != nil && logger != nil {
		logger.Warn("login could not be announced",
			"phase", "status_write",
			"error_code", "status_write",
			"reason", "io_error",
		)
	}
	return end
}

// showActiveLogin puts a login announced by another process over the saved
// status, with the same values `run` saves for its own login.
func showActiveLogin(status *plugin.Status) {
	status.State = plugin.StateLoginInProgress
	status.LastError = ""
	status.Details.InternetOnline = false
	status.Details.Stale = false
}
