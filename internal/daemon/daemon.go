// Package daemon runs the periodic captive-portal keep-alive loop.
//
// gsbwifi-alive deliberately does not touch the Wi-Fi radio, connection
// priority or failover; those responsibilities belong to wifiSentinel. This
// package only observes the SSID (optional filter), probes connectivity and
// logs in when the configured portal asks for it.
package daemon

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// Portal is the subset of portal.Portal used by the daemon.
type Portal interface {
	CheckInternet(ctx context.Context) (portal.CheckResult, error)
	Login(ctx context.Context, tcKimlik, sifre string) error
}

// SSIDProvider supplies the current SSID for the optional target filter.
type SSIDProvider interface {
	CurrentSSID(ctx context.Context) (string, error)
}

// Options configures a Daemon.
type Options struct {
	Config  *config.Config
	Portal  Portal
	SSID    SSIDProvider
	Logger  *slog.Logger
	Version string
	Now     func() time.Time
	// Reload re-reads the configuration. It lets the daemon notice credentials
	// that were fixed with `settings set` without a restart. Optional.
	Reload func() (*config.Config, error)
	// SkipStateWrite keeps once/check runs from overwriting the state file of a
	// live daemon.
	SkipStateWrite bool
	// OnCycle receives the final status of every cycle. The daemon never prints
	// to the terminal itself.
	OnCycle func(plugin.Status)
	// OnLoginStart fires when a captive portal is found and a login is about to
	// be attempted.
	OnLoginStart func()
	// VerifyRetries controls how many connectivity probes verify() runs after a
	// login is accepted (default 3). Captive portals often need a brief moment
	// after accepting POST credentials before NAT/firewall allows outbound HTTP.
	VerifyRetries int
	// VerifyDelay is the pause between failed post-login verification probes
	// (default 1s).
	VerifyDelay time.Duration
	// VerifyAttemptTimeout caps each individual verification probe (default 4s)
	// so one stalled socket does not consume the whole verification window.
	VerifyAttemptTimeout time.Duration
}

// Daemon owns the keep-alive loop and the runtime state file.
type Daemon struct {
	cfg     *config.Config
	portal  Portal
	ssid    SSIDProvider
	log     *slog.Logger
	version string
	now     func() time.Time

	running     bool
	lastLoginAt string
	failures    int
	cycleSeq    int

	reload               func() (*config.Config, error)
	credentialKey        string
	unloadedKey          string // last change logged as not loadable
	rejected             bool
	rejectedLogged       bool
	captchaStreak        int
	silentLogins         int
	lastSilentLoginAt    time.Time
	lastSSID             string
	skipStateWrite       bool
	onCycle              func(plugin.Status)
	onLoginStart         func()
	verifyRetries        int
	verifyDelay          time.Duration
	verifyAttemptTimeout time.Duration

	lastQuotaCheckAt   time.Time
	lastQuotaAttemptAt time.Time
	quotaGap           time.Duration
	pickQuotaGap       func() time.Duration
	quotaPackages      []plugin.QuotaPackage
	quotaError         string
	// quotaRejected and quotaCaptchaStreak suspend only quota logins.
	quotaRejected      bool
	quotaCaptchaStreak int
	// rejectionSeq counts cleared suspensions, to tell a new rejection apart.
	rejectionSeq    int
	lastQuotaWarnAt time.Time

	// history is nil outside Run.
	history     *plugin.History
	wasOffline  bool
	outage      outage
	lastCycleAt time.Time

	mu     sync.Mutex
	status plugin.Status
}

// New creates a daemon. The persisted status is loaded so that last_login_at
// survives restarts.
func New(opts Options) (*Daemon, error) {
	if opts.Config == nil {
		return nil, errors.New("daemon: config is required")
	}
	if opts.Portal == nil {
		return nil, errors.New("daemon: portal is required")
	}
	logger := opts.Logger
	if logger == nil {
		logger = logx.NewDiscardLogger()
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	verifyRetries := opts.VerifyRetries
	if verifyRetries <= 0 {
		verifyRetries = 3
	}
	verifyDelay := opts.VerifyDelay
	if verifyDelay < 0 {
		verifyDelay = 0
	} else if verifyDelay == 0 && opts.VerifyRetries == 0 {
		verifyDelay = time.Second
	}
	verifyAttemptTimeout := opts.VerifyAttemptTimeout
	if verifyAttemptTimeout <= 0 {
		verifyAttemptTimeout = 4 * time.Second
	}
	d := &Daemon{
		cfg:                  opts.Config,
		portal:               opts.Portal,
		ssid:                 opts.SSID,
		log:                  logger,
		version:              opts.Version,
		now:                  now,
		reload:               opts.Reload,
		status:               plugin.NewStatus(opts.Version),
		skipStateWrite:       opts.SkipStateWrite,
		onCycle:              opts.OnCycle,
		onLoginStart:         opts.OnLoginStart,
		verifyRetries:        verifyRetries,
		verifyDelay:          verifyDelay,
		verifyAttemptTimeout: verifyAttemptTimeout,
		pickQuotaGap:         randomQuotaGap,
	}
	d.credentialKey = d.currentCredentialKey()
	if d.cfg != nil {
		if previous, err := plugin.ReadStatus(d.cfg.Paths.StateDir); err == nil {
			d.lastLoginAt = previous.Details.LastLoginAt
			d.quotaPackages = append([]plugin.QuotaPackage(nil), previous.Details.QuotaPackages...)
			d.quotaError = previous.Details.QuotaError
			if checkedAt := previous.Details.LastQuotaCheckAt; checkedAt != "" {
				if parsed, parseErr := time.Parse(time.RFC3339, checkedAt); parseErr == nil {
					d.lastQuotaCheckAt = parsed
				}
			}
		}
	}
	return d, nil
}

// Status returns the most recently written status snapshot.
func (d *Daemon) Status() plugin.Status {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.status
}
