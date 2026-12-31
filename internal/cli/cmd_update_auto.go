package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/supervisor"
	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

// Schedule of the background check; testhooks.go shortens it.
var (
	updateFirstLook = 2 * time.Minute  // after the start of run
	updateRetry     = time.Minute      // while there is no healthy connection
	updateLook      = 10 * time.Minute // reads a local file; GitHub is asked once a day
)

// autoUpdates reports whether `run` may install a release without being asked.
func autoUpdates(cfg *config.Config) bool {
	return cfg.UpdateCheck && cfg.AutoUpdate && update.CanAutoUpdate()
}

func installTime(at time.Time) string { return at.Local().Format("2006-01-02 15:04") }

// validConfig loads the settings as `run` would at its next start.
func validConfig(configPath string) (*config.Config, error) {
	cfg, err := config.Load(config.LoadOptions{ConfigFile: configPath})
	if err != nil {
		return nil, err
	}
	return cfg, cfg.Validate()
}

// watchUpdates looks for a new release once a day while the connection is
// healthy. It returns true when a newer version was installed and run must
// restart into it. Where automatic updates are off it prints one notice per
// release. The settings are read again each time, so a change counts at once;
// while they are invalid nothing is checked, installed or restarted.
func watchUpdates(ctx context.Context, env *runtimeEnv, configPath string, stdout io.Writer, isHealthy func() bool) bool {
	if version == "" || version == "dev" {
		return false
	}
	stateDir := env.cfg.Paths.StateDir
	wanted := func() bool {
		cfg, err := validConfig(configPath)
		return err == nil && autoUpdates(cfg)
	}
	announced, notified := "", ""
	for wait := updateFirstLook; sleepContext(ctx, wait); wait = updateLook {
		for !isHealthy() {
			if !sleepContext(ctx, updateRetry) {
				return false
			}
		}
		cfg, err := validConfig(configPath)
		if err != nil || !cfg.UpdateCheck {
			continue
		}
		if !autoUpdates(cfg) {
			res := update.Check(ctx, update.Options{Current: version, CacheDir: stateDir})
			if res.UpdateAvailable && notified != res.Latest {
				notified = res.Latest
				env.log.Info("update available", "phase", "update_check", "latest", res.Latest, "url", res.URL)
				fmt.Fprintf(stdout, "Yeni sürüm var: %s (kurulu: %s) - %s (kurmak için: gsbwifi-alive update --apply)\n", res.Latest, version, res.URL)
			}
			continue
		}
		if !update.AutoDue(stateDir, time.Now()) {
			continue
		}
		res, err := update.Auto(ctx, update.ApplyOptions{
			Current: version, StateDir: stateDir, Wanted: wanted, CheckSettings: true, ConfigFile: configPath,
		})
		switch {
		case err != nil:
			logUpdateError(env.log, res.Latest, err)
		case res.Installed:
			env.log.Info("update installed", "phase", "update_apply", "from", version, "latest", res.Latest)
			if !waitForRestart(ctx, configPath, isHealthy) {
				continue
			}
			fmt.Fprintf(stdout, "Güncelleniyor: %s -> %s. Program bu pencerede yeniden başlıyor.\n", version, res.Latest)
			return true
		case res.Latest != "":
			if res.Changed {
				env.log.Warn("release files changed; waiting period starts again", "phase", "update_check", "latest", res.Latest)
			}
			if announced != res.Latest || res.Changed {
				announced = res.Latest
				env.log.Info("update waiting", "phase", "update_check", "latest", res.Latest, "install_at", res.InstallAt)
				fmt.Fprintf(stdout, "Yeni sürüm var: %s (kurulu: %s). %s sonrasında kendiliğinden kurulacak; şimdi kurmak için: gsbwifi-alive update --apply\n",
					res.Latest, version, installTime(res.InstallAt))
			}
		}
	}
	return false
}

// waitForRestart waits for a moment in which the next version can start: a
// healthy connection and valid settings. It returns false when the user
// switched automatic updates off or ctx ended.
func waitForRestart(ctx context.Context, configPath string, isHealthy func() bool) bool {
	for {
		if cfg, err := validConfig(configPath); err == nil {
			if !autoUpdates(cfg) {
				return false
			}
			if isHealthy() {
				return true
			}
		}
		if !sleepContext(ctx, time.Second) {
			return false
		}
	}
}

// logUpdateError keeps network trouble out of the window; a release that fails
// a check is shown.
func logUpdateError(log *slog.Logger, latest string, err error) {
	level, code := slog.LevelInfo, "update_failed"
	if errors.Is(err, update.ErrRejected) {
		level, code = slog.LevelWarn, "update_rejected"
	}
	log.Log(context.Background(), level, "update not installed",
		"phase", "update_apply", "error_code", code, "latest", latest, "reason", update.SafeReason(err))
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// confirmUpdate drops the way back once a new version has proven itself.
func confirmUpdate(ctx context.Context, env *runtimeEnv, stdout io.Writer, isHealthy func() bool) {
	if update.ConfirmWhenHealthy(ctx, env.cfg.Paths.StateDir, version, isHealthy) {
		env.log.Info("update confirmed", "phase", "update_apply", "latest", version)
		fmt.Fprintf(stdout, "Güncelleme tamamlandı: %s\n", version)
	}
}

// guardUpdate wraps everything `run` does. A new version that keeps failing is
// undone at its start, and when body asks for a restart into a newer version,
// this process becomes the supervisor. It turns the internal exit codes of
// body into public ones. An error exit with invalid settings is the user's to
// fix and never counts against a new version.
func guardUpdate(configPath string, run func() int, stdout, stderr io.Writer) int {
	body := func() int {
		code := run()
		if code == exitError {
			if _, err := validConfig(configPath); err != nil {
				return supervisor.ExitConfig
			}
		}
		return code
	}
	if supervisor.Supervised() {
		return body() // the supervisor counts and translates
	}
	paths, pathErr := resolvePaths(configPath)
	if pathErr == nil {
		p, undone, err := update.RecordStart(paths.StateDir, version)
		if undone || err != nil {
			reportFailedUpdate(paths.LogDir, p, "art arda erken kapandı", err, stderr)
		}
		if undone {
			fmt.Fprintln(stderr, "Programı yeniden başlatın.")
			return exitError
		}
	}
	code := body()
	switch code {
	case supervisor.ExitHandoff:
		return superviseUpdate(configPath, paths, stderr)
	case exitOK, supervisor.ExitAlreadyRunning, supervisor.ExitConfig:
		if pathErr == nil {
			update.ForgetStart(paths.StateDir, version)
		}
	}
	return supervisor.PublicCode(code)
}

func superviseUpdate(configPath string, paths config.Paths, stderr io.Writer) int {
	exe, err := update.ExecutablePath("")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	return supervisor.Run(supervisor.Options{
		Binary:   exe,
		Args:     startArgs,
		StateDir: paths.StateDir,
		Signals:  shutdownSignals(),
		SettingsValid: func() bool {
			_, err := validConfig(configPath)
			return err == nil
		},
		OnFailure: func(p update.Pending, reason string, restoreErr error) {
			reportFailedUpdate(paths.LogDir, p, reason, restoreErr, stderr)
		},
	})
}

// reportFailedUpdate tells the user and the log file about an undone update.
func reportFailedUpdate(logDir string, p update.Pending, reason string, restoreErr error, stderr io.Writer) {
	if restoreErr != nil {
		fmt.Fprintf(stderr, "%s çalışmadı (%s) ve geri alınamadı: %v\nElle düzeltmek için %s dosyasını %s olarak adlandırın.\n",
			p.To, reason, restoreErr, p.Backup, p.Binary)
	} else {
		fmt.Fprintf(stderr, "%s çalışmadı (%s); %s sürümüne dönüldü. Bu sürüm bir daha kurulmayacak.\n", p.To, reason, p.From)
	}
	logger, closeLog, err := logx.Setup(logx.SetupOptions{
		Dir: logDir, Version: version, Component: "run", Level: slog.LevelInfo, Stderr: io.Discard,
	})
	if err != nil {
		return
	}
	logger.Warn("update rolled back", "phase", "update_apply", "error_code", "update_rolled_back",
		"failed", p.To, "restored", p.From, "ok", restoreErr == nil, "reason", safeRollbackReason(reason))
	_ = closeLog()
}

func safeRollbackReason(reason string) string {
	switch reason {
	case "başlatılamadı":
		return "exec_failed"
	case "geçerli ayarları kabul etmedi":
		return "config_rejected"
	case "art arda erken kapandı":
		return "repeated_early_exit"
	default:
		return "early_exit"
	}
}
