package testrunner

import (
	"os"
	"syscall"
	"unsafe"
)

var getFileInformationByHandleEx = syscall.NewLazyDLL("kernel32.dll").NewProc("GetFileInformationByHandleEx")

// fileID returns the change time in ns and the index of the file, or 0 when unknown.
// os.FileInfo has neither on Windows.
func fileID(path string, _ os.FileInfo) (ctime int64, ino uint64) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	h := syscall.Handle(f.Fd())
	var info syscall.ByHandleFileInformation
	if syscall.GetFileInformationByHandle(h, &info) != nil {
		return 0, 0
	}
	var basic struct { // FILE_BASIC_INFO
		creation, access, write, change syscall.Filetime
		attributes                      uint32
		_                               uint32
	}
	r, _, _ := getFileInformationByHandleEx.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&basic)), unsafe.Sizeof(basic))
	if r == 0 {
		return 0, 0
	}
	return basic.change.Nanoseconds(), uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow)
}
