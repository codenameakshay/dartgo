//go:build linux

package formatcli

import (
	"os"
	"sync"
	"syscall"
)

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
	if err := syscall.Fstatfs(int(f.Fd()), &stfs); err == nil {
		ok = isReliableLinuxFSType(int64(stfs.Type))
	}
	localStatFSCache.Store(dev, ok)
	return ok
}

func isReliableLinuxFSType(fsType int64) bool {
	switch fsType {
	case 0xEF53, // ext2/ext3/ext4
		0x58465342, // xfs
		0x9123683E, // btrfs
		0x01021994, // tmpfs
		0x2FC12FC1, // zfs
		0xF2F52010, // f2fs
		0xCA451A4E: // bcachefs
		return true
	default:
		return false
	}
}
