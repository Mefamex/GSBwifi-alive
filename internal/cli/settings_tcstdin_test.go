package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
)

func runSetWithStdin(t *testing.T, input string, args ...string) (int, string, map[string]string) {
	t.Helper()
	return runSetWithStored(t, "", input, args...)
}

// runSetWithStored is runSetWithStdin with an .env file already in place.
func runSetWithStored(t *testing.T, stored, input string, args ...string) (int, string, map[string]string) {
	t.Helper()
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.yaml")
	in := filepath.Join(dir, "stdin")
	if err := os.WriteFile(in, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(in)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	paths, err := resolvePaths(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if stored != "" {
		if err := os.MkdirAll(paths.ConfigDir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(paths.EnvFile, []byte(stored), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	code := setCredentials(append([]string{"--config", cfg}, args...), file, &out, &errOut)
	data, _ := os.ReadFile(paths.EnvFile)
	return code, out.String() + errOut.String(), config.ParseDotEnv(string(data))
}

func TestSettingsSetReadsTCAndPasswordFromStdin(t *testing.T) {
	validTC := testValidTC(t)
	code, output, env := runSetWithStdin(t, validTC+"\nGizliParola1\n", "--tc-stdin", "--password-stdin")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, output)
	}
	if env["GSBWIFI_TC_KIMLIK"] != validTC || env["GSBWIFI_SIFRE"] != "GizliParola1" {
		t.Fatal("stdin values were not saved")
	}
	if strings.Contains(output, validTC) || strings.Contains(output, "GizliParola1") {
		t.Fatal("secret echoed in output")
	}
}

func TestSettingsSetTCStdinRejectsBadInput(t *testing.T) {
	validTC := testValidTC(t)
	// Values are already stored: a dropped guard would silently reuse them
	// instead of failing on "both required".
	stored := "GSBWIFI_TC_KIMLIK=" + validTC + "\nGSBWIFI_SIFRE=EskiParola1\n"
	for name, tc := range map[string]struct {
		input, want string
		args        []string
	}{
		"empty line":   {"\nGizliParola1\n", "TC satırı boş", []string{"--tc-stdin", "--password-stdin"}},
		"no password":  {validTC + "\n", "stdin okunamadı", []string{"--tc-stdin", "--password-stdin"}},
		"both sources": {validTC + "\n", "birlikte kullanılamaz", []string{"--tc", validTC, "--tc-stdin"}},
	} {
		code, output, env := runSetWithStored(t, stored, tc.input, tc.args...)
		if code == exitOK || !strings.Contains(output, tc.want) || env["GSBWIFI_SIFRE"] != "EskiParola1" {
			t.Fatalf("%s: exit %d, want error %q and an unchanged file: %s", name, code, tc.want, output)
		}
	}
}

func TestSettingsSetStdinLineEndings(t *testing.T) {
	validTC := testValidTC(t)
	for name, input := range map[string]string{
		"crlf":             validTC + "\r\nGizliParola1\r\n",
		"no final newline": validTC + "\nGizliParola1",
		"utf-8 bom":        "\uFEFF" + validTC + "\nGizliParola1\n",
	} {
		code, output, env := runSetWithStdin(t, input, "--tc-stdin", "--password-stdin")
		if code != exitOK || env["GSBWIFI_TC_KIMLIK"] != validTC || env["GSBWIFI_SIFRE"] != "GizliParola1" {
			t.Fatalf("%s: exit %d: %s", name, code, output)
		}
	}
}

func TestSettingsSetTCStdinAloneKeepsPassword(t *testing.T) {
	validTC := testValidTC(t)
	code, output, env := runSetWithStored(t, "GSBWIFI_SIFRE=EskiParola1\n", validTC+"\n", "--tc-stdin")
	if code != exitOK || env["GSBWIFI_TC_KIMLIK"] != validTC || env["GSBWIFI_SIFRE"] != "EskiParola1" {
		t.Fatalf("exit %d: %s", code, output)
	}
}
