//go:build windows

package plugin

import (
	"errors"
	"math"

	"golang.org/x/sys/windows"
)

const stillActive = 259

// ProcessAlive reports whether pid refers to a live process. Access denied
// means the process exists under another account or privilege level.
func ProcessAlive(pid int) bool {
	if pid <= 0 || uint64(pid) > math.MaxUint32 {
		return false
	}
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return errors.Is(err, windows.ERROR_ACCESS_DENIED)
	}
	defer windows.CloseHandle(handle)
	var exitCode uint32
	if err := windows.GetExitCodeProcess(handle, &exitCode); err != nil {
		return true
	}
	return exitCode == stillActive
}
