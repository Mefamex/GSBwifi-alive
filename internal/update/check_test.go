package update

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		current string
		latest  string
		want    bool
	}{
		{"v0.1.2", "v0.1.3", true},
		{"v0.1.3", "v0.1.3", false},
		{"v0.2.0", "v0.1.9", false},
		{"dev", "v9.9.9", false},
		{"v0.1.2", "v0.2.0-rc1", false},
		{"v0.1.2-rc1", "v0.1.2", true},
		{"v0.1.2-3-gabc1234", "v0.1.2", false},
		{"v0.1.3-4-gb5ef9d7", "v0.1.3", false},
		{"v0.1.3-4-gb5ef9d7-dirty", "v0.1.3", false},
		{"v0.1.3-dirty", "v0.1.3", false},
		{"v0.1.3-4-gb5ef9d7", "v0.1.4", true},
		{"0.1.2", "v0.1.3", true},
	}
	for _, tc := range cases {
		if got := Newer(tc.current, tc.latest); got != tc.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", tc.current, tc.latest, got, tc.want)
		}
	}
}

func fixedNow(at time.Time) func() time.Time {
	return func() time.Time { return at }
}

func newUpdateServer(t *testing.T, status int, body string) (*httptest.Server, *int32) {
	t.Helper()
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func TestCheckReportsNewerRelease(t *testing.T) {
	server, _ := newUpdateServer(t, http.StatusOK, `{"tag_name":"v0.2.0","html_url":"https://example.test/r"}`)
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

	res := Check(context.Background(), Options{
		Current:  "v0.1.2",
		CacheDir: t.TempDir(),
		URL:      server.URL,
		Client:   server.Client(),
		Now:      fixedNow(now),
	})

	if res.Error != "" {
		t.Fatalf("unexpected error: %s", res.Error)
	}
	wantURL := "https://github.com/Mefamex/GSBwifi-alive/releases/tag/v0.2.0"
	if !res.UpdateAvailable || res.Latest != "v0.2.0" || res.URL != wantURL || res.Cached {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestCheckUsesCacheWithin24h(t *testing.T) {
	server, calls := newUpdateServer(t, http.StatusOK, `{"tag_name":"v0.2.0"}`)
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	opts := Options{
		Current:  "v0.1.2",
		CacheDir: t.TempDir(),
		URL:      server.URL,
		Client:   server.Client(),
		Now:      fixedNow(now),
	}

	_ = Check(context.Background(), opts)
	if got := atomic.LoadInt32(calls); got != 1 {
		t.Fatalf("first call made %d requests, want 1", got)
	}

	opts.Now = fixedNow(now.Add(time.Hour))
	res := Check(context.Background(), opts)
	if got := atomic.LoadInt32(calls); got != 1 {
		t.Fatalf("cached call made %d requests, want 1", got)
	}
	if !res.Cached {
		t.Fatalf("expected cached result: %+v", res)
	}
}

func TestCheckForceBypassesCache(t *testing.T) {
	server, calls := newUpdateServer(t, http.StatusOK, `{"tag_name":"v0.2.0"}`)
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	opts := Options{
		Current:  "v0.1.2",
		CacheDir: t.TempDir(),
		URL:      server.URL,
		Client:   server.Client(),
		Now:      fixedNow(now),
	}

	_ = Check(context.Background(), opts)
	opts.Force = true
	_ = Check(context.Background(), opts)
	if got := atomic.LoadInt32(calls); got != 2 {
		t.Fatalf("force call made %d requests, want 2", got)
	}
}

func TestCheckSilentOnPortalHTML(t *testing.T) {
	server, _ := newUpdateServer(t, http.StatusOK, `<html>login</html>`)
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

	res := Check(context.Background(), Options{
		Current:  "v0.1.2",
		CacheDir: t.TempDir(),
		URL:      server.URL,
		Client:   server.Client(),
		Now:      fixedNow(now),
	})

	if res.Error == "" {
		t.Fatal("expected an error for an HTML response")
	}
	if res.UpdateAvailable {
		t.Fatalf("HTML response must not report an update: %+v", res)
	}
}

func TestCheckSilentOn403(t *testing.T) {
	server, calls := newUpdateServer(t, http.StatusForbidden, `forbidden`)
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	opts := Options{
		Current:  "v0.1.2",
		CacheDir: t.TempDir(),
		URL:      server.URL,
		Client:   server.Client(),
		Now:      fixedNow(now),
	}

	res := Check(context.Background(), opts)
	if !strings.Contains(res.Error, "status 403") {
		t.Fatalf("expected status 403 error, got %q", res.Error)
	}

	opts.Now = fixedNow(now.Add(time.Hour))
	_ = Check(context.Background(), opts)
	if got := atomic.LoadInt32(calls); got != 1 {
		t.Fatalf("failure cache did not suppress retry: %d requests", got)
	}
}
