//go:build unix

package analyzecache

import (
	"crypto/sha256"
	"errors"
	"os"
	"syscall"
)

const openFlags = syscall.O_RDONLY | syscall.O_NONBLOCK | syscall.O_CLOEXEC

var emptySHA256 = sha256.Sum256(nil)

// hashFile reads a regular file using direct syscalls and pooled buffers,
// returning its size, SHA-256 content hash, and whether it exists as a regular file.
func hashFile(path string) (size int64, sum [32]byte, exists bool, err error) {
	var fd int
	for {
		fd, err = syscall.Open(path, openFlags, 0)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		if err == syscall.ENOENT || err == syscall.ENOTDIR {
			return 0, [32]byte{}, false, nil
		}
		return 0, [32]byte{}, false, err
	}
	defer syscall.Close(fd)

	var st syscall.Stat_t
	for {
		err = syscall.Fstat(fd, &st)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		return 0, [32]byte{}, false, err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Size < 0 {
		return 0, [32]byte{}, false, nil
	}
	if st.Size == 0 {
		return 0, emptySHA256, true, nil
	}
	bp := getBuf(int(st.Size))
	defer putBuf(bp)
	buf := *bp
	read := 0
	for read < len(buf) {
		n, rerr := syscall.Read(fd, buf[read:])
		if rerr == syscall.EINTR {
			continue
		}
		if rerr != nil {
			return 0, [32]byte{}, false, rerr
		}
		if n == 0 {
			break
		}
		read += n
	}
	// If the file grew concurrently after fstat, fall back to os.ReadFile.
	var extra [1]byte
	for {
		n, rerr := syscall.Read(fd, extra[:])
		if rerr == syscall.EINTR {
			continue
		}
		if rerr == nil && n > 0 {
			data, rerr := os.ReadFile(path)
			if rerr != nil {
				return 0, [32]byte{}, false, rerr
			}
			return int64(len(data)), sha256.Sum256(data), true, nil
		}
		break
	}
	return int64(read), sha256.Sum256(buf[:read]), true, nil
}

// verifyFile checks that path matches the expected existence, size, and SHA-256
// content hash, rejecting size mismatches before reading any bytes.
func verifyFile(path string, wantExists bool, wantSize int64, wantHash [32]byte) bool {
	if !wantExists {
		_, err := os.Stat(path)
		return err != nil && (errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR))
	}
	var fd int
	var err error
	for {
		fd, err = syscall.Open(path, openFlags, 0)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		return false
	}
	defer syscall.Close(fd)

	var st syscall.Stat_t
	for {
		err = syscall.Fstat(fd, &st)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil || st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Size != wantSize {
		return false
	}
	if wantSize == 0 {
		return wantHash == emptySHA256
	}
	bp := getBuf(int(wantSize))
	defer putBuf(bp)
	buf := *bp
	read := 0
	for read < len(buf) {
		n, rerr := syscall.Read(fd, buf[read:])
		if rerr == syscall.EINTR {
			continue
		}
		if rerr != nil {
			return false
		}
		if n == 0 {
			return false
		}
		read += n
	}
	// Verify EOF (no concurrent growth).
	var extra [1]byte
	for {
		n, rerr := syscall.Read(fd, extra[:])
		if rerr == syscall.EINTR {
			continue
		}
		if rerr != nil || n != 0 {
			return false
		}
		break
	}
	return sha256.Sum256(buf) == wantHash
}
