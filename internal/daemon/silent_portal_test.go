package daemon

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// silentNetwork imitates GSBWIFI after a logout: the plain-HTTP probe accepts
// the TCP connection but never answers, while the portal answers over HTTPS.
type silentNetwork struct {
	probe  *httptest.Server
	portal *httptest.Server

	online       atomic.Bool // the probe answers 204
	loginOpens   atomic.Bool // an accepted login opens the internet
	rejectLogin  atomic.Bool
	captchaLogin atomic.Bool
	portalStatus atomic.Int32 // status of the portal root, 0 = redirect to login
	loginCalls   atomic.Int32
	portalGets   atomic.Int32
}

func newSilentNetwork(t *testing.T) *silentNetwork {
	t.Helper()
	n := &silentNetwork{}
	n.loginOpens.Store(true)
	n.probe = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.online.Load() {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		<-r.Context().Done()
	}))
	n.portal = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/j_spring_security_check" {
			n.loginCalls.Add(1)
			switch {
			case n.rejectLogin.Load():
				http.Redirect(w, r, "/login.html?error", http.StatusFound)
			case n.captchaLogin.Load():
				_, _ = w.Write([]byte("captcha"))
			default:
				n.online.Store(n.loginOpens.Load())
				http.Redirect(w, r, "/index.html", http.StatusFound)
			}
			return
		}
		n.portalGets.Add(1)
		if r.ContentLength > 0 || r.URL.RawQuery != "" {
			t.Errorf("reachability check must not carry data: %s %s", r.Method, r.URL)
		}
		if code := n.portalStatus.Load(); code != 0 {
			w.WriteHeader(int(code))
			return
		}
		http.Redirect(w, r, "/login.html", http.StatusFound)
	}))
	t.Cleanup(func() {
		n.probe.CloseClientConnections()
		n.probe.Close()
		n.portal.Close()
	})
	return n
}

func (n *silentNetwork) daemon(t *testing.T) (*Daemon, *time.Time) {
	t.Helper()
	client, err := portal.NewWithClient(portal.Config{
		LoginURL:      n.portal.URL + "/j_spring_security_check",
		TestURL:       n.probe.URL + "/generate_204",
		UsernameField: "j_username",
		PasswordField: "j_password",
		SuccessText:   "ok",
		Timeout:       500 * time.Millisecond,
	}, n.portal.Client())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	runner, err := New(Options{
		Config: verifyTestConfig(t), Portal: client, Version: "test",
		Now:           func() time.Time { return now },
		VerifyRetries: 1, VerifyAttemptTimeout: 200 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Quota would add its own web login to the portal; keep it out of the counts.
	runner.lastQuotaAttemptAt = now
	runner.quotaGap = 1000 * time.Hour
	return runner, &now
}

func TestSilentProbeWithReachablePortalLogsInOnce(t *testing.T) {
	n := newSilentNetwork(t)
	runner, _ := n.daemon(t)

	status := runner.Once(context.Background())
	if status.State != plugin.StateConnected || !status.Details.InternetOnline || status.LastError != "" {
		t.Fatalf("unexpected status %+v", status)
	}
	if status.Details.LastLoginAt == "" {
		t.Fatal("last_login_at must be set")
	}
	runner.Once(context.Background())
	if got := n.loginCalls.Load(); got != 1 {
		t.Fatalf("login calls = %d, want 1", got)
	}
}

func TestSilentProbeRunLogsIn(t *testing.T) {
	n := newSilentNetwork(t)
	runner, _ := n.daemon(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var state string
	runner.onCycle = func(s plugin.Status) { state = s.State; cancel() }

	if err := runner.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if state != plugin.StateConnected || n.loginCalls.Load() != 1 {
		t.Fatalf("state = %s, login calls = %d", state, n.loginCalls.Load())
	}
}

func TestSilentProbeWithUnreachablePortalNeverLogsIn(t *testing.T) {
	cases := map[string]func(*silentNetwork){
		"connection refused": func(n *silentNetwork) { n.portal.Close() },
		"server error":       func(n *silentNetwork) { n.portalStatus.Store(http.StatusBadGateway) },
	}
	for name, breakPortal := range cases {
		t.Run(name, func(t *testing.T) {
			n := newSilentNetwork(t)
			runner, _ := n.daemon(t)
			breakPortal(n)

			status := runner.Once(context.Background())
			if status.State != plugin.StateDisconnected || status.LastError != string(portal.CodeTimeout) {
				t.Fatalf("unexpected status %+v", status)
			}
			if got := n.loginCalls.Load(); got != 0 {
				t.Fatalf("login calls = %d, want 0", got)
			}
		})
	}
}

func TestSilentProbeWithUntrustedPortalCertificateNeverLogsIn(t *testing.T) {
	n := newSilentNetwork(t)
	client, err := portal.New(portal.Config{
		LoginURL: n.portal.URL + "/j_spring_security_check",
		TestURL:  n.probe.URL + "/generate_204",
		Timeout:  500 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	runner, _ := n.daemon(t)
	runner.portal = client

	if status := runner.Once(context.Background()); status.State != plugin.StateDisconnected {
		t.Fatalf("unexpected status %+v", status)
	}
	if got := n.loginCalls.Load(); got != 0 {
		t.Fatalf("login calls = %d, want 0", got)
	}
}

func TestSilentProbeRejectedCredentialsAreNotRetried(t *testing.T) {
	n := newSilentNetwork(t)
	n.rejectLogin.Store(true)
	runner, now := n.daemon(t)

	for i := 0; i < 4; i++ {
		status := runner.Once(context.Background())
		if status.State != plugin.StateLoginFailed || status.LastError != string(portal.CodeInvalidCredentials) {
			t.Fatalf("cycle %d: unexpected status %+v", i, status)
		}
		*now = now.Add(time.Hour)
	}
	if got := n.loginCalls.Load(); got != 1 {
		t.Fatalf("login calls = %d, want 1", got)
	}
}

func TestSilentProbeCaptchaBacksOffAndStops(t *testing.T) {
	n := newSilentNetwork(t)
	n.captchaLogin.Store(true)
	runner, now := n.daemon(t)

	var status plugin.Status
	for i := 0; i < captchaStopAfter+2; i++ {
		status = runner.Once(context.Background())
		*now = now.Add(time.Hour)
	}
	if status.State != plugin.StateCaptchaRequired || runner.nextDelay(status.State) != 15*time.Minute {
		t.Fatalf("unexpected status %+v", status)
	}
	if got := n.loginCalls.Load(); got != captchaStopAfter {
		t.Fatalf("login calls = %d, want %d", got, captchaStopAfter)
	}
}

// An accepted login that does not bring the internet back (for example an
// upstream outage while already logged in) must not repeat without limit.
func TestSilentProbeIneffectiveLoginsAreBounded(t *testing.T) {
	n := newSilentNetwork(t)
	n.loginOpens.Store(false)
	runner, now := n.daemon(t)

	for i := 1; i <= silentLoginLimit; i++ {
		status := runner.Once(context.Background())
		if status.State != plugin.StateLoginFailed {
			t.Fatalf("attempt %d: unexpected status %+v", i, status)
		}
		if got := runner.nextDelay(status.State); got <= runner.cfg.CheckInterval {
			t.Fatalf("attempt %d: delay = %v, want backoff", i, got)
		}
	}
	gets := n.portalGets.Load()
	for i := 0; i < 3; i++ {
		if status := runner.Once(context.Background()); status.State != plugin.StateDisconnected || status.LastError != string(portal.CodeTimeout) {
			t.Fatalf("paused: unexpected status %+v", status)
		}
	}
	if got := n.loginCalls.Load(); got != silentLoginLimit {
		t.Fatalf("login calls = %d, want %d", got, silentLoginLimit)
	}
	if n.portalGets.Load() != gets {
		t.Fatal("portal must not be polled while silent logins are paused")
	}

	// One more attempt after the pause, so an unattended run recovers.
	*now = now.Add(silentLoginPause)
	n.loginOpens.Store(true)
	if status := runner.Once(context.Background()); status.State != plugin.StateConnected {
		t.Fatalf("after pause: unexpected status %+v", status)
	}
	if runner.silentLogins != 0 {
		t.Fatalf("silent login count = %d after success, want 0", runner.silentLogins)
	}
}

func TestNonTimeoutProbeFailureDoesNotCheckPortal(t *testing.T) {
	n := newSilentNetwork(t)
	runner, _ := n.daemon(t)
	n.probe.Close()

	if status := runner.Once(context.Background()); status.State != plugin.StateDisconnected {
		t.Fatalf("unexpected status %+v", status)
	}
	if n.portalGets.Load() != 0 || n.loginCalls.Load() != 0 {
		t.Fatalf("portal gets = %d, logins = %d, want none", n.portalGets.Load(), n.loginCalls.Load())
	}
}
