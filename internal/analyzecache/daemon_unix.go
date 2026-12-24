//go:build unix

package analyzecache

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

const daemonSupported = true

type socketIdentity struct {
	dev   uint64
	ino   uint64
	valid bool
}

func socketID(path string) socketIdentity {
	info, err := os.Lstat(path)
	if err != nil {
		return socketIdentity{}
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return socketIdentity{}
	}
	return socketIdentity{
		dev:   uint64(st.Dev),
		ino:   uint64(st.Ino),
		valid: true,
	}
}

// verifyPrivateSocketDir checks (read-only) that dir is a non-symlink directory
// owned by the current UID with strict 0700 permissions. Returns os.ErrNotExist
// if dir does not exist yet.
func verifyPrivateSocketDir(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return errors.New("analyzecache: socket directory is not a regular directory")
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Uid != uint32(os.Getuid()) {
		return errors.New("analyzecache: socket directory owned by another user")
	}
	if info.Mode().Perm() != 0700 {
		return errors.New("analyzecache: socket directory permissions are not 0700")
	}
	return nil
}

// ensurePrivateSocketDir creates dir with 0700 permissions and verifies it is
// a non-symlink directory owned by the current UID so sockets are never exposed
// in a world-writable directory.
func ensurePrivateSocketDir(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return errors.New("analyzecache: socket directory is not a regular directory")
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Uid != uint32(os.Getuid()) {
		return errors.New("analyzecache: socket directory owned by another user")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return err
	}
	return verifyPrivateSocketDir(dir)
}

func lockDaemonFile(lockPath string) (func(), error) {
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	}, nil
}

// peerDisconnected performs a non-blocking peek on conn to report whether the
// peer closed its end of the socket while waiting in the request queue.
func peerDisconnected(conn net.Conn) bool {
	sc, ok := conn.(syscall.Conn)
	if !ok {
		return false
	}
	raw, err := sc.SyscallConn()
	if err != nil {
		return true
	}
	var disconnected bool
	if err := raw.Control(func(fd uintptr) {
		var buf [1]byte
		for {
			n, _, err := syscall.Recvfrom(int(fd), buf[:], syscall.MSG_PEEK|syscall.MSG_DONTWAIT)
			if err == syscall.EINTR {
				continue
			}
			if err == syscall.EAGAIN || err == syscall.EWOULDBLOCK {
				disconnected = false
				return
			}
			if err != nil {
				disconnected = true
				return
			}
			disconnected = n == 0
			return
		}
	}); err != nil {
		return true
	}
	return disconnected
}

// CloseInheritedFiles closes the files, other than stdin, stdout and stderr, that this
// process got from the one that started it, such as a lock a script holds in descriptor 9
// or a pipe it reads to the end. A worker would keep them open long after the run. Go
// marks each file it opens itself close-on-exec, so a file without the mark is inherited.
func CloseInheritedFiles() {
	entries, err := os.ReadDir("/dev/fd")
	if err != nil {
		return
	}
	for _, e := range entries {
		fd, err := strconv.Atoi(e.Name())
		if err != nil || fd <= 2 {
			continue
		}
		flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFD, 0)
		if errno == 0 && flags&syscall.FD_CLOEXEC == 0 {
			_ = syscall.Close(fd)
		}
	}
}

// spawnDetachedDaemon launches `dartgo _analyze-daemon` fully detached from
// the caller's session and standard file descriptors so shell pipelines and CI
// steps never hang waiting on inherited stdout/stderr pipes. The returned
// channel closes when the spawned child exits so CallDaemon can detect early
// exit without waiting out the full spawn timeout.
func spawnDetachedDaemon(sockPath, sdk string, idle time.Duration) (<-chan struct{}, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	defer devNull.Close()

	sockPath = CanonicalPath(sockPath)
	sdk = CanonicalPath(sdk)
	cmd := exec.Command(exe, "_analyze-daemon",
		"--socket="+sockPath,
		"--sdk="+sdk,
		"--idle="+idle.String(),
	)
	cmd.Dir = "/"
	cmd.Env = daemonChildEnv()
	cmd.Stdin = devNull
	cmd.Stdout = devNull
	cmd.Stderr = devNull
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	return exited, nil
}
