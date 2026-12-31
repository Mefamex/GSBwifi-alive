package update

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
)

// SafeReason maps an update error to a short, fixed token that never contains
// URLs, file paths, or raw operating-system messages.
func SafeReason(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, ErrNotWanted) {
		return "not_wanted"
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "timeout"
	}
	msg := strings.ToLower(err.Error())
	if errors.Is(err, ErrRejected) {
		if strings.Contains(msg, "sha256") || strings.Contains(msg, "checksum") {
			return "checksum_mismatch"
		}
		return "rejected"
	}
	if errors.Is(err, os.ErrPermission) {
		return "permission_denied"
	}
	if errors.Is(err, os.ErrNotExist) {
		return "not_found"
	}
	switch {
	case strings.Contains(msg, "sha256") || strings.Contains(msg, "checksum"):
		return "checksum_mismatch"
	case strings.Contains(msg, "non-https") || strings.Contains(msg, "tls") || strings.Contains(msg, "certificate"):
		return "tls_error"
	case strings.Contains(msg, "redirect"):
		return "redirect_error"
	case strings.Contains(msg, "exceeds") || strings.Contains(msg, "size limit"):
		return "too_large"
	case strings.Contains(msg, "not found in archive"):
		return "missing_binary"
	case strings.Contains(msg, "backup") || strings.Contains(msg, "replace binary") || strings.Contains(msg, "stage update"):
		return "replace_error"
	case strings.Contains(msg, "geri alın") || strings.Contains(msg, "rollback"):
		return "previously_rolled_back"
	case strings.Contains(msg, "diskteki program"):
		return "binary_changed"
	case strings.Contains(msg, "read tar") || strings.Contains(msg, "gzip") || strings.Contains(msg, "zip"):
		return "archive_error"
	case strings.Contains(msg, "status "):
		return "http_error"
	case strings.Contains(msg, "no such host") || strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "actively refused it") || strings.Contains(msg, "forcibly closed by the remote host") ||
		strings.Contains(msg, "connection reset") || strings.Contains(msg, "network is unreachable"):
		return "network_error"
	default:
		return "update_error"
	}
}
