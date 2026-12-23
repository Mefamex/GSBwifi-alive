package cli

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// quotaErrorText explains a quota error the user can fix, empty for others.
// A rejection seen only by the quota login may be false, so the text does not
// call the password wrong. online must be true only when the internet is known
// to work now.
func quotaErrorText(code string, online bool) string {
	switch portal.ErrorCode(code) {
	case portal.CodeInvalidCredentials:
		risk := "Bu şifreyle internete yeniden bağlanılamayabilir."
		if online {
			risk = "İnternet şu an çalışıyor, ama koparsa yeniden bağlanılamayabilir."
		}
		return "Portal kayıtlı şifreyi kabul etmedi. " + risk + " Şifrenizi değiştirdiyseniz: gsbwifi-alive settings set"
	case portal.CodeCaptchaRequired:
		return "Portal insan doğrulaması istiyor. Portalı tarayıcıda açıp doğrulamayı tamamlayın; düzelmezse programı yeniden başlatın"
	default:
		return ""
	}
}

// quotaErrorOutdated reports whether a saved quota error may be about
// credentials that are no longer in use: the snapshot is stale, or .env was
// saved after the last check, so the new credentials were not tried yet.
func quotaErrorOutdated(status plugin.Status, envFile string, now time.Time, interval time.Duration) bool {
	if status.Stale(now, interval) {
		return true
	}
	lastCheck, err := time.Parse(time.RFC3339, status.LastCheckAt)
	if err != nil {
		return false
	}
	info, err := os.Stat(envFile)
	return err == nil && info.ModTime().After(lastCheck)
}

// knownOnline reports whether the status shows a working connection right now:
// a snapshot of a stopped program does not.
func knownOnline(status plugin.Status) bool {
	return status.Running && !status.Details.Stale &&
		status.State == plugin.StateConnected && status.Details.InternetOnline
}

// mainLoginRejected reports a rejected captive-portal login, which has its own
// message.
func mainLoginRejected(status plugin.Status) bool {
	return status.State == plugin.StateLoginFailed && status.LastError == string(portal.CodeInvalidCredentials)
}

// newRejectionNotice returns a printer that repeats the rejected-credentials
// text in the run window at most once a day, and at once for a new rejection.
func newRejectionNotice(w io.Writer) func(plugin.Status, time.Time) {
	shown := 0
	var last time.Time
	return func(status plugin.Status, now time.Time) {
		current := status.Details.Rejection
		if current == 0 || mainLoginRejected(status) || current == shown && now.Sub(last) < 24*time.Hour {
			return
		}
		shown, last = current, now
		fmt.Fprintf(w, "%s  %s\n", now.Format("15:04:05"),
			quotaErrorText(string(portal.CodeInvalidCredentials), knownOnline(status)))
	}
}
