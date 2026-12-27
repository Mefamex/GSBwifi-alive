package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// stopTimeout matches the wait of `run --replace`.
var stopTimeout = 15 * time.Second

// cmdStop asks the running `run` to finish. It only resolves paths and never
// loads the configuration: a running program must stay stoppable when the
// configuration is broken.
func cmdStop(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("stop", stderr)
	configPath := addConfigFlag(fs)
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}
	if fs.NArg() > 0 {
		fmt.Fprintln(stderr, "kullanım: gsbwifi-alive stop")
		return exitError
	}
	paths, err := resolvePaths(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	if _, held := plugin.LockHeld(paths.StateDir); !held {
		fmt.Fprintln(stdout, "gsbwifi-alive çalışmıyor")
		return exitNotRunning
	}
	// Taking over the lock is how `run --replace` stops the holder; `stop`
	// releases it again at once.
	lock, meta, err := plugin.AcquireLockWithReplace(context.Background(), paths.StateDir, stopTimeout)
	switch {
	case errors.Is(err, plugin.ErrReplaceTimeout), errors.Is(err, plugin.ErrUnverifiedInstance):
		fmt.Fprintln(stderr, "çalışan gsbwifi-alive durdurulamadı ve çalışıyor olabilir; kendi penceresinde Ctrl+C ile durdurun")
		return exitError
	case err != nil:
		fmt.Fprintln(stderr, err)
		return exitError
	}
	plugin.RemoveMetaIfMatch(paths.StateDir, meta.InstanceID)
	_ = lock.Release()
	fmt.Fprintln(stdout, "gsbwifi-alive durduruldu")
	return exitOK
}
