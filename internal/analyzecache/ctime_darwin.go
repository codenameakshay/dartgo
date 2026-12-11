//go:build darwin

package analyzecache

import (
	"os"
	"syscall"
)

func statCtimeNano(info os.FileInfo) int64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return st.Ctimespec.Nano()
	}
	return 0
}
