package daemon

import (
	"context"
	"testing"
	"time"
)

func TestLongHorizonSilentProbeRateLimitAndReset(t *testing.T) {
	net := newSilentNetwork(t)
	net.loginOpens.Store(false)
	d, now := net.daemon(t)

	// Simulate 2 hours of 5-minute ticks while the probe stays silent and
	// logins do not restore internet. After 3 logins, A-3 caps at 1 per 15m.
	for i := 0; i < 24; i++ {
		_ = d.Cycle(context.Background())
		*now = now.Add(5 * time.Minute)
	}
	got := net.loginCalls.Load()
	if got < 4 || got > 11 {
		t.Fatalf("2h silent-probe loginCalls = %d, want bounded [4..11] (3 initial + <=1 per 15m)", got)
	}

	// Once internet comes back, silentLogins resets.
	net.online.Store(true)
	st := d.Cycle(context.Background())
	if st.State != "connected" {
		t.Fatalf("Cycle online state = %q, want connected", st.State)
	}
	if d.silentLogins != 0 {
		t.Fatalf("silentLogins = %d after online recovery, want 0", d.silentLogins)
	}
}
