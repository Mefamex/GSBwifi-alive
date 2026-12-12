package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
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

	env, code := prepare(prepareOpts{
		configPath: *configPath,
		logLevel:   *logLevel,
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
	if *replace {
		lock, meta, lockErr = plugin.AcquireLockWithReplace(context.Background(), env.cfg.Paths.StateDir, 15*time.Second)
	} else {
		lock, lockErr = plugin.AcquireLock(env.cfg.Paths.StateDir)
		if lockErr == nil {
			meta = plugin.NewInstanceMeta()
			_ = plugin.WriteMeta(env.cfg.Paths.StateDir, meta)
		}
	}
	if lockErr != nil {
		reportLockError(stderr, lockErr, plugin.LockPath(env.cfg.Paths.StateDir))
		return exitError
	}
	defer func() {
		plugin.RemoveMetaIfMatch(env.cfg.Paths.StateDir, meta.InstanceID)
		_ = lock.Release()
	}()

	return runDaemon(env, stdout, stderr, *configPath, started, reask, meta.InstanceID)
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
