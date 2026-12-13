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
	"strings"
	"testing"
)

func buildTarGz(t *testing.T, name string, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(data))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func buildZip(t *testing.T, name string, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestApplyVerifiedTarGz(t *testing.T) {
	newBin := []byte("#!/bin/sh\necho v0.2.0\n")
	archive := buildTarGz(t, "gsbwifi-alive_0.2.0_linux_amd64/gsbwifi-alive", newBin)
	sum := sha256.Sum256(archive)
	hashHex := hex.EncodeToString(sum[:])

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(releaseWithAssets{
				TagName: "v0.2.0",
				Assets: []releaseAsset{
					{Name: "gsbwifi-alive_0.2.0_linux_amd64.tar.gz", BrowserDownloadURL: srv.URL + "/pkg.tar.gz"},
					{Name: "checksums.txt", BrowserDownloadURL: srv.URL + "/checksums.txt"},
				},
			})
		case "/checksums.txt":
			_, _ = fmt.Fprintf(w, "%s  gsbwifi-alive_0.2.0_linux_amd64.tar.gz\n", hashHex)
		case "/pkg.tar.gz":
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	target := filepath.Join(t.TempDir(), "gsbwifi-alive")
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	res := Apply(context.Background(), ApplyOptions{
		Current:              "v0.1.5",
		TargetPath:           target,
		URL:                  srv.URL + "/latest",
		Client:               srv.Client(),
		GOOS:                 "linux",
		GOARCH:               "amd64",
		AllowInsecureForTest: true,
	})
	if res.Error != "" || !res.Updated || res.SHA256 != hashHex {
		t.Fatalf("unexpected result: %+v", res)
	}
	got, err := os.ReadFile(target)
	if err != nil || !bytes.Equal(got, newBin) {
		t.Fatalf("binary not replaced: got=%q err=%v", got, err)
	}
}

func TestApplyRejectsBadChecksumAndNonHTTPS(t *testing.T) {
	archive := buildZip(t, "gsbwifi-alive.exe", []byte("MZ-new"))
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(releaseWithAssets{
				TagName: "v0.2.0",
				Assets: []releaseAsset{
					{Name: "gsbwifi-alive_0.2.0_windows_amd64.zip", BrowserDownloadURL: srv.URL + "/pkg.zip"},
					{Name: "checksums.txt", BrowserDownloadURL: srv.URL + "/checksums.txt"},
				},
			})
		case "/checksums.txt":
			_, _ = fmt.Fprintf(w, "%s  gsbwifi-alive_0.2.0_windows_amd64.zip\n", strings.Repeat("0", 64))
		case "/pkg.zip":
			_, _ = w.Write(archive)
		}
	}))
	defer srv.Close()

	target := filepath.Join(t.TempDir(), "gsbwifi-alive.exe")
	_ = os.WriteFile(target, []byte("old-exe"), 0o755)

	// Without AllowInsecureForTest, HTTP URL must be rejected.
	resHTTP := Apply(context.Background(), ApplyOptions{
		Current: "v0.1.5", TargetPath: target, URL: srv.URL + "/latest", Client: srv.Client(), GOOS: "windows", GOARCH: "amd64",
	})
	if resHTTP.Error == "" || resHTTP.Updated {
		t.Fatalf("expected non-HTTPS rejection, got %+v", resHTTP)
	}

	// With AllowInsecureForTest, bad SHA-256 must fail and leave target intact.
	resBad := Apply(context.Background(), ApplyOptions{
		Current: "v0.1.5", TargetPath: target, URL: srv.URL + "/latest", Client: srv.Client(), GOOS: "windows", GOARCH: "amd64", AllowInsecureForTest: true,
	})
	if !strings.Contains(resBad.Error, "sha256 mismatch") || resBad.Updated {
		t.Fatalf("expected sha256 mismatch, got %+v", resBad)
	}
	got, _ := os.ReadFile(target)
	if string(got) != "old-exe" {
		t.Fatalf("target modified on failed checksum: %q", got)
	}
}

func TestParseChecksumRejectsNonHex(t *testing.T) {
	bad := strings.Repeat("z", 64) + "  gsbwifi-alive_0.2.0_linux_amd64.tar.gz\n"
	if _, err := parseChecksum(bad, "gsbwifi-alive_0.2.0_linux_amd64.tar.gz"); err == nil {
		t.Fatal("expected error for non-hex sha256")
	}
}

func TestSafeHTTPClientBlocksRedirectDowngrade(t *testing.T) {
	httpTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("downgraded"))
	}))
	defer httpTarget.Close()

	httpsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, httpTarget.URL+"/asset", http.StatusFound)
	}))
	defer httpsSrv.Close()

	client := safeHTTPClient(httpsSrv.Client(), false)
	if _, err := client.Get(httpsSrv.URL + "/start"); err == nil {
		t.Fatal("expected HTTPS->HTTP redirect downgrade to be rejected")
	}
}
