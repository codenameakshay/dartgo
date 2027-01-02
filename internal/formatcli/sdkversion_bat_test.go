package formatcli

import (
	"os"
	"path/filepath"
	"testing"
)

func flutterBatCheckout(t *testing.T, root string) string {
	t.Helper()
	const rev = "0123456789abcdef0123456789abcdef01234567"
	const eng = "fedcba9876543210fedcba9876543210fedcba98"
	write(t, filepath.Join(root, ".git", "HEAD"), rev+"\n")
	write(t, filepath.Join(root, "bin", "internal", "shared.bat"), "@ECHO off\n")
	write(t, filepath.Join(root, "bin", "internal", "engine.version"), eng+"\n")
	write(t, filepath.Join(root, "bin", "cache", "engine.stamp"), eng+"\r\n")
	write(t, filepath.Join(root, "bin", "cache", "engine-dart-sdk.stamp"), eng+"\r\n")
	wrapper := filepath.Join(root, "bin", "dart.bat")
	write(t, wrapper, "@ECHO off\r\nCALL \"%FLUTTER_ROOT%\\bin\\internal\\shared.bat\"\r\n")
	return wrapper
}

func TestSettledFlutterRootBat(t *testing.T) {
	t.Setenv("FLUTTER_PREBUILT_ENGINE_VERSION", "")
	t.Setenv("PROCESSOR_ARCHITECTURE", "AMD64")
	t.Setenv("PROCESSOR_ARCHITEW6432", "")

	root := filepath.Join(t.TempDir(), "flutter")
	wrapper := flutterBatCheckout(t, root)
	if got := settledFlutterRootBat(wrapper); got != root {
		t.Fatalf("settled bat checkout: got %q, want %q", got, root)
	}

	unsettle := map[string]func(t *testing.T, root string) string{
		"not in bin": func(t *testing.T, root string) string {
			other := filepath.Join(root, "other", "dart.bat")
			write(t, other, "@ECHO off\r\nCALL shared.bat\r\n")
			return other
		},
		"missing shared.bat": func(t *testing.T, root string) string {
			os.Remove(filepath.Join(root, "bin", "internal", "shared.bat"))
			return filepath.Join(root, "bin", "dart.bat")
		},
		"bootstrap.bat": func(t *testing.T, root string) string {
			write(t, filepath.Join(root, "bin", "internal", "bootstrap.bat"), "")
			return filepath.Join(root, "bin", "dart.bat")
		},
		"prebuilt engine env": func(t *testing.T, root string) string {
			t.Setenv("FLUTTER_PREBUILT_ENGINE_VERSION", "deadbeef")
			return filepath.Join(root, "bin", "dart.bat")
		},
		"32-bit windows": func(t *testing.T, root string) string {
			t.Setenv("PROCESSOR_ARCHITECTURE", "x86")
			t.Setenv("PROCESSOR_ARCHITEW6432", "")
			return filepath.Join(root, "bin", "dart.bat")
		},
		"missing git on PATH": func(t *testing.T, root string) string {
			t.Setenv("PATH", t.TempDir())
			return filepath.Join(root, "bin", "dart.bat")
		},
		"missing .git": func(t *testing.T, root string) string {
			os.RemoveAll(filepath.Join(root, ".git"))
			return filepath.Join(root, "bin", "dart.bat")
		},
		"missing engine.stamp": func(t *testing.T, root string) string {
			os.Remove(filepath.Join(root, "bin", "cache", "engine.stamp"))
			return filepath.Join(root, "bin", "dart.bat")
		},
		"mismatched engine.stamp": func(t *testing.T, root string) string {
			write(t, filepath.Join(root, "bin", "cache", "engine.stamp"), "1111111111111111111111111111111111111111\n")
			return filepath.Join(root, "bin", "dart.bat")
		},
		"mismatched dart stamp": func(t *testing.T, root string) string {
			write(t, filepath.Join(root, "bin", "cache", "engine-dart-sdk.stamp"), "1111111111111111111111111111111111111111\n")
			return filepath.Join(root, "bin", "dart.bat")
		},
		"multiline engine.version": func(t *testing.T, root string) string {
			const v = "aaa\nbbb\n"
			write(t, filepath.Join(root, "bin", "internal", "engine.version"), v)
			write(t, filepath.Join(root, "bin", "cache", "engine.stamp"), v)
			write(t, filepath.Join(root, "bin", "cache", "engine-dart-sdk.stamp"), v)
			return filepath.Join(root, "bin", "dart.bat")
		},
	}
	for name, change := range unsettle {
		t.Run(name, func(t *testing.T) {
			t.Setenv("FLUTTER_PREBUILT_ENGINE_VERSION", "")
			t.Setenv("PROCESSOR_ARCHITECTURE", "AMD64")
			t.Setenv("PROCESSOR_ARCHITEW6432", "")
			r := filepath.Join(t.TempDir(), "flutter")
			flutterBatCheckout(t, r)
			w := change(t, r)
			if got := settledFlutterRootBat(w); got != "" {
				t.Errorf("got %q, want empty", got)
			}
		})
	}
}
