//go:build unix

package libgraph

import (
	"os"
	"syscall"
)

// Opening a FIFO must not wait for a writer. readSource rejects it after open.
const sourceOpenFlags = syscall.O_RDONLY | syscall.O_NONBLOCK | syscall.O_CLOEXEC

// readSource reads the file into *buf, growing it when needed, with the system calls
// and nothing else: a run reads thousands of files. The result is only valid until
// the buffer is reused. A file that grows while it is read is cut at its size.
func readSource(path string, buf *[]byte) ([]byte, error) {
	var fd int
	var err error
	for {
		if fd, err = syscall.Open(path, sourceOpenFlags, 0); err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	defer syscall.Close(fd)
	var st syscall.Stat_t
	if err := retrySourceStat(func() error { return syscall.Fstat(fd, &st) }); err != nil {
		return nil, &os.PathError{Op: "stat", Path: path, Err: err}
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Size < 0 {
		return nil, os.ErrInvalid
	}
	b, err := readSourceBytes(buf, st.Size, func(p []byte) (int, error) {
		return retrySourceRead(p, func(p []byte) (int, error) { return syscall.Read(fd, p) })
	})
	if err != nil {
		return nil, &os.PathError{Op: "read", Path: path, Err: err}
	}
	return b, nil
}

func retrySourceStat(stat func() error) error {
	for {
		if err := stat(); err != syscall.EINTR {
			return err
		}
	}
}

func retrySourceRead(p []byte, read func([]byte) (int, error)) (int, error) {
	for {
		if n, err := read(p); err != syscall.EINTR {
			return n, err
		}
	}
}
