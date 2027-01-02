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

func TestBatCmdLine(t *testing.T) {
	for _, tc := range []struct {
		name    string
		comspec string
		path    string
		args    []string
		want    string
	}{
		{
			name:    "spaces in path and arg",
			comspec: `C:\Windows\System32\cmd.exe`,
			path:    `C:\Program Files\flutter\bin\flutter.bat`,
			args:    []string{"test", "--name", "foo bar"},
			want:    `C:\Windows\System32\cmd.exe /d /c ""C:\Program Files\flutter\bin\flutter.bat" test --name "foo bar""`,
		},
		{
			name:    "cmd metacharacters",
			comspec: `cmd.exe`,
			path:    `C:\flutter\bin\flutter.bat`,
			args:    []string{"test", "--name", "foo|bar", "--dart-define=A=1&2"},
			want:    `cmd.exe /d /c ""C:\flutter\bin\flutter.bat" test --name "foo|bar" "--dart-define=A=1&2""`,
		},
		{
			name:    "quotes empty and trailing backslash",
			comspec: `cmd.exe`,
			path:    `C:\flutter\bin\dart.bat`,
			args:    []string{"", `a"b`, `C:\my dir\`},
			want:    `cmd.exe /d /c ""C:\flutter\bin\dart.bat" "" "a\"b" "C:\my dir\\""`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := batCmdLine(tc.comspec, tc.path, tc.args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
	if _, err := batCmdLine("cmd.exe", `C:\flutter\bin\flutter.bat`, []string{"a\nb"}); err == nil {
		t.Error("expected error for newline in batch argument")
	}
	if _, err := batCmdLine("cmd.exe", `C:\bad"path\flutter.bat`, nil); err == nil {
		t.Error("expected error for quote in batch path")
	}
}
