package stamp

import (
	"bytes"
	"syscall"
	"unsafe"
)

func times(st *syscall.Stat_t) (mtime, ctime int64) {
	return st.Mtimespec.Nano(), st.Ctimespec.Nano()
}

func statBytes(path *[4096]byte) (state, bool) {
	return statPath(string(path[:bytes.IndexByte(path[:], 0)]))
}

func isTerminal(fd uintptr) bool {
	var ws [4]uint16
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&ws)))
	return errno == 0
}

// reliableFS reports whether path is on a local filesystem that keeps change times.
func reliableFS(path string) bool {
	const mntLocal = 0x1000
	var fs syscall.Statfs_t
	if syscall.Statfs(path, &fs) != nil || fs.Flags&mntLocal == 0 {
		return false
	}
	var name []byte
	for _, c := range fs.Fstypename {
		if c == 0 {
			break
		}
		name = append(name, byte(c))
	}
	switch string(name) {
	case "apfs", "hfs", "ufs":
		return true
	}
	return false
}
