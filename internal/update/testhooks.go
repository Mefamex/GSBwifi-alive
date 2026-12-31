//go:build gsbwifi_testupdate

package update

import (
	"os"
	"time"
)

// Only for the end-to-end test, which builds the real program with this tag:
// a loopback release server and short waits.
func init() {
	releaseEndpoint = os.Getenv("GSBWIFI_TESTHOOK_ENDPOINT")
	allowInsecure = true
	soakDuration = time.Second
	healthWindow = 2 * time.Second
}
