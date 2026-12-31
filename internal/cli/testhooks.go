//go:build gsbwifi_testupdate

package cli

import "time"

// See internal/update/testhooks.go.
func init() {
	updateFirstLook, updateRetry, updateLook = 200*time.Millisecond, 200*time.Millisecond, 200*time.Millisecond
}
