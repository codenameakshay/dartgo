package testcli

import (
	"context"
	"os/exec"
	"syscall"
	"time"
)

// Preparation commands can start Dart and flutter_tester children. Keep their
// process groups separate so cancellation reaches all of them.
func prepCommand(ctx context.Context, flutter string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, flutter, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		killPrepGroup(cmd)
		return nil
	}
	cmd.WaitDelay = 500 * time.Millisecond
	return cmd
}

func runPrep(cmd *exec.Cmd) error {
	defer killPrepGroup(cmd)
	return runWatched(cmd)
}

func killPrepGroup(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
