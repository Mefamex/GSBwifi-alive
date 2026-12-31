package selftest

import "testing"

func TestRunPasses(t *testing.T) {
	report := Run("v1.2.3")
	if !report.OK || len(report.Checks) != 6 {
		t.Fatalf("self-test failed: %+v", report)
	}
}
