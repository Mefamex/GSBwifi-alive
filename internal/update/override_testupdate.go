//go:build gsbwifi_testupdate

package update

import "os"

// EndpointOverride returns the test-only GSBWIFI_UPDATE_URL when not an official build.
func EndpointOverride() string {
	if Official() {
		return ""
	}
	return os.Getenv("GSBWIFI_UPDATE_URL")
}
