//go:build unix

package testcli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestPreparationStopsItsChildOnCancelAndExit(t *testing.T) {
	for _, mode := range []string{"cancel", "exit"} {
		t.Run(mode, func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "child")
			t.Setenv("DARTGO_PREP_CHILD", marker)
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			cmd := prepCommand(ctx, "/bin/sh", "-c", `
sleep 20 &
echo "$!" > "$DARTGO_PREP_CHILD"
if [ "$1" = cancel ]; then wait; fi
`, "fake-flutter", mode)
			done := make(chan error, 1)
			go func() { done <- runPrep(cmd) }()
			var pid int
			for until := time.Now().Add(time.Second); time.Now().Before(until); time.Sleep(10 * time.Millisecond) {
				if b, err := os.ReadFile(marker); err == nil {
					if _, err := fmt.Sscan(string(b), &pid); err == nil && pid > 0 {
						break
					}
				}
			}
			if pid == 0 {
				t.Fatal("preparation command never started a descendant")
			}
			if mode == "cancel" {
				cancel()
			}
			select {
			case err := <-done:
				if mode == "exit" && err != nil {
					t.Fatal(err)
				}
			case <-time.After(time.Second):
				t.Fatal("preparation command did not return promptly")
			}
			for until := time.Now().Add(time.Second); time.Now().Before(until); time.Sleep(10 * time.Millisecond) {
				if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
					return
				}
			}
			t.Fatalf("preparation descendant %d survived %s", pid, mode)
		})
	}
}
