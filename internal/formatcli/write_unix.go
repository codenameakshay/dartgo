//go:build unix

package formatcli

import (
	"os"
	"syscall"
)

func identity(info os.FileInfo) fileIdentity {
	st := info.Sys().(*syscall.Stat_t)
	return fileIdentity{int(st.Uid), int(st.Gid), uint64(st.Nlink)}
}
