package cli

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
)

func TestSyncWriterConcurrentWrites(t *testing.T) {
	var buf bytes.Buffer
	sw := &syncWriter{w: &buf}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				fmt.Fprintf(sw, "worker-%d-line-%d\n", id, j)
			}
		}(i)
	}
	wg.Wait()
	if got := bytes.Count(buf.Bytes(), []byte("\n")); got != 200 {
		t.Fatalf("line count = %d, want 200", got)
	}
}
