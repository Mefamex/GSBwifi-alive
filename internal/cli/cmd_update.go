package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

// cmdUpdate checks GitHub Releases for a newer version, and when --apply is
// passed, downloads and verifies the release archive against checksums.txt.
func cmdUpdate(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("update", stderr)
	configPath := addConfigFlag(fs)
	asJSON := fs.Bool("json", false, "JSON olarak yazdır")
	apply := fs.Bool("apply", false, "Yeni sürümü SHA-256 doğrulayarak indir ve kur")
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
		URL:      os.Getenv("GSBWIFI_UPDATE_URL"),
	})

	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(res); err != nil {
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
		fmt.Fprintln(stdout, "Kurmak için: gsbwifi-alive update --apply")
		return exitOK
	}
	fmt.Fprintf(stdout, "gsbwifi-alive %s güncel.\n", res.Current)
	return exitOK
}

func runUpdateApply(configPath string, asJSON bool, stdout, stderr io.Writer) int {
	res := update.Apply(context.Background(), update.ApplyOptions{
		Current: version,
		URL:     os.Getenv("GSBWIFI_UPDATE_URL"),
	})
	if asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(res); err != nil {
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
	if paths, err := resolvePaths(configPath); err == nil {
		if _, held := plugin.LockHeld(paths.StateDir); held {
			fmt.Fprintln(stdout, "Çalışan oturumu yeni sürümle yenilemek için: gsbwifi-alive run --replace")
		}
	}
	return exitOK
}
