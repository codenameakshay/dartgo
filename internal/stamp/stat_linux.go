package stamp

import (
	"syscall"
	"unsafe"
)

func times(st *syscall.Stat_t) (mtime, ctime int64) { return st.Mtim.Nano(), st.Ctim.Nano() }

// statBytes is statPath on a NUL-terminated buffer, without the copy syscall.Stat makes.
func statBytes(path *[4096]byte) (state, bool) {
	var st syscall.Stat_t
	const atFdcwd = -100
	for {
		dir := atFdcwd
		_, _, errno := syscall.RawSyscall6(sysNewfstatat, uintptr(dir), uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(&st)), 0, 0, 0)
		switch errno {
		case 0:
			return fromStat(&st), true
		case syscall.EINTR:
		case syscall.ENOENT, syscall.ENOTDIR:
			return state{}, true
		default:
			return state{}, false
		}
	}
}

func isTerminal(fd uintptr) bool {
	var ws [4]uint16
	_, _, errno := syscall.RawSyscall(syscall.SYS_IOCTL, fd, syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&ws)))
	return errno == 0
}

// reliableFS reports whether path is on a local filesystem that keeps change times.
func reliableFS(path string) bool {
	var fs syscall.Statfs_t
	if syscall.Statfs(path, &fs) != nil {
		return false
	}
	return ReliableFSType(int64(fs.Type))
}

// ReliableFSType reports whether a statfs type is a local filesystem that keeps change
// times and inode numbers.
func ReliableFSType(fsType int64) bool {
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
