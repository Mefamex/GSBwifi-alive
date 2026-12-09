package cli

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	info := func(v string) func() (*debug.BuildInfo, bool) {
		return func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{Main: debug.Module{Version: v}}, true
		}
	}
	none := func() (*debug.BuildInfo, bool) { return nil, false }

	cases := []struct {
		name     string
		injected string
		build    func() (*debug.BuildInfo, bool)
		want     string
	}{
		{"ldflags wins", "v0.2.0", info("v0.1.0"), "v0.2.0"},
		{"go install module version", "dev", info("v0.1.3"), "v0.1.3"},
		{"empty injected uses build info", "", info("v0.1.3"), "v0.1.3"},
		{"devel build stays dev", "dev", info("(devel)"), "dev"},
		{"no build info", "", none, "dev"},
	}
	for _, tc := range cases {
		if got := resolveVersion(tc.injected, tc.build); got != tc.want {
			t.Errorf("%s: resolveVersion(%q) = %q, want %q", tc.name, tc.injected, got, tc.want)
		}
	}
}
