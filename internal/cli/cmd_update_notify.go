package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

// notifyUpdates checks for a new release shortly after start and then every
// six hours (network at most once a day thanks to the cache), only while
// connectivity is healthy. It prints and logs a notice once per process and
// never downloads anything.
func notifyUpdates(ctx context.Context, env *runtimeEnv, stdout io.Writer, isHealthy func() bool) {
	if version == "" || version == "dev" {
		return
	}
	timer := time.NewTimer(2 * time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if isHealthy != nil && !isHealthy() {
			timer.Reset(1 * time.Minute)
			continue
		}
		res := update.Check(ctx, update.Options{Current: version, CacheDir: env.cfg.Paths.StateDir})
		if res.UpdateAvailable {
			env.log.Info("update available", "phase", "update_check", "latest", res.Latest, "url", res.URL)
			fmt.Fprintf(stdout, "Yeni sürüm var: %s (kurulu: %s) - %s (kurmak için: gsbwifi-alive update --apply)\n", res.Latest, version, res.URL)
			return
		}
		timer.Reset(6 * time.Hour)
	}
}
