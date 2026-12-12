//go:build darwin

package netinfo

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"time"
)

func platformCurrentSSID(ctx context.Context) (string, error) {
	runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	ifaces := darwinWiFiInterfaces(runCtx)
	for _, iface := range ifaces {
		cmd := exec.CommandContext(runCtx, "/usr/sbin/networksetup", "-getairportnetwork", iface)
		cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
		out, err := cmd.Output()
		if err != nil {
			continue
		}
		ssid, parseErr := parseNetworksetup(string(out))
		if parseErr == nil {
			return ssid, nil
		}
		if errors.Is(parseErr, ErrLocationPermission) {
			return "", parseErr
		}
	}
	return "", ErrNotConnected
}

func darwinWiFiInterfaces(ctx context.Context) []string {
	cmd := exec.CommandContext(ctx, "/usr/sbin/networksetup", "-listallhardwareports")
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	if out, err := cmd.Output(); err == nil {
		if ifaces := parseHardwarePortInterfaces(string(out)); len(ifaces) > 0 {
			return ifaces
		}
	}
	return []string{"en0", "en1", "en2"}
}
