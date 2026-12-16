package cli

import (
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
)

// The CLI must not shorten the portal client's documented default timeout.
func TestPortalConfigKeepsClientTimeoutDefault(t *testing.T) {
	if got := portalConfig(config.Defaults()).Timeout; got != 0 {
		t.Fatalf("Timeout = %v, want 0 (portal package default)", got)
	}
}
