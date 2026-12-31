//go:build windows

package fsutil

import (
	"syscall"
	"time"
	"unsafe"
)

const (
	movefileReplaceExisting      = 0x1
	movefileWriteThrough         = 0x8
	errorSharingViolation        = syscall.Errno(32)
	renameSharingRetryIterations = 8
)

var procMoveFileExW = syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")

// RenameReplace atomically replaces newPath with oldPath, retrying briefly on
// Windows sharing violations.
func RenameReplace(oldPath, newPath string) error {
	return renameReplace(oldPath, newPath)
}

func renameReplace(oldPath, newPath string) error {
	oldPtr, err := syscall.UTF16PtrFromString(oldPath)
	if err != nil {
		return err
	}
	newPtr, err := syscall.UTF16PtrFromString(newPath)
	if err != nil {
		return err
	}
	for attempt := 0; attempt < renameSharingRetryIterations; attempt++ {
		r, _, callErr := procMoveFileExW.Call(
			uintptr(unsafe.Pointer(oldPtr)),
			uintptr(unsafe.Pointer(newPtr)),
			movefileReplaceExisting|movefileWriteThrough,
		)
		if r != 0 {
			return nil
		}
		if callErr != errorSharingViolation {
			if callErr != syscall.Errno(0) {
				return callErr
			}
			return syscall.EINVAL
		}
		time.Sleep(15 * time.Millisecond)
	}
	return errorSharingViolation
}
