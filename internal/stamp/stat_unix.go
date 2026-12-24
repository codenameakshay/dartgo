//go:build linux || darwin

package stamp

import (
	"io"
	"os"
	"syscall"
)

// statPath returns the metadata of path, following links, or the zero state when it does
// not exist. ok is false when that cannot be told, for example without permission.
func statPath(path string) (state, bool) {
	var st syscall.Stat_t
	for {
		switch err := syscall.Stat(path, &st); err {
		case nil:
			return fromStat(&st), true
		case syscall.EINTR:
		case syscall.ENOENT, syscall.ENOTDIR:
			return state{}, true
		default:
			return state{}, false
		}
	}
}

// executable reports whether the caller may run path. The mode alone does not tell.
func executable(path string) bool {
	const xOK = 1
	return syscall.Access(path, xOK) == nil
}

func fromStat(st *syscall.Stat_t) state {
	mtime, ctime := times(st)
	return state{
		dev: uint64(st.Dev), ino: uint64(st.Ino), size: st.Size, mtime: mtime, ctime: ctime,
		mode: uint32(st.Mode), uid: st.Uid, gid: st.Gid,
	}
}

// unchanged checks the n recorded paths left in r.
func unchanged(r *reader, n int) bool {
	var buf [4096]byte
	for range n {
		path := r.bytes()
		want := r.state()
		if !r.ok || len(path) >= len(buf) {
			return false
		}
		copy(buf[:], path)
		buf[len(path)] = 0
		got, ok := statBytes(&buf)
		if !ok || got != want {
			return false
		}
	}
	return len(r.b) == 0
}

// readTrusted reads an entry only when it is a regular file that nobody but the caller
// could have written.
func readTrusted(path string) ([]byte, bool) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, false
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	var st syscall.Stat_t
	if syscall.Fstat(fd, &st) != nil || st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Mode&0o022 != 0 ||
		int(st.Uid) != os.Geteuid() || st.Size > 2*maxBytes {
		return nil, false
	}
	data := make([]byte, st.Size)
	if _, err := io.ReadFull(f, data); err != nil {
		return nil, false
	}
	return data, true
}

// IsTerminal reports whether f is a terminal, the way analyze decides on colors.
func IsTerminal(f *os.File) bool { return isTerminal(f.Fd()) }
