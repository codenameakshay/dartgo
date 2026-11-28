package testcli

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func fakeFlutter(t *testing.T) (calls *[][]string) {
	t.Helper()
	root := t.TempDir()
	bin := filepath.Join(root, "bin", "flutter")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLUTTER_ROOT", root)
	calls = new([][]string)
	old := execFlutter
	execFlutter = func(path string, argv []string) int {
		*calls = append(*calls, argv)
		return 42
	}
	t.Cleanup(func() { execFlutter = old })
	return calls
}

func inDir(t *testing.T, dir string) {
	t.Helper()
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
}

func TestHandOffRunsFlutterWithTheOriginalArguments(t *testing.T) {
	calls := fakeFlutter(t)
	pkg := t.TempDir()
	os.WriteFile(filepath.Join(pkg, "pubspec.yaml"), []byte("name: x\n"), 0o644)
	inDir(t, pkg)
	for _, args := range [][]string{
		{"--coverage", "test/a_test.dart"},
		{"--dartgo-results", "r.tsv", "--start-paused", "test/a_test.dart"},
	} {
		*calls = nil
		var out, errOut bytes.Buffer
		if code := Run(args, &out, &errOut); code != 42 {
			t.Fatalf("%v: exit %d, want flutter's 42", args, code)
		}
		if len(*calls) != 1 {
			t.Fatalf("%v: flutter ran %d times", args, len(*calls))
		}
		got := (*calls)[0]
		want := append([]string{got[0], "test"}, flutterArgs(args)...)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("argv %v, want %v", got, want)
		}
		if lines := strings.Count(strings.TrimRight(errOut.String(), "\n"), "\n") + 1; lines != 1 || !strings.Contains(errOut.String(), "handing the run to flutter test") {
			t.Fatalf("stderr should be one hand-off line, got %q", errOut.String())
		}
	}
}

func TestHandOffOutsideAPackage(t *testing.T) {
	calls := fakeFlutter(t)
	inDir(t, t.TempDir())
	var out, errOut bytes.Buffer
	if code := Run([]string{"test"}, &out, &errOut); code != 42 || len(*calls) != 1 {
		t.Fatalf("exit %d, calls %d, stderr %q", code, len(*calls), errOut.String())
	}
}

func TestHandOffForDefaultGitHubReporter(t *testing.T) {
	calls := fakeFlutter(t)
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("_DART_TEST_TESTING", "")
	inDir(t, t.TempDir())
	var out, errOut bytes.Buffer
	if code := Run([]string{"test"}, &out, &errOut); code != 42 || len(*calls) != 1 ||
		!strings.Contains(errOut.String(), "GitHub Actions reporter") {
		t.Fatalf("exit %d, calls %d, stderr %q", code, len(*calls), errOut.String())
	}
}

func TestSelectionHandsOffBeforeSDKAndPubPreparation(t *testing.T) {
	calls := fakeFlutter(t)
	root := t.TempDir()
	inDir(t, root)
	for _, rel := range []string{"pubspec.yaml", "test", "valid.dart", "integration_test_extra.dart"} {
		if err := os.WriteFile(filepath.Join(root, rel), []byte("name: x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "no test files found"},
		{[]string{"valid.dart", "missing.dart"}, "test path does not exist"},
		{[]string{"integration_test_extra.dart"}, "integration tests need Flutter"},
	} {
		var out, errOut bytes.Buffer
		if code := Run(tc.args, &out, &errOut); code != 42 || !strings.Contains(errOut.String(), tc.want) {
			t.Errorf("Run(%q): exit %d, stderr %q; want hand-off for %q", tc.args, code, errOut.String(), tc.want)
		}
	}
	if len(*calls) != 3 {
		t.Fatalf("got %d Flutter invocations, want three", len(*calls))
	}
}

func TestUnsupportedTestConfigAndHooks(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte("tags:\n  golden:\nplatforms: [vm, chrome]\n"), 0o644)
	if got := unsupportedTestConfig(root); got != "platforms" {
		t.Fatalf("got %q", got)
	}
	os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte("tags:\n  golden:\ntimeout: 2x\n"), 0o644)
	if got := unsupportedTestConfig(root); got != "" {
		t.Fatalf("tags and timeout are passed through, got %q", got)
	}
	pkg := filepath.Join(root, "p")
	os.MkdirAll(filepath.Join(pkg, "hook"), 0o755)
	os.WriteFile(filepath.Join(pkg, "hook", "build.dart"), nil, 0o644)
	if got := nativeAssetHook([]packageEntry{{Name: "p", RootURI: pkg}}); got != "p" {
		t.Fatalf("got %q", got)
	}
}
