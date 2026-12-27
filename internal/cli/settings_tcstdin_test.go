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
	var out, errOut bytes.Buffer
	code := setCredentials(append([]string{"--config", cfg}, args...), file, &out, &errOut)
	paths, err := resolvePaths(cfg)
	if err != nil {
		t.Fatal(err)
	}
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
	for name, tc := range map[string]struct {
		input string
		args  []string
	}{
		"empty line":   {"\nGizliParola1\n", []string{"--tc-stdin", "--password-stdin"}},
		"no password":  {validTC + "\n", []string{"--tc-stdin", "--password-stdin"}},
		"both sources": {validTC + "\n", []string{"--tc", validTC, "--tc-stdin"}},
	} {
		code, output, env := runSetWithStdin(t, tc.input, tc.args...)
		if code == exitOK || env["GSBWIFI_TC_KIMLIK"] != "" {
			t.Fatalf("%s: accepted (%d): %s", name, code, output)
		}
	}
}
