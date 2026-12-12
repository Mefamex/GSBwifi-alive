package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/open"
)

// openDirFn is overridden in tests so no real file manager is launched.
var openDirFn = open.Open

func cmdOpen(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("open", stderr)
	configPath := addConfigFlag(fs)
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}

	targetName := "config"
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "kullanım: gsbwifi-alive open [config|logs|state]")
		return exitError
	}
	if fs.NArg() == 1 {
		targetName = strings.ToLower(strings.TrimSpace(fs.Arg(0)))
	}

	paths, err := resolvePaths(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}

	var dir string
	switch targetName {
	case "config":
		dir = paths.ConfigDir
	case "logs", "log":
		dir = paths.LogDir
	case "state":
		dir = paths.StateDir
	default:
		fmt.Fprintf(stderr, "bilinmeyen dizin: %s (config, logs veya state kullanın)\n", targetName)
		return exitError
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		fmt.Fprintf(stderr, "dizin oluşturulamadı: %v\n", err)
		return exitError
	}
	if err := openDirFn(dir); err != nil {
		fmt.Fprintf(stderr, "dizin açılamadı (%s): %v\n", dir, err)
		return exitError
	}
	fmt.Fprintf(stdout, "açılıyor: %s\n", dir)
	return exitOK
}
