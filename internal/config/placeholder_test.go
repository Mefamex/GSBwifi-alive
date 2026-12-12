package config

import "testing"

func TestIsPlaceholderSecretAcceptsRealPasswordsAndRejectsTemplates(t *testing.T) {
	accepted := []string{
		"P@ss<123>",
		"myxxxpass",
		"a<b",
		"xX9!secure",
	}
	for _, p := range accepted {
		if IsPlaceholderSecret(p) {
			t.Errorf("IsPlaceholderSecret(%q) = true, want false (valid password)", p)
		}
	}

	rejected := []string{
		"",
		"   ",
		"<sifre>",
		"<11-haneli-tc>",
		"BURAYA_SIFRENIZI_YAZIN",
		"CHANGE_ME",
		"YOUR_PASSWORD",
		"PLACEHOLDER",
		"XXX",
		"xxxxx",
	}
	for _, p := range rejected {
		if !IsPlaceholderSecret(p) {
			t.Errorf("IsPlaceholderSecret(%q) = false, want true (template placeholder)", p)
		}
	}
}
