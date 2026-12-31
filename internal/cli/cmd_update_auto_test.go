package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/supervisor"
)

func TestGuardUpdateTranslatesInternalCodes(t *testing.T) {
	isolateEnvironment(t)
	var stdout, stderr bytes.Buffer
	for internal, public := range map[int]int{
		exitOK: exitOK, exitError: exitError, supervisor.ExitAlreadyRunning: exitError,
	} {
		if got := guardUpdate(func() int { return internal }, &stdout, &stderr); got != public {
			t.Errorf("code %d became %d, want %d", internal, got, public)
		}
	}
	t.Setenv("GSBWIFI_SUPERVISED", "1")
	if got := guardUpdate(func() int { return supervisor.ExitAlreadyRunning }, &stdout, &stderr); got != supervisor.ExitAlreadyRunning {
		t.Errorf("a supervised run must pass its code to the supervisor, got %d", got)
	}
}

func TestSecondRunStillExits1(t *testing.T) {
	configPath, stateDir := setupRunEnvironment(t, "")
	first := startRun("--config", configPath)
	meta := waitForInstance(t, stateDir, "")
	second := startRun("--config", configPath)
	if code := second.wait(t); code != exitError || !strings.Contains(second.stderr.String(), "zaten çalışıyor") {
		t.Fatalf("second run: exit %d, stderr %s", code, second.stderr.String())
	}
	requestStop(t, stateDir, meta.InstanceID)
	first.wait(t)
}

// While an update restarts the program nobody holds the lock for a moment.
// `stop` must end the next version instead of answering "not running".
func TestStopDuringUpdateRestart(t *testing.T) {
	configPath, stateDir := setupRunEnvironment(t, "")
	first := startRun("--config", configPath)
	requestStop(t, stateDir, waitForInstance(t, stateDir, "").InstanceID)
	first.wait(t)

	plugin.BeginRestart(stateDir)
	next := make(chan *runResult, 1)
	go func() {
		time.Sleep(300 * time.Millisecond)
		next <- startRun("--config", configPath)
	}()
	var stdout, stderr bytes.Buffer
	if code := cmdStop(nil, &stdout, &stderr); code != exitOK {
		t.Fatalf("stop: exit %d, %s%s", code, stdout.String(), stderr.String())
	}
	if code := (<-next).wait(t); code != exitOK {
		t.Fatalf("next version: exit %d", code)
	}
	if plugin.Restarting(stateDir) {
		t.Fatal("restart mark must be gone once the next version holds the lock")
	}
}

func TestSelfTestCommand(t *testing.T) {
	isolateEnvironment(t)
	withVersion(t, "v1.2.3")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"self-test", "--json"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	var report struct {
		OK      bool   `json:"ok"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil || !report.OK || report.Version != "v1.2.3" {
		t.Fatalf("report %s: %v", stdout.String(), err)
	}
}
