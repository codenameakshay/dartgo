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
	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

// writeScript writes an executable shell script. On Windows, a .bat file beside it runs it with
// the sh of Git Bash.
func writeScript(t *testing.T, path, script string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	if proc.Windows {
		if err := os.WriteFile(path+".bat", []byte("@sh \"%~dpn0\" %*\r\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func fakeFlutter(t *testing.T) (calls *[][]string) {
	t.Helper()
	root := t.TempDir()
	bin := filepath.Join(root, "bin", "flutter")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	writeScript(t, bin, "")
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
		proc.Exe("bin/cache/dart-sdk/bin/dartaotruntime"),
		"bin/cache/dart-sdk/bin/snapshots/frontend_server_aot.dart.snapshot",
		"bin/cache/artifacts/engine/" + engine + "/" + proc.Exe("flutter_tester"),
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
	writeScript(t, filepath.Join(root, "bin/flutter"), source)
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
	if name, _, err := manifestSettings("# default-flavor: dev\nname: x\n", nil); err != nil || name != "x" {
		t.Fatalf("commented default-flavor should not hand off: name=%q err=%v", name, err)
	}
}

func TestRunDartgoFlagErrorExitsWithoutHandOff(t *testing.T) {
	calls := fakeFlutter(t)
	inDir(t, t.TempDir())
	var out, errOut bytes.Buffer
	code := Run([]string{"--dartgo-batch=abc"}, &out, &errOut)
	if code != 2 || len(*calls) != 0 || !strings.Contains(errOut.String(), "unparsable --dartgo-batch") {
		t.Fatalf("code=%d calls=%v stderr=%q", code, *calls, errOut.String())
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

	// Supported dart_test.yaml features (including flow maps, nested tags/presets, single VM platform).
	for _, tc := range []struct {
		yaml string
		want testConfigDefaults
	}{
		{"tags:\n  golden:\n  platforms:\n    timeout: 2x\ntimeout: 2x\n", testConfigDefaults{TimeoutSet: true}},
		{"'reporter': github\n", testConfigDefaults{Reporter: "github"}},
		{"concurrency: 3\n", testConfigDefaults{Concurrency: 3}},
		{"---\n{file_reporters: {json: report.json}}\n", testConfigDefaults{FileReporter: "report.json"}},
		{"--- {reporter: silent}\n", testConfigDefaults{Reporter: "silent"}},
		{"platforms: [vm]\n", testConfigDefaults{}},
		{"presets:\n  ci:\n    timeout: 2x\n", testConfigDefaults{}},
		{"on_platform:\n  vm:\n    timeout: 2x\n", testConfigDefaults{}},
		{"pause_after_load: false\n", testConfigDefaults{}},
	} {
		if err := os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte(tc.yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		got, reason := loadTestConfig(root)
		if reason != "" || got != tc.want {
			t.Errorf("config %q: got (%+v, %q), want (%+v, \"\")", tc.yaml, got, reason, tc.want)
		}
	}

	// Recursive include: child overrides included file.
	if err := os.WriteFile(filepath.Join(root, "base_test.yaml"), []byte("reporter: expanded\nconcurrency: 4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte("include: base_test.yaml\nreporter: github\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, reason := loadTestConfig(root); reason != "" || got != (testConfigDefaults{Reporter: "github", Concurrency: 4}) {
		t.Fatalf("include config: got (%+v, %q)", got, reason)
	}

	// Unsupported dart_test.yaml constructs still hand off.
	for _, tc := range []struct{ yaml, reason string }{
		{"tags:\n  golden:\nplatforms: [vm, chrome]\n", "dart_test.yaml sets platforms"},
		{"reporter: failures-only\n", "dart_test.yaml sets reporter"},
		{"concurrency: 0\n", "dart_test.yaml sets concurrency"},
		{"file_reporters:\n  expanded: out.txt\n", "dart_test.yaml sets file_reporters"},
		{"define_platforms:\n  my_vm:\n    name: MyVM\n", "dart_test.yaml sets define_platforms"},
		{"override_platforms:\n  vm:\n    settings: {}\n", "dart_test.yaml sets override_platforms"},
		{"include: missing.yaml\n", "unreadable test configuration"},
		{"paths:\n  - test/unit\n", "dart_test.yaml sets paths"},
		{"filename: '*_spec.dart'\n", "dart_test.yaml sets filename"},
		{"pause_after_load: 'yes'\n", "dart_test.yaml sets pause_after_load"},
		{"presets:\n  ci:\n    platforms: [chrome]\n    reporter: failures-only\n", "dart_test.yaml sets platforms"},
		{"on_platform:\n  vm:\n    reporter: expanded\n", "dart_test.yaml sets reporter"},
		{"on_os:\n  'mac-os || linux':\n    reporter: expanded\n", "dart_test.yaml sets on_os selector"},
		{"on_os:\n  '!windows':\n    reporter: expanded\n", "dart_test.yaml sets on_os selector"},
	} {
		if err := os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte(tc.yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := unsupportedTestConfig(root); got != tc.reason {
			t.Errorf("config %q: got %q, want %q", tc.yaml, got, tc.reason)
		}
	}
	_ = os.Remove(filepath.Join(root, "dart_test.yaml"))

	// Global config: supported keys (or empty file) accepted; local-only or unsupported keys hand off.
	global := filepath.Join(root, "global_test.yaml")
	if err := os.WriteFile(global, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DART_TEST_CONFIG", global)
	if got, reason := loadTestConfig(root); reason != "" || got != (testConfigDefaults{}) {
		t.Fatalf("empty global config should not hand off: (%+v, %q)", got, reason)
	}
	if err := os.WriteFile(global, []byte("reporter: github\nconcurrency: 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, reason := loadTestConfig(root); reason != "" || got != (testConfigDefaults{Reporter: "github", Concurrency: 2}) {
		t.Fatalf("supported global config: (%+v, %q)", got, reason)
	}
	if err := os.WriteFile(global, []byte("tags:\n  slow:\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := unsupportedTestConfig(root); got == "" {
		t.Fatal("global config with local-only key tags must hand off")
	}
	incLocal := filepath.Join(root, "global_inc.yaml")
	if err := os.WriteFile(incLocal, []byte("tags:\n  slow:\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(global, []byte("include: global_inc.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := unsupportedTestConfig(root); got != "global test configuration sets tags" {
		t.Fatalf("global include with local-only key tags: got %q, want global disallowed error", got)
	}

	pkg := filepath.Join(root, "p")
	os.MkdirAll(filepath.Join(pkg, "hook"), 0o755)
	os.WriteFile(filepath.Join(pkg, "hook", "build.dart"), nil, 0o644)
	if got := nativeAssetHook([]packageEntry{{Name: "p", RootURI: pkg}}); got != "p" {
		t.Fatalf("got %q", got)
	}
}

func TestReporterEnvironment(t *testing.T) {
	root := t.TempDir()
	t.Setenv("DART_TEST_CONFIG", filepath.Join(root, "no-global-config"))
	for _, reporter := range []string{"compact", "expanded", "github", "json", "silent"} {
		t.Run("supported/"+reporter, func(t *testing.T) {
			t.Setenv("DART_TEST_REPORTER", reporter)
			got, reason := loadTestConfig(root)
			if reason != "" || got.Reporter != reporter {
				t.Fatalf("got (%+v, %q), want reporter %q", got, reason, reporter)
			}
		})
	}
	for _, reporter := range []string{"failures-only", "direct", "unknown", ""} {
		t.Run("unsupported/"+reporter, func(t *testing.T) {
			t.Setenv("DART_TEST_REPORTER", reporter)
			if got := unsupportedTestConfig(root); got != "DART_TEST_REPORTER environment configuration" {
				t.Fatalf("got %q", got)
			}
		})
	}
}

func TestReporterEnvironmentIgnoredBefore314(t *testing.T) {
	defer sdkver.Set("3.14.4")
	root := t.TempDir()
	t.Setenv("DART_TEST_CONFIG", filepath.Join(root, "no-global-config"))
	t.Setenv("DART_TEST_REPORTER", "unknown")
	sdkver.Set("3.13.7")
	if got, reason := loadTestConfig(root); reason != "" || got.Reporter != "" {
		t.Fatalf("3.13.7 must ignore DART_TEST_REPORTER, got (%+v, %q)", got, reason)
	}
	sdkver.Set("3.14.0")
	if got := unsupportedTestConfig(root); got != "DART_TEST_REPORTER environment configuration" {
		t.Fatalf("3.14.0 must honor DART_TEST_REPORTER, got %q", got)
	}
}

func TestRunHandsOffFlutter3410(t *testing.T) {
	calls := fakeFlutterForSetup(t, "echo unexpected pub get; exit 99\n")
	root := os.Getenv("FLUTTER_ROOT")
	if err := os.WriteFile(filepath.Join(root, "bin/cache/dart-sdk/version"), []byte("3.11.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "bin/cache/flutter.version.json"), []byte(`{"frameworkVersion":"3.41.0","dartSdkVersion":"3.11.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	inDir(t, t.TempDir())
	if err := os.WriteFile("pubspec.yaml", []byte("name: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("smoke_test.dart", []byte("void main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	code := Run([]string{"--no-pub", "smoke_test.dart"}, &out, &stderr)
	want := "dartgo test: handing the run to flutter test: Flutter 3.41.0 (test_core 0.6.14) is handed off to flutter test\n"
	if code != 42 || out.Len() != 0 || stderr.String() != want || len(*calls) != 1 {
		t.Fatalf("code %d, stdout %q, stderr %q, calls %v", code, out.String(), stderr.String(), *calls)
	}
}

func TestRepeatedTagsBefore314(t *testing.T) {
	defer sdkver.Set("3.14.4")
	sdkver.Set("3.13.7")
	cfg := Config{Tags: []string{"a", "b"}, ExcludeTags: []string{"x", "y"}}
	applyTagRulesForSDK(&cfg)
	if !reflect.DeepEqual(cfg.Tags, []string{"b"}) || !reflect.DeepEqual(cfg.ExcludeTags, []string{"y"}) {
		t.Fatalf("3.13.7 should keep last tag selector, got tags=%v exclude=%v", cfg.Tags, cfg.ExcludeTags)
	}
	sdkver.Set("3.14.4")
	cfg = Config{Tags: []string{"a", "b"}, ExcludeTags: []string{"x", "y"}}
	applyTagRulesForSDK(&cfg)
	if !reflect.DeepEqual(cfg.Tags, []string{"a", "b"}) || !reflect.DeepEqual(cfg.ExcludeTags, []string{"x", "y"}) {
		t.Fatalf("3.14.4 should keep repeated tag selectors, got tags=%v exclude=%v", cfg.Tags, cfg.ExcludeTags)
	}
}

func TestRunHandsOffUnsupportedSDKBeforePub(t *testing.T) {
	for _, version := range []string{"", "3.10.9", "3.15.0"} {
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
			want := "dartgo test: handing the run to flutter test: the Dart SDK is not " + formatcli.SupportedSDKs() + "\n"
			if code != 42 || out.Len() != 0 || stderr.String() != want || len(*calls) != 1 {
				t.Fatalf("code %d, stdout %q, stderr %q, calls %v", code, out.String(), stderr.String(), *calls)
			}
			if got := (*calls)[0][1:]; !reflect.DeepEqual(got, []string{"test", "smoke_test.dart"}) {
				t.Fatalf("arguments: %q", got)
			}
		})
	}
}

func TestConfigTimeoutDisablesDefaultWatchdog(t *testing.T) {
	if got := idleTimeout(Config{ConfigTimeout: true}); got != 0 {
		t.Errorf("config timeout: got %v, want 0", got)
	}
	root := t.TempDir()
	t.Setenv("DART_TEST_CONFIG", filepath.Join(root, "no-global-config"))
	for name, yaml := range map[string]string{
		"top":   "timeout: none\n",
		"on_os": "on_os:\n  " + currentDartTestOS() + ":\n    timeout: none\n",
	} {
		os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte(yaml), 0o644)
		if got, reason := loadTestConfig(root); reason != "" || !got.TimeoutSet {
			t.Errorf("%s: got %+v, %q; want TimeoutSet", name, got, reason)
		}
	}
	os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte("reporter: expanded\n"), 0o644)
	if got, _ := loadTestConfig(root); got.TimeoutSet {
		t.Error("TimeoutSet without a timeout key")
	}
}

func TestTopLevelRunnerKeysBeatOnOS(t *testing.T) {
	root := t.TempDir()
	t.Setenv("DART_TEST_CONFIG", filepath.Join(root, "no-global-config"))
	yaml := "reporter: compact\non_os:\n  " + currentDartTestOS() + ":\n    reporter: expanded\n    concurrency: 3\n"
	os.WriteFile(filepath.Join(root, "dart_test.yaml"), []byte(yaml), 0o644)
	got, reason := loadTestConfig(root)
	if reason != "" || got.Reporter != "compact" || got.Concurrency != 3 {
		t.Fatalf("got %+v, %q; want reporter compact, concurrency 3", got, reason)
	}
}

func TestVersionKeyIsolatesAcrossSDKWithoutFlutterVersionJSON(t *testing.T) {
	base := t.TempDir()
	sdk1 := filepath.Join(base, "sdk1")
	sdk2 := filepath.Join(base, "sdk2")
	for _, root := range []string{sdk1, sdk2} {
		for rel, body := range map[string]string{
			"bin/cache/dart-sdk/version":  "3.14.0\n",
			"bin/internal/engine.version": "eng-1\n",
		} {
			p := filepath.Join(root, rel)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	link := filepath.Join(base, "current")
	if err := os.Symlink(sdk1, link); err != nil {
		t.Fatal(err)
	}
	k0 := versionKey(testrunner.Env{FlutterRoot: link})
	if err := os.WriteFile(filepath.Join(sdk1, "bin/cache/dart-sdk/version"), []byte("3.14.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	k1 := versionKey(testrunner.Env{FlutterRoot: link})
	if k1 == k0 {
		t.Fatalf("versionKey did not change when dart-sdk/version changed: %q", k1)
	}
	if err := os.WriteFile(filepath.Join(sdk1, "bin/internal/engine.version"), []byte("eng-2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	k2 := versionKey(testrunner.Env{FlutterRoot: link})
	if k2 == k1 {
		t.Fatalf("versionKey did not change when bin/internal/engine.version changed: %q", k2)
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(sdk2, link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sdk2, "bin/cache/dart-sdk/version"), []byte("3.14.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sdk2, "bin/internal/engine.version"), []byte("eng-2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	k3 := versionKey(testrunner.Env{FlutterRoot: link})
	if k3 == k2 {
		t.Fatalf("versionKey did not change when FLUTTER_ROOT symlink retargeted: %q", k3)
	}
}

func TestRunAcceptsSupportedSameSDKBeforePackageConfigCheck(t *testing.T) {
	calls := fakeFlutterForSetup(t, "echo unexpected pub get; exit 99\n")
	path := filepath.Join(os.Getenv("FLUTTER_ROOT"), "bin/cache/dart-sdk/version")
	if err := os.WriteFile(path, []byte("3.14.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	inDir(t, t.TempDir())
	if err := os.WriteFile("pubspec.yaml", []byte("name: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("smoke_test.dart", []byte("void main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	code := Run([]string{"--no-pub", "smoke_test.dart"}, &out, &stderr)
	if code != 42 || len(*calls) != 1 || !strings.Contains(stderr.String(), "no .dart_tool/package_config.json") {
		t.Fatalf("expected 3.14.0 to pass SDK guard and fail on missing package_config.json, got code=%d stderr=%q", code, stderr.String())
	}
}

// Flutter accepts any Dart identifier here, and apps such as "name: Prism" exist.
func TestManifestSettingsPackageName(t *testing.T) {
	for _, name := range []string{"x", "_a1", "Prism", "myApp"} {
		if got, _, err := manifestSettings("name: "+name+"\n", nil); err != nil || got != name {
			t.Errorf("name %q: got %q, %v", name, got, err)
		}
	}
	for _, name := range []string{"1app", "my-app", "a/b", "'a b'"} {
		if _, _, err := manifestSettings("name: "+name+"\n", nil); err == nil {
			t.Errorf("name %s: want an error", name)
		}
	}
}
