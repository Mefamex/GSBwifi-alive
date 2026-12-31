package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	testTag   = "v0.2.0"
	testAsset = "gsbwifi-alive_0.2.0_linux_amd64.tar.gz"
)

// fakeRelease is a release server whose parts can be broken one at a time.
type fakeRelease struct {
	tag          string
	assets       func(base string) []releaseAsset // nil -> asset + checksums.txt; the signature is added
	latestBody   string                           // overrides the JSON when set
	checksums    func(hash string) string         // nil -> valid line for testAsset
	checksumCode int                              // 0 -> 200
	signature    func(sums []byte) []byte         // nil -> signed by the test key; returning nil leaves it out
	date         func() time.Time                 // nil -> now
	archive      []byte
	archiveCode  int // 0 -> 200
}

func (f *fakeRelease) serve(t *testing.T) *httptest.Server {
	t.Helper()
	sum := sha256.Sum256(f.archive)
	hash := hex.EncodeToString(sum[:])
	sums := func() []byte {
		if f.checksums != nil {
			return []byte(f.checksums(hash))
		}
		return []byte(hash + "  " + testAsset + "\n")
	}
	sig := func() []byte {
		if f.signature != nil {
			return f.signature(sums())
		}
		return signForTest(sums())
	}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.date != nil {
			w.Header().Set("Date", f.date().UTC().Format(http.TimeFormat))
		}
		switch r.URL.Path {
		case "/latest":
			if f.latestBody != "" {
				_, _ = w.Write([]byte(f.latestBody))
				return
			}
			tag := f.tag
			if tag == "" {
				tag = testTag
			}
			assets := []releaseAsset{
				{Name: testAsset, BrowserDownloadURL: srv.URL + "/pkg"},
				{Name: "checksums.txt", BrowserDownloadURL: srv.URL + "/checksums.txt"},
			}
			if f.assets != nil {
				assets = f.assets(srv.URL)
			}
			if sig() != nil {
				assets = append(assets, releaseAsset{Name: "checksums.txt.sig", BrowserDownloadURL: srv.URL + "/checksums.txt.sig"})
			}
			_ = json.NewEncoder(w).Encode(releaseWithAssets{TagName: tag, Assets: assets})
		case "/checksums.txt":
			if f.checksumCode != 0 {
				w.WriteHeader(f.checksumCode)
				return
			}
			_, _ = w.Write(sums())
		case "/checksums.txt.sig":
			_, _ = w.Write(sig())
		case "/pkg":
			if f.archiveCode != 0 {
				w.WriteHeader(f.archiveCode)
				return
			}
			_, _ = w.Write(f.archive)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func applyAgainst(srv *httptest.Server, target string) ApplyResult {
	return Apply(context.Background(), testOptions(srv, target, filepath.Join(filepath.Dir(target), "state")))
}

func testOptions(srv *httptest.Server, target, stateDir string) ApplyOptions {
	return ApplyOptions{
		Current:              "v0.1.5",
		StateDir:             stateDir,
		TargetPath:           target,
		URL:                  srv.URL + "/latest",
		Client:               srv.Client(),
		GOOS:                 "linux",
		GOARCH:               "amd64",
		AllowInsecureForTest: true,
	}
}

func writeTarget(t *testing.T) string {
	t.Helper()
	target := filepath.Join(t.TempDir(), "gsbwifi-alive")
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	return target
}

func assertTargetUnchanged(t *testing.T, target string) {
	t.Helper()
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "old" {
		t.Fatalf("target changed on failure: got=%q err=%v", got, err)
	}
}

func goodArchive(t *testing.T) []byte {
	return buildTarGz(t, "gsbwifi-alive_0.2.0_linux_amd64/gsbwifi-alive", []byte("new"))
}

func TestApplyErrorPaths(t *testing.T) {
	cases := []struct {
		name    string
		release func(t *testing.T) *fakeRelease
		wantErr string
	}{
		{
			name:    "invalid release JSON",
			release: func(t *testing.T) *fakeRelease { return &fakeRelease{latestBody: "{not json"} },
			wantErr: "invalid release JSON",
		},
		{
			name:    "release without tag",
			release: func(t *testing.T) *fakeRelease { return &fakeRelease{latestBody: `{"tag_name":""}`} },
			wantErr: "invalid release JSON",
		},
		{
			name: "missing checksums.txt",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{archive: goodArchive(t), assets: func(base string) []releaseAsset {
					return []releaseAsset{{Name: testAsset, BrowserDownloadURL: base + "/pkg"}}
				}}
			},
			wantErr: "release has no asset checksums.txt",
		},
		{
			name: "missing platform asset",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{checksums: func(hash string) string {
					return hash + "  gsbwifi-alive_0.2.0_darwin_arm64.tar.gz\n"
				}, assets: func(base string) []releaseAsset {
					return []releaseAsset{
						{Name: "gsbwifi-alive_0.2.0_darwin_arm64.tar.gz", BrowserDownloadURL: base + "/pkg"},
						{Name: "checksums.txt", BrowserDownloadURL: base + "/checksums.txt"},
					}
				}}
			},
			wantErr: "checksums.txt has no entry for " + testAsset,
		},
		{
			name: "asset URL with unsafe scheme",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{assets: func(base string) []releaseAsset {
					return []releaseAsset{
						{Name: testAsset, BrowserDownloadURL: "file:///etc/passwd"},
						{Name: "checksums.txt", BrowserDownloadURL: base + "/checksums.txt"},
					}
				}}
			},
			wantErr: "invalid download URL",
		},
		{
			name: "checksum URL with unsafe scheme",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{assets: func(base string) []releaseAsset {
					return []releaseAsset{
						{Name: testAsset, BrowserDownloadURL: base + "/pkg"},
						{Name: "checksums.txt", BrowserDownloadURL: "ftp://example.com/checksums.txt"},
					}
				}}
			},
			wantErr: `refusing non-HTTPS URL scheme "ftp"`,
		},
		{
			name: "release without a signature",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{archive: goodArchive(t), signature: func([]byte) []byte { return nil }}
			},
			wantErr: "sürümde checksums.txt.sig yok",
		},
		{
			name: "signature of another file",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{archive: goodArchive(t), signature: func([]byte) []byte { return signForTest([]byte("other")) }}
			},
			wantErr: "imza dosyayla uyuşmuyor",
		},
		{
			name: "checksums.txt download fails",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{archive: goodArchive(t), checksumCode: http.StatusNotFound}
			},
			wantErr: "download checksums.txt: status 404",
		},
		{
			name: "checksums.txt has no entry for asset",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{archive: goodArchive(t), checksums: func(hash string) string {
					return hash + "  some-other-file.tar.gz\n"
				}}
			},
			wantErr: "checksums.txt has no entry for " + testAsset,
		},
		{
			name: "checksum with wrong length",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{archive: goodArchive(t), checksums: func(string) string {
					return "abcd  " + testAsset + "\n"
				}}
			},
			wantErr: "invalid sha256 length",
		},
		{
			name: "archive download fails",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{archive: goodArchive(t), archiveCode: http.StatusInternalServerError}
			},
			wantErr: "download " + testAsset + ": status 500",
		},
		{
			name:    "archive is not gzip",
			release: func(t *testing.T) *fakeRelease { return &fakeRelease{archive: []byte("definitely not gzip")} },
			wantErr: "open gzip",
		},
		{
			name: "archive without binary",
			release: func(t *testing.T) *fakeRelease {
				return &fakeRelease{archive: buildTarGz(t, "README.md", []byte("hi"))}
			},
			wantErr: "binary gsbwifi-alive not found in archive",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := tc.release(t).serve(t)
			target := writeTarget(t)
			res := applyAgainst(srv, target)
			if res.Updated || !strings.Contains(res.Error, tc.wantErr) {
				t.Fatalf("want error containing %q, got %+v", tc.wantErr, res)
			}
			assertTargetUnchanged(t, target)
		})
	}
}

func TestApplyDevBuildRefuses(t *testing.T) {
	var nilCtx context.Context // Apply must also accept a nil context.
	for _, current := range []string{"", "dev"} {
		res := Apply(nilCtx, ApplyOptions{Current: current})
		if res.Error == "" || res.Updated {
			t.Fatalf("current=%q: expected dev refusal, got %+v", current, res)
		}
	}
}

func TestApplyAlreadyLatestDoesNothing(t *testing.T) {
	srv := (&fakeRelease{tag: "v0.1.5"}).serve(t)
	target := writeTarget(t)
	res := applyAgainst(srv, target)
	if res.Error != "" || res.Updated || res.Latest != "v0.1.5" {
		t.Fatalf("unexpected result: %+v", res)
	}
	assertTargetUnchanged(t, target)
}

func TestApplyFollowsSymlinkTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	srv := (&fakeRelease{archive: goodArchive(t)}).serve(t)
	real := writeTarget(t)
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	// The temp dir itself can sit behind a symlink (/var -> /private/var on macOS).
	want, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatal(err)
	}
	res := applyAgainst(srv, link)
	if res.Error != "" || !res.Updated || res.Path != want {
		t.Fatalf("unexpected result: %+v (want path %s)", res, want)
	}
	if got, _ := os.ReadFile(real); string(got) != "new" {
		t.Fatalf("real binary not replaced: %q", got)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink should stay a symlink: %v %v", fi, err)
	}
}

func TestApplyMissingTargetFails(t *testing.T) {
	srv := (&fakeRelease{archive: goodArchive(t)}).serve(t)
	missing := filepath.Join(t.TempDir(), "nope", "gsbwifi-alive")
	res := applyAgainst(srv, missing)
	if res.Updated || !strings.Contains(res.Error, "resolve executable symlink") {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestApplyWindowsZip(t *testing.T) {
	archive := buildZip(t, `gsbwifi-alive_0.2.0_windows_amd64\gsbwifi-alive.exe`, []byte("MZ-new"))
	const asset = "gsbwifi-alive_0.2.0_windows_amd64.zip"
	srv := (&fakeRelease{
		archive: archive,
		assets: func(base string) []releaseAsset {
			return []releaseAsset{
				{Name: asset, BrowserDownloadURL: base + "/pkg"},
				{Name: "checksums.txt", BrowserDownloadURL: base + "/checksums.txt"},
			}
		},
		checksums: func(hash string) string { return strings.ToUpper(hash) + " *" + asset + "\n" },
	}).serve(t)
	target := filepath.Join(t.TempDir(), "gsbwifi-alive.exe")
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	res := Apply(context.Background(), ApplyOptions{
		Current: "v0.1.5", TargetPath: target, URL: srv.URL + "/latest", Client: srv.Client(),
		GOOS: "windows", GOARCH: "amd64", AllowInsecureForTest: true, StateDir: t.TempDir(),
	})
	if res.Error != "" || !res.Updated || res.Asset != asset {
		t.Fatalf("unexpected result: %+v", res)
	}
	if got, _ := os.ReadFile(target); string(got) != "MZ-new" {
		t.Fatalf("binary not replaced: %q", got)
	}
}

func TestExtractBinaryFromZipErrors(t *testing.T) {
	if _, err := extractBinaryFromZip([]byte("not a zip"), "gsbwifi-alive.exe"); err == nil || !strings.Contains(err.Error(), "open zip") {
		t.Fatalf("want open zip error, got %v", err)
	}
	// A directory entry with the binary's name must not count as the binary.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if _, err := zw.Create("gsbwifi-alive.exe/"); err != nil {
		t.Fatal(err)
	}
	if _, err := zw.Create("README.txt"); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := extractBinaryFromZip(buf.Bytes(), "gsbwifi-alive.exe"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("want not found error, got %v", err)
	}
}

func TestExtractBinaryFromTarGzSkipsNonRegularAndCorrupt(t *testing.T) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	// A symlink named like the binary must be skipped.
	if err := tw.WriteHeader(&tar.Header{Name: "gsbwifi-alive", Typeflag: tar.TypeSymlink, Linkname: "/bin/sh"}); err != nil {
		t.Fatal(err)
	}
	_ = tw.Close()
	_ = gw.Close()
	if _, err := extractBinaryFromTarGz(buf.Bytes(), "gsbwifi-alive"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("want not found error, got %v", err)
	}

	// Valid gzip stream wrapping garbage that is not a tar archive.
	var bad bytes.Buffer
	gw = gzip.NewWriter(&bad)
	_, _ = gw.Write(bytes.Repeat([]byte{0xff}, 1024))
	_ = gw.Close()
	if _, err := extractBinaryFromTarGz(bad.Bytes(), "gsbwifi-alive"); err == nil || !strings.Contains(err.Error(), "read tar") {
		t.Fatalf("want read tar error, got %v", err)
	}
}

func TestDownloadBytesLimitAndStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "gsbwifi-alive/v9" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write(bytes.Repeat([]byte("a"), 11))
	}))
	defer srv.Close()
	if _, err := downloadBytes(context.Background(), srv.Client(), srv.URL, "v9", 10); err == nil || !strings.Contains(err.Error(), "exceeds 10 bytes") {
		t.Fatalf("want size limit error, got %v", err)
	}
	if data, err := downloadBytes(context.Background(), srv.Client(), srv.URL, "v9", 11); err != nil || len(data) != 11 {
		t.Fatalf("want 11 bytes at exact limit, got %d %v", len(data), err)
	}
	if _, err := downloadBytes(context.Background(), srv.Client(), srv.URL, "other", 100); err == nil || !strings.Contains(err.Error(), "status 400") {
		t.Fatalf("want status error, got %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := downloadBytes(ctx, srv.Client(), srv.URL, "v9", 100); err == nil {
		t.Fatal("want error for cancelled context")
	}
	if _, err := downloadBytes(context.Background(), srv.Client(), "://bad", "v9", 100); err == nil {
		t.Fatal("want error for malformed URL")
	}
}

func TestCheckDownloadURL(t *testing.T) {
	cases := []struct {
		raw      string
		insecure bool
		ok       bool
	}{
		{"https://github.com/x", false, true},
		{"  https://github.com/x  ", false, true},
		{"http://github.com/x", false, false},
		{"http://github.com/x", true, true},
		{"ftp://github.com/x", true, false},
		{"https:///no-host", false, false},
		{"", false, false},
		{"%zz", false, false},
	}
	for _, tc := range cases {
		err := checkDownloadURL(tc.raw, tc.insecure)
		if (err == nil) != tc.ok {
			t.Errorf("checkDownloadURL(%q, %v) = %v, want ok=%v", tc.raw, tc.insecure, err, tc.ok)
		}
	}
}

func TestSafeHTTPClientDefaultsAndChaining(t *testing.T) {
	if c := safeHTTPClient(nil, false); c.Timeout != applyTimeout || c.CheckRedirect == nil {
		t.Fatalf("nil base: timeout=%v redirect=%v", c.Timeout, c.CheckRedirect != nil)
	}
	called := false
	base := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		called = true
		return fmt.Errorf("blocked by base")
	}}
	c := safeHTTPClient(base, false)
	if c.Timeout != applyTimeout {
		t.Fatalf("zero timeout should default, got %v", c.Timeout)
	}
	if base.CheckRedirect == nil || base.Timeout != 0 {
		t.Fatal("base client must not be mutated")
	}

	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			http.Redirect(w, r, "/end", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	c = safeHTTPClient(&http.Client{Transport: srv.Client().Transport, CheckRedirect: base.CheckRedirect}, false)
	if _, err := c.Get(srv.URL + "/start"); err == nil || !called {
		t.Fatalf("base CheckRedirect should run after the safety check: err=%v called=%v", err, called)
	}
}

func TestSafeHTTPClientStopsRedirectLoop(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Path+"x", http.StatusFound)
	}))
	defer srv.Close()
	c := safeHTTPClient(srv.Client(), false)
	_, err := c.Get(srv.URL + "/")
	if err == nil || !strings.Contains(err.Error(), "10 redirects") {
		t.Fatalf("want redirect limit error, got %v", err)
	}
}
