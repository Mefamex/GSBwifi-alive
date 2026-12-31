//go:build gsbwifi_testupdate

package update

import (
	"os"
	"time"
)

// Only for the end-to-end test, which builds the real program with this tag:
// a loopback release server, a throwaway signing key and short waits.
func init() {
	releaseEndpoint = os.Getenv("GSBWIFI_TESTHOOK_ENDPOINT")
	allowInsecure = true
	trustedSigners = append(trustedSigners, os.Getenv("GSBWIFI_TESTHOOK_SIGNER"))
	soakDuration = time.Second
	healthWindow = 2 * time.Second
}
