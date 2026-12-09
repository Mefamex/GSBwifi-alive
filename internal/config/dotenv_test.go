package config

import "testing"

func TestDotEnvRoundTrip(t *testing.T) {
	values := []string{
		"plain",
		"with space",
		`pa ss#"word\sample`,
		"tab\there",
		"line\nbreak",
		" leading",
		"trailing ",
		"#hash-start",
		`back\\slash`,
		"",
		// Values carried over from the removed loose-parser round-trip test.
		`p@ss\word`,
		`ends-with\`,
		`\\double`,
		`three\\\backslashes`,
		`a\nb`,
		`quote"inside`,
		`pa ss#"word\sample`,
		"tab\tand\nnewline",
	}
	for _, v := range values {
		content := UpsertDotEnv("", map[string]string{"GSBWIFI_SIFRE": v, "GSBWIFI_TC_KIMLIK": "x"})
		got := ParseDotEnv(content)["GSBWIFI_SIFRE"]
		if got != v {
			t.Errorf("round trip %q -> %q (content %q)", v, got, content)
		}
	}
}

func TestParseDotEnvHandlesBOMExportAndComments(t *testing.T) {
	content := "\uFEFF# yorum\r\nexport GSBWIFI_LOG_LEVEL=debug\r\nGSBWIFI_SIFRE=abc # yorum\nBOZUK\n=bos\n"
	got := ParseDotEnv(content)
	if got["GSBWIFI_LOG_LEVEL"] != "debug" || got["GSBWIFI_SIFRE"] != "abc" {
		t.Fatalf("unexpected parse: %#v", got)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 keys, got %#v", got)
	}
}

func TestUpsertDotEnvKeepsCommentsAndUnknownKeys(t *testing.T) {
	original := "# not\nOTHER=1\nGSBWIFI_SIFRE=eski\n"
	out := UpsertDotEnv(original, map[string]string{"GSBWIFI_SIFRE": "yeni", "GSBWIFI_TC_KIMLIK": "t"})
	parsed := ParseDotEnv(out)
	if parsed["OTHER"] != "1" || parsed["GSBWIFI_SIFRE"] != "yeni" || parsed["GSBWIFI_TC_KIMLIK"] != "t" {
		t.Fatalf("unexpected: %q", out)
	}
	if out[:5] != "# not" {
		t.Fatalf("comment lost: %q", out)
	}
}
