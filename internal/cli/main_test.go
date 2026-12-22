package cli

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// Tests in this package must never reach a real host. Two guards enforce it:
// the default portal client constructor dials loopback only, and the
// default HTTP transport (used by the update check) refuses non-loopback
// dials. Every refusal is recorded and fails the whole run, so a leak cannot
// pass silently even if the code under test swallows the error.
var (
	leakMu sync.Mutex
	leaks  []string
)

func recordLeak(what string) {
	leakMu.Lock()
	defer leakMu.Unlock()
	leaks = append(leaks, what)
}

func isLoopbackHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func loopbackOnlyTransport() *http.Transport {
	var dialer net.Dialer
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// A proxy on loopback would hide a leak: the dial target is the proxy.
	transport.Proxy = nil
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if !isLoopbackHost(addr) {
			recordLeak("dial " + addr)
			return nil, fmt.Errorf("test guard: refusing non-loopback dial to %s", addr)
		}
		return dialer.DialContext(ctx, network, addr)
	}
	return transport
}

// guardedPortalClient is the default newPortalClient in tests: a real portal
// client whose transport only dials loopback addresses.
func guardedPortalClient(cfg portal.Config) (*portal.Portal, error) {
	return portal.NewWithClient(cfg, &http.Client{Transport: loopbackOnlyTransport()})
}

func TestMain(m *testing.M) {
	newPortalClient = guardedPortalClient
	http.DefaultTransport = loopbackOnlyTransport()

	code := m.Run()
	if len(leaks) > 0 {
		fmt.Fprintf(os.Stderr, "FAIL: tests tried to reach non-loopback hosts: %v\n", leaks)
		code = 1
	}
	os.Exit(code)
}
