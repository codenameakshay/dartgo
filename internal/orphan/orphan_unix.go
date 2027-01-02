//go:build unix

package orphan

import (
	"fmt"
	"io"
	"os/exec"
	"sync"
	"syscall"
)

// reaper reads the groups to watch. Its input ends when dartgo is gone, no matter how it
// ended, and then it kills those that are left. macOS has no other way to follow a parent.
const reaper = `trap '' HUP INT TERM
live=' '
while read -r op pid; do
  case $op in
    +) live="$live$pid " ;;
    -) case $live in *" $pid "*) live="${live%% $pid *} ${live#* $pid }" ;; esac ;;
  esac
done
for pid in $live; do kill -s KILL -- "-$pid"; done 2>/dev/null`

var (
	mu      sync.Mutex
	started bool
	pipe    io.Writer // to the reaper; nil if it did not start
)

func watch(pid int) {
	mu.Lock()
	defer mu.Unlock()
	if !started {
		started = true
		cmd := exec.Command("/bin/sh", "-c", reaper)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // out of reach of what kills dartgo
		cmd.Dir = "/"
		if in, err := cmd.StdinPipe(); err == nil {
			if cmd.Start() == nil {
				pipe = in
				go func() { _ = cmd.Wait() }()
			} else {
				_ = in.Close()
			}
		}
	}
	if pipe != nil {
		fmt.Fprintf(pipe, "+ %d\n", pid)
	}
}

func unwatch(pid int) {
	mu.Lock()
	defer mu.Unlock()
	if pipe != nil {
		fmt.Fprintf(pipe, "- %d\n", pid)
	}
}
