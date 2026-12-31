package plugin

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
)

// LockFileName is the single-run lock file inside StateDir.
const LockFileName = "run.lock"

// AlreadyRunningError reports that another live process owns the run lock.
type AlreadyRunningError struct {
	PID int
}

func (e *AlreadyRunningError) Error() string {
	return fmt.Sprintf("gsbwifi-alive zaten çalışıyor (pid %d)", e.PID)
}

// LockPath returns the lock file path for stateDir.
func LockPath(stateDir string) string {
	return filepath.Join(stateDir, LockFileName)
}

var errLockBusy = errors.New("run lock busy")

// Lock represents an acquired single-run lock.
type Lock struct {
	path string
	pid  int
	file *os.File
}

// AcquireLock opens state_dir/run.lock and takes an exclusive OS file lock
// that the operating system releases automatically if the process dies.
// The PID written into the file is informational only.
func AcquireLock(stateDir string) (*Lock, error) {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, fmt.Errorf("create state directory: %w", err)
	}
	path := LockPath(stateDir)
	file, err := fsutil.OpenNoFollow(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open run lock: %w", err)
	}
	if err := tryLockFile(file); err != nil {
		_ = file.Close()
		if errors.Is(err, errLockBusy) {
			return nil, &AlreadyRunningError{PID: readLockPID(path)}
		}
		return nil, fmt.Errorf("lock run lock: %w", err)
	}
	pid := os.Getpid()
	pidBytes := []byte(strconv.Itoa(pid) + "\n")
	if _, err := file.WriteAt(pidBytes, 0); err == nil {
		_ = file.Truncate(int64(len(pidBytes)))
	}
	// A failed PID write is not fatal: the OS lock is what matters.
	return &Lock{path: path, pid: pid, file: file}, nil
}

// LockHeld reports whether another open descriptor holds the run lock, and
// the PID recorded in the lock file (0 if unknown).
func LockHeld(stateDir string) (int, bool) {
	path := LockPath(stateDir)
	file, err := fsutil.OpenNoFollow(path, os.O_RDWR, 0)
	if err != nil {
		return 0, false
	}
	defer file.Close()
	pid := readLockPID(path)
	if err := tryLockFile(file); err != nil {
		return pid, errors.Is(err, errLockBusy)
	}
	_ = unlockFile(file)
	return pid, false
}

// LockFree reports that no run holds the lock. Unlike !LockHeld it answers
// false when the lock file cannot be opened, so "unknown" is never read as
// "stopped".
func LockFree(stateDir string) bool {
	file, err := fsutil.OpenNoFollow(LockPath(stateDir), os.O_RDWR, 0)
	if errors.Is(err, os.ErrNotExist) {
		return true
	}
	if err != nil {
		return false
	}
	defer file.Close()
	if err := tryLockFile(file); err != nil {
		return false
	}
	_ = unlockFile(file)
	return true
}

func readLockPID(path string) int {
	data, err := fsutil.ReadFileBounded(path, 64*1024)
	if err != nil {
		return 0
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid < 0 {
		return 0
	}
	return pid
}

// PID returns the PID written by this lock holder.
func (l *Lock) PID() int { return l.pid }

// Release unlocks and closes the lock file. The file itself is kept on
// purpose: removing it after unlocking would let a process that already
// opened the old inode and a process that creates a new file both hold
// "the" lock. A leftover run.lock is harmless because only the OS lock
// counts; the PID inside is informational.
func (l *Lock) Release() error {
	if l == nil || l.file == nil {
		return nil
	}
	_ = l.file.Truncate(0)
	_ = unlockFile(l.file)
	err := l.file.Close()
	l.file = nil
	return err
}
