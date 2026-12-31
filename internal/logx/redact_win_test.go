package logx

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestRedactorMasksEscapedWindowsUserPathsFromSlogTextHandler(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	winBack := "C:\\" + "Users\\" + "alice\\AppData\\Local\\gsbwifi-alive\\state.json"
	winSlash := "D:/" + "Users/" + "bob/config.yaml"
	logger.Warn("path check",
		"backslash", winBack,
		"slash", winSlash,
	)

	r, err := NewRedactor(RedactStandard, nil)
	if err != nil {
		t.Fatal(err)
	}
	out := r.Redact(buf.String())
	if strings.Contains(out, "alice") || strings.Contains(out, "bob") {
		t.Fatalf("redactor leaked Windows username in slog output:\n%s", out)
	}
	if !strings.Contains(out, "[redacted:") {
		t.Fatalf("expected redacted token in output:\n%s", out)
	}

	strict, err := NewRedactor(RedactStrict, nil)
	if err != nil {
		t.Fatal(err)
	}
	strictOut := strict.Redact(`C:\\Users\\carol\\file.log`)
	if strings.Contains(strictOut, "carol") || !strings.Contains(strictOut, "***") {
		t.Fatalf("strict redactor leaked username: %q", strictOut)
	}
}
