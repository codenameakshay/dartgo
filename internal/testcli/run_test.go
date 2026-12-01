package testcli

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/testrunner"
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

func TestDefaultGitHubReporterDoesNotHandOff(t *testing.T) {
	calls := fakeFlutter(t)
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("_DART_TEST_TESTING", "")
	inDir(t, t.TempDir())
	var out, errOut bytes.Buffer
	// With no pubspec.yaml the run still hands off, but not for the reporter.
	if code := Run(nil, &out, &errOut); code != 42 || len(*calls) != 1 ||
		!strings.Contains(errOut.String(), "no pubspec.yaml") {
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

func fakeFlutterForSetup(t *testing.T, source string) *[][]string {
	t.Helper()
	calls := fakeFlutter(t)
	root := os.Getenv("FLUTTER_ROOT")
	engine := testrunner.HostEngineDir(runtime.GOOS, runtime.GOARCH)
	for _, rel := range []string{
		"bin/cache/dart-sdk/bin/dartaotruntime",
		"bin/cache/dart-sdk/bin/snapshots/frontend_server_aot.dart.snapshot",
		"bin/cache/artifacts/engine/" + engine + "/flutter_tester",
	} {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "bin/cache/dart-sdk/version"), []byte(formatcli.DartSDKVersion), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "bin/cache/artifacts/engine/common/flutter_patched_sdk"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "bin/flutter"), []byte("#!/bin/sh\n"+source), 0o755); err != nil {
		t.Fatal(err)
	}
	return calls
}

func TestPubFailureKeepsExitCodeWithoutRetry(t *testing.T) {
	calls := fakeFlutterForSetup(t, "printf '%s\\n' \"$*\"\nexit 37\n")
	inDir(t, t.TempDir())
	if err := os.WriteFile("pubspec.yaml", []byte("name: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("some_test.dart", []byte("void main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := Run([]string{"some_test.dart"}, &out, &errOut); code != 37 || out.String() != "pub get\n" || len(*calls) != 0 {
		t.Fatalf("pub exit %d, stdout %q, retries %v", code, out.String(), *calls)
	}
	out.Reset()
	if code := Run([]string{"--no-pub", "some_test.dart"}, &out, &errOut); code != 42 || out.Len() != 0 || len(*calls) != 1 {
		t.Fatalf("--no-pub exit %d, stdout %q, hand-offs %v", code, out.String(), *calls)
	}
}

func TestMissingTestDependencyHandsOffBeforeBuildingAssets(t *testing.T) {
	calls := fakeFlutterForSetup(t, "exit 99\n")
	inDir(t, t.TempDir())
	if err := os.Mkdir(".dart_tool", 0o755); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{
		"pubspec.yaml":                   "name: x\n",
		"smoke_test.dart":                "void main() {}\n",
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"x","rootUri":"../","packageUri":"lib/"}]}`,
	} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := Run([]string{"--no-pub", "smoke_test.dart"}, &out, &errOut); code != 42 || len(*calls) != 1 ||
		!strings.Contains(errOut.String(), "test_api") || strings.Contains(errOut.String(), "building build/unit_test_assets") {
		t.Fatalf("exit %d, hand-offs %v, stderr %q", code, *calls, errOut.String())
	}
}

func TestManifestSettingsMatchFlutterRuntimeInputs(t *testing.T) {
	name, defs, err := manifestSettings("name: actual_package\nversion: '1.2.3-rc.1+42' # build\n", nil)
	if err != nil || name != "actual_package" || !reflect.DeepEqual(defs, []string{"FLUTTER_BUILD_NAME=1.2.3-rc.1", "FLUTTER_BUILD_NUMBER=42"}) {
		t.Fatalf("manifest settings: %q, %v, %v", name, defs, err)
	}
	for _, define := range []string{"FLUTTER_VERSION=manual", "FLUTTER_ENABLED_FEATURE_FLAGS=windowing", "FLUTTER_BUILD_NAME=bad", "dart.vm.product=true", "dart.vm.profile=true"} {
		if _, _, err := manifestSettings("name: x\n", []string{define}); err == nil {
			t.Errorf("reserved define %q did not hand off", define)
		}
	}
	if _, _, err := manifestSettings("name: x\nflutter: {default-flavor: dev}\n", nil); err == nil {
		t.Fatal("default flavor did not hand off")
	}
}

func TestExplicitTimeoutDoesNotUseDefaultWatchdog(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want time.Duration
	}{
		{nil, 2 * time.Minute},
		{[]string{"--ignore-timeouts"}, 0},
		{[]string{"--timeout=none"}, 0},
		{[]string{"--timeout=5m"}, 0},
		{[]string{"--dartgo-idle-timeout=0s"}, 0},
		{[]string{"--ignore-timeouts", "--dartgo-idle-timeout=4s"}, 4 * time.Second},
	} {
		cfg, why := Parse(tc.args, t.TempDir())
		if got := idleTimeout(cfg); why != "" || got != tc.want {
			t.Errorf("%q: got timeout %v, hand-off %q; want %v", tc.args, got, why, tc.want)
		}
	}
}

func TestUnsupportedTestConfigAndHooks(t *testing.T) {
	root := t.TempDir()
	t.Setenv("DART_TEST_CONFIG", filepath.Join(root, "no-global-config"))
	os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte("tags:\n  golden:\nplatforms: [vm, chrome]\n"), 0o644)
	if got := unsupportedTestConfig(root); got != "dart_test.yaml sets platforms" {
		t.Fatalf("got %q", got)
	}
	os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte("tags:\n  golden:\ntimeout: 2x\n"), 0o644)
	if got := unsupportedTestConfig(root); got != "" {
		t.Fatalf("tags and timeout are passed through, got %q", got)
	}
	for _, tc := range []struct{ yaml, reason string }{
		{"'reporter': github\n", "dart_test.yaml sets reporter"},
		{"concurrency: 1\n", "dart_test.yaml sets concurrency"},
		{"---\n{file_reporters: {json: report.json}}\n", "dart_test.yaml flow mapping"},
		{"--- {reporter: silent}\n", "dart_test.yaml flow mapping"},
		{"? reporter\n: silent\n", "dart_test.yaml uses an explicit mapping key"},
	} {
		if err := os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte(tc.yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := unsupportedTestConfig(root); got != tc.reason {
			t.Errorf("config %q: got %q, want %q", tc.yaml, got, tc.reason)
		}
	}
	global := filepath.Join(root, "global_test.yaml")
	if err := os.WriteFile(global, []byte("reporter: github\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DART_TEST_CONFIG", global)
	if got := unsupportedTestConfig(root); got != "global test configuration" {
		t.Fatalf("global config was ignored: %q", got)
	}
	pkg := filepath.Join(root, "p")
	os.MkdirAll(filepath.Join(pkg, "hook"), 0o755)
	os.WriteFile(filepath.Join(pkg, "hook", "build.dart"), nil, 0o644)
	if got := nativeAssetHook([]packageEntry{{Name: "p", RootURI: pkg}}); got != "p" {
		t.Fatalf("got %q", got)
	}
}

func TestReporterEnvironmentHandsOff(t *testing.T) {
	for _, reporter := range []string{"github", "direct", "unknown", ""} {
		t.Run(reporter, func(t *testing.T) {
			t.Setenv("DART_TEST_REPORTER", reporter)
			if got := unsupportedTestConfig(t.TempDir()); got != "DART_TEST_REPORTER environment configuration" {
				t.Fatalf("got %q", got)
			}
		})
	}
}

func TestRunHandsOffUnsupportedSDKBeforePub(t *testing.T) {
	for _, version := range []string{"", "3.13.7", "3.14.1", "3.15.0"} {
		t.Run(version, func(t *testing.T) {
			calls := fakeFlutterForSetup(t, "echo unexpected pub get; exit 99\n")
			path := filepath.Join(os.Getenv("FLUTTER_ROOT"), "bin/cache/dart-sdk/version")
			if err := os.WriteFile(path, []byte(version), 0o644); err != nil {
				t.Fatal(err)
			}
			if version == "" {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			}
			inDir(t, t.TempDir())
			if err := os.WriteFile("pubspec.yaml", []byte("name: x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile("smoke_test.dart", []byte("void main() {}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			var out, stderr bytes.Buffer
			args := []string{"smoke_test.dart"}
			code := Run(args, &out, &stderr)
			want := "dartgo test: handing the run to flutter test: the Dart SDK is not " + formatcli.DartSDKVersion + "\n"
			if code != 42 || out.Len() != 0 || stderr.String() != want || len(*calls) != 1 {
				t.Fatalf("code %d, stdout %q, stderr %q, calls %v", code, out.String(), stderr.String(), *calls)
			}
			if got := (*calls)[0][1:]; !reflect.DeepEqual(got, []string{"test", "smoke_test.dart"}) {
				t.Fatalf("arguments: %q", got)
			}
		})
	}
}
