//go:build unix

package formatcli

import (
	"bytes"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestFormatCacheFIFODoesNotBlock(t *testing.T) {
	work := t.TempDir()
	fifoPath := filepath.Join(work, "cache.fifo")
	if err := syscall.Mkfifo(fifoPath, 0o600); err != nil {
		t.Skipf("mkfifo unsupported: %v", err)
	}
	dartFile := filepath.Join(work, "ok.dart")
	write(t, dartFile, "void ok() {}\n")

	t.Setenv("DARTGO_FORMAT_CACHE", fifoPath)

	done := make(chan int, 1)
	var stdout, stderr bytes.Buffer
	go func() {
		done <- Run([]string{"--output=none", dartFile}, os.Stdin, &stdout, &stderr)
	}()

	select {
	case rc := <-done:
		if rc != 0 || stderr.Len() != 0 {
			t.Fatalf("FIFO cache path failed: exit %d, stderr %q", rc, &stderr)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("formatting blocked on FIFO DARTGO_FORMAT_CACHE")
	}

	st, err := os.Lstat(fifoPath)
	if err != nil {
		t.Fatalf("stat FIFO: %v", err)
	}
	if st.Mode()&os.ModeNamedPipe == 0 {
		t.Fatalf("FIFO was replaced with mode %v", st.Mode())
	}
}
