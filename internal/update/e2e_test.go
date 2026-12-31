package update

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// The end-to-end test builds the real program (tag gsbwifi_testupdate, see
// testhooks.go), serves signed releases on loopback and lets `run` update
// itself. HOME and all settings are temporary.

const crashingProgram = `package main

import ("fmt"; "os"; "strconv")

var version, code string

func main() {
	switch os.Args[1] {
	case "version":
		fmt.Println("gsbwifi-alive " + version)
	case "self-test":
		fmt.Println("{\"ok\": true}")
	default:
		n, _ := strconv.Atoi(code)
		os.Exit(n)
	}
}
`

type e2e struct {
	t        *testing.T
	exe      string
	stateDir string
	env      []string
	mu       sync.Mutex
	tag      string
	files    map[string][]byte
	out      syncBuffer
	cmd      *exec.Cmd
	exited   chan struct{}
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func goBuild(t *testing.T, args ...string) []byte {
	t.Helper()
	out := filepath.Join(t.TempDir(), "program.exe")
	cmd := exec.Command("go", append([]string{"build", "-o", out}, args...)...)
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, msg)
	}
	return []byte(readFile(t, out))
}

func buildReal(t *testing.T, version string) []byte {
	return goBuild(t, "-tags", "gsbwifi_testupdate", "-ldflags",
		"-s -w -X main.version="+version+" -X github.com/Mefamex/GSBwifi-alive/internal/update.official=true",
		"../../cmd/gsbwifi-alive")
}

// buildCrashing makes a version that passes every check and ends `run` with code.
func buildCrashing(t *testing.T, version, code string) []byte {
	src := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(src, []byte(crashingProgram), 0o600); err != nil {
		t.Fatal(err)
	}
	return goBuild(t, "-ldflags", "-X main.version="+version+" -X main.code="+code, src)
}

func newE2E(t *testing.T, program []byte) *e2e {
	t.Helper()
	root := t.TempDir()
	e := &e2e{t: t, exe: filepath.Join(root, "bin", "gsbwifi-alive"), files: map[string][]byte{}}
	if runtime.GOOS == "windows" {
		e.exe += ".exe"
	}
	if err := os.MkdirAll(filepath.Dir(e.exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.exe, program, 0o755); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(e.serve))
	t.Cleanup(srv.Close)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GSBWIFI_") {
			e.env = append(e.env, kv)
		}
	}
	for _, name := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "XDG_STATE_HOME"} {
		e.env = append(e.env, name+"="+filepath.Join(root, "home"))
	}
	e.env = append(e.env,
		"GSBWIFI_TC_KIMLIK="+"100000001"+"46", // split: no valid number in the file
		"GSBWIFI_SIFRE=test", "GSBWIFI_CHECK_INTERVAL=5",
		"GSBWIFI_TEST_URL="+srv.URL+"/generate_204",
		"GSBWIFI_LOGIN_URL=https://127.0.0.1:1/j_spring_security_check",
		"GSBWIFI_LOGOUT_URL=https://127.0.0.1:1/logout",
		"GSBWIFI_TESTHOOK_ENDPOINT="+srv.URL+"/latest",
		"GSBWIFI_TESTHOOK_SIGNER="+base64.StdEncoding.EncodeToString(testPublicBlob()))
	var paths plugin.Paths
	if err := json.Unmarshal([]byte(e.command("paths", "--json")), &paths); err != nil {
		t.Fatal(err)
	}
	e.stateDir = paths.StateDir
	return e
}

func (e *e2e) serve(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	defer e.mu.Unlock()
	switch name := strings.TrimPrefix(r.URL.Path, "/"); name {
	case "generate_204":
		w.WriteHeader(http.StatusNoContent)
	case "latest":
		rel := releaseWithAssets{TagName: e.tag}
		for file := range e.files {
			rel.Assets = append(rel.Assets, releaseAsset{Name: file, BrowserDownloadURL: "http://" + r.Host + "/" + file})
		}
		_ = json.NewEncoder(w).Encode(rel)
	default:
		if data, ok := e.files[name]; ok {
			_, _ = w.Write(data)
			return
		}
		http.NotFound(w, r)
	}
}

// publish makes program the latest release and lifts the daily limit.
func (e *e2e) publish(tag string, program []byte) {
	e.t.Helper()
	asset := expectedAssetName(tag, runtime.GOOS, runtime.GOARCH)
	archive := buildTarGz
	name := "gsbwifi-alive"
	if runtime.GOOS == "windows" {
		archive, name = buildZip, "gsbwifi-alive.exe"
	}
	data := archive(e.t, name, program)
	sums := fmt.Appendf(nil, "%x  %s\n", sha256.Sum256(data), asset)
	e.mu.Lock()
	e.tag = tag
	e.files = map[string][]byte{asset: data, checksumsName: sums, signatureName: signForTest(sums)}
	e.mu.Unlock()
	_ = os.Remove(filepath.Join(e.stateDir, soakName))
}

func (e *e2e) command(args ...string) string {
	e.t.Helper()
	cmd := exec.Command(e.exe, args...)
	cmd.Env = e.env
	out, err := cmd.Output()
	if err != nil {
		e.t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return string(out)
}

func (e *e2e) startRun() {
	e.t.Helper()
	e.cmd = exec.Command(e.exe, "run")
	e.cmd.Env, e.cmd.Stdout, e.cmd.Stderr = e.env, &e.out, &e.out
	if err := e.cmd.Start(); err != nil {
		e.t.Fatal(err)
	}
	e.exited = make(chan struct{})
	go func() {
		_ = e.cmd.Wait() // returns only when no child holds the output any more
		close(e.exited)
	}()
	e.t.Cleanup(func() {
		_ = e.cmd.Process.Kill()
		<-e.exited
	})
}

func (e *e2e) waitFor(what string, ok func() bool) {
	e.t.Helper()
	for deadline := time.Now().Add(120 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if ok() {
			return
		}
	}
	logs, _ := filepath.Glob(filepath.Join(filepath.Dir(e.stateDir), "*", "logs", "*.log"))
	for _, path := range logs {
		e.t.Log(readFile(e.t, path))
	}
	e.t.Fatalf("timed out: %s\noutput:\n%s", what, e.out.String())
}

func (e *e2e) running(version string) func() bool {
	return func() bool {
		st, err := plugin.ReadStatus(e.stateDir)
		_, held := plugin.LockHeld(e.stateDir)
		return err == nil && held && st.Running && st.Version == version && st.Details.InternetOnline
	}
}

func (e *e2e) stopAndExpectExit0() {
	e.t.Helper()
	e.command("stop")
	select {
	case <-e.exited:
	case <-time.After(20 * time.Second):
		e.t.Fatalf("`stop` left a process behind; output:\n%s", e.out.String())
	}
	if code := e.cmd.ProcessState.ExitCode(); code != 0 {
		e.t.Fatalf("exit code %d after stop; output:\n%s", code, e.out.String())
	}
}

func TestRealProgramUpdatesItself(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program")
	}
	v1, v2, v3 := buildReal(t, "v0.9.1"), buildReal(t, "v0.9.2"), buildReal(t, "v0.9.3")

	t.Run("two updates in one window", func(t *testing.T) {
		e := newE2E(t, v1)
		e.publish("v0.9.2", v2)
		e.startRun()
		e.waitFor("v0.9.2 running", e.running("v0.9.2"))
		e.waitFor("v0.9.2 confirmed", func() bool { _, p := LoadPending(e.stateDir); return !p })

		e.publish("v0.9.3", v3)
		e.waitFor("v0.9.3 running", e.running("v0.9.3"))
		e.waitFor("v0.9.3 confirmed", func() bool { _, p := LoadPending(e.stateDir); return !p })
		e.stopAndExpectExit0()
		if out := e.command("version"); !strings.HasPrefix(out, "gsbwifi-alive v0.9.3\n") {
			t.Fatalf("installed: %s", out)
		}
		if _, err := os.Stat(filepath.Join(e.stateDir, "run.lock.restart")); !os.IsNotExist(err) {
			t.Fatalf("restart mark left behind: %v", err)
		}
	})

	t.Run("crashing version is undone", func(t *testing.T) {
		e := newE2E(t, v1)
		e.publish("v0.9.2", buildCrashing(t, "v0.9.2", "2"))
		e.startRun()
		e.waitFor("rollback", func() bool { return strings.Contains(e.out.String(), "v0.9.1 sürümüne dönüldü") })
		e.waitFor("v0.9.1 running again", e.running("v0.9.1"))
		if !isBlacklisted(e.stateDir, "v0.9.2") {
			t.Fatal("v0.9.2 must be blacklisted")
		}
		// The failed version stays out even when the next check is due.
		_ = os.Remove(filepath.Join(e.stateDir, soakName))
		e.waitFor("next check", func() bool { _, err := os.Stat(filepath.Join(e.stateDir, soakName)); return err == nil })
		time.Sleep(time.Second)
		if !e.running("v0.9.1")() || strings.Count(e.out.String(), "Güncelleniyor") != 1 {
			t.Fatalf("blacklisted version was tried again:\n%s", e.out.String())
		}
		e.stopAndExpectExit0()
	})

	t.Run("version that rejects valid settings is undone", func(t *testing.T) {
		e := newE2E(t, v1)
		e.publish("v0.9.2", buildCrashing(t, "v0.9.2", "77"))
		e.startRun()
		e.waitFor("rollback", func() bool { return strings.Contains(e.out.String(), "v0.9.1 sürümüne dönüldü") })
		e.waitFor("v0.9.1 running again", e.running("v0.9.1"))
		if !isBlacklisted(e.stateDir, "v0.9.2") {
			t.Fatal("v0.9.2 must be blacklisted")
		}
		e.stopAndExpectExit0()
	})

	t.Run("killed supervisor leaves nothing running", func(t *testing.T) {
		e := newE2E(t, v1)
		e.publish("v0.9.2", v2)
		e.startRun()
		e.waitFor("v0.9.2 running", e.running("v0.9.2"))
		if err := e.cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		e.waitFor("the new version to end", func() bool { return plugin.LockFree(e.stateDir) })
	})

	t.Run("settings changed while running", func(t *testing.T) {
		e := newE2E(t, v1)
		e.publish("v0.9.1", v1)
		e.startRun()
		e.waitFor("v0.9.1 running", e.running("v0.9.1"))
		checked := func() bool { _, err := os.Stat(filepath.Join(e.stateDir, soakName)); return err == nil }
		e.waitFor("a check", checked)

		e.command("settings", "set", "auto_update", "false")
		time.Sleep(time.Second) // a check under way ends
		e.publish("v0.9.2", v2)
		time.Sleep(3 * time.Second)
		if checked() || !e.running("v0.9.1")() {
			t.Fatalf("opt-out ignored by the running program:\n%s", e.out.String())
		}

		// Invalid settings must neither end the session nor blame v0.9.2.
		var paths plugin.Paths
		if err := json.Unmarshal([]byte(e.command("paths", "--json")), &paths); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(paths.ConfigFile, []byte("check_interval: soon\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Second)
		if !e.running("v0.9.1")() || isBlacklisted(e.stateDir, "v0.9.2") {
			t.Fatalf("invalid settings hurt the session:\n%s", e.out.String())
		}

		if err := os.WriteFile(paths.ConfigFile, []byte("auto_update: true\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		e.waitFor("v0.9.2 running", e.running("v0.9.2"))
		e.stopAndExpectExit0()
	})

	t.Run("setting off only tells", func(t *testing.T) {
		e := newE2E(t, v1)
		e.env = append(e.env, "GSBWIFI_AUTO_UPDATE=false", "GSBWIFI_UPDATE_CHECK=false")
		e.publish("v0.9.2", v2)
		e.startRun()
		e.waitFor("v0.9.1 running", e.running("v0.9.1"))
		time.Sleep(2 * time.Second)
		if _, err := os.Stat(filepath.Join(e.stateDir, soakName)); !os.IsNotExist(err) {
			t.Fatal("the automatic check ran although it is off")
		}
		// --apply works without the wait and leaves the running window alone.
		if out := e.command("update", "--apply"); !strings.Contains(out, "Güncellendi: v0.9.1 -> v0.9.2") {
			t.Fatalf("--apply: %s", out)
		}
		if !e.running("v0.9.1")() {
			t.Fatal("--apply must not stop the running window")
		}
		if got := binaryVersion(t.Context(), e.exe+".old-0.9.1"); got != "v0.9.1" {
			t.Fatalf("backup is %q", got)
		}
		e.stopAndExpectExit0()
	})
}
