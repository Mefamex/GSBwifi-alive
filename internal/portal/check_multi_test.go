package portal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckInternetMultiURLDetectsPortalEvenIfGenerate204Whitelisted(t *testing.T) {
	portalSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer portalSrv.Close()

	// Endpoint 1 simulates a portal that whitelists generate_204 (returns 204).
	ep1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ep1.Close()

	// Endpoint 2 redirects to the captive portal login host.
	ep2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, portalSrv.URL+"/login.html", http.StatusFound)
	}))
	defer ep2.Close()

	p, err := NewWithClient(Config{
		LoginURL: portalSrv.URL + "/j_spring_security_check",
		TestURLs: []string{ep1.URL + "/generate_204", ep2.URL + "/success.txt"},
	}, portalSrv.Client())
	if err != nil {
		t.Fatalf("NewWithClient: %v", err)
	}

	res, err := p.CheckInternet(context.Background())
	if err != nil {
		t.Fatalf("CheckInternet error: %v", err)
	}
	if res.Status != StatusPortalLoginNeeded {
		t.Fatalf("Status = %q, want %q", res.Status, StatusPortalLoginNeeded)
	}
}

func TestCheckInternetMultiURLFallbackAndExpectedBody(t *testing.T) {
	portalSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer portalSrv.Close()

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer failing.Close()

	okSuccess := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("success\n"))
	}))
	defer okSuccess.Close()

	interceptedConnectTest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><body>Portal Login</body></html>"))
	}))
	defer interceptedConnectTest.Close()

	// First fails with 503, second returns expected success.txt -> connected.
	p1, err := NewWithClient(Config{
		LoginURL: portalSrv.URL + "/j_spring_security_check",
		TestURLs: []string{failing.URL + "/generate_204", okSuccess.URL + "/success.txt"},
	}, portalSrv.Client())
	if err != nil {
		t.Fatalf("NewWithClient p1: %v", err)
	}
	res, err := p1.CheckInternet(context.Background())
	if err != nil || res.Status != StatusConnected {
		t.Fatalf("p1 CheckInternet = (%+v, %v), want connected", res, err)
	}

	// connecttest.txt with portal HTML body -> portal_login_needed.
	p2, err := NewWithClient(Config{
		LoginURL: portalSrv.URL + "/j_spring_security_check",
		TestURLs: []string{okSuccess.URL + "/success.txt", interceptedConnectTest.URL + "/connecttest.txt"},
	}, portalSrv.Client())
	if err != nil {
		t.Fatalf("NewWithClient p2: %v", err)
	}
	res, err = p2.CheckInternet(context.Background())
	if err != nil || res.Status != StatusPortalLoginNeeded {
		t.Fatalf("p2 CheckInternet = (%+v, %v), want portal_login_needed", res, err)
	}

	// Custom probe URL returning 200 OK with captive portal markers -> portal_login_needed.
	customPortal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><form action='/j_spring_security_check'>Giriş Yap</form></html>"))
	}))
	defer customPortal.Close()
	pCustom, err := NewWithClient(Config{
		LoginURL: portalSrv.URL + "/j_spring_security_check",
		TestURLs: []string{customPortal.URL + "/probe"},
	}, portalSrv.Client())
	if err != nil {
		t.Fatalf("NewWithClient pCustom: %v", err)
	}
	res, err = pCustom.CheckInternet(context.Background())
	if err != nil || res.Status != StatusPortalLoginNeeded {
		t.Fatalf("pCustom CheckInternet = (%+v, %v), want portal_login_needed", res, err)
	}

	// All endpoints fail -> disconnected with error.
	p3, err := NewWithClient(Config{
		LoginURL: portalSrv.URL + "/j_spring_security_check",
		TestURLs: []string{failing.URL + "/generate_204", failing.URL + "/success.txt"},
	}, portalSrv.Client())
	if err != nil {
		t.Fatalf("NewWithClient p3: %v", err)
	}
	res, err = p3.CheckInternet(context.Background())
	if err == nil || res.Status != StatusDisconnected {
		t.Fatalf("p3 CheckInternet = (%+v, %v), want disconnected + error", res, err)
	}
}
