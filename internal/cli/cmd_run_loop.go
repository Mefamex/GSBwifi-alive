package cli

import (
	"context"
	"fmt"
	"io"
	"os/signal"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/daemon"
	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/netinfo"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/supervisor"
)

// runDaemon builds the keep-alive daemon and blocks until the context ends.
func runDaemon(env *runtimeEnv, stdout, stderr io.Writer, configPath string, started time.Time, reask bool, instanceID string) int {
	env.log.Info("run command starting",
		"phase", "run_started",
		"check_interval_seconds", int(env.cfg.CheckInterval/time.Second),
		"check_interval_ms", env.cfg.CheckInterval.Milliseconds(),
		"target_ssid_filter", env.cfg.TargetSSID != "",
		"target_ssid", logx.SafeSSID(env.cfg.TargetSSID),
		"log_level", env.cfg.LogLevel,
	)
	safeOut := &syncWriter{w: stdout}
	onCycle, onLoginStart := newRunProgress(safeOut)
	var healthy atomic.Bool
	wrappedCycle := onCycle
	onCycle = func(st plugin.Status) {
		healthy.Store(st.State == plugin.StateConnected && st.Details.InternetOnline)
		if wrappedCycle != nil {
			wrappedCycle(st)
		}
	}
	loginStarts := onLoginStart
	onLoginStart = func() {
		healthy.Store(false) // no update restart in the middle of a login
		if loginStarts != nil {
			loginStarts()
		}
	}
	var ctx context.Context
	if reask && stdinIsTerminal() && stdoutIsTerminal() {
		onCycle = withCredentialReask(onCycle, func() bool {
			// ctx is set below, before the first cycle runs.
			return askUntilDone(ctx, func() bool { return reaskCredentials(safeOut, stderr) })
		}, safeOut)
	}
	runner, err := daemon.New(daemon.Options{
		Config:  env.cfg,
		Portal:  env.portal,
		SSID:    netinfo.Provider{},
		Logger:  env.log,
		Version: version,
		Reload: func() (*config.Config, error) {
			return config.Load(config.LoadOptions{ConfigFile: configPath})
		},
		OnCycle:      onCycle,
		OnLoginStart: onLoginStart,
	})
	if err != nil {
		env.log.Error("daemon could not be created",
			"phase", "daemon_init",
			"error_code", "config_error",
			"reason", "daemon_init",
			"duration_ms", time.Since(started).Milliseconds(),
		)
		fmt.Fprintf(stderr, "daemon oluşturulamadı: %v\n", err)
		return exitError
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), shutdownSignals()...)
	defer stop()
	var cancelDaemon context.CancelFunc
	ctx, cancelDaemon = context.WithCancel(sigCtx)
	var stopRequested atomic.Bool
	watchDone := make(chan struct{})
	if instanceID != "" {
		go func() {
			defer close(watchDone)
			plugin.WatchStop(ctx, env.cfg.Paths.StateDir, instanceID, 200*time.Millisecond, func() {
				stopRequested.Store(true)
				env.log.Info("stop request received; shutting down gracefully", "phase", "replace_stop")
				cancelDaemon()
			})
		}()
	} else {
		close(watchDone)
	}
	defer func() {
		cancelDaemon()
		<-watchDone
	}()
	supervisor.WatchParent(cancelDaemon)
	var handoff atomic.Bool
	var updates sync.WaitGroup
	updates.Go(func() { confirmUpdate(ctx, env, safeOut, healthy.Load) })
	updates.Go(func() {
		if watchUpdates(ctx, env, configPath, safeOut, healthy.Load) {
			handoff.Store(true)
			cancelDaemon()
		}
	})
	defer func() {
		cancelDaemon()
		updates.Wait()
	}()
	if err := runner.Run(ctx); err != nil {
		env.log.Error("daemon stopped with error",
			"phase", "run_error",
			"error_code", "daemon_run_error",
			"reason", "daemon_run_error",
			"duration_ms", time.Since(started).Milliseconds(),
		)
		return exitError
	}
	env.log.Info("run command returned",
		"phase", "run_returned",
		"duration_ms", time.Since(started).Milliseconds(),
		"reason", "shutdown",
	)
	if shouldHandoff(handoff.Load(), sigCtx.Err() != nil, stopRequested.Load()) {
		plugin.BeginRestart(env.cfg.Paths.StateDir)
		return supervisor.ExitHandoff
	}
	return exitOK
}

func shouldHandoff(handoff, sigCanceled, stopRequested bool) bool {
	return handoff && !sigCanceled && !stopRequested
}

// onceRun executes a single cycle and prints the result.
func onceRun(env *runtimeEnv, configPath string, asJSON bool, stdout, stderr io.Writer, started time.Time) int {
	skipStateWrite := false
	if pid, held := plugin.LockHeld(env.cfg.Paths.StateDir); held {
		skipStateWrite = true
		fmt.Fprintf(stderr, "uyarı: gsbwifi-alive zaten çalışıyor (pid %d); durum dosyası korunacak\n", pid)
	}
	endLogin := func() {}
	defer func() { endLogin() }()
	runner, err := daemon.New(daemon.Options{
		Config:  env.cfg,
		Portal:  env.portal,
		SSID:    netinfo.Provider{},
		Logger:  env.log,
		Version: version,
		Reload: func() (*config.Config, error) {
			return config.Load(config.LoadOptions{ConfigFile: configPath})
		},
		SkipStateWrite: skipStateWrite,
		// Also without a live run: one may start during this login.
		OnLoginStart: func() { endLogin = announceLogin(env.cfg, env.log) },
	})
	if err != nil {
		env.log.Error("daemon could not be created",
			"phase", "daemon_init",
			"error_code", "config_error",
			"reason", "daemon_init",
			"duration_ms", time.Since(started).Milliseconds(),
		)
		fmt.Fprintf(stderr, "daemon oluşturulamadı: %v\n", err)
		return exitError
	}

	ctx, stop := signal.NotifyContext(context.Background(), shutdownSignals()...)
	defer stop()
	status := runner.Once(ctx)
	endLogin()
	exitCode := statusExitCode(status)
	env.log.Info("once command completed",
		"phase", "cycle_finished",
		"state", status.State,
		"error_code", status.LastError,
		"reason", valueOrDefault(status.LastError, "ok"),
		"internet_online", status.Details.InternetOnline,
		"on_target_network", status.Details.OnTargetNetwork,
		"current_ssid", logx.SafeSSID(status.Details.CurrentSSID),
		"duration_ms", time.Since(started).Milliseconds(),
		"exit_code", exitCode,
	)
	if asJSON {
		if err := writeJSON(stdout, status); err != nil {
			fmt.Fprintln(stderr, err)
			return exitError
		}
	} else {
		printStatus(stdout, status, true)
	}
	return exitCode
}

type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}
