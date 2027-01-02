//go:build unix

package orphan

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestMain is also the process that the test kills: it starts two groups and waits for one.
func TestMain(m *testing.M) {
	if os.Getenv("ORPHAN_TEST_IGNORED") != "" { // in its own process, whose children would inherit it
		signal.Ignore(syscall.SIGHUP)
		fmt.Print(Handled(syscall.SIGTERM, syscall.SIGHUP), Handled(syscall.SIGHUP))
		os.Exit(0)
	}
	if os.Getenv("ORPHAN_TEST_PARENT") == "" {
		os.Exit(m.Run())
	}
	group := func(script string) *exec.Cmd {
		cmd := exec.Command("/bin/sh", "-c", script)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := Start(cmd); err != nil {
			panic(err)
		}
		return cmd
	}
	done := group("sleep 60 & exit 0") // leaves a child after Wait: no longer watched
	_ = Wait(done)
	hung := group("sleep 60 & wait")
	fmt.Println(done.Process.Pid, hung.Process.Pid)
	time.Sleep(time.Minute)
}

func TestKilledParentTakesItsGroupsAlong(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGKILL, syscall.SIGHUP} {
		t.Run(sig.String(), func(t *testing.T) {
			parent := exec.Command(os.Args[0])
			parent.Env = append(os.Environ(), "ORPHAN_TEST_PARENT=1")
			out, err := parent.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := parent.Start(); err != nil {
				t.Fatal(err)
			}
			var done, hung int
			if _, err := fmt.Fscan(bufio.NewReader(out), &done, &hung); err != nil {
				t.Fatal(err)
			}
			defer syscall.Kill(-done, syscall.SIGKILL)
			defer syscall.Kill(-hung, syscall.SIGKILL)
			if err := syscall.Kill(-hung, 0); err != nil {
				t.Fatalf("the group is not running: %v", err)
			}
			_ = parent.Process.Signal(sig)
			_ = parent.Wait()
			for until := time.Now().Add(5 * time.Second); !errors.Is(syscall.Kill(-hung, 0), syscall.ESRCH); time.Sleep(10 * time.Millisecond) {
				if time.Now().After(until) {
					t.Fatal("the group outlived its parent")
				}
			}
			if err := syscall.Kill(-done, 0); err != nil {
				t.Errorf("a group that Wait released was killed: %v", err)
			}
		})
	}
}

func TestHandledLeavesIgnoredSignalsAlone(t *testing.T) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "ORPHAN_TEST_IGNORED=1")
	if out, err := cmd.Output(); err != nil || string(out) != "[terminated] []" {
		t.Errorf("got %q, want only SIGTERM, and then nothing (%v)", out, err)
	}
}

func TestReaperIgnoresGroupsItDoesNotKnow(t *testing.T) {
	script := strings.Replace(reaper, `kill -s KILL -- "-$pid"`, `echo "$pid"`, 1)
	if script == reaper {
		t.Fatal("the reaper has no kill command to replace")
	}
	cmd := exec.Command("/bin/sh", "-c", script)
	cmd.Stdin = strings.NewReader("- 7\n+ 11\n+ 12\n+ 13\n- 9\n- 12\n- 1\n")
	out, err := cmd.Output()
	if got := strings.Fields(string(out)); err != nil || !slices.Equal(got, []string{"11", "13"}) {
		t.Errorf("killed %v, want 11 and 13 once each (%v)", got, err)
	}
}
