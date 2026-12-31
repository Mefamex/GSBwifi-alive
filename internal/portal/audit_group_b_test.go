package portal

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type auditRoundTrip func(*http.Request) (*http.Response, error)

func (f auditRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestEndSession403AndCaptcha(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
	}{
		{"403 plain", http.StatusForbidden, "forbidden", CodeLoginFailed},
		{"403 captcha", http.StatusForbidden, "please solve captcha", CodeCaptchaRequired},
		{"401 plain", http.StatusUnauthorized, "unauthorized", CodeInvalidCredentials},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &http.Client{Transport: auditRoundTrip(func(req *http.Request) (*http.Response, error) {
				if req.Method == http.MethodGet {
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       io.NopCloser(strings.NewReader(`<form id="servisUpdateForm" name="servisUpdateForm" action="/index.html" method="post"><input type="hidden" name="javax.faces.ViewState" value="v1"><button id="servisUpdateForm:j_idt1" name="servisUpdateForm:j_idt1">Oturumu Sonlandır</button></form>`)),
						Request:    req,
					}, nil
				}
				return &http.Response{
					StatusCode: tc.status,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(tc.body)),
					Request:    req,
				}, nil
			})}
			p, err := NewWithClient(Config{
				LoginURL:      "https://wifi.gsb.gov.tr/j_spring_security_check",
				TestURL:       "http://connectivitycheck.gstatic.com/generate_204",
				UsernameField: "j_username",
				PasswordField: "j_password",
				SuccessText:   "ok",
			}, client)
			if err != nil {
				t.Fatal(err)
			}
			_, err = p.EndSessionWithCredentials(context.Background(), "test-tc", "pw")
			if CodeOf(err) != tc.wantCode {
				t.Fatalf("got code %q (err=%v), want %q", CodeOf(err), err, tc.wantCode)
			}
		})
	}
}

func TestErrWebLoginRejectedIsNotInvalidCredentials(t *testing.T) {
	if got := CodeOf(errWebLoginRejected()); got != CodeLoginFailed {
		t.Fatalf("got %q, want %q", got, CodeLoginFailed)
	}
}

func TestParseQuotaTurkishUppercaseLabels(t *testing.T) {
	page := `<table>
		<tr><td>PAKET TİPİ</td><td>Toplam</td></tr>
		<tr><td>TOPLAM KOTA (MB)</td><td>32768</td></tr>
		<tr><td>TOPLAM KALAN KOTA (MB)</td><td>1024</td></tr>
		<tr><td>BAŞLANGIÇ TARİHİ</td><td>01.12.2026</td></tr>
		<tr><td>KALAN KOTA ZAMANI</td><td>12 saat</td></tr>
	</table>`
	report, err := parseQuotaPackages(page)
	if err != nil {
		t.Fatalf("parseQuotaPackages: %v", err)
	}
	if len(report.Packages) != 1 || report.Packages[0].StartDate != "01.12.2026" || report.Packages[0].RemainingTime != "12 saat" {
		t.Fatalf("unexpected report: %+v", report.Packages)
	}
}
