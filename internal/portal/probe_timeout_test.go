package portal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A logged-out network may never answer the probe. Waiting the full portal
// timeout there only delays the login.
func TestProbeGivesUpBeforePortalTimeout(t *testing.T) {
	silent := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer silent.Close()
	cfg := testConfig("https://portal.invalid/login", "", silent.URL+"/generate_204")
	cfg.Timeout = 5 * time.Second
	p, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if p.probeTimeout != defaultProbeTimeout || defaultProbeTimeout >= defaultTimeout {
		t.Fatalf("probe timeout = %v, want a default below %v", p.probeTimeout, defaultTimeout)
	}
	p.probeTimeout = 100 * time.Millisecond
	started := time.Now()
	_, err = p.CheckInternet(context.Background())
	if CodeOf(err) != CodeTimeout {
		t.Fatalf("code = %s, want timeout (the silent-network login depends on it)", CodeOf(err))
	}
	if took := time.Since(started); took > 2*time.Second {
		t.Fatalf("probe took %v", took)
	}
}
