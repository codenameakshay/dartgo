package formatcli

import (
	"os"
	"syscall"
)

func hasSpecialMetadata(f *os.File, _ os.FileInfo) (bool, error) {
	n, _, errno := syscall.Syscall(syscall.SYS_FLISTXATTR, f.Fd(), 0, 0)
	if errno == syscall.ENOTSUP {
		return false, nil
	}
	if errno != 0 {
		return false, errno
	}
	return n > 0, nil
}

func fileCtimeNs(info os.FileInfo) (int64, bool) {
	if st, ok := info.Sys().(*syscall.Stat_t); ok && st != nil {
		return st.Ctim.Nano(), true
	}
	return 0, false
}
