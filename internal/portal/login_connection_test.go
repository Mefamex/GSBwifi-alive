package portal

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type openedLoggedOut struct{}

// GSBWIFI stops answering on TCP connections opened before the login, so the
// first probe after a login must not reuse the one that carried the redirect.
func TestProbeAfterLoginUsesNewConnection(t *testing.T) {
	var loggedIn atomic.Bool
	portalSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		loggedIn.Store(true)
		http.Redirect(w, r, "/index.html", http.StatusFound)
	}))
	defer portalSrv.Close()

	probe := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loggedIn.Load() {
			http.Redirect(w, r, portalSrv.URL+"/login.html", http.StatusFound)
			return
		}
		if old, _ := r.Context().Value(openedLoggedOut{}).(bool); old {
			<-r.Context().Done()
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	probe.Config.ConnContext = func(ctx context.Context, _ net.Conn) context.Context {
		return context.WithValue(ctx, openedLoggedOut{}, !loggedIn.Load())
	}
	probe.Start()
	defer probe.Close()

	cfg := testConfig(portalSrv.URL+"/j_spring_security_check", "", probe.URL+"/generate_204")
	cfg.Timeout = time.Second
	p, err := NewWithClient(cfg, portalSrv.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if res, err := p.CheckInternet(ctx); err != nil || res.Status != StatusPortalLoginNeeded {
		t.Fatalf("before login: %+v, %v", res, err)
	}
	if err := p.Login(ctx, "test-user", "secret"); err != nil {
		t.Fatal(err)
	}
	if res, err := p.CheckInternet(ctx); err != nil || res.Status != StatusConnected {
		t.Fatalf("first probe after login: %+v, %v", res, err)
	}
}
