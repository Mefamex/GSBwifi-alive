package cli

import (
	"errors"
	"fmt"
	"io"
	"runtime"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func cmdStatus(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("status", stderr)
	configPath := addConfigFlag(fs)
	asJSON := fs.Bool("json", false, "JSON durum yazdır")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}

	paths, err := resolvePaths(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}

	status, err := plugin.ReadStatus(paths.StateDir)
	neverRan := false
	if err != nil {
		if !errors.Is(err, plugin.ErrNoState) {
			fmt.Fprintln(stderr, err)
			return exitError
		}
		neverRan = true
		status = plugin.NewStatus(version)
		status.Details.PID = 0
	}
	if status.Details.QuotaPackages == nil {
		status.Details.QuotaPackages = []plugin.QuotaPackage{}
	}
	if status.SchemaVersion == 0 {
		status.SchemaVersion = plugin.SchemaVersion
	}
	if status.Version == "" {
		status.Version = version
	}
	if status.State == "" {
		status.State = plugin.StateDisconnected
	}
	if status.Details.OS == "" {
		status.Details.OS = runtime.GOOS
	}
	if status.Details.Arch == "" {
		status.Details.Arch = runtime.GOARCH
	}
	status.Running = status.EffectiveRunning()
	// A killed run leaves running=true behind and its PID can be reused: only
	// the holder of the run lock is really running. In the normal case the lock
	// is held, so this probe never takes it.
	if status.Running && plugin.LockFree(paths.StateDir) {
		status.Running = false
	}
	status.Details.QuotaStale = savedQuotaStale(status.Details.QuotaPackages, status.Details.LastQuotaCheckAt, status.Details.QuotaError, time.Now())

	interval := config.DefaultCheckInterval
	if cfg, cfgErr := config.Load(config.LoadOptions{ConfigFile: *configPath}); cfgErr == nil {
		interval = cfg.CheckInterval
	}
	explainQuota := !quotaErrorOutdated(status, paths.EnvFile, time.Now(), interval)
	if status.Stale(time.Now(), interval) {
		status.State = plugin.StateDisconnected
		status.LastError = ""
		status.Details.InternetOnline = false
		status.Details.Stale = true
	}
	loginActive := plugin.LoginActive(paths.StateDir, time.Now())
	if loginActive {
		showActiveLogin(&status)
	}

	if *asJSON {
		if err := writeJSON(stdout, status); err != nil {
			fmt.Fprintln(stderr, err)
			return exitError
		}
		return exitOK
	}
	if neverRan && !loginActive {
		fmt.Fprintln(stdout, "Henüz hiç çalıştırılmadı. Başlatmak için: gsbwifi-alive run")
		return exitOK
	}
	printStatus(stdout, status, explainQuota)
	if history, err := plugin.ReadHistory(paths.StateDir); err == nil {
		printDays(stdout, history, time.Now())
	}
	return exitOK
}

// printStatus prints the human status; explainQuota adds a text for a quota
// error that is still about the credentials in use.
func printStatus(w io.Writer, status plugin.Status, explainQuota bool) {
	internet := yesNo(status.Details.InternetOnline)
	running := yesNo(status.Running)
	target := status.Details.TargetSSID
	if target == "" {
		target = "(filtre yok)"
	}
	lastError := status.LastError
	if lastError == "" {
		lastError = "-"
	}
	fmt.Fprintf(w, "durum          %s\n", status.State)
	if status.Running {
		running += fmt.Sprintf(" (pid %d)", status.Details.PID)
	}
	fmt.Fprintf(w, "çalışıyor      %s\n", running)
	fmt.Fprintf(w, "son kontrol    %s\n", orDash(status.LastCheckAt))
	fmt.Fprintf(w, "ssid           %s (hedef: %s)\n", orDash(status.Details.CurrentSSID), target)
	fmt.Fprintf(w, "internet       %s\n", internet)
	fmt.Fprintf(w, "son giriş      %s\n", orDash(status.Details.LastLoginAt))
	fmt.Fprintf(w, "son hata       %s\n", lastError)
	if mainLoginRejected(status) {
		fmt.Fprintln(w, "Şifre ya da TC yanlış. Düzeltmek için: gsbwifi-alive settings set")
	}
	if len(status.Details.QuotaPackages) > 0 {
		for _, pkg := range status.Details.QuotaPackages {
			name := pkg.PackageType
			if name == "" {
				name = "(paket adı yok)"
			}
			fmt.Fprintf(w, "kota           %s %.2f/%.2f MB\n", name, pkg.RemainingQuotaMB, pkg.TotalQuotaMB)
			if text := forecastText(pkg, time.Now()); text != "" {
				fmt.Fprintf(w, "               %s\n", text)
			}
		}
		fmt.Fprintf(w, "kota kontrol   %s\n", orDash(status.Details.LastQuotaCheckAt))
	} else {
		fmt.Fprintln(w, "kota           bilgi yok")
	}
	if status.Details.QuotaStale {
		fmt.Fprintln(w, "kota bayat     evet")
	}
	if status.Details.QuotaError != "" {
		fmt.Fprintf(w, "kota hata      %s\n", status.Details.QuotaError)
		if text := quotaErrorText(status.Details.QuotaError, knownOnline(status)); text != "" && explainQuota && !mainLoginRejected(status) {
			fmt.Fprintln(w, text)
		}
	}
	if status.Details.Stale {
		fmt.Fprintln(w, "Son bilgi bayat (gsbwifi-alive çalışmıyor). Başlatmak için: gsbwifi-alive run")
	}
}

func yesNo(value bool) string {
	if value {
		return "evet"
	}
	return "hayır"
}

func statusExitCode(status plugin.Status) int {
	switch status.State {
	case plugin.StateConnected:
		return exitOK
	case plugin.StateCaptchaRequired, plugin.StateLoginFailed:
		return exitLoginFail
	default:
		return exitDisconnect
	}
}
