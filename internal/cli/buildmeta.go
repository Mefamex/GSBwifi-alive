package cli

import (
	"fmt"
	"io"
	"runtime"
	"runtime/debug"
)

// Build and project metadata injected at release time via -ldflags.
var (
	buildCommit string
	buildDate   string
)

const (
	projectAuthor     = "Mefamex"
	projectWebsite    = "https://mefamex.com"
	projectRepository = "https://github.com/Mefamex/GSBwifi-alive"
	projectLicense    = "MIT"
)

func printVersion(w io.Writer) {
	commit, date := resolveBuildMeta(debug.ReadBuildInfo)
	fmt.Fprintf(w, "gsbwifi-alive %s\n", version)
	if commit != "" {
		fmt.Fprintf(w, "commit:  %s\n", commit)
	}
	if date != "" {
		fmt.Fprintf(w, "built:   %s\n", date)
	}
	fmt.Fprintf(w, "go:      %s (%s/%s)\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(w, "author:  %s <%s>\n", projectAuthor, projectWebsite)
	fmt.Fprintf(w, "repo:    %s\n", projectRepository)
	fmt.Fprintf(w, "license: %s\n", projectLicense)
}

func resolveBuildMeta(buildInfo func() (*debug.BuildInfo, bool)) (commit, date string) {
	commit, date = buildCommit, buildDate
	if commit != "" && date != "" {
		return commit, date
	}
	info, ok := buildInfo()
	if !ok || info == nil {
		return commit, date
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			if commit == "" {
				commit = s.Value
				if len(commit) > 7 {
					commit = commit[:7]
				}
			}
		case "vcs.time":
			if date == "" {
				date = s.Value
			}
		}
	}
	return commit, date
}
