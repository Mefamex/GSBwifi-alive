//go:build linux

package netinfo

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func platformCurrentSSID(ctx context.Context) (string, error) {
	// --rescan no avoids triggering an active 3-4s Wi-Fi scan on every keep-alive cycle.
	if out, err := run(ctx, "nmcli", "-t", "-f", "active,ssid", "dev", "wifi", "list", "--rescan", "no"); err == nil {
		if ssid := parseNMCLIActiveSSID(string(out)); ssid != "" {
			return ssid, nil
		}
	}

	for _, iface := range wirelessInterfaces() {
		if out, err := run(ctx, "iw", "dev", iface, "link"); err == nil {
			if ssid := parseIWLinkSSID(string(out)); ssid != "" {
				return ssid, nil
			}
		}
	}

	if out, err := run(ctx, "iwgetid", "-r"); err == nil {
		ssid := strings.TrimSpace(string(out))
		if ssid != "" {
			return ssid, nil
		}
	}

	return "", ErrNotConnected
}

func wirelessInterfaces() []string {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return nil
	}
	var ifaces []string
	for _, entry := range entries {
		info, err := os.Stat(filepath.Join("/sys/class/net", entry.Name(), "wireless"))
		if err == nil && info.IsDir() {
			ifaces = append(ifaces, entry.Name())
		}
	}
	return ifaces
}

func parseIWLinkSSID(out string) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if strings.HasPrefix(line, "SSID:") {
			if ssid := strings.TrimSpace(strings.TrimPrefix(line, "SSID:")); ssid != "" {
				return ssid
			}
		}
	}
	return ""
}

func parseNMCLIActiveSSID(out string) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if !strings.HasPrefix(line, "yes:") {
			continue
		}
		ssid := strings.TrimSpace(strings.TrimPrefix(line, "yes:"))
		// nmcli escapes ':' inside SSIDs as "\:".
		ssid = strings.ReplaceAll(ssid, `\:`, ":")
		if ssid != "" && ssid != "--" {
			return ssid
		}
	}
	return ""
}

func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(runCtx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	return cmd.Output()
}
