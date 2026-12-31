package plugin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
)

// AcquireLockWithReplace acquires run.lock, gracefully stopping a verified
// existing holder first if needed. Concurrent replacements are serialized via
// ReplaceLockPath. Never hard-kills any process; fails closed on timeout or
// missing metadata.
func AcquireLockWithReplace(ctx context.Context, stateDir string, timeout time.Duration) (*Lock, InstanceMeta, error) {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, InstanceMeta{}, fmt.Errorf("create state directory: %w", err)
	}
	deadline := time.Now().Add(timeout)

	replaceLock, err := acquireFileLockBounded(ctx, ReplaceLockPath(stateDir), deadline)
	if err != nil {
		var busy *AlreadyRunningError
		if errors.As(err, &busy) {
			return nil, InstanceMeta{}, ErrReplaceTimeout
		}
		return nil, InstanceMeta{}, err
	}
	defer func() { _ = replaceLock.Release() }()

	if lock, err := AcquireLock(stateDir); err == nil {
		meta := NewInstanceMeta()
		if werr := WriteMeta(stateDir, meta); werr != nil {
			_ = lock.Release()
			return nil, InstanceMeta{}, fmt.Errorf("oturum metadata yazılamadı: %w", werr)
		}
		return lock, meta, nil
	} else {
		var busy *AlreadyRunningError
		if !errors.As(err, &busy) {
			return nil, InstanceMeta{}, err
		}
	}

	targetMeta, err := waitForReplaceMeta(ctx, stateDir, deadline)
	if err != nil || targetMeta.InstanceID == "" {
		if lock, acqErr := AcquireLock(stateDir); acqErr == nil {
			meta := NewInstanceMeta()
			if werr := WriteMeta(stateDir, meta); werr != nil {
				_ = lock.Release()
				return nil, InstanceMeta{}, fmt.Errorf("oturum metadata yazılamadı: %w", werr)
			}
			return lock, meta, nil
		}
		return nil, InstanceMeta{}, ErrUnverifiedInstance
	}

	reqID := newRandomID()
	req := StopRequest{
		RequestID:        reqID,
		TargetInstanceID: targetMeta.InstanceID,
		RequesterPID:     os.Getpid(),
		RequestedAt:      time.Now().UTC().Format(time.RFC3339Nano),
	}
	if err := WriteStopRequest(stateDir, req); err != nil {
		return nil, InstanceMeta{}, fmt.Errorf("stop isteği yazılamadı: %w", err)
	}
	defer RemoveStopRequestIfMatch(stateDir, reqID)

	lock, err := acquireRunLockBounded(ctx, stateDir, deadline)
	if err != nil {
		var busy *AlreadyRunningError
		if errors.As(err, &busy) {
			return nil, InstanceMeta{}, ErrReplaceTimeout
		}
		return nil, InstanceMeta{}, err
	}
	meta := NewInstanceMeta()
	if werr := WriteMeta(stateDir, meta); werr != nil {
		_ = lock.Release()
		return nil, InstanceMeta{}, fmt.Errorf("oturum metadata yazılamadı: %w", werr)
	}
	return lock, meta, nil
}

// AcquireLockWait takes run.lock, retrying until timeout while another process
// holds it.
func AcquireLockWait(ctx context.Context, stateDir string, timeout time.Duration) (*Lock, error) {
	return acquireRunLockBounded(ctx, stateDir, time.Now().Add(timeout))
}

// AcquireFile takes the same kind of OS lock on another file, retrying until
// timeout; *AlreadyRunningError means it stayed busy.
func AcquireFile(ctx context.Context, path string, timeout time.Duration) (*Lock, error) {
	return acquireFileLockBounded(ctx, path, time.Now().Add(timeout))
}

func waitForReplaceMeta(ctx context.Context, stateDir string, deadline time.Time) (InstanceMeta, error) {
	metaDeadline := time.Now().Add(500 * time.Millisecond)
	if deadline.Before(metaDeadline) {
		metaDeadline = deadline
	}
	for {
		if meta, err := ReadMeta(stateDir); err == nil && meta.InstanceID != "" {
			return meta, nil
		}
		if !time.Now().Before(metaDeadline) {
			return InstanceMeta{}, ErrUnverifiedInstance
		}
		if err := sleepReplacePoll(ctx, 20*time.Millisecond); err != nil {
			return InstanceMeta{}, err
		}
	}
}

func acquireRunLockBounded(ctx context.Context, stateDir string, deadline time.Time) (*Lock, error) {
	for {
		lock, err := AcquireLock(stateDir)
		if err == nil {
			return lock, nil
		}
		var busy *AlreadyRunningError
		if !errors.As(err, &busy) || !time.Now().Before(deadline) {
			return nil, err
		}
		if err := sleepReplacePoll(ctx, 25*time.Millisecond); err != nil {
			return nil, err
		}
	}
}

func acquireFileLockBounded(ctx context.Context, path string, deadline time.Time) (*Lock, error) {
	for {
		file, err := fsutil.OpenNoFollow(path, os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			return nil, err
		}
		if err := tryLockFile(file); err == nil {
			return &Lock{path: path, pid: os.Getpid(), file: file}, nil
		} else {
			_ = file.Close()
			if !errors.Is(err, errLockBusy) {
				return nil, err
			}
		}
		if !time.Now().Before(deadline) {
			return nil, &AlreadyRunningError{}
		}
		if err := sleepReplacePoll(ctx, 25*time.Millisecond); err != nil {
			return nil, err
		}
	}
}

func sleepReplacePoll(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
