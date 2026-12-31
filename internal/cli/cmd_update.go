package cli

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

// cmdUpdate checks GitHub Releases for a newer version, and when --apply is
// passed, installs it after checking SHA-256 and self-test.
// Overridden only by tests in this package so normal builds never honor
// GSBWIFI_UPDATE_URL.
var (
	updateEndpoint = update.EndpointOverride
	updateClient   *http.Client
)

func cmdUpdate(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("update", stderr)
	configPath := addConfigFlag(fs)
	asJSON := fs.Bool("json", false, "JSON olarak yazdır")
	apply := fs.Bool("apply", false, "Yeni sürümü SHA-256 doğrulayarak şimdi kur")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}

	if *apply {
		return runUpdateApply(*configPath, *asJSON, stdout, stderr)
	}

	cacheDir := ""
	if paths, err := resolvePaths(*configPath); err == nil {
		cacheDir = paths.StateDir
	}

	res := update.Check(context.Background(), update.Options{
		Current:  version,
		CacheDir: cacheDir,
		Force:    true,
		URL:      updateEndpoint(),
		Client:   updateClient,
	})

	if *asJSON {
		if err := writeJSON(stdout, res); err != nil {
			return exitError
		}
		if res.Error != "" {
			return exitError
		}
		return exitOK
	}

	if res.Error != "" {
		fmt.Fprintf(stderr, "güncelleme kontrol edilemedi: %s\n", res.Error)
		return exitError
	}
	if res.UpdateAvailable {
		fmt.Fprintf(stdout, "Yeni sürüm var: %s (kurulu: %s)\n", res.Latest, res.Current)
		fmt.Fprintf(stdout, "İndir: %s\n", res.URL)
		if cfg, err := config.Load(config.LoadOptions{ConfigFile: *configPath}); err == nil && autoUpdates(cfg) {
			if at, ok := update.InstallsAt(cacheDir, res.Latest); ok {
				fmt.Fprintf(stdout, "Program açıkken kendiliğinden kurulur: %s\n", installTime(at))
			}
		}
		fmt.Fprintln(stdout, "Şimdi kurmak için: gsbwifi-alive update --apply")
		return exitOK
	}
	fmt.Fprintf(stdout, "gsbwifi-alive %s güncel.\n", res.Current)
	return exitOK
}

func runUpdateApply(configPath string, asJSON bool, stdout, stderr io.Writer) int {
	paths, err := resolvePaths(configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	_, configErr := validConfig(configPath)
	res := update.Apply(context.Background(), update.ApplyOptions{
		Current:  version,
		StateDir: paths.StateDir,
		URL:      updateEndpoint(),
		Client:   updateClient,
		// Before the first setup there is nothing the new version could reject.
		CheckSettings: configErr == nil,
		ConfigFile:    configPath,
	})
	if asJSON {
		if err := writeJSON(stdout, res); err != nil {
			return exitError
		}
		if res.Error != "" {
			return exitError
		}
		return exitOK
	}
	if res.Error != "" {
		fmt.Fprintf(stderr, "güncelleme uygulanamadı: %s\n", res.Error)
		return exitError
	}
	if !res.Updated {
		fmt.Fprintf(stdout, "gsbwifi-alive %s güncel.\n", res.Current)
		return exitOK
	}
	fmt.Fprintf(stdout, "Güncellendi: %s -> %s (SHA-256 doğrulandı)\n", res.Current, res.Latest)
	fmt.Fprintf(stdout, "Dosya: %s\n", res.Path)
	if _, held := plugin.LockHeld(paths.StateDir); held {
		fmt.Fprintln(stdout, "Çalışan oturumu yeni sürümle yenilemek için: gsbwifi-alive run --replace")
	}
	return exitOK
}
