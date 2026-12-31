package update

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	// candidateTimeout is for each start of a program. Windows Defender holds
	// the first start of a new exe for 11-12 seconds.
	candidateTimeout = 90 * time.Second
	versionPrefix    = "gsbwifi-alive "
)

// checkCandidate tries a downloaded program before it replaces the installed
// one. Tests replace it when their "program" is not executable.
var checkCandidate = runCandidate

// runCandidate requires the exact version line and a passing offline self-test
// with selfTestArgs.
func runCandidate(ctx context.Context, path, tag string, selfTestArgs ...string) error {
	if got := binaryVersion(ctx, path); got != tag {
		return fmt.Errorf("%w: sürüm satırı %q, beklenen %q", ErrRejected, got, tag)
	}
	ctx, cancel := context.WithTimeout(ctx, candidateTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, append([]string{"self-test", "--json"}, selfTestArgs...)...).Output()
	if err != nil {
		return fmt.Errorf("%w: self-test: %v", ErrRejected, err)
	}
	var report struct {
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(out, &report); err != nil || !report.OK {
		return fmt.Errorf("%w: self-test başarısız", ErrRejected)
	}
	return nil
}

// binaryVersion returns the version a gsbwifi-alive binary prints on its first
// line, or "" when it cannot be started or prints something else.
func binaryVersion(ctx context.Context, path string) string {
	ctx, cancel := context.WithTimeout(ctx, candidateTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "version").Output()
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(out), "\n")
	ver, ok := strings.CutPrefix(strings.TrimRight(line, "\r"), versionPrefix)
	if !ok {
		return ""
	}
	return ver
}
