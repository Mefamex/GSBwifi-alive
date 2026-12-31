package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
)

// DefaultURL is the GitHub "latest release" API endpoint.
const DefaultURL = "https://api.github.com/repos/Mefamex/GSBwifi-alive/releases/latest"

const (
	cacheTTL     = 24 * time.Hour
	httpTimeout  = 5 * time.Second
	maxBodyBytes = 512 * 1024
	cacheName    = "update-check.json"
)

// Options controls one Check call. Zero values select the defaults.
type Options struct {
	Current  string           // running version, e.g. "v0.1.2"
	CacheDir string           // state dir; "" disables the cache
	Force    bool             // skip the 24h cache
	URL      string           // "" -> DefaultURL
	Client   *http.Client     // nil -> &http.Client{Timeout: httpTimeout}
	Now      func() time.Time // nil -> time.Now
}

// Result is the outcome of a check. It is safe to serialize as JSON.
type Result struct {
	Current         string `json:"current"`
	Latest          string `json:"latest"`
	UpdateAvailable bool   `json:"update_available"`
	URL             string `json:"url"`
	CheckedAt       string `json:"checked_at"`
	Cached          bool   `json:"cached"`
	Error           string `json:"error,omitempty"`
}

type cacheEntry struct {
	CheckedAt time.Time `json:"checked_at"`
	Latest    string    `json:"latest"`
	URL       string    `json:"url"`
}

type release struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

// Check reports whether a newer GitHub release exists. It only reads the API;
// it never downloads or runs anything. Failures are returned in Result.Error
// instead of panicking or exiting.
func Check(ctx context.Context, opts Options) Result {
	if ctx == nil {
		ctx = context.Background()
	}
	now := time.Now
	if opts.Now != nil {
		now = opts.Now
	}
	checkedAt := now()
	cached := readCache(opts.CacheDir)

	age := checkedAt.Sub(cached.CheckedAt)
	if !opts.Force && !cached.CheckedAt.IsZero() && age >= 0 && age < cacheTTL {
		return Result{
			Current:         opts.Current,
			Latest:          cached.Latest,
			UpdateAvailable: Newer(opts.Current, cached.Latest),
			URL:             cached.URL,
			CheckedAt:       cached.CheckedAt.UTC().Format(time.RFC3339),
			Cached:          true,
		}
	}

	latest, releaseURL, errText := fetchLatest(ctx, opts)
	if errText != "" {
		// Remember the failure so the next call waits a full day before
		// retrying, while keeping the last known release values.
		writeCache(opts.CacheDir, cacheEntry{CheckedAt: checkedAt, Latest: cached.Latest, URL: cached.URL})
		return Result{Current: opts.Current, Error: errText}
	}

	result := Result{
		Current:         opts.Current,
		Latest:          latest,
		UpdateAvailable: Newer(opts.Current, latest),
		URL:             releaseURL,
		CheckedAt:       checkedAt.UTC().Format(time.RFC3339),
	}
	writeCache(opts.CacheDir, cacheEntry{CheckedAt: checkedAt, Latest: latest, URL: releaseURL})
	return result
}

func fetchLatest(ctx context.Context, opts Options) (string, string, string) {
	endpoint := opts.URL
	if endpoint == "" {
		endpoint = releaseEndpoint
	}
	allowInsecure := opts.Client != nil
	if err := checkDownloadURL(endpoint, allowInsecure); err != nil {
		return "", "", "invalid request URL"
	}
	client := safeHTTPClient(opts.Client, allowInsecure)
	if opts.Client == nil {
		client.Timeout = httpTimeout
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", "", "invalid request URL"
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "gsbwifi-alive/"+opts.Current)

	resp, err := client.Do(req)
	if err != nil {
		return "", "", "network error"
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Sprintf("status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return "", "", "read error"
	}

	var rel release
	if err := json.Unmarshal(body, &rel); err != nil || rel.TagName == "" {
		return "", "", "invalid release JSON"
	}
	releaseURL := sanitizeReleaseURL(rel.HTMLURL, rel.TagName)
	return rel.TagName, releaseURL, ""
}

const repoReleasePrefix = "https://github.com/Mefamex/GSBwifi-alive/"

func sanitizeReleaseURL(raw, tag string) string {
	clean := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, strings.TrimSpace(raw))
	if strings.HasPrefix(clean, repoReleasePrefix) {
		return clean
	}
	cleanTag := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, strings.TrimSpace(tag))
	return repoReleasePrefix + "releases/tag/" + cleanTag
}

func readCache(dir string) cacheEntry {
	if dir == "" {
		return cacheEntry{}
	}
	data, err := os.ReadFile(filepath.Join(dir, cacheName))
	if err != nil {
		return cacheEntry{}
	}
	var entry cacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return cacheEntry{}
	}
	return entry
}

func writeCache(dir string, entry cacheEntry) {
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return
	}
	_ = fsutil.WriteFileAtomic(filepath.Join(dir, cacheName), data, 0o600)
}
