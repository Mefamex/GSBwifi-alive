package open

import (
	"os"
	"testing"
	"time"
)

func waitForFile(t *testing.T, path, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		data, err := os.ReadFile(path)
		if err == nil && string(data) == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("launcher did not record %q (got %q, err %v)", want, data, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
