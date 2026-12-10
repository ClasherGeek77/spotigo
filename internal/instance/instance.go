// Package instance guarantees that only one spotigo player runs at a time.
//
// The process-list check alone is racy when two launches start at the same moment (Launchpad, Dock and the
// command line), so the first one takes an OS file lock and the others see it taken.
package instance

import (
	"fmt"
	"os"
	"path/filepath"
)

const lockFileName = "instance.lock"

// Lock is a held instance lock. The OS drops it when the process ends, even after a crash.
type Lock struct {
	file *os.File
}

// Acquire tries to take the lock in dir. It returns nil and no error when another instance already holds it.
func Acquire(dir string) (*Lock, error) {
	err := os.MkdirAll(dir, 0o755)
	if err != nil {
		return nil, fmt.Errorf("creating %s: %w", dir, err)
	}
	file, err := os.OpenFile(filepath.Join(dir, lockFileName), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("opening the instance lock: %w", err)
	}
	held, err := tryLock(file)
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("locking %s: %w", file.Name(), err)
	}
	if !held {
		_ = file.Close()
		return nil, nil
	}
	return &Lock{file: file}, nil
}

// Release gives the lock back. It is safe to call on a nil Lock.
func (lock *Lock) Release() {
	if lock == nil {
		return
	}
	unlock(lock.file)
	_ = lock.file.Close()
}
