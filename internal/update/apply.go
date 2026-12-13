package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"
)

const (
	applyTimeout    = 60 * time.Second
	maxArchiveBytes = 64 * 1024 * 1024
	maxChecksumFile = 256 * 1024
)

// ApplyOptions configures a verified self-update.
type ApplyOptions struct {
	Current              string
	TargetPath           string // empty -> os.Executable()
	URL                  string // empty -> DefaultURL
	Client               *http.Client
	GOOS                 string
	GOARCH               string
	AllowInsecureForTest bool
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

type releaseWithAssets struct {
	TagName string         `json:"tag_name"`
	Assets  []releaseAsset `json:"assets"`
}

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// Apply downloads the latest release archive for this OS/arch, verifies its
// SHA-256 digest against checksums.txt from the same release over HTTPS, and
// atomically replaces the executable.
func Apply(ctx context.Context, opts ApplyOptions) ApplyResult {
	if ctx == nil {
		ctx = context.Background()
	}
	goos := opts.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := opts.GOARCH
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	client := opts.Client
	if client == nil {
		client = &http.Client{Timeout: applyTimeout}
	}

	rel, err := fetchReleaseWithAssets(ctx, client, opts)
	if err != nil {
		return ApplyResult{Current: opts.Current, Error: err.Error()}
	}
	res := ApplyResult{Current: opts.Current, Latest: rel.TagName}
	if !Newer(opts.Current, rel.TagName) {
		return res
	}

	assetName := expectedAssetName(rel.TagName, goos, goarch)
	assetURL, checksumURL, err := findReleaseAssets(rel.Assets, assetName)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if err := checkDownloadURL(assetURL, opts.AllowInsecureForTest); err != nil {
		res.Error = err.Error()
		return res
	}
	if err := checkDownloadURL(checksumURL, opts.AllowInsecureForTest); err != nil {
		res.Error = err.Error()
		return res
	}

	checksumData, err := downloadBytes(ctx, client, checksumURL, opts.Current, maxChecksumFile)
	if err != nil {
		res.Error = fmt.Sprintf("download checksums.txt: %v", err)
		return res
	}
	expectedHash, err := parseChecksum(string(checksumData), assetName)
	if err != nil {
		res.Error = err.Error()
		return res
	}

	archiveBytes, err := downloadBytes(ctx, client, assetURL, opts.Current, maxArchiveBytes)
	if err != nil {
		res.Error = fmt.Sprintf("download %s: %v", assetName, err)
		return res
	}
	sum := sha256.Sum256(archiveBytes)
	actualHash := hex.EncodeToString(sum[:])
	if !strings.EqualFold(actualHash, expectedHash) {
		res.Error = fmt.Sprintf("sha256 mismatch for %s", assetName)
		return res
	}

	binName := "gsbwifi-alive"
	if goos == "windows" {
		binName = "gsbwifi-alive.exe"
	}
	binBytes, err := extractBinary(archiveBytes, assetName, binName)
	if err != nil {
		res.Error = err.Error()
		return res
	}

	targetPath := opts.TargetPath
	if targetPath == "" {
		exe, err := os.Executable()
		if err != nil {
			res.Error = fmt.Sprintf("resolve executable: %v", err)
			return res
		}
		targetPath = exe
	}
	if err := replaceExecutable(targetPath, binBytes); err != nil {
		res.Error = err.Error()
		return res
	}

	res.Updated = true
	res.Asset = assetName
	res.SHA256 = actualHash
	res.Path = targetPath
	return res
}

func fetchReleaseWithAssets(ctx context.Context, client *http.Client, opts ApplyOptions) (releaseWithAssets, error) {
	endpoint := opts.URL
	if endpoint == "" {
		endpoint = DefaultURL
	}
	if err := checkDownloadURL(endpoint, opts.AllowInsecureForTest); err != nil {
		return releaseWithAssets{}, err
	}
	data, err := downloadBytes(ctx, client, endpoint, opts.Current, maxBodyBytes)
	if err != nil {
		return releaseWithAssets{}, err
	}
	var rel releaseWithAssets
	if err := json.Unmarshal(data, &rel); err != nil || rel.TagName == "" {
		return releaseWithAssets{}, fmt.Errorf("invalid release JSON")
	}
	return rel, nil
}

func expectedAssetName(tag, goos, goarch string) string {
	ver := strings.TrimPrefix(strings.TrimSpace(tag), "v")
	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("gsbwifi-alive_%s_%s_%s%s", ver, goos, goarch, ext)
}

func findReleaseAssets(assets []releaseAsset, assetName string) (assetURL, checksumURL string, err error) {
	for _, a := range assets {
		switch a.Name {
		case assetName:
			assetURL = a.BrowserDownloadURL
		case "checksums.txt":
			checksumURL = a.BrowserDownloadURL
		}
	}
	if checksumURL == "" {
		return "", "", fmt.Errorf("release is missing checksums.txt")
	}
	if assetURL == "" {
		return "", "", fmt.Errorf("release has no asset %s", assetName)
	}
	return assetURL, checksumURL, nil
}

func checkDownloadURL(raw string, allowInsecure bool) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return fmt.Errorf("invalid download URL")
	}
	if u.Scheme == "https" {
		return nil
	}
	if allowInsecure && u.Scheme == "http" {
		return nil
	}
	return fmt.Errorf("refusing non-HTTPS URL scheme %q", u.Scheme)
}

func downloadBytes(ctx context.Context, client *http.Client, rawURL, current string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gsbwifi-alive/"+current)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("download exceeds %d bytes", limit)
	}
	return data, nil
}
