package update

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
)

// fileVersion turns a version into the X.Y.Z used in file names.
func fileVersion(v string) string {
	n, _, _ := parse(v)
	return fmt.Sprintf("%d.%d.%d", n[0], n[1], n[2])
}

// swap puts candidate in place of exe and keeps the old program as
// <exe>.old-X.Y.Z. The version in the name matters on Windows: a backup that is
// still running cannot be overwritten by the next update.
func swap(stateDir, exe, candidate, from, to string) error {
	previous, hadPrevious := LoadPending(stateDir)
	p := Pending{From: from, To: to, Binary: exe, Backup: exe + ".old-" + fileVersion(from)}
	if err := writeState(stateDir, pendingName, p); err != nil {
		return fmt.Errorf("güncelleme kaydı yazılamadı: %w", err)
	}
	err := replaceProgram(exe, candidate, p.Backup)
	switch {
	case err == nil:
	case strings.Contains(err.Error(), "rollback failed"):
		// Keep update-pending.json so the backup record is never lost.
	case hadPrevious: // the installed version still needs its own way back
		_ = writeState(stateDir, pendingName, previous)
	default:
		removePending(stateDir)
	}
	return err
}

func replaceProgram(exe, candidate, backup string) error {
	if runtime.GOOS == "windows" {
		// A running program cannot be overwritten there, but it can be renamed.
		// fsutil.RenameReplace retries briefly on transient sharing violations.
		if err := fsutil.RenameReplace(exe, backup); err != nil {
			return fmt.Errorf("backup current binary: %w", err)
		}
		if err := fsutil.RenameReplace(candidate, exe); err != nil {
			if restoreErr := fsutil.RenameReplace(backup, exe); restoreErr != nil {
				return fmt.Errorf("replace binary: %w (rollback failed: %v)", err, restoreErr)
			}
			return fmt.Errorf("replace binary: %w", err)
		}
		return nil
	}
	// Copy, then rename over exe: the program exists at every moment.
	if err := copyProgram(exe, backup); err != nil {
		return fmt.Errorf("backup current binary: %w", err)
	}
	if err := os.Rename(candidate, exe); err != nil {
		_ = os.Remove(backup)
		return fmt.Errorf("replace binary: %w", err)
	}
	return nil
}

// restore puts the backup of p back in place.
func restore(p Pending) error {
	if !validBackupPath(p.Binary, p.Backup) {
		return fmt.Errorf("güvensiz yedek yolu")
	}
	info, err := os.Lstat(p.Backup)
	if err != nil {
		return fmt.Errorf("önceki sürümün yedeği yok: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("yedek dosyası normal dosya değil")
	}
	if runtime.GOOS != "windows" {
		if err := copyProgram(p.Backup, p.Binary); err != nil {
			return fmt.Errorf("önceki sürüm geri konamadı: %w", err)
		}
		_ = os.Remove(p.Backup)
		return nil
	}
	failed := fmt.Sprintf("%s.failed-%s.%d", p.Binary, fileVersion(p.To), os.Getpid())
	moved := fsutil.RenameReplace(p.Binary, failed) == nil
	if err := fsutil.RenameReplace(p.Backup, p.Binary); err != nil {
		if moved {
			_ = fsutil.RenameReplace(failed, p.Binary)
		}
		return fmt.Errorf("önceki sürüm geri konamadı: %w", err)
	}
	_ = os.Remove(failed)
	return nil
}

func validBackupPath(binary, backup string) bool {
	if binary == "" || backup == "" {
		return false
	}
	if filepath.Dir(binary) != filepath.Dir(backup) {
		return false
	}
	return strings.HasPrefix(filepath.Base(backup), filepath.Base(binary)+".old-")
}

func copyProgram(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(dst, data, 0o755)
}

// leftover matches the suffixes of our own update files; `.old.<pid>` was
// written by versions up to v0.1.14 on Windows. The folder is often shared
// (~/.local/bin), so nothing else may match.
var leftover = regexp.MustCompile(`^\.(old-\d+\.\d+\.\d+|old\.\d+|(new|failed)-\d+\.\d+\.\d+\.\d+)$`)

// The newest backup stays until the next update: 90 healthy seconds do not prove
// that the portal login of the new version works.
func removeLeftovers(exe string) {
	entries, err := os.ReadDir(filepath.Dir(exe))
	if err != nil {
		return
	}
	newest := ""
	for _, e := range entries {
		ver, ok := strings.CutPrefix(e.Name(), filepath.Base(exe)+".old-")
		if ok && leftover.MatchString(".old-"+ver) && (newest == "" || Newer("v"+newest, "v"+ver)) {
			newest = ver
		}
	}
	for _, e := range entries {
		suffix, ok := strings.CutPrefix(e.Name(), filepath.Base(exe))
		if ok && e.Type().IsRegular() && leftover.MatchString(suffix) && suffix != ".old-"+newest {
			_ = os.Remove(filepath.Join(filepath.Dir(exe), e.Name()))
		}
	}
}

// CleanLeftovers removes files of finished updates that could not be removed
// earlier: Windows keeps a backup locked while the supervisor runs from it. It
// does nothing while an update is pending or being installed.
func CleanLeftovers(stateDir string) {
	exe, err := ExecutablePath("")
	if err != nil {
		return
	}
	lock, err := lockApply(context.Background(), stateDir, 0)
	if err != nil {
		return
	}
	defer func() { _ = lock.Release() }()
	if _, pending := LoadPending(stateDir); !pending {
		removeLeftovers(exe)
	}
}
