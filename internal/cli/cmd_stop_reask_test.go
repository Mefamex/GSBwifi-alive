package cli

import (
	"context"
	"testing"
	"time"
)

func TestAskUntilDoneReturnsWhenRunEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	blocked := make(chan struct{})
	defer close(blocked)
	time.AfterFunc(20*time.Millisecond, cancel)
	result := make(chan bool, 1)
	go func() { result <- askUntilDone(ctx, func() bool { <-blocked; return true }) }()
	select {
	case ok := <-result:
		if ok {
			t.Fatal("an unanswered question counted as saved")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting for the answer after the context ended")
	}
	if !askUntilDone(context.Background(), func() bool { return true }) {
		t.Fatal("answer lost")
	}
}
