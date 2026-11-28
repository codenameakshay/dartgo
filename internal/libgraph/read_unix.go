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
	if err := syscall.Fstat(fd, &st); err != nil {
		return nil, &os.PathError{Op: "stat", Path: path, Err: err}
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG {
		return nil, os.ErrInvalid
	}
	size := int(st.Size)
	b := (*buf)[:0]
	if cap(b) < size+512 {
		b = make([]byte, 0, size+512)
	}
	for len(b) < size {
		n, err := syscall.Read(fd, b[len(b):size])
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return nil, &os.PathError{Op: "read", Path: path, Err: err}
		}
		if n == 0 {
			break
		}
		b = b[:len(b)+n]
	}
	*buf = b
	return b, nil
}
