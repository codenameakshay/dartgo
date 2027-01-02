package testcli

import (
	"context"
	"os/exec"
	"time"

	"github.com/codenameakshay/dartgo/internal/proc"
)

// Preparation commands can start Dart and flutter_tester children. Keep their
// process groups separate so cancellation reaches all of them.
func prepCommand(ctx context.Context, flutter string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, flutter, args...)
	proc.NewGroup(cmd)
	cmd.Cancel = func() error {
		killPrepGroup(cmd)
		return nil
	}
	cmd.WaitDelay = 500 * time.Millisecond
	return cmd
}

func runPrep(cmd *exec.Cmd) error {
	defer killPrepGroup(cmd)
	return cmd.Run()
}

func killPrepGroup(cmd *exec.Cmd) {
	proc.KillGroup(cmd)
}
