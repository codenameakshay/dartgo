package testrunner

import (
	"os"
	"syscall"
)

// ctimeNs is the inode change time of fi in ns, or 0 when unknown.
func ctimeNs(fi os.FileInfo) int64 {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return int64(st.Ctim.Sec)*1e9 + int64(st.Ctim.Nsec)
	}
	return 0
}
