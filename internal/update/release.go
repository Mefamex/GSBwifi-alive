package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	checksumsName = "checksums.txt"
	signatureName = checksumsName + ".sig"
	// smallTimeout bounds the release JSON, checksums.txt and its signature;
	// only the archive gets the full applyTimeout.
	smallTimeout = 30 * time.Second
)

// Overridden only by testhooks.go (build tag gsbwifi_testupdate).
var (
	releaseEndpoint = DefaultURL
	allowInsecure   = false
)

type releaseWithAssets struct {
	TagName    string         `json:"tag_name"`
	HTMLURL    string         `json:"html_url"`
	Draft      bool           `json:"draft"`
	Prerelease bool           `json:"prerelease"`
	Assets     []releaseAsset `json:"assets"`
	// serverTime is the Date header of the answer; zero when it is missing.
	serverTime time.Time
}

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// source downloads the files of one release.
type source struct {
	client   *http.Client
	current  string
	insecure bool
}

func newSource(opts ApplyOptions) source {
	insecure := opts.AllowInsecureForTest || allowInsecure
	return source{client: safeHTTPClient(opts.Client, insecure), current: opts.Current, insecure: insecure}
}

func (s source) latest(ctx context.Context, endpoint string) (releaseWithAssets, error) {
	if endpoint == "" {
		endpoint = releaseEndpoint
	}
	if err := checkDownloadURL(endpoint, s.insecure); err != nil {
		return releaseWithAssets{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, smallTimeout)
	defer cancel()
	data, header, err := download(ctx, s.client, endpoint, s.current, maxBodyBytes)
	if err != nil {
		return releaseWithAssets{}, err
	}
	var rel releaseWithAssets
	if err := json.Unmarshal(data, &rel); err != nil || rel.TagName == "" {
		return releaseWithAssets{}, errors.New("invalid release JSON")
	}
	if t, err := http.ParseTime(header.Get("Date")); err == nil {
		rel.serverTime = t.UTC()
	}
	return rel, nil
}

// installable reports whether rel is a stable release newer than current.
func (rel releaseWithAssets) installable(current string) bool {
	return !rel.Draft && !rel.Prerelease && Newer(current, rel.TagName)
}

func (rel releaseWithAssets) assetURL(name string) (string, bool) {
	for _, a := range rel.Assets {
		if a.Name == name {
			return a.BrowserDownloadURL, true
		}
	}
	return "", false
}

// asset downloads one named file of rel.
func (s source) asset(ctx context.Context, rel releaseWithAssets, name string, limit int64) ([]byte, error) {
	rawURL, ok := rel.assetURL(name)
	if !ok {
		return nil, fmt.Errorf("release has no asset %s", name)
	}
	if err := checkDownloadURL(rawURL, s.insecure); err != nil {
		return nil, err
	}
	data, err := downloadBytes(ctx, s.client, rawURL, s.current, limit)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", name, err)
	}
	return data, nil
}

// checksums returns checksums.txt after verifying its signature. Nothing of a
// release may be used before this succeeds.
func (s source) checksums(ctx context.Context, rel releaseWithAssets) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, smallTimeout)
	defer cancel()
	sums, err := s.asset(ctx, rel, checksumsName, maxChecksumFile)
	if err != nil {
		return nil, err
	}
	if _, ok := rel.assetURL(signatureName); !ok {
		return nil, fmt.Errorf("%w: sürümde %s yok", ErrSignature, signatureName)
	}
	sig, err := s.asset(ctx, rel, signatureName, maxChecksumFile)
	if err != nil {
		return nil, err
	}
	if err := verifySignature(sums, sig); err != nil {
		return nil, err
	}
	return sums, nil
}

func expectedAssetName(tag, goos, goarch string) string {
	ver := strings.TrimPrefix(strings.TrimSpace(tag), "v")
	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("gsbwifi-alive_%s_%s_%s%s", ver, goos, goarch, ext)
}
