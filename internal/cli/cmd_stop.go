package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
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
	// LockHeld reads an unreadable lock file as free; do not report that as
	// "nothing running".
	if f, err := os.OpenFile(plugin.LockPath(paths.StateDir), os.O_RDWR, 0); err == nil {
		_ = f.Close()
	} else if !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(stderr, "kilit dosyası okunamadı: %v\n", err)
		return exitError
	}
	stopped := false
	deadline := time.Now().Add(stopTimeout)
	for {
		if _, held := plugin.LockHeld(paths.StateDir); held {
			if code := stopHolder(paths.StateDir, stderr); code != exitOK {
				return code
			}
			stopped = true
		}
		// An update restart frees the lock for a moment before the next
		// version takes it; wait for that one and stop it too.
		if !plugin.Restarting(paths.StateDir) || !time.Now().Before(deadline) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !stopped {
		fmt.Fprintln(stdout, "gsbwifi-alive çalışmıyor")
		return exitNotRunning
	}
	fmt.Fprintln(stdout, "gsbwifi-alive durduruldu")
	return exitOK
}

func stopHolder(stateDir string, stderr io.Writer) int {
	// Taking over the lock is how `run --replace` stops the holder; `stop`
	// releases it again at once.
	lock, meta, err := plugin.AcquireLockWithReplace(context.Background(), stateDir, stopTimeout)
	switch {
	case errors.Is(err, plugin.ErrReplaceTimeout), errors.Is(err, plugin.ErrUnverifiedInstance):
		fmt.Fprintln(stderr, "çalışan gsbwifi-alive durdurulamadı ve çalışıyor olabilir; kendi penceresinde Ctrl+C ile durdurun")
		return exitError
	case err != nil:
		fmt.Fprintln(stderr, err)
		return exitError
	}
	plugin.RemoveMetaIfMatch(stateDir, meta.InstanceID)
	_ = lock.Release()
	return exitOK
}
