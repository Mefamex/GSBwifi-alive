package plugin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
)

// ErrReplaceTimeout reports that an active instance did not release run.lock
// within the replacement timeout. No hard kill is attempted.
var ErrReplaceTimeout = errors.New("mevcut gsbwifi-alive oturumu zaman aşımı içinde durmadı")

// ErrUnverifiedInstance reports that run.lock is held without verifiable
// instance metadata, so cooperative replacement refuses to proceed.
var ErrUnverifiedInstance = errors.New("çalışan oturum doğrulanamadı; güvenli değiştirme yapılamıyor")

// InstanceMeta identifies the current run.lock holder.
type InstanceMeta struct {
	InstanceID string `json:"instance_id"`
	PID        int    `json:"pid"`
	StartedAt  string `json:"started_at"`
}

// StopRequest asks one specific running instance to stop gracefully.
type StopRequest struct {
	RequestID        string `json:"request_id"`
	TargetInstanceID string `json:"target_instance_id"`
	RequesterPID     int    `json:"requester_pid"`
	RequestedAt      string `json:"requested_at"`
}

// MetaPath returns the instance metadata file path for stateDir.
func MetaPath(stateDir string) string { return filepath.Join(stateDir, LockFileName+".meta") }

// StopPath returns the cooperative stop-request path for stateDir.
func StopPath(stateDir string) string { return filepath.Join(stateDir, LockFileName+".stop") }

// ReplaceLockPath returns the serialization lock path for concurrent --replace calls.
func ReplaceLockPath(stateDir string) string { return filepath.Join(stateDir, LockFileName+".replace") }

// NewInstanceMeta creates metadata for the current process.
func NewInstanceMeta() InstanceMeta {
	return InstanceMeta{
		InstanceID: newRandomID(),
		PID:        os.Getpid(),
		StartedAt:  time.Now().UTC().Format(time.RFC3339Nano),
	}
}

func newRandomID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("fallback-%d-%d", os.Getpid(), time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

// WriteMeta atomically writes instance metadata with mode 0600.
func WriteMeta(stateDir string, meta InstanceMeta) error {
	return writeReplaceJSON(MetaPath(stateDir), meta)
}

// ReadMeta reads the current instance metadata.
func ReadMeta(stateDir string) (InstanceMeta, error) {
	var meta InstanceMeta
	data, err := fsutil.ReadFileBounded(MetaPath(stateDir), 64*1024)
	if err != nil {
		return meta, err
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return InstanceMeta{}, err
	}
	return meta, nil
}

// RemoveMetaIfMatch removes metadata only if its instance_id matches.
func RemoveMetaIfMatch(stateDir, instanceID string) {
	if instanceID == "" {
		return
	}
	meta, err := ReadMeta(stateDir)
	if err != nil || meta.InstanceID != instanceID {
		return
	}
	_ = os.Remove(MetaPath(stateDir))
}

// WriteStopRequest atomically writes a cooperative stop request.
func WriteStopRequest(stateDir string, req StopRequest) error {
	return writeReplaceJSON(StopPath(stateDir), req)
}

// ReadStopRequest reads the current stop request.
func ReadStopRequest(stateDir string) (StopRequest, error) {
	var req StopRequest
	data, err := fsutil.ReadFileBounded(StopPath(stateDir), 64*1024)
	if err != nil {
		return req, err
	}
	if err := json.Unmarshal(data, &req); err != nil {
		return StopRequest{}, err
	}
	return req, nil
}

// RemoveStopRequestIfMatch deletes the stop request only if request_id matches.
func RemoveStopRequestIfMatch(stateDir, requestID string) {
	if requestID == "" {
		return
	}
	req, err := ReadStopRequest(stateDir)
	if err != nil || req.RequestID != requestID {
		return
	}
	_ = os.Remove(StopPath(stateDir))
}

// WatchStop polls for a matching stop request and calls onStop once.
func WatchStop(ctx context.Context, stateDir, instanceID string, poll time.Duration, onStop func()) {
	if instanceID == "" || onStop == nil {
		return
	}
	if poll <= 0 {
		poll = 200 * time.Millisecond
	}
	ticker := time.NewTicker(poll)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			req, err := ReadStopRequest(stateDir)
			if err != nil || req.RequestID == "" {
				continue
			}
			if req.TargetInstanceID == instanceID {
				onStop()
				return
			}
		}
	}
}

func writeReplaceJSON(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, data, 0o600)
}
