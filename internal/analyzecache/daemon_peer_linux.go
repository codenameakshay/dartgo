//go:build linux

package analyzecache

import (
	"errors"
	"net"
	"os"
	"syscall"
)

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
	var ucred *syscall.Ucred
	if err := raw.Control(func(fd uintptr) {
		ucred, credErr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return err
	}
	if credErr != nil {
		return credErr
	}
	if ucred.Uid != uint32(os.Getuid()) {
		return errors.New("analyzecache: daemon peer UID mismatch")
	}
	return nil
}
