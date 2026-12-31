package cli

import (
	"slices"
	"testing"
)

func TestInteractiveSetupArgsIncludesConfigPath(t *testing.T) {
	if got := interactiveSetupArgs(""); !slices.Equal(got, []string{"set"}) {
		t.Fatalf("empty configPath: got %v", got)
	}
	if got := interactiveSetupArgs("/custom/config.yaml"); !slices.Equal(got, []string{"set", "--config", "/custom/config.yaml"}) {
		t.Fatalf("custom configPath: got %v", got)
	}
}

func TestShouldHandoffRespectsStopAndSignal(t *testing.T) {
	if !shouldHandoff(true, false, false) {
		t.Fatal("expected handoff when requested and neither signal nor stop happened")
	}
	if shouldHandoff(false, false, false) {
		t.Fatal("must not handoff when handoff flag is false")
	}
	if shouldHandoff(true, true, false) {
		t.Fatal("must not handoff after OS signal")
	}
	if shouldHandoff(true, false, true) {
		t.Fatal("must not handoff after stop/replace request")
	}
}
