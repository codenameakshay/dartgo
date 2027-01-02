package formatcli

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/proc"
)

// nativeDart writes a file that looks like an ELF executable but fails if run, so a
// test proves the version came from the version file, not from running it.
func nativeDart(t *testing.T, sdk, version string) string {
	t.Helper()
	dart := proc.Exe(filepath.Join(sdk, "bin", "dart"))
	write(t, dart, "\x7fELF not runnable")
	if err := os.Chmod(dart, 0o755); err != nil {
		t.Fatal(err)
	}
	if version != "" {
		write(t, filepath.Join(sdk, "version"), version+"\n")
	}
	return dart
}

func TestVersionFromFilesNativeDart(t *testing.T) {
	dir := t.TempDir()
	dart := nativeDart(t, filepath.Join(dir, "sdk"), "3.14.0")
	if got := versionFromFiles(dart); got != "3.14.0" {
		t.Fatalf("native dart: %q", got)
	}
	link := proc.Exe(filepath.Join(dir, "link", "dart"))
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dart, link); err != nil {
		t.Fatal(err)
	}
	if got := versionFromFiles(link); got != "3.14.0" {
		t.Errorf("linked native dart: %q", got)
	}
	if got := versionFromFiles(nativeDart(t, filepath.Join(dir, "noversion"), "")); got != "" {
		t.Errorf("no version file must fall back to running dart: %q", got)
	}
}

// flutterCheckout lays out the parts of a Flutter checkout that bin/dart reads before
// it execs the cached SDK, in the settled state, and returns the wrapper path.
func flutterCheckout(t *testing.T, root, cachedVersion, wrapperVersion string) string {
	t.Helper()
	const rev = "0123456789abcdef0123456789abcdef01234567"
	write(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/stable\n")
	write(t, filepath.Join(root, ".git", "packed-refs"), "# pack-refs with: peeled\n"+rev+" refs/heads/stable\n")
	write(t, filepath.Join(root, "bin", "internal", "shared.sh"), "")
	write(t, filepath.Join(root, "bin", "cache", "flutter_tools.stamp"), rev+":\n")
	write(t, filepath.Join(root, "bin", "cache", "flutter_tools.snapshot"), "")
	tools := filepath.Join(root, "packages", "flutter_tools")
	write(t, filepath.Join(tools, "pubspec.yaml"), "")
	write(t, filepath.Join(tools, "pubspec.lock"), "")
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(tools, "pubspec.yaml"), old, old); err != nil {
		t.Fatal(err)
	}
	nativeDart(t, filepath.Join(root, "bin", "cache", "dart-sdk"), cachedVersion)
	wrapper := filepath.Join(root, "bin", "dart")
	// The wrapper reports wrapperVersion, as if it had updated the SDK first.
	write(t, wrapper, "#!/bin/sh\n# shared::execute\n"+versionScript(wrapperVersion)+"\nexit 99\n")
	if err := os.Chmod(wrapper, 0o755); err != nil {
		t.Fatal(err)
	}
	return wrapper
}

func TestVersionFromFilesFlutterWrapper(t *testing.T) {
	if proc.Windows {
		t.Skip("see TestSettledFlutterRootBat")
	}
	t.Setenv("FLUTTER_TOOL_ARGS", "")
	t.Setenv("GIT_DIR", "")
	os.Unsetenv("GIT_DIR")
	root := filepath.Join(t.TempDir(), "flutter")
	wrapper := flutterCheckout(t, root, DartSDKVersion, "3.0.1")
	if got := versionFromFiles(wrapper); got != DartSDKVersion {
		t.Fatalf("settled wrapper: %q", got)
	}
	if got := versionGuard(wrapper); got != "" {
		t.Errorf("settled wrapper on the pinned SDK: %q", got)
	}

	// Each change makes bin/dart update the SDK first: run it instead.
	unsettle := map[string]func(){
		"stamp": func() {
			write(t, filepath.Join(root, "bin", "cache", "flutter_tools.stamp"), "other:\n")
		},
		"tool args": func() { t.Setenv("FLUTTER_TOOL_ARGS", "--profile") },
		"snapshot":  func() { os.Remove(filepath.Join(root, "bin", "cache", "flutter_tools.snapshot")) },
		"pubspec": func() {
			future := time.Now().Add(time.Hour)
			os.Chtimes(filepath.Join(root, "packages", "flutter_tools", "pubspec.yaml"), future, future)
		},
		"git dir":   func() { t.Setenv("GIT_DIR", t.TempDir()) },
		"bootstrap": func() { write(t, filepath.Join(root, "bin", "internal", "bootstrap.sh"), "") },
		"head":      func() { write(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main\n") },
	}
	for name, change := range unsettle {
		t.Run(name, func(t *testing.T) {
			t.Setenv("FLUTTER_TOOL_ARGS", "")
			t.Setenv("GIT_DIR", "")
			os.Unsetenv("GIT_DIR")
			root = filepath.Join(t.TempDir(), "flutter")
			wrapper := flutterCheckout(t, root, DartSDKVersion, "3.0.1")
			change()
			if got := versionFromFiles(wrapper); got != "" {
				t.Errorf("must run the wrapper: %q", got)
			}
			if got := sdkVersion(wrapper); got != "3.0.1" {
				t.Errorf("wrapper version: %q", got)
			}
		})
	}
}

func TestGitHead(t *testing.T) {
	git := filepath.Join(t.TempDir(), ".git")
	const rev = "89abcdef0123456789abcdef0123456789abcdef"
	write(t, filepath.Join(git, "HEAD"), rev+"\n")
	if got := gitHead(git); got != rev {
		t.Errorf("detached: %q", got)
	}
	write(t, filepath.Join(git, "HEAD"), "ref: refs/heads/stable\n")
	write(t, filepath.Join(git, "refs", "heads", "stable"), rev+"\n")
	if got := gitHead(git); got != rev {
		t.Errorf("loose ref: %q", got)
	}
	write(t, filepath.Join(git, "HEAD"), "ref: refs/heads/../../x\n")
	if got := gitHead(git); got != "" {
		t.Errorf("escaping ref: %q", got)
	}
}
