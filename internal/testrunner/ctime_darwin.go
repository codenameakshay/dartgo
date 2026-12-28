package testrunner

import (
	"os"
	"syscall"
)

// ctimeNs is the inode change time of fi in ns, or 0 when unknown.
func ctimeNs(fi os.FileInfo) int64 {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return st.Ctimespec.Sec*1e9 + st.Ctimespec.Nsec
	}
	return 0
}

// inode is the inode number of fi, or 0 when unknown.
func inode(fi os.FileInfo) uint64 {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Ino)
	}
	return 0
}
