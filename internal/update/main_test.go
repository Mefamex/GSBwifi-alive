package update

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestMain(m *testing.M) {
	// Copies of this test binary act as a downloaded gsbwifi-alive.
	if ver := os.Getenv("FAKE_CANDIDATE_VERSION"); ver != "" && len(os.Args) > 1 {
		if os.Args[1] == "version" {
			fmt.Printf("gsbwifi-alive %s\ncommit: x\n", ver)
		} else {
			ok := os.Getenv("FAKE_CANDIDATE_OK")
			if ok == "rejects settings" {
				ok = fmt.Sprint(!slices.Contains(os.Args, "--settings"))
			}
			fmt.Printf("{\"ok\": %s}\n", ok)
		}
		os.Exit(0)
	}
	// The archives of these tests hold text, not a program.
	checkCandidate = func(context.Context, string, string, ...string) error { return nil }
	os.Exit(m.Run())
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
