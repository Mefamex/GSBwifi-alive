// Package selftest holds the offline checks of `gsbwifi-alive self-test`. The
// updater runs them on a downloaded version before installing it. They use a
// temporary folder only: no network, no user settings, state or logs.
package selftest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

// Check is the result of one check.
type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

// Report is the output of `self-test --json`. Older versions read OK before
// they install this one: never rename it.
type Report struct {
	Version string  `json:"version"`
	OS      string  `json:"os"`
	Arch    string  `json:"arch"`
	OK      bool    `json:"ok"`
	Checks  []Check `json:"checks"`
}

// Add records the result of one more check.
func (r *Report) Add(name string, err error) {
	c := Check{Name: name, OK: err == nil}
	if err != nil {
		c.Detail = err.Error()
		r.OK = false
	}
	r.Checks = append(r.Checks, c)
}

// Run executes every check.
func Run(version string) Report {
	report := Report{Version: version, OS: runtime.GOOS, Arch: runtime.GOARCH, OK: true}
	dir, err := os.MkdirTemp("", "gsbwifi-alive-selftest-*")
	if err != nil {
		report.Add("temp_dir", err)
		return report
	}
	defer func() { _ = os.RemoveAll(dir) }()
	report.Add("config", checkConfig(dir))
	report.Add("portal_client", checkPortalClient())
	report.Add("run_lock", checkLock(dir))
	report.Add("status", checkStatus(dir, version))
	report.Add("log_masking", checkMasking())
	report.Add("update_signature", update.SelfCheck())
	return report
}

func checkConfig(dir string) error {
	paths := config.Paths{
		ConfigDir: dir, StateDir: dir, LogDir: dir,
		ConfigFile: filepath.Join(dir, "config.yaml"), EnvFile: filepath.Join(dir, ".env"),
	}
	if _, err := config.SetConfigKey(paths.ConfigFile, "check_interval", "30"); err != nil {
		return err
	}
	if err := os.WriteFile(paths.EnvFile, []byte("GSBWIFI_SIFRE=\"a b#c\"\n"), 0o600); err != nil {
		return err
	}
	cfg, err := config.Load(config.LoadOptions{Paths: &paths, Environ: []string{}})
	if err != nil {
		return err
	}
	if cfg.CheckInterval.Seconds() != 30 || cfg.Credentials.Sifre.Reveal() != "a b#c" {
		return errors.New("yazılan ayar geri okunamadı")
	}
	return nil
}

func checkPortalClient() error {
	p := config.Defaults().Portal
	_, err := portal.New(portal.Config{
		LoginURL: p.LoginURL, LogoutURL: p.LogoutURL, TestURL: p.TestURL, TestURLs: p.EffectiveTestURLs(),
		UsernameField: p.UsernameField, PasswordField: p.PasswordField, SuccessText: p.SuccessText,
	})
	return err
}

func checkLock(dir string) error {
	lock, err := plugin.AcquireLock(dir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Release() }()
	if _, err := plugin.AcquireLock(dir); err == nil {
		return errors.New("kilit iki kez alınabildi")
	}
	return nil
}

func checkStatus(dir, version string) error {
	if err := plugin.WriteStatus(dir, plugin.NewStatus(version)); err != nil {
		return err
	}
	st, err := plugin.ReadStatus(dir)
	if err != nil {
		return err
	}
	if st.SchemaVersion != 1 || st.Version != version {
		return fmt.Errorf("beklenmeyen durum: şema %d, sürüm %q", st.SchemaVersion, st.Version)
	}
	return nil
}

func checkMasking() error {
	const secret = "self-test-secret"
	redactor, err := logx.NewRedactor("strict", []string{secret})
	if err != nil {
		return err
	}
	if strings.Contains(redactor.Redact("password="+secret), secret) || strings.Contains(fmt.Sprint(logx.Secret(secret)), secret) {
		return errors.New("gizli değer maskelenmedi")
	}
	return nil
}
