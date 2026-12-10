package portal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestEndSessionSendsPrimeFacesRequest(t *testing.T) {
	var gotMethod, gotPath, gotContentType, gotFacesRequest string
	var gotForm url.Values
	var sawLogout bool

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/logout" {
			sawLogout = true
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.URL.Path != "/index.html" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method == http.MethodPost {
			gotMethod = r.Method
			gotPath = r.URL.Path
			gotContentType = r.Header.Get("Content-Type")
			gotFacesRequest = r.Header.Get("Faces-Request")
			_ = r.ParseForm()
			gotForm = r.PostForm
			w.Header().Set("Content-Type", "application/xml")
			w.Write([]byte(`<partial-response><changes></changes></partial-response>`))
			return
		}
		w.Write([]byte(quotaPageFixture()))
	}))
	defer server.Close()

	host := server.Listener.Addr().String()
	cfg := testConfig("https://"+host+"/j_spring_security_check", "https://"+host+"/logout", "https://"+host+"/test")
	cfg.Timeout = 2 * time.Second
	p, err := NewWithClient(cfg, server.Client())
	if err != nil {
		t.Fatal(err)
	}

	if err := p.EndSession(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sawLogout {
		t.Fatal("EndSession must not call /logout")
	}
	if gotMethod != http.MethodPost || gotPath != "/index.html" {
		t.Fatalf("request = %s %s, want POST /index.html", gotMethod, gotPath)
	}
	if !strings.HasPrefix(gotContentType, "application/x-www-form-urlencoded") {
		t.Fatalf("content type = %q", gotContentType)
	}
	if gotFacesRequest != "partial/ajax" {
		t.Fatalf("Faces-Request = %q, want partial/ajax", gotFacesRequest)
	}
	for key, want := range map[string]string{
		"javax.faces.partial.ajax":    "true",
		"javax.faces.source":          endSessionButtonID,
		"javax.faces.partial.execute": "@all",
		"javax.faces.ViewState":       "view-state",
		servisFormID:                  servisFormID,
		endSessionButtonID:            endSessionButtonID,
	} {
		if got := gotForm.Get(key); got != want {
			t.Fatalf("form[%q] = %q, want %q; all keys=%v", key, got, want, gotForm)
		}
	}
	for _, secretField := range []string{"j_username", "j_password", "sifre", "password", "tcKimlik"} {
		if gotForm.Has(secretField) {
			t.Fatalf("credential field %q must not be sent", secretField)
		}
	}
}

func TestEndSessionNoActiveSessionIsIdempotent(t *testing.T) {
	var postCalled bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			postCalled = true
		}
		if r.URL.Path == "/index.html" {
			http.Redirect(w, r, "/login.html", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	p := testPortalForHost(t, server, server.Client())

	if err := p.EndSession(context.Background()); err != nil {
		t.Fatal(err)
	}
	if postCalled {
		t.Fatal("no POST should be sent when there is no active session")
	}
}

func TestEndSessionLoginPageNoActiveSessionIsIdempotent(t *testing.T) {
	var postCalled bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			postCalled = true
		}
		w.Write([]byte(`<form name="f" action="/j_spring_security_check" method="POST"><input name="j_username"><input name="j_password" type="password"></form>`))
	}))
	defer server.Close()
	p := testPortalForHost(t, server, server.Client())

	if err := p.EndSession(context.Background()); err != nil {
		t.Fatal(err)
	}
	if postCalled {
		t.Fatal("no POST should be sent when a login page has no active session")
	}
}

func TestEndSessionRejectsUnrecognizedSuccess(t *testing.T) {
	for _, body := range []string{"OK", `<html><body>Logout</body></html>`, `<partial-response><error-name>x</error-name></partial-response>`, `<partial-response><error>x</error></partial-response>`, `<!-- <partial-response></partial-response> -->`} {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				w.Write([]byte(body))
				return
			}
			w.Write([]byte(`<form id="servisUpdateForm" name="servisUpdateForm" action="/index.html" method="post">
<input type="hidden" name="javax.faces.ViewState" value="view-state" />
<button id="servisUpdateForm:j_idt127" name="servisUpdateForm:j_idt127">Oturumu Sonlandır</button></form>`))
		}))
		p := testPortalForHost(t, server, server.Client())
		if err := p.EndSession(context.Background()); err == nil {
			server.Close()
			t.Fatalf("unrecognized success body %q accepted", body)
		}
		server.Close()
	}
}

func TestEndSessionOutcomeNoSessionAndRequested(t *testing.T) {
	t.Run("no session", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/login.html", http.StatusFound)
		}))
		defer server.Close()
		p := testPortalForHost(t, server, server.Client())
		result, err := p.EndSessionOutcome(context.Background())
		if err != nil || result != EndSessionNoSession {
			t.Fatalf("result=%q err=%v", result, err)
		}
	})

	t.Run("requested", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				w.Write([]byte(`<partial-response><changes></changes></partial-response>`))
				return
			}
			w.Write([]byte(`<form id="servisUpdateForm" name="servisUpdateForm" action="/index.html" method="post"><input type="hidden" name="javax.faces.ViewState" value="v"><button id="servisUpdateForm:j_idt127">End Session</button></form>`))
		}))
		defer server.Close()
		p := testPortalForHost(t, server, server.Client())
		result, err := p.EndSessionOutcome(context.Background())
		if err != nil || result != EndSessionRequested {
			t.Fatalf("result=%q err=%v", result, err)
		}
	})
}

func TestEndSessionRejectsCrossHostRedirect(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "https://evil.example/logout")
		w.WriteHeader(http.StatusFound)
	}))
	defer server.Close()
	p := testPortalForHost(t, server, server.Client())

	if err := p.EndSession(context.Background()); CodeOf(err) != CodeCrossHostRedirect {
		t.Fatalf("error code = %s, err=%v", CodeOf(err), err)
	}
}

func TestEndSessionRejectsUnsafeFormActions(t *testing.T) {
	var renderedAction string
	var postCalled bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			postCalled = true
		}
		w.Write([]byte(`<form id="servisUpdateForm" name="servisUpdateForm" action="` + renderedAction + `" method="post">
<input type="hidden" name="javax.faces.ViewState" value="view-state" />
<button id="servisUpdateForm:j_idt127" name="servisUpdateForm:j_idt127">Oturumu Sonlandır</button></form>`))
	}))
	defer server.Close()
	p := testPortalForHost(t, server, server.Client())

	host := server.Listener.Addr().String()
	unsafeActions := []string{
		"/logout",
		"/",
		"/other",
		"/index.html?x=1",
		"/index.html#x",
		"/index.html?",
		"https://evil.example/index.html",
		"https://" + host + "/logout",
		"https://" + host + "/",
		"https://" + host + ":444/index.html",
		"https://user@" + host + "/index.html",
		"http://" + host + "/index.html",
	}
	for _, action := range unsafeActions {
		t.Run(action, func(t *testing.T) {
			renderedAction = action
			postCalled = false
			if err := p.EndSession(context.Background()); err == nil {
				t.Fatalf("unsafe form action %q accepted", action)
			}
			if postCalled {
				t.Fatalf("unsafe form action %q received POST", action)
			}
		})
	}
}

func TestValidEndSessionFormURLAcceptsIndexHTML(t *testing.T) {
	base := mustParseURL(t, "https://wifi.gsb.gov.tr/index.html")
	for _, action := range []string{"https://wifi.gsb.gov.tr/index.html", "/index.html", "index.html", "https://wifi.gsb.gov.tr:443/index.html"} {
		target := base.ResolveReference(mustParseURL(t, action))
		if !validEndSessionFormURL(target, base) {
			t.Fatalf("safe action %q rejected", action)
		}
	}
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestEndSessionRejectsCrossHostFormAction(t *testing.T) {
	var postCalled bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			postCalled = true
		}
		w.Write([]byte(`<form id="servisUpdateForm" name="servisUpdateForm" action="https://evil.example/end" method="post">
<input type="hidden" name="javax.faces.ViewState" value="view-state" />
<button id="servisUpdateForm:j_idt127" name="servisUpdateForm:j_idt127">Oturumu Sonlandır</button></form>`))
	}))
	defer server.Close()
	p := testPortalForHost(t, server, server.Client())

	if err := p.EndSession(context.Background()); CodeOf(err) != CodeCrossHostRedirect {
		t.Fatalf("error code = %s, err=%v", CodeOf(err), err)
	}
	if postCalled {
		t.Fatal("cross-host form action must not receive ViewState")
	}
}

func testPortalForHost(t *testing.T, server *httptest.Server, client *http.Client) *Portal {
	t.Helper()
	host := server.Listener.Addr().String()
	cfg := testConfig("https://"+host+"/j_spring_security_check", "https://"+host+"/logout", "https://"+host+"/test")
	cfg.Timeout = 2 * time.Second
	p, err := NewWithClient(cfg, client)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
