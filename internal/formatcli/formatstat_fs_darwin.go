//go:build darwin

package formatcli

import (
	"os"
	"sync"
	"syscall"
)

const darwinMntLocal = 0x1000

var localStatFSCache sync.Map // map[uint64]bool (dev -> reliable local POSIX FS)

func isReliableLocalStatFS(f *os.File, info os.FileInfo) bool {
	if f == nil || info == nil || !info.Mode().IsRegular() {
		return false
	}
	dev := identity(info).dev
	if v, ok := localStatFSCache.Load(dev); ok {
		return v.(bool)
	}
	var stfs syscall.Statfs_t
	ok := false
	if err := syscall.Fstatfs(int(f.Fd()), &stfs); err == nil && stfs.Flags&darwinMntLocal != 0 {
		ok = isReliableDarwinFSType(darwinFSTypeName(stfs.Fstypename[:]))
	}
	localStatFSCache.Store(dev, ok)
	return ok
}

func darwinFSTypeName(raw []int8) string {
	buf := make([]byte, 0, len(raw))
	for _, c := range raw {
		if c == 0 {
			break
		}
		buf = append(buf, byte(c))
	}
	return string(buf)
}

func isReliableDarwinFSType(name string) bool {
	switch name {
	case "apfs", "hfs", "ufs":
		return true
	default:
		return false
	}
}
