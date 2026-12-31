//go:build !gsbwifi_testupdate

package update

// EndpointOverride returns "" in normal builds; GSBWIFI_UPDATE_URL is only
// compiled in with the gsbwifi_testupdate build tag.
func EndpointOverride() string { return "" }
