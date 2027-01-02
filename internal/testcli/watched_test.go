//go:build unix

package testcli

import (
	"bytes"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"testing"
)

// The fake flutter pub get sends the signal to dartgo, which is this process.
func TestSignalsDuringARun(t *testing.T) {
	if signal.Ignored(syscall.SIGHUP) {
		t.Skip("runs under nohup")
	}
	for _, tc := range []struct {
		signal string
		code   int
	}{
		{"HUP", 129},
		{"TERM", 143},
		{"PIPE", 37}, // as when a compiler that dartgo writes to crashed: the run goes on
	} {
		t.Run(tc.signal, func(t *testing.T) {
			fakeFlutterForSetup(t, "kill -"+tc.signal+" $PPID\nsleep 0.3\nexit 37\n")
			inDir(t, t.TempDir())
			for name, body := range map[string]string{"pubspec.yaml": "name: x\n", "some_test.dart": "void main() {}\n"} {
				if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var out, errOut bytes.Buffer
			if code := Run([]string{"some_test.dart"}, &out, &errOut); code != tc.code {
				t.Errorf("exit %d, want %d\n%s", code, tc.code, strings.TrimSpace(errOut.String()))
			}
		})
	}
}

func TestHangUpIsIgnoredUnderNohup(t *testing.T) {
	signal.Ignore(syscall.SIGHUP)
	defer func() { // Reset alone leaves it ignored in the processes that later tests start
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGHUP)
		signal.Stop(c)
	}()
	ctx, stop := hangUpContext()
	defer stop()
	if !signal.Ignored(syscall.SIGHUP) || ctx.Err() != nil {
		t.Error("the signal was turned on again")
	}
}
