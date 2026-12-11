//go:build darwin

package analyzecache

import (
	"errors"
	"net"
	"os"
	"syscall"
	"unsafe"
)

const (
	solLocal      = 0
	localPeerCred = 0x001
)

// macOS struct xucred (sys/ucred.h): cr_version, cr_uid, cr_ngroups, cr_groups[16].
type darwinXucred struct {
	Version uint32
	UID     uint32
	NGroups int16
	_       [2]byte
	Groups  [16]uint32
}

// verifyPeerUID verifies that the connected Unix socket peer runs as the current UID.
func verifyPeerUID(conn net.Conn) error {
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		return errors.New("analyzecache: expected unix connection")
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return err
	}
	var credErr error
	var cred darwinXucred
	credLen := uint32(unsafe.Sizeof(cred))
	if err := raw.Control(func(fd uintptr) {
		_, _, errno := syscall.Syscall6(
			syscall.SYS_GETSOCKOPT,
			fd,
			solLocal,
			localPeerCred,
			uintptr(unsafe.Pointer(&cred)),
			uintptr(unsafe.Pointer(&credLen)),
			0,
		)
		if errno != 0 {
			credErr = errno
		}
	}); err != nil {
		return err
	}
	if credErr != nil {
		return credErr
	}
	if cred.UID != uint32(os.Getuid()) {
		return errors.New("analyzecache: daemon peer UID mismatch")
	}
	return nil
}
