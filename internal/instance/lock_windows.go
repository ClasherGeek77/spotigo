//go:build windows

package instance

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

const (
	lockfileFailImmediately = 0x1
	lockfileExclusiveLock   = 0x2
	errorLockViolation      = syscall.Errno(33)
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx   = kernel32.NewProc("LockFileEx")
	procUnlockFileEx = kernel32.NewProc("UnlockFileEx")
)

// tryLock takes an exclusive LockFileEx lock on the first byte without waiting. It reports false (and no error)
// when another process holds it.
func tryLock(file *os.File) (bool, error) {
	overlapped := new(syscall.Overlapped)
	flags := uintptr(lockfileExclusiveLock | lockfileFailImmediately)
	result, _, callErr := procLockFileEx.Call(file.Fd(), flags, 0, 1, 0, uintptr(unsafe.Pointer(overlapped)))
	if result != 0 {
		return true, nil
	}
	if errors.Is(callErr, errorLockViolation) {
		return false, nil
	}
	return false, callErr
}

func unlock(file *os.File) {
	overlapped := new(syscall.Overlapped)
	_, _, _ = procUnlockFileEx.Call(file.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(overlapped)))
}
