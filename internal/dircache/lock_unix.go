//go:build unix

package dircache

import (
	"errors"
	"os"
	"syscall"
	"time"
)

func tryLock(path string) (unlock func(), busy bool, err error) {
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
		if err != nil {
			return nil, false, err
		}
		for {
			err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
			if !errors.Is(err, syscall.EINTR) {
				break
			}
		}
		if err != nil {
			_ = f.Close()
			return nil, errors.Is(err, syscall.EWOULDBLOCK), err
		}
		// Prune can have deleted the file after it was opened here. Then the next process makes
		// a new one, and a lock on the old one keeps nobody out.
		mine, err := f.Stat()
		if err != nil {
			_ = f.Close()
			return nil, false, err
		}
		if there, err := os.Stat(path); err != nil || !os.SameFile(mine, there) {
			_ = f.Close()
			continue
		}
		now := time.Now()
		_ = os.Chtimes(path, now, now) // for Prune
		return func() { _ = f.Close() }, false, nil
	}
}

// removeLock deletes a lock file that no process holds.
func removeLock(path string) {
	if unlock, ok := TryLock(path); ok {
		_ = os.Remove(path)
		unlock()
	}
}
