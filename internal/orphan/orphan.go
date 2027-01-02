// Package orphan stops the programs dartgo started when dartgo itself is killed.
//
// A tester runs in its own process group, so that a run can kill it with all its children.
// The price is that it no longer gets the signals of dartgo's group: when something kills
// dartgo with SIGKILL, nobody tells the tester, and one that hangs stays for hours.
package orphan

import (
	"os"
	"os/exec"
	"os/signal"
	"slices"
)

// Handled returns the signals that this process did not get ignored from its parent. Asking
// for an ignored one would turn it on again, and a run under nohup would end with its terminal.
// The result can be empty, which signal.Notify takes for all signals: do not call it then.
func Handled(signals ...os.Signal) []os.Signal {
	return slices.DeleteFunc(signals, signal.Ignored)
}

// Start starts cmd, which must have its own process group, and has that group killed if this
// process dies before Wait returns.
func Start(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	watch(cmd.Process.Pid)
	return nil
}

// Wait waits for a cmd that Start started.
func Wait(cmd *exec.Cmd) error {
	err := cmd.Wait()
	unwatch(cmd.Process.Pid)
	return err
}

// Run is Start and Wait.
func Run(cmd *exec.Cmd) error {
	if err := Start(cmd); err != nil {
		return err
	}
	return Wait(cmd)
}
