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

// watchUpdates looks for a new release once a day while the connection is
// healthy. It returns true when a newer version was installed and run must
// restart into it. Where automatic updates are off it prints one notice.
func watchUpdates(ctx context.Context, env *runtimeEnv, stdout io.Writer, isHealthy func() bool) bool {
	if version == "" || version == "dev" {
		return false
	}
	auto := autoUpdates(env.cfg)
	stateDir := env.cfg.Paths.StateDir
	announced := ""
	for wait := updateFirstLook; sleepContext(ctx, wait); wait = updateLook {
		for !isHealthy() {
			if !sleepContext(ctx, updateRetry) {
				return false
			}
		}
		if !auto {
			res := update.Check(ctx, update.Options{Current: version, CacheDir: stateDir})
			if res.UpdateAvailable {
				env.log.Info("update available", "phase", "update_check", "latest", res.Latest, "url", res.URL)
				fmt.Fprintf(stdout, "Yeni sürüm var: %s (kurulu: %s) - %s (kurmak için: gsbwifi-alive update --apply)\n", res.Latest, version, res.URL)
				return false
			}
			continue
		}
		if !update.AutoDue(stateDir, time.Now()) {
			continue
		}
		res, err := update.Auto(ctx, update.ApplyOptions{Current: version, StateDir: stateDir})
		switch {
		case err != nil:
			logUpdateError(env.log, res.Latest, err)
		case res.Installed:
			env.log.Info("update installed", "phase", "update_apply", "from", version, "latest", res.Latest)
			for !isHealthy() {
				if !sleepContext(ctx, time.Second) {
					return false
				}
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

// logUpdateError keeps network trouble out of the window; a release that fails
// a check is shown.
func logUpdateError(log *slog.Logger, latest string, err error) {
	level, reason := slog.LevelInfo, "update_failed"
	if errors.Is(err, update.ErrSignature) || errors.Is(err, update.ErrRejected) {
		level, reason = slog.LevelWarn, "update_rejected"
	}
	log.Log(context.Background(), level, "update not installed",
		"phase", "update_apply", "error_code", reason, "latest", latest, "detail", err.Error())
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
func confirmUpdate(ctx context.Context, env *runtimeEnv, stdout io.Writer) {
	if update.ConfirmWhenHealthy(ctx, env.cfg.Paths.StateDir, version) {
		env.log.Info("update confirmed", "phase", "update_apply", "latest", version)
		fmt.Fprintf(stdout, "Güncelleme tamamlandı: %s\n", version)
	}
}

// guardUpdate wraps everything `run` does. A new version that keeps failing is
// undone at its start, and when body asks for a restart into a newer version,
// this process becomes the supervisor. It turns the internal exit codes of
// body into public ones.
func guardUpdate(body func() int, stdout, stderr io.Writer) int {
	if supervisor.Supervised() {
		return body() // the supervisor counts and translates
	}
	paths, pathErr := resolvePaths("")
	if pathErr == nil {
		p, undone, err := update.RecordStart(paths.StateDir, version)
		if undone || err != nil {
			reportFailedUpdate(p, "art arda erken kapandı", err, stderr)
		}
		if undone {
			fmt.Fprintln(stderr, "Programı yeniden başlatın.")
			return exitError
		}
	}
	code := body()
	switch code {
	case supervisor.ExitHandoff:
		return superviseUpdate(paths.StateDir, stderr)
	case exitOK, supervisor.ExitAlreadyRunning:
		if pathErr == nil {
			update.ForgetStart(paths.StateDir, version)
		}
	}
	if code == supervisor.ExitAlreadyRunning {
		return exitError
	}
	return code
}

func superviseUpdate(stateDir string, stderr io.Writer) int {
	exe, err := update.ExecutablePath("")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	return supervisor.Run(supervisor.Options{
		Binary:   exe,
		Args:     startArgs,
		StateDir: stateDir,
		Signals:  shutdownSignals(),
		OnFailure: func(p update.Pending, reason string, restoreErr error) {
			reportFailedUpdate(p, reason, restoreErr, stderr)
		},
	})
}

// reportFailedUpdate tells the user and the log file about an undone update.
func reportFailedUpdate(p update.Pending, reason string, restoreErr error, stderr io.Writer) {
	if restoreErr != nil {
		fmt.Fprintf(stderr, "%s çalışmadı (%s) ve geri alınamadı: %v\nElle düzeltmek için %s dosyasını %s olarak adlandırın.\n",
			p.To, reason, restoreErr, p.Backup, p.Binary)
	} else {
		fmt.Fprintf(stderr, "%s çalışmadı (%s); %s sürümüne dönüldü. Bu sürüm bir daha kurulmayacak.\n", p.To, reason, p.From)
	}
	cfg, err := config.Load(config.LoadOptions{})
	if err != nil {
		return
	}
	logger, closeLog, err := logx.Setup(logx.SetupOptions{
		Dir: cfg.Paths.LogDir, Version: version, Component: "run", Level: slog.LevelInfo, Stderr: io.Discard,
	})
	if err != nil {
		return
	}
	logger.Warn("update rolled back", "phase", "update_apply", "error_code", "update_rolled_back",
		"failed", p.To, "restored", p.From, "ok", restoreErr == nil, "detail", reason)
	_ = closeLog()
}
