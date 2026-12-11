package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

func TestVerifyAfterSetupAcceptsValidCredentials(t *testing.T) {
	var out bytes.Buffer
	asked := 0
	verifyAfterSetup(&out, func() error { return nil }, func() bool { asked++; return true })
	if asked != 0 || !strings.Contains(out.String(), "doğru") {
		t.Fatalf("asked=%d out=%q", asked, out.String())
	}
}

func TestVerifyAfterSetupRepromptsOnRejection(t *testing.T) {
	var out bytes.Buffer
	results := []error{&portal.Error{Code: portal.CodeInvalidCredentials}, nil}
	calls, asked := 0, 0
	check := func() error { err := results[calls]; calls++; return err }
	verifyAfterSetup(&out, check, func() bool { asked++; return true })
	if calls != 2 || asked != 1 || !strings.Contains(out.String(), "doğru") {
		t.Fatalf("calls=%d asked=%d out=%q", calls, asked, out.String())
	}
}

func TestVerifyAfterSetupStopsAfterThreeRejections(t *testing.T) {
	var out bytes.Buffer
	calls, asked := 0, 0
	check := func() error { calls++; return &portal.Error{Code: portal.CodeInvalidCredentials} }
	verifyAfterSetup(&out, check, func() bool { asked++; return true })
	if calls != 3 || asked != 3 || !strings.Contains(out.String(), "yine reddedildi") {
		t.Fatalf("calls=%d asked=%d out=%q", calls, asked, out.String())
	}
}

func TestVerifyAfterSetupContinuesWhenPortalUnreachable(t *testing.T) {
	var out bytes.Buffer
	asked := 0
	for _, err := range []error{
		&portal.Error{Code: portal.CodeNetworkError},
		&portal.Error{Code: portal.CodeCaptchaRequired},
		&portal.Error{Code: portal.CodeLoginFailed},
		errors.New("config"),
	} {
		out.Reset()
		verifyAfterSetup(&out, func() error { return err }, func() bool { asked++; return true })
		if !strings.Contains(out.String(), "denenemedi") {
			t.Fatalf("%v: out=%q", err, out.String())
		}
	}
	if asked != 0 {
		t.Fatalf("asked=%d for non-credential errors", asked)
	}
}
