package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

func withVersion(t *testing.T, value string) {
	t.Helper()
	original := version
	version = value
	t.Cleanup(func() { version = original })
}

func updateTestServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

func withUpdateServer(t *testing.T, server *httptest.Server) {
	t.Helper()
	origURL, origClient := updateEndpoint, updateClient
	updateEndpoint = func() string { return server.URL }
	updateClient = server.Client()
	t.Cleanup(func() {
		updateEndpoint = origURL
		updateClient = origClient
	})
}

func TestUpdateHumanReportsNewerRelease(t *testing.T) {
	isolateEnvironment(t)
	withVersion(t, "v0.1.2")
	server := updateTestServer(t, http.StatusOK, `{"tag_name":"v0.2.0","html_url":"https://example.test/r"}`)
	withUpdateServer(t, server)

	var stdout, stderr bytes.Buffer
	if code := run([]string{"update"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("unexpected exit code %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Yeni sürüm var: v0.2.0") {
		t.Fatalf("missing update notice: %s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "İndir: https://github.com/Mefamex/GSBwifi-alive/releases/tag/v0.2.0") {
		t.Fatalf("missing download URL: %s", stdout.String())
	}
}

func TestUpdateJSONReportsUpdateAvailable(t *testing.T) {
	isolateEnvironment(t)
	withVersion(t, "v0.1.2")
	server := updateTestServer(t, http.StatusOK, `{"tag_name":"v0.2.0"}`)
	withUpdateServer(t, server)

	var stdout, stderr bytes.Buffer
	if code := run([]string{"update", "--json"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("unexpected exit code %d: %s", code, stderr.String())
	}
	var res update.Result
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout.String())
	}
	if !res.UpdateAvailable || res.Latest != "v0.2.0" {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestUpdateServerErrorIsSilentFailure(t *testing.T) {
	isolateEnvironment(t)
	withVersion(t, "v0.1.2")
	server := updateTestServer(t, http.StatusInternalServerError, `boom`)
	withUpdateServer(t, server)

	var stdout, stderr bytes.Buffer
	if code := run([]string{"update"}, &stdout, &stderr); code != exitError {
		t.Fatalf("expected exit %d, got %d", exitError, code)
	}
	if !strings.Contains(stderr.String(), "güncelleme kontrol edilemedi") {
		t.Fatalf("missing failure notice: %s", stderr.String())
	}
}
