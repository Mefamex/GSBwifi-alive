package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

type versionJSON struct {
	Version string         `json:"version"`
	OS      string         `json:"os"`
	Arch    string         `json:"arch"`
	Update  *update.Result `json:"update,omitempty"`
}

func cmdVersion(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printVersion(stdout)
		return exitOK
	}
	fs := newFlagSet("version", stderr)
	configPath := addConfigFlag(fs)
	asJSON := fs.Bool("json", false, "sürüm bilgisini JSON olarak yazdır")
	checkUpdate := fs.Bool("check", false, "yeni sürüm var mı kontrol et (yalnızca bildirir)")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}

	var upd *update.Result
	if *checkUpdate {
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
		upd = &res
	}

	if *asJSON {
		payload := versionJSON{
			Version: version,
			OS:      runtime.GOOS,
			Arch:    runtime.GOARCH,
			Update:  upd,
		}
		if err := writeJSON(stdout, payload); err != nil {
			fmt.Fprintln(stderr, err)
			return exitError
		}
		if upd != nil && upd.Error != "" {
			return exitError
		}
		return exitOK
	}

	printVersion(stdout)
	if upd != nil {
		if upd.Error != "" {
			fmt.Fprintf(stderr, "güncelleme kontrol edilemedi: %s\n", upd.Error)
			return exitError
		}
		if upd.UpdateAvailable {
			fmt.Fprintf(stdout, "Yeni sürüm var: %s (kurulu: %s)\nİndir: %s\n", upd.Latest, upd.Current, upd.URL)
		} else {
			fmt.Fprintf(stdout, "gsbwifi-alive %s güncel.\n", upd.Current)
		}
	}
	return exitOK
}
