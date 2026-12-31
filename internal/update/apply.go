package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
)

const (
	applyTimeout         = 5 * time.Minute // slow Wi-Fi
	maxArchiveBytes      = 64 * 1024 * 1024
	maxDecompressedBytes = 128 * 1024 * 1024
	maxChecksumFile      = 256 * 1024
)

// ErrRejected means a downloaded release failed a check and was not installed.
var ErrRejected = errors.New("indirilen sürüm doğrulanamadı")

// ErrNotWanted means ApplyOptions.Wanted said no; nothing was changed.
var ErrNotWanted = errors.New("otomatik güncelleme kapatıldı")

// ApplyOptions configures a verified self-update.
type ApplyOptions struct {
	Current              string
	StateDir             string           // records needed to undo the update
	TargetPath           string           // empty -> os.Executable()
	URL                  string           // empty -> DefaultURL
	Client               *http.Client     // nil -> default client
	Now                  func() time.Time // nil -> time.Now
	GOOS                 string
	GOARCH               string
	AllowInsecureForTest bool
	// Wanted is asked right before the program is replaced; nil -> yes. The
	// user may have switched updates off during the download.
	Wanted func() bool
	// CheckSettings: the settings of ConfigFile (empty -> default) are valid
	// here, so the new program must accept them too.
	CheckSettings bool
	ConfigFile    string
}

func (o ApplyOptions) withDefaults() ApplyOptions {
	if o.GOOS == "" {
		o.GOOS = runtime.GOOS
	}
	if o.GOARCH == "" {
		o.GOARCH = runtime.GOARCH
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return o
}

// ApplyResult summarizes a self-update attempt.
type ApplyResult struct {
	Current string `json:"current"`
	Latest  string `json:"latest"`
	Updated bool   `json:"updated"`
	Asset   string `json:"asset,omitempty"`
	SHA256  string `json:"sha256,omitempty"`
	Path    string `json:"path,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Apply installs the latest release now, without the waiting period of Auto.
func Apply(ctx context.Context, opts ApplyOptions) ApplyResult {
	if ctx == nil {
		ctx = context.Background()
	}
	res := ApplyResult{Current: opts.Current}
	fail := func(err error) ApplyResult {
		res.Error = err.Error()
		return res
	}
	if opts.Current == "" || opts.Current == "dev" {
		return fail(errors.New("dev derlemesi sürüm karşılaştırması yapamaz"))
	}
	if opts.StateDir == "" {
		return fail(errors.New("state klasörü bulunamadı"))
	}
	opts = opts.withDefaults()
	src := newSource(opts)
	rel, err := src.latest(ctx, opts.URL)
	if err != nil {
		return fail(err)
	}
	res.Latest = rel.TagName
	if !rel.installable(opts.Current) {
		return res
	}
	if isBlacklisted(opts.StateDir, rel.TagName) {
		return fail(fmt.Errorf("%s bu bilgisayarda çalışmadığı için geri alınmıştı; sonraki sürümü bekleyin", rel.TagName))
	}
	sums, err := src.checksums(ctx, rel)
	if err != nil {
		return fail(err)
	}
	done, err := install(ctx, src, opts, rel, sums)
	if err != nil {
		return fail(err)
	}
	done.Current, done.Latest, done.Updated = opts.Current, rel.TagName, true
	return done
}

// install downloads the archive of rel, checks it against the verified
// checksums, tries the new program and swaps it in. The apply lock is held all
// the time, so two updates never mix and cleanup never removes a file in use.
func install(ctx context.Context, src source, opts ApplyOptions, rel releaseWithAssets, sums []byte) (ApplyResult, error) {
	exe, err := ExecutablePath(opts.TargetPath)
	if err != nil {
		return ApplyResult{}, err
	}
	lock, err := lockApply(ctx, opts.StateDir, applyLockWait)
	if err != nil {
		return ApplyResult{}, err
	}
	defer func() { _ = lock.Release() }()

	// Another process may have updated the file while this one kept running. Its
	// backup must not be overwritten with a version that is already new.
	switch disk := binaryVersion(ctx, exe); disk {
	case rel.TagName:
		return ApplyResult{Path: exe}, nil
	case "", opts.Current:
	default:
		return ApplyResult{}, fmt.Errorf("diskteki program %s, çalışan %s; programı yeniden başlatın", disk, opts.Current)
	}

	asset := expectedAssetName(rel.TagName, opts.GOOS, opts.GOARCH)
	want, err := parseChecksum(string(sums), asset)
	if err != nil {
		return ApplyResult{}, err
	}
	archive, err := src.asset(ctx, rel, asset, maxArchiveBytes)
	if err != nil {
		return ApplyResult{}, err
	}
	sum := sha256.Sum256(archive)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return ApplyResult{}, fmt.Errorf("%w: sha256 mismatch for %s", ErrRejected, asset)
	}
	binName := "gsbwifi-alive"
	if opts.GOOS == "windows" {
		binName += ".exe"
	}
	bin, err := extractBinary(archive, asset, binName)
	if err != nil {
		return ApplyResult{}, err
	}

	candidate := fmt.Sprintf("%s.new-%s.%d", exe, fileVersion(rel.TagName), os.Getpid())
	if err := fsutil.WriteFileAtomic(candidate, bin, 0o755); err != nil {
		return ApplyResult{}, fmt.Errorf("stage update: %w", err)
	}
	defer func() { _ = os.Remove(candidate) }()
	var selfTestArgs []string
	if opts.CheckSettings {
		selfTestArgs = []string{"--settings", "--config", opts.ConfigFile}
	}
	if err := checkCandidate(ctx, candidate, rel.TagName, selfTestArgs...); err != nil {
		return ApplyResult{}, err
	}
	if opts.Wanted != nil && !opts.Wanted() {
		return ApplyResult{}, ErrNotWanted
	}
	if err := swap(opts.StateDir, exe, candidate, opts.Current, rel.TagName); err != nil {
		return ApplyResult{}, err
	}
	return ApplyResult{Asset: asset, SHA256: got, Path: exe}, nil
}
