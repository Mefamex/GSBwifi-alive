package portal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestReachable(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		want    ErrorCode
	}{
		{"login page", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }, CodeNone},
		{"same-host redirect", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/login.html", http.StatusFound)
		}, CodeNone},
		{"cross-host redirect", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://evil.example/login", http.StatusFound)
		}, CodeCrossHostRedirect},
		{"server error", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }, CodeHTTPError},
		{"silent", func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, CodeTimeout},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/" || r.URL.RawQuery != "" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				tc.handler(w, r)
			}))
			defer server.Close()
			cfg := testConfig(server.URL+"/j_spring_security_check?x=1", "", "http://probe.example/generate_204")
			cfg.Timeout = 500 * time.Millisecond
			p, err := NewWithClient(cfg, server.Client())
			if err != nil {
				t.Fatal(err)
			}
			if got := CodeOf(p.Reachable(context.Background())); got != tc.want {
				t.Fatalf("code = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReachableRequiresHTTPS(t *testing.T) {
	p, err := New(testConfig("http://portal.example/login", "", "http://probe.example/generate_204"))
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Reachable(context.Background()); CodeOf(err) != CodeHTTPError {
		t.Fatalf("err = %v, want http_error", err)
	}
}

// A mixed failure is not a silent network: timeout is reported only when every
// probe timed out, whatever the order of the URLs.
func TestCheckInternetMultiURLTimeoutOnlyWhenAllTimeOut(t *testing.T) {
	silent := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer silent.Close()
	foreign := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://other.example/login", http.StatusFound)
	}))
	defer foreign.Close()

	for name, tc := range map[string]struct {
		urls []string
		want ErrorCode
	}{
		"all silent":    {[]string{silent.URL, silent.URL}, CodeTimeout},
		"silent last":   {[]string{foreign.URL, silent.URL}, CodeCrossHostRedirect},
		"silent before": {[]string{silent.URL, foreign.URL}, CodeCrossHostRedirect},
	} {
		t.Run(name, func(t *testing.T) {
			p, err := New(Config{LoginURL: "https://portal.example/login", TestURLs: tc.urls, Timeout: 200 * time.Millisecond})
			if err != nil {
				t.Fatal(err)
			}
			_, err = p.CheckInternet(context.Background())
			if CodeOf(err) != tc.want {
				t.Fatalf("code = %q, want %q", CodeOf(err), tc.want)
			}
		})
	}
}
