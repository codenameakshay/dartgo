//go:build unix

package formatcli

import (
	"os"
	"syscall"
)

func identity(info os.FileInfo) fileIdentity {
	st := info.Sys().(*syscall.Stat_t)
	return fileIdentity{
		uid: int(st.Uid), gid: int(st.Gid), links: uint64(st.Nlink),
		dev: uint64(st.Dev), ino: uint64(st.Ino),
	}
}
