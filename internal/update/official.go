package update

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// official is set to "true" only by .goreleaser.yaml for a real release. Every
// other build (make, go install, snapshot) may check for updates and run
// `update --apply`, but never replaces itself on its own.
var official = "false"

// Official reports whether this binary came from the release pipeline.
func Official() bool { return official == "true" }

// EndpointOverride returns the hidden GSBWIFI_UPDATE_URL used by tests. An
// official build ignores it.
func EndpointOverride() string {
	if Official() {
		return ""
	}
	return os.Getenv("GSBWIFI_UPDATE_URL")
}

// ExecutablePath returns target, or this program when target is empty, with
// symlinks resolved.
func ExecutablePath(target string) (string, error) {
	if target == "" {
		exe, err := os.Executable()
		if err != nil {
			return "", fmt.Errorf("resolve executable: %w", err)
		}
		target = exe
	}
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		return "", fmt.Errorf("resolve executable symlink: %w", err)
	}
	return resolved, nil
}

// managedDirs belong to package managers, which update their own files.
var managedDirs = []string{
	"/usr/bin/", "/usr/sbin/", "/bin/", "/sbin/", "/nix/store/", "/snap/", "/app/",
	"/opt/homebrew/", "/usr/local/cellar/",
	"c:/program files/", "c:/program files (x86)/", "c:/programdata/chocolatey/",
}

func isManagedPath(path string) bool {
	norm := strings.ToLower(strings.ReplaceAll(path, `\`, "/"))
	for _, dir := range managedDirs {
		if strings.HasPrefix(norm, dir) {
			return true
		}
	}
	return strings.Contains(norm, "/scoop/apps/")
}

// CanAutoUpdate reports whether this program may replace itself without being
// asked: an official build in a writable folder no package manager owns.
func CanAutoUpdate() bool {
	if !Official() {
		return false
	}
	exe, err := ExecutablePath("")
	return err == nil && !isManagedPath(exe) && dirWritable(filepath.Dir(exe))
}

func dirWritable(dir string) bool {
	probe, err := os.CreateTemp(dir, ".gsbwifi-alive-probe-*")
	if err != nil {
		return false
	}
	_ = probe.Close()
	return os.Remove(probe.Name()) == nil
}
