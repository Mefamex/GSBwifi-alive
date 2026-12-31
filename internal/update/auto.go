package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
)

// Fixed on purpose: no setting or environment variable shortens them. Only
// testhooks.go (build tag gsbwifi_testupdate) changes them.
var (
	soakDuration = 72 * time.Hour
	healthWindow = 90 * time.Second
)

const (
	soakName = "update-soak.json"
	// clockSlack is how far a stored first sight may be ahead of the server.
	clockSlack = time.Hour
)

// soakState remembers when a release was first seen and what it contained.
type soakState struct {
	Version         string    `json:"version"`
	FirstSeen       time.Time `json:"first_seen"` // GitHub's clock
	ChecksumsSHA256 string    `json:"checksums_sha256"`
	CheckedAt       time.Time `json:"checked_at"` // local clock, for the daily limit
}

// AutoResult is the outcome of one automatic check.
type AutoResult struct {
	Latest    string // release that waits or was installed; "" when there is none
	URL       string
	Installed bool
	InstallAt time.Time // end of the wait while not installed
	Changed   bool      // checksums.txt changed, so the wait started again
}

// AutoDue reports whether the daily check may run: once per 24 h, and once more
// as soon as a waiting release is ready.
func AutoDue(stateDir string, now time.Time) bool {
	st, _ := readSoak(stateDir)
	age := now.Sub(st.CheckedAt)
	if age < 0 || age >= cacheTTL {
		return true
	}
	ready := st.FirstSeen.Add(soakDuration)
	return st.Version != "" && !now.Before(ready) && st.CheckedAt.Before(ready)
}

// Auto looks for a newer release and installs it once it has been public
// for 72 hours without a change. The wait is measured with GitHub's clock at
// both ends, so a wrong local clock neither shortens nor extends it.
func Auto(ctx context.Context, opts ApplyOptions) (AutoResult, error) {
	opts = opts.withDefaults()
	st, _ := readSoak(opts.StateDir)
	st.CheckedAt = opts.Now().UTC()
	// Written first: a check that fails also counts for the daily limit.
	if err := writeState(opts.StateDir, soakName, st); err != nil {
		return AutoResult{}, err
	}

	src := newSource(opts)
	rel, err := src.latest(ctx, opts.URL)
	if err != nil {
		return AutoResult{}, err
	}
	if !rel.installable(opts.Current) || isBlacklisted(opts.StateDir, rel.TagName) {
		return AutoResult{}, nil
	}
	sums, err := src.checksums(ctx, rel)
	if err != nil {
		return AutoResult{}, err
	}
	sum := sha256.Sum256(sums)
	digest := hex.EncodeToString(sum[:])
	now := rel.serverTime
	if now.IsZero() {
		now = opts.Now().UTC()
	}

	res := AutoResult{Latest: rel.TagName, URL: rel.HTMLURL}
	res.Changed = st.Version == rel.TagName && st.ChecksumsSHA256 != digest
	if st.Version != rel.TagName || res.Changed {
		st.Version, st.ChecksumsSHA256, st.FirstSeen = rel.TagName, digest, now
	} else if !rel.serverTime.IsZero() && st.FirstSeen.After(now.Add(clockSlack)) {
		st.FirstSeen = now // written without a Date header by a clock that was ahead
	}
	if err := writeState(opts.StateDir, soakName, st); err != nil {
		return AutoResult{}, err
	}
	res.InstallAt = st.FirstSeen.Add(soakDuration)
	if now.Before(res.InstallAt) {
		return res, nil
	}
	// install uses the bytes checked above, not a second download.
	if _, err := install(ctx, src, opts, rel, sums); err != nil {
		return res, err
	}
	res.Installed = true
	return res, nil
}

// InstallsAt returns when the wait of release tag ends; ok is false when the
// automatic update has not seen that release or will not install it.
func InstallsAt(stateDir, tag string) (at time.Time, ok bool) {
	st, ok := readSoak(stateDir)
	if !ok || st.Version != tag || isBlacklisted(stateDir, tag) {
		return time.Time{}, false
	}
	return st.FirstSeen.Add(soakDuration), true
}

func readSoak(stateDir string) (soakState, bool) {
	var st soakState
	if !readState(stateDir, soakName, &st) {
		return soakState{}, false
	}
	return st, st.Version != "" && !st.FirstSeen.IsZero()
}

func readState(stateDir, name string, v any) bool {
	data, err := fsutil.ReadFileBounded(filepath.Join(stateDir, name), 1*1024*1024)
	return err == nil && json.Unmarshal(data, v) == nil
}
