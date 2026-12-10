package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

// cmdUpdate checks GitHub Releases for a newer version. It never downloads.
func cmdUpdate(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("update", stderr)
	configPath := addConfigFlag(fs)
	asJSON := fs.Bool("json", false, "JSON olarak yazdır")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}

	cacheDir := ""
	if paths, err := config.ResolvePaths(*configPath); err == nil {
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
		return exitOK
	}
	fmt.Fprintf(stdout, "gsbwifi-alive %s güncel.\n", res.Current)
	return exitOK
}
