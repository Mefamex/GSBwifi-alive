package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
)

func cmdConfigKeys(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("settings keys", stderr)
	asJSON := fs.Bool("json", false, "anahtar listesini JSON olarak yazdır")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}
	keys := config.EditableKeys()
	if *asJSON {
		if err := writeJSON(stdout, keys); err != nil {
			fmt.Fprintln(stderr, err)
			return exitError
		}
		return exitOK
	}
	fmt.Fprintf(stdout, "%-22s %-10s %-24s %s\n", "ANAHTAR", "TİP", "ORTAM DEĞİŞKENİ", "AÇIKLAMA")
	for _, k := range keys {
		fmt.Fprintf(stdout, "%-22s %-10s %-24s %s\n", k.Key, k.Type, k.EnvVar, k.Description)
	}
	fmt.Fprintln(stdout, "\nÖrnek:")
	fmt.Fprintln(stdout, "  gsbwifi-alive settings set check_interval 30")
	fmt.Fprintln(stdout, "  gsbwifi-alive settings set log_level=debug")
	fmt.Fprintln(stdout, "  gsbwifi-alive settings set            # TC Kimlik No ve şifre (.env)")
	return exitOK
}

func cmdConfigSetKey(configPath, key, value string, stdout, stderr io.Writer) int {
	paths, err := resolvePaths(configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	normalized, err := config.SetConfigKey(paths.ConfigFile, key, value)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	display := normalized
	if display == "" {
		display = "(boş)"
	}
	fmt.Fprintf(stdout, "güncellendi: %s\n", paths.ConfigFile)
	fmt.Fprintf(stdout, "%s = %s\n", strings.ToLower(strings.TrimSpace(key)), display)
	return exitOK
}
