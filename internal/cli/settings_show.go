package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
)

func cmdConfigShow(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("config show", stderr)
	configPath := addConfigFlag(fs)
	asJSON := fs.Bool("json", false, "yapılandırmayı JSON olarak yazdır (sırlar maskeli)")
	showDefaults := fs.Bool("defaults", false, "yalnızca varsayılan ayarları göster")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}
	paths, err := resolvePaths(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	var cfg *config.Config
	if *showDefaults {
		cfg = config.Defaults()
		cfg.Paths = paths
	} else {
		var loadErr error
		cfg, loadErr = config.Load(config.LoadOptions{ConfigFile: *configPath})
		if loadErr != nil {
			fmt.Fprintf(stderr, "uyarı: yapılandırma okunamadı: %v\n", loadErr)
			cfg = config.Defaults()
			cfg.Paths = paths
		}
	}
	if *asJSON {
		return writeSettingsShowJSON(stdout, stderr, paths, cfg, *showDefaults)
	}
	fmt.Fprintf(stdout, "config_file  %s (%s)\n", paths.ConfigFile, existsLabel(paths.ConfigFile))
	fmt.Fprintf(stdout, "env_file     %s (%s)\n", paths.EnvFile, existsLabel(paths.EnvFile))
	fmt.Fprintf(stdout, "config_dir   %s\n", paths.ConfigDir)
	fmt.Fprintf(stdout, "log_dir      %s\n", paths.LogDir)
	fmt.Fprintf(stdout, "state_dir    %s\n", paths.StateDir)
	fmt.Fprintf(stdout, "tc_kimlik    %s\n", maskedCredential(cfg.Credentials.TCKimlik.Reveal()))
	fmt.Fprintf(stdout, "sifre        %s\n", maskedCredential(cfg.Credentials.Sifre.Reveal()))
	fmt.Fprintf(stdout, "log_level    %s\n", valueOrDefault(cfg.LogLevel, "info"))
	fmt.Fprintf(stdout, "check_interval %ds\n", int(cfg.CheckInterval.Seconds()))
	fmt.Fprintf(stdout, "update_check %t\n", cfg.UpdateCheck)
	fmt.Fprintf(stdout, "auto_update  %t\n", cfg.AutoUpdate)
	if cfg.TargetSSID != "" {
		fmt.Fprintf(stdout, "target_ssid  %s\n", cfg.TargetSSID)
	} else {
		fmt.Fprintf(stdout, "target_ssid  (filtre yok)\n")
	}
	fmt.Fprintf(stdout, "login_url    %s\n", cfg.Portal.LoginURL)
	if len(cfg.Portal.TestURLs) > 0 {
		fmt.Fprintf(stdout, "test_urls    %s\n", strings.Join(cfg.Portal.TestURLs, ", "))
	}
	if *showDefaults {
		fmt.Fprintln(stdout, "durum        varsayılanlar")
		return exitOK
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(stdout, "durum        eksik/geçersiz\n")
		fmt.Fprintf(stdout, "neden        %s\n", strings.ReplaceAll(err.Error(), "\n", "\n  "))
		fmt.Fprintln(stdout, "sonraki adım:")
		fmt.Fprintln(stdout, "  • Kimlik:     gsbwifi-alive settings set")
		fmt.Fprintln(stdout, "  • Ayar:       gsbwifi-alive settings keys")
		fmt.Fprintln(stdout, "  • Kontrol:    gsbwifi-alive check")
		fmt.Fprintln(stdout, "  • Log:        gsbwifi-alive logs --tail 100")
		return exitOK
	}
	fmt.Fprintf(stdout, "durum        hazır\n")
	fmt.Fprintln(stdout, "sonraki adım: gsbwifi-alive once | run | check --test-login")
	return exitOK
}

type settingsShowJSON struct {
	ConfigFile    string   `json:"config_file"`
	EnvFile       string   `json:"env_file"`
	ConfigDir     string   `json:"config_dir"`
	LogDir        string   `json:"log_dir"`
	StateDir      string   `json:"state_dir"`
	TCKimlikSet   bool     `json:"tc_kimlik_set"`
	PasswordSet   bool     `json:"password_set"`
	LogLevel      string   `json:"log_level"`
	CheckInterval int      `json:"check_interval"`
	UpdateCheck   bool     `json:"update_check"`
	AutoUpdate    bool     `json:"auto_update"`
	TargetSSID    string   `json:"target_ssid"`
	LoginURL      string   `json:"login_url"`
	LogoutURL     string   `json:"logout_url"`
	TestURL       string   `json:"test_url"`
	TestURLs      []string `json:"test_urls,omitempty"`
	Defaults      bool     `json:"defaults,omitempty"`
	Valid         bool     `json:"valid"`
}

func writeSettingsShowJSON(stdout, stderr io.Writer, paths config.Paths, cfg *config.Config, defaults bool) int {
	payload := settingsShowJSON{
		ConfigFile:    paths.ConfigFile,
		EnvFile:       paths.EnvFile,
		ConfigDir:     paths.ConfigDir,
		LogDir:        paths.LogDir,
		StateDir:      paths.StateDir,
		TCKimlikSet:   strings.TrimSpace(cfg.Credentials.TCKimlik.Reveal()) != "",
		PasswordSet:   strings.TrimSpace(cfg.Credentials.Sifre.Reveal()) != "",
		LogLevel:      valueOrDefault(cfg.LogLevel, "info"),
		CheckInterval: int(cfg.CheckInterval.Seconds()),
		UpdateCheck:   cfg.UpdateCheck,
		AutoUpdate:    cfg.AutoUpdate,
		TargetSSID:    cfg.TargetSSID,
		LoginURL:      cfg.Portal.LoginURL,
		LogoutURL:     cfg.Portal.LogoutURL,
		TestURL:       cfg.Portal.TestURL,
		TestURLs:      append([]string(nil), cfg.Portal.TestURLs...),
		Defaults:      defaults,
		Valid:         cfg.Validate() == nil,
	}
	if err := writeJSON(stdout, payload); err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	return exitOK
}

func maskedCredential(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "(ayarlı değil)"
	}
	return "*** (ayarlı)"
}

func valueOrDefault(value, def string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return def
	}
	return value
}
