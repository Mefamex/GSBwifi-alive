package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func buildTarGz(t *testing.T, name string, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw, _ := gzip.NewWriterLevel(&buf, gzip.NoCompression) // slow for real programs under -race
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

func TestApplyInstallsAndKeepsWayBack(t *testing.T) {
	srv := (&fakeRelease{archive: goodArchive(t)}).serve(t)
	target := writeTarget(t)
	stateDir := t.TempDir()
	res := Apply(context.Background(), testOptions(srv, target, stateDir))
	if res.Error != "" || !res.Updated || res.Latest != testTag || len(res.SHA256) != 64 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if got := readFile(t, target); got != "new" {
		t.Fatalf("binary not replaced: %q", got)
	}
	p, ok := LoadPending(stateDir)
	if !ok || p.From != "v0.1.5" || p.To != testTag || !strings.HasSuffix(p.Backup, ".old-0.1.5") {
		t.Fatalf("unexpected pending record: %+v %v", p, ok)
	}
	if got := readFile(t, p.Backup); got != "old" {
		t.Fatalf("backup holds %q", got)
	}
	if left, _ := filepath.Glob(target + ".new-*"); len(left) != 0 {
		t.Fatalf("staged file left behind: %v", left)
	}
}

func TestApplyRejectsBadChecksumAndNonHTTPS(t *testing.T) {
	srv := (&fakeRelease{archive: goodArchive(t), checksums: func(string) string {
		return strings.Repeat("0", 64) + "  " + testAsset + "\n"
	}}).serve(t)
	target := writeTarget(t)
	opts := testOptions(srv, target, t.TempDir())
	if res := Apply(context.Background(), opts); res.Updated || !strings.Contains(res.Error, "sha256 mismatch") {
		t.Fatalf("expected sha256 mismatch, got %+v", res)
	}
	opts.AllowInsecureForTest = false
	if res := Apply(context.Background(), opts); res.Updated || !strings.Contains(res.Error, "non-HTTPS") {
		t.Fatalf("expected non-HTTPS rejection, got %+v", res)
	}
	assertTargetUnchanged(t, target)
}

func TestApplyRejectsFailingCandidate(t *testing.T) {
	orig := checkCandidate
	t.Cleanup(func() { checkCandidate = orig })
	checkCandidate = func(context.Context, string, string) error { return ErrRejected }
	srv := (&fakeRelease{archive: goodArchive(t)}).serve(t)
	target := writeTarget(t)
	if res := applyAgainst(srv, target); res.Updated || res.Error == "" {
		t.Fatalf("candidate that fails its self-test must be refused: %+v", res)
	}
	assertTargetUnchanged(t, target)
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
