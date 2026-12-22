package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

func cmdQuota(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("quota", stderr)
	configPath := addConfigFlag(fs)
	asJSON := fs.Bool("json", false, "kota bilgisini JSON olarak yazdır")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}

	cfg, err := config.Load(config.LoadOptions{ConfigFile: *configPath})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(stderr, err)
		printCredentialHint(stderr, *configPath)
		return exitError
	}

	client, err := newPortalClient(portalConfig(cfg))
	if err != nil {
		fmt.Fprintf(stderr, "portal istemcisi oluşturulamadı: %v\n", err)
		return exitError
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	report, err := client.Quota(ctx, cfg.Credentials.TCKimlik.Reveal(), cfg.Credentials.Sifre.Reveal())
	if err != nil {
		if reason := portal.ReasonOf(err); reason != "" && reason != string(portal.CodeOf(err)) {
			fmt.Fprintf(stderr, "kota okunamadı: %s (%s)\n", portal.CodeOf(err), reason)
		} else {
			fmt.Fprintf(stderr, "kota okunamadı: %s\n", portal.CodeOf(err))
		}
		if text := quotaErrorText(string(portal.CodeOf(err)), false); text != "" && !*asJSON {
			fmt.Fprintln(stderr, text)
		}
		return exitError
	}

	now := time.Now()
	if history, err := plugin.ReadHistory(cfg.Paths.StateDir); err == nil {
		history.Forecast(report.Packages, now)
	}

	if *asJSON {
		if err := writeJSON(stdout, report); err != nil {
			fmt.Fprintln(stderr, err)
			return exitError
		}
		return exitOK
	}
	printQuota(stdout, report)
	return exitOK
}

func printQuota(w io.Writer, report plugin.QuotaReport) {
	if len(report.Packages) == 0 {
		fmt.Fprintln(w, "kota bilgisi bulunamadı")
		return
	}
	for i, pkg := range report.Packages {
		if i > 0 {
			fmt.Fprintln(w)
		}
		packageType := pkg.PackageType
		if packageType == "" {
			packageType = "(paket adı yok)"
		}
		fmt.Fprintf(w, "Paket Tipi:        %s\n", packageType)
		fmt.Fprintf(w, "Toplam Kota:       %.2f MB\n", pkg.TotalQuotaMB)
		fmt.Fprintf(w, "Kalan Kota:        %.2f MB\n", pkg.RemainingQuotaMB)
		fmt.Fprintf(w, "Başlangıç Tarihi:  %s\n", orDash(pkg.StartDate))
		fmt.Fprintf(w, "Sona Erme Tarihi:  %s\n", orDash(pkg.EndDate))
		fmt.Fprintf(w, "Kalan Kota Zamanı: %s\n", orDash(pkg.RemainingTime))
		if text := forecastText(pkg, time.Now()); text != "" {
			fmt.Fprintf(w, "Tahmin:            %s\n", text)
		}
	}
}
