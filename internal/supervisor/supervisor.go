// Package supervisor runs an updated program in the same terminal and puts the
// previous version back when the new one fails early. The old process stays as
// the parent: no service, nothing detached, and never deeper than one level,
// because a supervised program asks for the next restart with ExitHandoff.
package supervisor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

// Exit codes between a supervised `run` and its supervisor; users never see
// them. Old and new versions talk through them: do not change the values.
const (
	ExitHandoff        = 75 // a newer version is installed, start it
	ExitAlreadyRunning = 76 // another run holds the lock; not a failure
	ExitConfig         = 77 // the program finds the user's settings invalid
)

// healthWindow is a variable for the tests.
var healthWindow = update.HealthWindow()

// PublicCode turns an exit code of `run` into the one the user sees.
func PublicCode(code int) int {
	switch code {
	case ExitHandoff: // only left over when the user stopped the restart
		return 0
	case ExitAlreadyRunning, ExitConfig:
		return 1
	}
	return code
}

// envSupervised marks the program started by a supervisor.
const envSupervised = "GSBWIFI_SUPERVISED"

// Supervised reports whether a supervisor started this process.
func Supervised() bool { return os.Getenv(envSupervised) == "1" }

// Options configures Run.
type Options struct {
	Binary   string   // absolute path, the same before and after an update
	Args     []string // arguments the user started the program with
	StateDir string
	Signals  []os.Signal // the ones that stop `run`
	// SettingsValid is the opinion of this older version. When the new one
	// rejects settings that are fine here, the new one is at fault.
	SettingsValid func() bool
	// OnFailure is told about a new version that failed; restoreErr is nil
	// when the previous one is back.
	OnFailure func(p update.Pending, reason string, restoreErr error)
}

// Run starts the program and waits for it. It returns the exit code for the
// user.
func Run(opts Options) int {
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, opts.Signals...)
	defer signal.Stop(signals)
	stopCtx, cancel := signal.NotifyContext(context.Background(), opts.Signals...)
	defer cancel()
	defer plugin.EndRestart(opts.StateDir)

	fastHandoffs := 0
	for {
		select {
		case <-signals: // between two versions
			return 0
		default:
		}
		// Only the version started now can be blamed for its exit: a later
		// `update --apply` may leave another update pending.
		started, unproven := update.LoadPending(opts.StateDir)
		start := time.Now()
		code, stopped, err := runChild(opts, signals)
		switch {
		case err != nil:
		case stopped:
			return PublicCode(max(code, 0)) // -1: ended by the signal itself
		case code == 0:
			return 0
		case code == ExitAlreadyRunning, code == ExitConfig && !opts.SettingsValid():
			return PublicCode(code)
		case code == ExitHandoff:
			if time.Since(start) < healthWindow {
				fastHandoffs++
				if fastHandoffs > 3 {
					break // fall through to rollback/stop instead of looping forever
				}
			} else {
				fastHandoffs = 0
			}
			continue
		}

		pending, still := update.LoadPending(opts.StateDir)
		late := err == nil && time.Since(start) >= healthWindow
		if !unproven || !still || pending.To != started.To || late {
			if err != nil {
				fmt.Fprintf(os.Stderr, "program başlatılamadı: %v\n", err)
			}
			if err != nil || code < 0 {
				return 1
			}
			return PublicCode(code)
		}
		reason := fmt.Sprintf("çıkış kodu %d", code)
		if code == ExitConfig {
			reason = "geçerli ayarları kabul etmedi"
		}
		if err != nil {
			reason = "başlatılamadı"
		}
		plugin.BeginRestart(opts.StateDir)
		restoreErr := update.Rollback(stopCtx, opts.StateDir, pending, reason)
		if errors.Is(restoreErr, update.ErrSuperseded) {
			continue // start the version installed meanwhile
		}
		if stopCtx.Err() != nil && restoreErr != nil {
			return 0
		}
		opts.OnFailure(pending, reason, restoreErr)
		if restoreErr != nil {
			return 1
		}
	}
}

// runChild runs the program once. stopped reports that the user ended it.
func runChild(opts Options, signals <-chan os.Signal) (code int, stopped bool, err error) {
	cmd := exec.Command(opts.Binary, opts.Args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), envSupervised+"=1")
	release, err := startTied(cmd)
	if err != nil {
		return 0, false, err
	}
	defer release()

	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = cmd.Wait() // the exit code below says it all
	}()
	var killTimer *time.Timer
	var killCh <-chan time.Time
	defer func() {
		if killTimer != nil {
			killTimer.Stop()
		}
	}()
	for {
		select {
		case sig := <-signals:
			stopped = true
			forward(cmd, sig)
			if killTimer == nil {
				killTimer = time.NewTimer(10 * time.Second)
				killCh = killTimer.C
			}
		case <-killCh:
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
			killCh = nil
		case <-done:
			select {
			case <-signals: // arrived together with the exit
				stopped = true
			default:
			}
			return cmd.ProcessState.ExitCode(), stopped, nil
		}
	}
}
