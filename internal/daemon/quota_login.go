package daemon

import (
	"context"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// PassiveQuotaProvider is implemented by portal clients that can read the quota
// without sending credentials. It is the only read used while quota login is
// suspended; its error wraps portal.ErrLoginRequired when a login is needed.
type PassiveQuotaProvider interface {
	QuotaWithoutLogin(ctx context.Context) (plugin.QuotaReport, string, error)
}

var _ PassiveQuotaProvider = (*portal.Portal)(nil)

// quotaLoginSuspended reports whether a quota refresh must not send
// credentials. A suspended portal login always suspends quota login. The
// reverse does not hold: a rejection seen only by the quota read may be false,
// and stopping the portal login for it could leave the user offline. The portal
// login then makes at most one more attempt before its own rejection stops it.
func (d *Daemon) quotaLoginSuspended() bool {
	return d.loginSuspended() || d.quotaRejected || d.quotaCaptchaStreak >= captchaStopAfter
}

// readQuota prefers QuotaSessionProvider so the log shows whether the portal
// web session was reused; plain providers report "unknown".
func (d *Daemon) readQuota(ctx context.Context, provider QuotaProvider) (plugin.QuotaReport, string, error) {
	if d.quotaLoginSuspended() {
		if passive, ok := provider.(PassiveQuotaProvider); ok {
			return passive.QuotaWithoutLogin(ctx)
		}
		return plugin.QuotaReport{}, "", portal.ErrLoginRequired
	}
	tcKimlik, sifre := d.cfg.Credentials.TCKimlik.Reveal(), d.cfg.Credentials.Sifre.Reveal()
	if sp, ok := provider.(QuotaSessionProvider); ok {
		return sp.QuotaSession(ctx, tcKimlik, sifre)
	}
	report, err := provider.Quota(ctx, tcKimlik, sifre)
	return report, "unknown", err
}

// noteQuotaLoginFailure suspends quota login after a rejection or repeated
// CAPTCHA. The internet works at this point, so the cycle state is left alone.
func (d *Daemon) noteQuotaLoginFailure(c *cycle, code portal.ErrorCode) {
	switch code {
	case portal.CodeInvalidCredentials:
		d.quotaRejected = true
	case portal.CodeCaptchaRequired:
		d.quotaCaptchaStreak++
	default:
		return
	}
	if !d.quotaLoginSuspended() {
		return
	}
	errorCode, reason := d.quotaSuspension()
	// The run window explains the rejection itself; this line adds what it does not.
	message := "kota girişi durduruldu. Bilgiler doğruysa programı yeniden başlatmak girişi tekrar dener"
	if reason == "captcha_repeated" {
		message = "kota girişi durduruldu: portal insan doğrulaması istiyor; internet bağlantısı etkilenmez. Portalı tarayıcıda açıp doğrulamayı tamamlayın, sonra programı yeniden başlatın"
	}
	attrs := []any{"error_code", errorCode, "reason", reason}
	if reason == "credentials_rejected" {
		attrs = append(attrs, "hint", "gsbwifi-alive settings set")
	}
	c.warn(message, "quota", attrs...)
}

// skipQuotaLogin records a refresh that needed a login while it is suspended.
func (d *Daemon) skipQuotaLogin(c *cycle) {
	errorCode, reason := d.quotaSuspension()
	d.quotaError = errorCode
	c.debug("quota refresh skipped: login is suspended", "quota",
		"error_code", errorCode,
		"reason", reason,
	)
}

// quotaSuspension names why quota login is suspended.
func (d *Daemon) quotaSuspension() (errorCode, reason string) {
	if d.rejected || d.quotaRejected {
		return string(portal.CodeInvalidCredentials), "credentials_rejected"
	}
	return string(portal.CodeCaptchaRequired), "captcha_repeated"
}
