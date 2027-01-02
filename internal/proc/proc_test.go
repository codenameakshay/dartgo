package proc

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("PROC_TEST_SLEEP") != "" {
		time.Sleep(time.Minute)
	}
	os.Exit(m.Run())
}

func TestKillGroup(t *testing.T) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "PROC_TEST_SLEEP=1")
	NewGroup(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	KillGroup(cmd)
	if err := cmd.Wait(); err == nil || time.Since(start) > 30*time.Second {
		t.Fatalf("the process was not killed: %v after %v", err, time.Since(start))
	}
	KillGroup(cmd) // a second call is harmless
}

func TestIsExecutable(t *testing.T) {
	if !IsExecutable(os.Args[0]) || IsExecutable(t.TempDir()) {
		t.Fatal("want true for a program and false for a folder")
	}
}
