package cli

import (
	"fmt"
	"io"

	"github.com/Mefamex/GSBwifi-alive/internal/selftest"
)

// cmdSelfTest runs the offline checks. The updater runs it on a downloaded
// version before installing it, so the flags and the "ok" field must stay.
func cmdSelfTest(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("self-test", stderr)
	asJSON := fs.Bool("json", false, "sonucu JSON olarak yazdır")
	settings := fs.Bool("settings", false, "kayıtlı ayarların kabul edildiğini de denetle")
	configPath := addConfigFlag(fs)
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}
	report := selftest.Run(version)
	if *settings {
		_, err := validConfig(*configPath)
		report.Add("settings", err)
	}
	if *asJSON {
		if err := writeJSON(stdout, report); err != nil {
			fmt.Fprintln(stderr, err)
			return exitError
		}
	} else {
		for _, c := range report.Checks {
			if c.OK {
				fmt.Fprintf(stdout, "tamam  %s\n", c.Name)
			} else {
				fmt.Fprintf(stdout, "HATA   %s: %s\n", c.Name, c.Detail)
			}
		}
	}
	if !report.OK {
		return exitError
	}
	return exitOK
}
