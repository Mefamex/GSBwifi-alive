package update

import (
	"errors"
	"testing"
)

func TestSafeReasonDoesNotMisclassifyTarSubstring(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{errors.New("stage update: target busy"), "replace_error"},
		{errors.New("restart failed"), "update_error"},
		{errors.New("read tar: unexpected EOF"), "archive_error"},
		{errors.New("open gzip: invalid header"), "archive_error"},
		{errors.New("backup current binary: busy"), "replace_error"},
		{errors.New("diskteki program degisti"), "binary_changed"},
	}
	for _, tc := range cases {
		if got := SafeReason(tc.err); got != tc.want {
			t.Errorf("SafeReason(%q) = %q, want %q", tc.err, got, tc.want)
		}
	}
}
