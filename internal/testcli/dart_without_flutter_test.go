package testcli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/proc"
)

func TestDartWithoutFlutter(t *testing.T) {
	makeFile := func(path string, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"), mode); err != nil {
			t.Fatal(err)
		}
	}

	dartDir := t.TempDir()
	dartBin := proc.Exe(filepath.Join(dartDir, "dart"))
	makeFile(dartBin, 0o755)

	t.Run("plain dart on PATH", func(t *testing.T) {
		t.Setenv("FLUTTER_ROOT", "")
		t.Setenv("DARTGO_DART", "")
		t.Setenv("HOME", t.TempDir())
		t.Setenv("PATH", dartDir)
		if got := DartWithoutFlutter(); got != dartBin {
			t.Fatalf("got %q, want %q", got, dartBin)
		}
	})

	t.Run("FLUTTER_ROOT set to bad folder", func(t *testing.T) {
		t.Setenv("FLUTTER_ROOT", filepath.Join(t.TempDir(), "missing"))
		t.Setenv("DARTGO_DART", "")
		t.Setenv("HOME", t.TempDir())
		t.Setenv("PATH", dartDir)
		if got := DartWithoutFlutter(); got != "" {
			t.Fatalf("got %q, want empty when FLUTTER_ROOT is set", got)
		}
	})

	t.Run("non-executable flutter on PATH", func(t *testing.T) {
		badFlutterDir := t.TempDir()
		makeFile(filepath.Join(badFlutterDir, "flutter"), 0o644)
		t.Setenv("FLUTTER_ROOT", "")
		t.Setenv("DARTGO_DART", "")
		t.Setenv("HOME", t.TempDir())
		t.Setenv("PATH", badFlutterDir+string(os.PathListSeparator)+dartDir)
		if got := DartWithoutFlutter(); got != "" {
			t.Fatalf("got %q, want empty when flutter is on PATH", got)
		}
	})

	t.Run("fvm default only", func(t *testing.T) {
		home := t.TempDir()
		makeFile(proc.Script(filepath.Join(home, "fvm", "default", "bin", "dart")), 0o755)
		makeFile(proc.Script(filepath.Join(home, "fvm", "default", "bin", "flutter")), 0o755)
		t.Setenv("FLUTTER_ROOT", "")
		t.Setenv("DARTGO_DART", "")
		t.Setenv("HOME", home)
		t.Setenv("PATH", t.TempDir())
		if got := DartWithoutFlutter(); got != "" {
			t.Fatalf("got %q, want empty for fvm fallback", got)
		}
	})

	t.Run("dart on PATH is self", func(t *testing.T) {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		selfDir := t.TempDir()
		selfDart := proc.Exe(filepath.Join(selfDir, "dart"))
		if err := os.Symlink(exe, selfDart); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
		t.Setenv("FLUTTER_ROOT", "")
		t.Setenv("DARTGO_DART", "")
		t.Setenv("HOME", t.TempDir())
		t.Setenv("PATH", selfDir)
		if got := DartWithoutFlutter(); got != "" {
			t.Fatalf("got %q, want empty when dart resolves to self", got)
		}
		t.Setenv("DARTGO_DART", selfDart)
		if got := DartWithoutFlutter(); got != "" {
			t.Fatalf("got %q, want empty when DARTGO_DART resolves to self", got)
		}
	})
}
