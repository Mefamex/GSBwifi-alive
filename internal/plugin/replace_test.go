package plugin

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAcquireLockWithReplaceNoExisting(t *testing.T) {
	stateDir := t.TempDir()
	l, meta, err := AcquireLockWithReplace(context.Background(), stateDir, 2*time.Second)
	if err != nil {
		t.Fatalf("AcquireLockWithReplace: %v", err)
	}
	defer func() {
		RemoveMetaIfMatch(stateDir, meta.InstanceID)
		_ = l.Release()
	}()
	if meta.InstanceID == "" {
		t.Fatal("empty instance_id")
	}
	read, err := ReadMeta(stateDir)
	if err != nil || read.InstanceID != meta.InstanceID {
		t.Fatalf("ReadMeta = (%+v, %v), want %q", read, err, meta.InstanceID)
	}
}

func TestAcquireLockWithReplaceStopsExistingGracefully(t *testing.T) {
	stateDir := t.TempDir()
	l1, err := AcquireLock(stateDir)
	if err != nil {
		t.Fatalf("AcquireLock 1: %v", err)
	}
	meta1 := NewInstanceMeta()
	if err := WriteMeta(stateDir, meta1); err != nil {
		t.Fatalf("WriteMeta: %v", err)
	}

	ctx1, cancel1 := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go WatchStop(ctx1, stateDir, meta1.InstanceID, 10*time.Millisecond, cancel1)
	go func() {
		<-ctx1.Done()
		RemoveMetaIfMatch(stateDir, meta1.InstanceID)
		_ = l1.Release()
		close(stopped)
	}()

	l2, meta2, err := AcquireLockWithReplace(context.Background(), stateDir, 3*time.Second)
	if err != nil {
		t.Fatalf("AcquireLockWithReplace: %v", err)
	}
	defer func() {
		RemoveMetaIfMatch(stateDir, meta2.InstanceID)
		_ = l2.Release()
	}()

	<-stopped
	if meta2.InstanceID == meta1.InstanceID {
		t.Fatal("replacement reused old instance_id")
	}
	if _, err := os.Stat(StopPath(stateDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stop request not cleaned up: %v", err)
	}
}

func TestAcquireLockWithReplaceUnverifiedAndTimeoutFailClosed(t *testing.T) {
	stateDir := t.TempDir()
	l1, err := AcquireLock(stateDir)
	if err != nil {
		t.Fatalf("AcquireLock: %v", err)
	}
	defer func() { _ = l1.Release() }()

	// No metadata -> ErrUnverifiedInstance.
	if _, _, err := AcquireLockWithReplace(context.Background(), stateDir, 250*time.Millisecond); !errors.Is(err, ErrUnverifiedInstance) {
		t.Fatalf("err without meta = %v, want ErrUnverifiedInstance", err)
	}

	// Metadata present but holder ignores stop -> ErrReplaceTimeout.
	_ = WriteMeta(stateDir, NewInstanceMeta())
	if _, _, err := AcquireLockWithReplace(context.Background(), stateDir, 200*time.Millisecond); !errors.Is(err, ErrReplaceTimeout) {
		t.Fatalf("err on timeout = %v, want ErrReplaceTimeout", err)
	}
	if _, statErr := os.Stat(StopPath(stateDir)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("stop request leftover after timeout: %v", statErr)
	}
}

func TestWatchStopIgnoresWrongInstance(t *testing.T) {
	stateDir := t.TempDir()
	_ = WriteStopRequest(stateDir, StopRequest{RequestID: "req-1", TargetInstanceID: "other"})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	var fired atomic.Bool
	WatchStop(ctx, stateDir, "mine", 10*time.Millisecond, func() { fired.Store(true) })
	if fired.Load() {
		t.Fatal("WatchStop fired for wrong target_instance_id")
	}
}

func TestConcurrentReplaceNeverOverlaps(t *testing.T) {
	stateDir := t.TempDir()
	var active, maxActive atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l, meta, err := AcquireLockWithReplace(context.Background(), stateDir, 5*time.Second)
			if err != nil {
				t.Errorf("AcquireLockWithReplace: %v", err)
				return
			}
			cur := active.Add(1)
			for {
				prev := maxActive.Load()
				if cur <= prev || maxActive.CompareAndSwap(prev, cur) {
					break
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
			go WatchStop(ctx, stateDir, meta.InstanceID, 10*time.Millisecond, cancel)
			<-ctx.Done()
			cancel()
			active.Add(-1)
			RemoveMetaIfMatch(stateDir, meta.InstanceID)
			_ = l.Release()
		}()
	}
	wg.Wait()
	if got := maxActive.Load(); got > 1 {
		t.Fatalf("max concurrent holders = %d, want <= 1", got)
	}
}
