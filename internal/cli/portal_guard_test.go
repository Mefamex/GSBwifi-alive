package cli

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A portal client built with portal.New directly has its own transport and
// would bypass the loopback guard in main_test.go. Production code must go
// through the newPortalClient seam (a bare function value, never a call).
func TestNoDirectPortalNewCallsInProductionFiles(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for i, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, "portal.New(") {
				t.Errorf("%s:%d calls portal.New directly; use newPortalClient", name, i+1)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no production files were checked")
	}
}

// The guard transport must ignore HTTP(S)_PROXY: with a proxy on loopback the
// dial target would be loopback and a leak would go unrecorded.
func TestLoopbackOnlyTransportIgnoresProxyAndRefusesRemoteDial(t *testing.T) {
	transport := loopbackOnlyTransport()
	if transport.Proxy != nil {
		t.Fatal("guard transport must not use a proxy")
	}

	leakMu.Lock()
	before := len(leaks)
	leakMu.Unlock()

	req, err := http.NewRequest(http.MethodGet, "http://203.0.113.1/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := transport.RoundTrip(req); err == nil {
		_ = resp.Body.Close()
		t.Fatal("request to a non-loopback address must be refused")
	}

	// The refusal is the expected outcome here: take it back out of the
	// record so that it does not fail the whole run.
	leakMu.Lock()
	defer leakMu.Unlock()
	if len(leaks) != before+1 || !strings.Contains(leaks[len(leaks)-1], "203.0.113.1:80") {
		t.Fatalf("refused dial was not recorded: %v", leaks[before:])
	}
	leaks = leaks[:before]
}
