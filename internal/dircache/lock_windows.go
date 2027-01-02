package dircache

import (
	"errors"
	"os"
	"syscall"
	"time"
)

// tryLock opens the file so that nobody else can open it. Windows closes it when the
// process ends.
func tryLock(path string) (unlock func(), busy bool, err error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, false, err
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil,
		syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		const sharingViolation = syscall.Errno(32)
		return nil, errors.Is(err, sharingViolation), err
	}
	now := syscall.NsecToFiletime(time.Now().UnixNano())
	_ = syscall.SetFileTime(h, nil, &now, &now) // for Prune
	return func() { _ = syscall.CloseHandle(h) }, false, nil
}

// removeLock deletes a lock file that no process holds: Windows does not delete an open one.
func removeLock(path string) { _ = os.Remove(path) }
