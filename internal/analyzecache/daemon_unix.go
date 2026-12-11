//go:build unix

package analyzecache

import (
	"os"
	"os/exec"
	"syscall"
	"time"
)

const daemonSupported = true

// spawnDetachedDaemon launches `dartgo _analyze-daemon` fully detached from
// the caller's session and standard file descriptors so shell pipelines and CI
// steps never hang waiting on inherited stdout/stderr pipes.
func spawnDetachedDaemon(sockPath, sdk string, idle time.Duration) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer devNull.Close()

	cmd := exec.Command(exe, "_analyze-daemon",
		"--socket="+sockPath,
		"--sdk="+sdk,
		"--idle="+idle.String(),
	)
	cmd.Stdin = devNull
	cmd.Stdout = devNull
	cmd.Stderr = devNull
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return nil
}
