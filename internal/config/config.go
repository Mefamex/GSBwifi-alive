package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
)

const (
	// DefaultLoginURL is the GSBWIFI captive portal login endpoint.
	DefaultLoginURL = "https://wifi.gsb.gov.tr/j_spring_security_check"
	// DefaultLogoutURL is the GSBWIFI captive portal logout endpoint.
	DefaultLogoutURL = "https://wifi.gsb.gov.tr/logout"
	// DefaultTestURL is a captive-portal detection endpoint that answers 204
	// when the network is online.
	DefaultTestURL = "http://connectivitycheck.gstatic.com/generate_204"

	DefaultUsernameField = "j_username"
	DefaultPasswordField = "j_password"
	DefaultSuccessText   = "giriş başarılı"

	DefaultCheckInterval = 60 * time.Second
	MinCheckInterval     = 5 * time.Second
	MaxCheckInterval     = 24 * time.Hour
	maxConfigBytes       = 1 * 1024 * 1024
)

// Credentials holds the portal login credentials as logx.Secret so that
// formatting or logging them prints "***". Use Reveal() only at the login
// call and for validation.
type Credentials struct {
	TCKimlik logx.Secret
	Sifre    logx.Secret
}

// Portal holds captive-portal endpoints and form details.
type Portal struct {
	LoginURL      string
	LogoutURL     string
	TestURL       string
	TestURLs      []string
	UsernameField string
	PasswordField string
	SuccessText   string
}

// EffectiveTestURLs returns TestURLs when configured, falling back to TestURL.
func (p Portal) EffectiveTestURLs() []string {
	var out []string
	for _, raw := range p.TestURLs {
		if u := strings.TrimSpace(raw); u != "" {
			out = append(out, u)
		}
	}
	if len(out) > 0 {
		return out
	}
	if u := strings.TrimSpace(p.TestURL); u != "" {
		return []string{u}
	}
	return nil
}

// Config is the fully resolved runtime configuration.
type Config struct {
	Credentials   Credentials
	TargetSSID    string
	CheckInterval time.Duration
	UpdateCheck   bool
	AutoUpdate    bool // no effect while UpdateCheck is false
	LogLevel      string
	Portal        Portal
	Paths         Paths
}

// LoadOptions controls configuration loading.
type LoadOptions struct {
	// ConfigFile optionally overrides the config.yaml path.
	ConfigFile string
	// Paths optionally overrides platform path resolution (used by tests).
	Paths *Paths
	// Environ optionally overrides the process environment (used by tests).
	// A nil slice means os.Environ(); an empty non-nil slice means no
	// environment variables.
	Environ []string
}

// Defaults returns a configuration populated with production defaults.
func Defaults() *Config {
	return &Config{
		CheckInterval: DefaultCheckInterval,
		UpdateCheck:   true,
		AutoUpdate:    true,
		LogLevel:      "info",
		Portal: Portal{
			LoginURL:      DefaultLoginURL,
			LogoutURL:     DefaultLogoutURL,
			TestURL:       DefaultTestURL,
			UsernameField: DefaultUsernameField,
			PasswordField: DefaultPasswordField,
			SuccessText:   DefaultSuccessText,
		},
	}
}

// Load resolves paths and loads configuration using the documented priority:
// process environment > config_dir/.env > config.yaml > defaults.
func Load(opts LoadOptions) (*Config, error) {
	environ := opts.Environ
	if environ == nil {
		environ = os.Environ()
	}
	envMap := environMap(environ)

	var paths Paths
	var err error
	if opts.Paths != nil {
		paths = *opts.Paths
		if opts.ConfigFile != "" {
			paths = paths.WithConfigFile(opts.ConfigFile)
		}
	} else {
		configFile := opts.ConfigFile
		if configFile == "" {
			configFile = envMap["GSBWIFI_CONFIG"]
		}
		paths, err = ResolvePaths(configFile)
		if err != nil {
			return nil, err
		}
	}

	cfg := Defaults()
	cfg.Paths = paths

	explicitConfig := opts.ConfigFile != "" || (opts.Paths == nil && envMap["GSBWIFI_CONFIG"] != "")

	if err := applyConfigFile(cfg, paths.ConfigFile, explicitConfig); err != nil {
		return nil, err
	}

	dotEnv, err := readDotEnv(paths.EnvFile)
	if err != nil {
		return nil, err
	}
	for key, value := range dotEnv {
		if err := applyKey(cfg, key, value); err != nil {
			return nil, fmt.Errorf("%s: %w", paths.EnvFile, err)
		}
	}
	// Process environment has the highest priority.
	for key, value := range envMap {
		if err := applyKey(cfg, key, value); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}

// EnsureDirs creates the configuration, state and log directories with
// owner-only permissions.
func (c *Config) EnsureDirs() error {
	for _, dir := range []string{c.Paths.ConfigDir, c.Paths.StateDir, c.Paths.LogDir} {
		if dir == "" {
			continue
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("dizin oluşturulamadı (%s): %w", dir, err)
		}
	}
	return nil
}
