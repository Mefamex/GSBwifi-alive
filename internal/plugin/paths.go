// Package plugin holds everything the app shares with other processes as a
// NerveDispatch plugin: the `paths --json` and `status --json` contracts,
// the quota report inside status, the single-run lock and process checks.
// The name is kept on purpose (N-2): these types are the plugin interface
// that NerveDispatch and wifiSentinel read, not general app state.
package plugin

import "github.com/Mefamex/GSBwifi-alive/internal/config"

// Paths is the `paths --json` schema.
type Paths struct {
	ConfigDir  string `json:"config_dir"`
	LogDir     string `json:"log_dir"`
	StateDir   string `json:"state_dir"`
	ConfigFile string `json:"config_file"`
	EnvFile    string `json:"env_file"`
}

// FromConfig converts resolved configuration paths to the public schema.
func FromConfig(paths config.Paths) Paths {
	return Paths{
		ConfigDir:  paths.ConfigDir,
		LogDir:     paths.LogDir,
		StateDir:   paths.StateDir,
		ConfigFile: paths.ConfigFile,
		EnvFile:    paths.EnvFile,
	}
}
