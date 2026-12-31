package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/supervisor"
	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

func cmdRun(args []string, stdout, stderr io.Writer) int {
	return runForeground(args, stdout, stderr, false)
}

// cmdRunReask is the double-click variant of run: when the portal rejects the
// credentials it asks for them again in the same window.
func cmdRunReask(args []string, stdout, stderr io.Writer) int {
	return runForeground(args, stdout, stderr, true)
}

func runForeground(args []string, stdout, stderr io.Writer, reask bool) int {
	started := time.Now()
	fs := newFlagSet("run", stderr)
	configPath := addConfigFlag(fs)
	logLevel := fs.String("log-level", "", "log seviyesi (debug, info, warn, error)")
	replace := fs.Bool("replace", false, "çalışan mevcut oturumu zarifçe durdurup yerine geç")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}
	// A typing error must not count as a failed start of a new version.
	if err := applyLogLevel(&config.Config{}, *logLevel); err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	body := func() int { return runLocked(*configPath, *logLevel, *replace, reask, started, stdout, stderr) }
	if reask {
		return body() // the double-click flow is guarded as a whole
	}
	return guardUpdate(*configPath, body, stdout, stderr)
}

// runLocked prepares and runs the daemon while holding run.lock. It returns the
// exit codes of guardUpdate.
func runLocked(configPath, logLevel string, replace, reask bool, started time.Time, stdout, stderr io.Writer) int {
	env, code := prepare(prepareOpts{
		configPath: configPath,
		logLevel:   logLevel,
		component:  "run",
		allowSetup: true,
		stdout:     stdout,
		stderr:     stderr,
	})
	if code != exitOK {
		return code
	}
	defer func() { _ = env.close() }()

	var lock *plugin.Lock
	var meta plugin.InstanceMeta
	var lockErr error
	if replace && !supervisor.Supervised() {
		lock, meta, lockErr = plugin.AcquireLockWithReplace(context.Background(), env.cfg.Paths.StateDir, 15*time.Second)
	} else {
		wait := 250 * time.Millisecond
		if supervisor.Supervised() {
			// The previous version has just released the lock. If another
			// run took it meanwhile, that one was started later: leave it.
			wait = 5 * time.Second
		}
		lock, lockErr = plugin.AcquireLockWait(context.Background(), env.cfg.Paths.StateDir, wait)
		if lockErr == nil {
			meta = plugin.NewInstanceMeta()
			if err := plugin.WriteMeta(env.cfg.Paths.StateDir, meta); err != nil {
				env.log.Warn("instance metadata could not be written", "phase", "run_started", "error_code", "state_write", "reason", "io_error")
			}
		}
	}
	if lockErr != nil {
		reportLockError(stderr, lockErr, plugin.LockPath(env.cfg.Paths.StateDir))
		if errors.Is(lockErr, plugin.ErrReplaceTimeout) || errors.Is(lockErr, plugin.ErrUnverifiedInstance) ||
			errors.As(lockErr, new(*plugin.AlreadyRunningError)) {
			return supervisor.ExitAlreadyRunning
		}
		return exitError
	}
	plugin.EndRestart(env.cfg.Paths.StateDir)
	update.CleanLeftovers(env.cfg.Paths.StateDir)
	defer func() {
		plugin.RemoveMetaIfMatch(env.cfg.Paths.StateDir, meta.InstanceID)
		_ = lock.Release()
	}()

	return runDaemon(env, stdout, stderr, configPath, started, reask, meta.InstanceID)
}

func reportLockError(stderr io.Writer, err error, lockPath string) {
	var busy *plugin.AlreadyRunningError
	if errors.As(err, &busy) {
		fmt.Fprintf(stderr, "%s. Durum için: gsbwifi-alive status (yerine geçmek için: gsbwifi-alive run --replace)\n", busy.Error())
		fmt.Fprintf(stderr, "Çalışan bir gsbwifi-alive penceresi yoksa kilit kendiliğinden bırakılmıştır; sorun sürerse silin: %s\n", lockPath)
		return
	}
	fmt.Fprintln(stderr, err)
}
