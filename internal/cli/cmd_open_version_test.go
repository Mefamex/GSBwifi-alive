package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestCmdOpenTargetsAndErrors(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	t.Setenv("APPDATA", tmp)
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("XDG_STATE_HOME", tmp)

	var opened []string
	orig := openDirFn
	openDirFn = func(p string) error {
		opened = append(opened, p)
		return nil
	}
	t.Cleanup(func() { openDirFn = orig })

	for _, args := range [][]string{{"open"}, {"open", "logs"}, {"open", "state"}} {
		var out, errOut bytes.Buffer
		if code := Main("test", args, &out, &errOut); code != exitOK {
			t.Fatalf("%v exited %d: %s", args, code, errOut.String())
		}
	}
	if len(opened) != 3 {
		t.Fatalf("opened %d paths, want 3: %v", len(opened), opened)
	}
	if filepath.Base(opened[1]) != "logs" && !strings.Contains(strings.ToLower(opened[1]), "log") {
		t.Fatalf("logs target unexpected: %q", opened[1])
	}

	var out, errOut bytes.Buffer
	if code := Main("test", []string{"open", "bogus"}, &out, &errOut); code == exitOK {
		t.Fatal("open bogus should fail")
	}
}

func TestCmdVersionJSONAndCheck(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	t.Setenv("APPDATA", tmp)
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("XDG_STATE_HOME", tmp)

	var out, errOut bytes.Buffer
	if code := Main("v0.1.3", []string{"version", "--json"}, &out, &errOut); code != exitOK {
		t.Fatalf("version --json exited %d: %s", code, errOut.String())
	}
	var payload versionJSON
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal version --json: %v", err)
	}
	if payload.Version != "v0.1.3" || payload.OS == "" || payload.Arch == "" {
		t.Fatalf("unexpected version --json payload: %+v", payload)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v0.2.0","html_url":"https://example.invalid/release/v0.2.0"}`))
	}))
	defer srv.Close()
	t.Setenv("GSBWIFI_UPDATE_URL", srv.URL)

	out.Reset()
	errOut.Reset()
	if code := Main("v0.1.3", []string{"version", "--check", "--json"}, &out, &errOut); code != exitOK {
		t.Fatalf("version --check --json exited %d: %s", code, errOut.String())
	}
	var withUpd versionJSON
	if err := json.Unmarshal(out.Bytes(), &withUpd); err != nil {
		t.Fatalf("unmarshal version --check --json: %v", err)
	}
	if withUpd.Update == nil || !withUpd.Update.UpdateAvailable || withUpd.Update.Latest != "v0.2.0" {
		t.Fatalf("unexpected update result: %+v", withUpd.Update)
	}
}

func TestSuggestCommandEditDistanceAndUsageListsQuotaAndOpen(t *testing.T) {
	cases := map[string]string{
		"statuz": "status",
		"chek":   "check",
		"qouta":  "quota",
		"opne":   "open",
		"ver":    "version",
		"zzzzzz": "",
	}
	for in, want := range cases {
		if got := suggestCommand(in); got != want {
			t.Errorf("suggestCommand(%q) = %q, want %q", in, got, want)
		}
	}

	var out bytes.Buffer
	printUsage(&out)
	text := out.String()
	for _, cmd := range []string{"quota", "open"} {
		if !strings.Contains(text, "  "+cmd+" ") {
			t.Errorf("printUsage output missing command %q", cmd)
		}
	}
}
