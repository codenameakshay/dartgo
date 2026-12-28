//go:build linux || darwin

package testcli

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/replay"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

const (
	fakeFrontendServer = `#!/bin/sh
while [ "$#" -gt 0 ]; do
  if [ "$1" = --output-dill ]; then dill=$2; fi
  shift
done
while read -r cmd uri key; do
  case $cmd in
    recompile) while read -r sub && [ "$sub" != "$key" ]; do :; done ;;
    compile) ;;
    quit) exit 0 ;;
    *) continue ;;
  esac
  echo dill > "$dill"
  printf 'result k\nk\n'
  grep ' as test' "${uri#file://}" | sed "s/.*'\(file:[^']*\)'.*/+\1/"
  printf 'k %s 0\n' "$dill"
done
`
	fakeTesterScript = `#!/bin/sh
events="${DARTGO_TEST_SPEC%.spec.json}.events.jsonl"
id=0
for p in $(tr ',"[]{}' '\n' < "$DARTGO_TEST_SPEC" | grep '\.dart$'); do
  id=$((id + 10))
  echo '{"suite":{"id":'$id',"platform":"vm","path":"'$p'"},"type":"suite","time":1}'
  echo '{"test":{"id":'$((id+3))',"name":"loading '$p'","suiteID":'$id',"groupIDs":[]},"type":"testStart","time":1}'
  echo '{"testID":'$((id+3))',"result":"success","skipped":false,"hidden":true,"type":"testDone","time":1}'
  echo '{"group":{"id":'$((id+1))',"suiteID":'$id',"parentID":null,"name":"","testCount":1},"type":"group","time":1}'
  echo '{"test":{"id":'$((id+2))',"name":"passes","suiteID":'$id',"groupIDs":['$((id+1))']},"type":"testStart","time":2}'
  echo '{"testID":'$((id+2))',"result":"success","skipped":false,"hidden":false,"type":"testDone","time":3}'
done > "$events"
echo '{"success":true,"type":"done","time":4}' >> "$events"
`
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, text := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// newReplayPackage makes the package ws/app, enters it and returns ws.
func newReplayPackage(t *testing.T) string {
	t.Helper()
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "DARTGO_") {
			t.Setenv(name, "")
		}
	}
	for _, name := range []string{"FORCE_COLOR", "CLICOLOR_FORCE", "GITHUB_ACTIONS", "DART_TEST_CONFIG", "DART_TEST_REPORTER"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	fakeFlutterForSetup(t, "exit 99\n")
	sdk := os.Getenv("FLUTTER_ROOT")
	engine := "bin/cache/artifacts/engine/"
	writeFiles(t, sdk, map[string]string{
		"bin/cache/dart-sdk/bin/dartaotruntime":                                             fakeFrontendServer,
		engine + "common/flutter_patched_sdk/platform_strong.dill":                          "platform",
		engine + testrunner.HostEngineDir(runtime.GOOS, runtime.GOARCH) + "/icudtl.dat":     "icu",
		engine + testrunner.HostEngineDir(runtime.GOOS, runtime.GOARCH) + "/flutter_tester": fakeTesterScript,
		"packages/flutter_tools/.dart_tool/package_config.json":                             `{"configVersion":2,"packages":[]}`,
		"bin/cache/flutter.version.json":                                                    `{"frameworkVersion":"3.50.1","frameworkRevision":"1234567890ab","engineRevision":"1234567890ab"}`,
	})
	ws, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", ws)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(ws, "cache"))
	writeFiles(t, ws, map[string]string{
		"app/pubspec.yaml":     "name: app\ndependencies:\n  dep: any\n",
		"app/test/a_test.dart": "void main() {}\n",
		"app/lib/a.dart":       "",
		"dep/pubspec.yaml":     "name: dep\n",
		"unused/pubspec.yaml":  "name: unused\n",
		".dart_tool/package_graph.json": `{"configVersion":1,"packages":[{"name":"app","dependencies":["dep"]},` +
			`{"name":"dep","dependencies":[]},{"name":"unused","dependencies":[]}]}`,
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"app","rootUri":"../app","packageUri":"lib/"},` +
			`{"name":"dep","rootUri":"../dep","packageUri":"lib/"},{"name":"unused","rootUri":"../unused","packageUri":"lib/"},` +
			`{"name":"test_api","rootUri":"../test_api","packageUri":"lib/"}]}`,
	})
	// The result keys hold the sources the generated runner imports.
	child, err := testrunner.GenerateChild(nil, false, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`package:(test_api)/([^']+)`).FindAllStringSubmatch(child, -1) {
		writeFiles(t, ws, map[string]string{m[1] + "/lib/" + m[2]: ""})
	}
	inDir(t, filepath.Join(ws, "app"))
	t.Setenv("PWD", filepath.Join(ws, "app"))
	return ws
}

var liveTimeRE = regexp.MustCompile(`(?m)^\d\d:\d\d `)

// output calls f with stdout, also as os.Stdout, writing to the file path.
func output(t *testing.T, path string, f func(stdout *os.File)) string {
	t.Helper()
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	old := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = old }()
	f(out)
	if path == os.DevNull {
		return ""
	}
	b, _ := os.ReadFile(path)
	return liveTimeRE.ReplaceAllString(string(b), "")
}

// record runs args until all results come from the cache, and reports whether the next run
// is answered from the record of the last one.
func record(t *testing.T, stdout string, args ...string) bool {
	t.Helper()
	last := ""
	for range 3 {
		time.Sleep(50 * time.Millisecond) // files that are too new are not trusted
		last = output(t, stdout, func(out *os.File) {
			if code := Run(args, out, os.Stderr); code != 0 {
				t.Fatalf("exit %d", code)
			}
		})
	}
	code, ok := 0, false
	again := output(t, stdout, func(*os.File) { code, ok = replay.Try(append([]string{"test"}, args...)) })
	if ok && (code != 0 || again != last) {
		t.Fatalf("exit %d, replayed %q, want %q", code, again, last)
	}
	return ok
}

func replays(t *testing.T, args ...string) (ok bool) {
	t.Helper()
	output(t, filepath.Join(t.TempDir(), "out"), func(*os.File) { _, ok = replay.Try(append([]string{"test"}, args...)) })
	return ok
}

func TestReplayFollowsInputsTheResultKeysDoNotHold(t *testing.T) {
	const opt = "--dartgo-result-cache"
	file := func(rel, text string) func(*testing.T, string) {
		return func(t *testing.T, ws string) { writeFiles(t, ws, map[string]string{rel: text}) }
	}
	env := func(name, value string) func(*testing.T, string) {
		return func(t *testing.T, _ string) { t.Setenv(name, value) }
	}
	for _, tc := range []struct {
		name   string
		args   []string
		change func(*testing.T, string)
	}{
		{"new test in a folder without fixtures", nil, file("app/test/build/b_test.dart", "void main() {}\n")},
		{"new config in a folder without fixtures", nil, file("app/test/build/flutter_test_config.dart", "")},
		{"new test outside the package", []string{"../other"}, file("other/b_test.dart", "void main() {}\n")},
		{"new config above a test outside the package", []string{"../other/a_test.dart"}, file("flutter_test_config.dart", "")},
		{"nearer package config", nil, file("app/.dart_tool/package_config.json", `{"configVersion":2,"packages":[]}`)},
		{"defines outside the package", []string{"--dart-define-from-file=../env.json"}, file("env.json", `{"K":"two"}`)},
		{"include of a preset", nil, file("shared.yaml", "[")},
		{"license of a package that is not used", nil, file("unused/NOTICES", "text")},
		{"forced color", nil, env("FORCE_COLOR", "1")},
		{"color forced by CLICOLOR_FORCE", nil, env("CLICOLOR_FORCE", "1")},
		{"the same folder through a link", []string{"--dart-define-from-file=../env.json"}, func(t *testing.T, ws string) {
			writeFiles(t, ws, map[string]string{"links/env.json": `{"K":"link"}`})
			if err := os.Symlink(filepath.Join(ws, "app"), filepath.Join(ws, "links/app")); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PWD", filepath.Join(ws, "links/app"))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ws := newReplayPackage(t)
			writeFiles(t, ws, map[string]string{
				"app/test/build/a_test.dart": "void main() {}\n", "other/a_test.dart": "void main() {}\n",
				"env.json": `{"K":"one"}`, "shared.yaml": "timeout: 2x\n",
				"app/dart_test.yaml": "presets:\n  ci:\n    include: ../shared.yaml\n",
			})
			args := append([]string{"--no-pub", opt}, tc.args...)
			if !record(t, filepath.Join(ws, "out"), args...) {
				t.Fatal("an unchanged run is not replayed")
			}
			tc.change(t, ws)
			if replays(t, args...) {
				t.Error("replayed after the change")
			}
		})
	}
}

func TestRunsThatAreNeverReplayed(t *testing.T) {
	const opt = "--dartgo-result-cache"
	for name, tc := range map[string]struct {
		args []string
		yaml string
		test string
	}{
		"test that can open files": {[]string{opt}, "", "import 'dart:io';\n"},
		"without the result cache": {},
		"file reporter":            {[]string{opt, "--file-reporter=json:../events.json"}, "", ""},
		"file reporter in yaml":    {[]string{opt}, "file_reporters:\n  json: ../events.json\n", ""},
		"results file":             {[]string{opt, "--dartgo-results=../results.tsv"}, "", ""},
		"update goldens":           {[]string{opt, "--update-goldens"}, "", ""},
		"random seed":              {[]string{opt, "--test-randomize-ordering-seed=random"}, "", ""},
		"fail fast":                {[]string{opt, "--fail-fast"}, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			ws := newReplayPackage(t)
			writeFiles(t, ws, map[string]string{"app/dart_test.yaml": tc.yaml, "app/test/a_test.dart": tc.test + "void main() {}\n"})
			if record(t, filepath.Join(ws, "out"), append([]string{"--no-pub"}, tc.args...)...) {
				t.Error("replayed")
			}
		})
	}
}

// /dev/null is a device, for which package:test's default reporter is the compact one.
func TestReplayKeepsOutputForADeviceApart(t *testing.T) {
	newReplayPackage(t)
	os.Unsetenv("NO_COLOR")
	args := []string{"--no-pub", "--dartgo-result-cache"}
	if !record(t, os.DevNull, args...) {
		t.Fatal("a run to /dev/null is not replayed")
	}
	if replays(t, args...) {
		t.Error("the output for a device was replayed to a file")
	}
}

func TestDefinesChangedAfterParseAreNotRecorded(t *testing.T) {
	ws := newReplayPackage(t)
	writeFiles(t, ws, map[string]string{"env.json": `{"K":"one"}`})
	root := filepath.Join(ws, "app")
	cfg, why := Parse([]string{"--dart-define-from-file=../env.json", "-DA=b"}, root)
	if why != "" || !slices.Equal(cfg.Defines, []string{"K=one", "A=b"}) {
		t.Fatalf("defines %q, %s", cfg.Defines, why)
	}
	for _, want := range []bool{false, true} {
		in := replay.Record([]string{"test"}).Inputs()
		addDefineInputs(in, root, cfg)
		if in.Rejected() != want {
			t.Errorf("rejected = %v, want %v", !want, want)
		}
		writeFiles(t, ws, map[string]string{"env.json": `{"K":"two"}`})
	}
}

// The runner resolves includes against the root without links, and this package against $PWD.
func TestTestConfigBehindALinkIsNotRecorded(t *testing.T) {
	ws := newReplayPackage(t)
	link := filepath.Join(ws, "link")
	if err := os.Symlink(filepath.Join(ws, "app"), link); err != nil {
		t.Fatal(err)
	}
	for i, want := range []bool{false, true} {
		if i == 1 {
			writeFiles(t, ws, map[string]string{"app/dart_test.yaml": "include: ../shared.yaml\n"})
		}
		in := replay.Record([]string{"test"}).Inputs()
		addTestConfigInputs(in, link)
		if in.Rejected() != want {
			t.Errorf("dart_test.yaml %v: rejected = %v", want, !want)
		}
	}
}

func TestPubGetWaitsOutTheClockTick(t *testing.T) {
	for _, args := range [][]string{{"--dartgo-result-cache"}, nil} {
		fakeFlutterForSetup(t, "exit 0\n")
		inDir(t, t.TempDir())
		writeFiles(t, ".", map[string]string{"pubspec.yaml": "name: x\n", "test/a_test.dart": "void main() {}\n"})
		waits := 0
		old := waitClockTick
		waitClockTick = func() { waits++ }
		Run(args, new(strings.Builder), new(strings.Builder))
		waitClockTick = old
		if waits != len(args) {
			t.Errorf("%q: waited %d times", args, waits)
		}
	}
}

func TestAssetInputsHoldLinkedVariantFolders(t *testing.T) {
	ws := newReplayPackage(t)
	root := filepath.Join(ws, "app")
	writeFiles(t, ws, map[string]string{"app/.art/a.png": "x", "app/pubspec.yaml": "name: app\nflutter:\n  assets:\n    - .art/a.png\n"})
	link := filepath.Join(root, ".art/2x")
	if err := os.Symlink("../later", link); err != nil {
		t.Fatal(err)
	}
	env, err := testrunner.FindEnv()
	if err != nil {
		t.Fatal(err)
	}
	pkgs := []packageEntry{{Name: "app", RootURI: root, PackageURI: "lib/"}}
	_, dirs, err := resolveAssetInputPaths(env, root, "app", pkgs, pkgs)
	if err != nil || !slices.Contains(dirs, link) {
		t.Errorf("dirs %q (%v) lack %s", dirs, err, link)
	}
}

func TestReplayFollowsObservedSymlinkTreesAndBrokenLinks(t *testing.T) {
	const opt = "--dartgo-result-cache"
	for _, tc := range []struct {
		name   string
		setup  func(*testing.T, string) string // returns observer record line
		change func(*testing.T, string)
	}{
		{
			name: "file added under symlinked tree",
			setup: func(t *testing.T, ws string) string {
				writeFiles(t, ws, map[string]string{"ext/sub/a.txt": "1"})
				if err := os.Symlink(filepath.Join(ws, "ext"), filepath.Join(ws, "tree_link")); err != nil {
					t.Fatal(err)
				}
				return `["r","l","` + filepath.Join(ws, "tree_link") + `"]`
			},
			change: func(t *testing.T, ws string) {
				writeFiles(t, ws, map[string]string{"ext/sub/b.txt": "2"})
			},
		},
		{
			name: "target of symlink in listed dir appears",
			setup: func(t *testing.T, ws string) string {
				if err := os.MkdirAll(filepath.Join(ws, "listed"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(ws, "target_later"), filepath.Join(ws, "listed/sym")); err != nil {
					t.Fatal(err)
				}
				return `["l","d","` + filepath.Join(ws, "listed") + `"]`
			},
			change: func(t *testing.T, ws string) {
				writeFiles(t, ws, map[string]string{"target_later": "now exists"})
			},
		},
		{
			name: "broken symlink created at absent path",
			setup: func(t *testing.T, ws string) string {
				if err := os.MkdirAll(filepath.Join(ws, "holder"), 0o755); err != nil {
					t.Fatal(err)
				}
				return `["e","-","` + filepath.Join(ws, "holder/missing") + `"]`
			},
			change: func(t *testing.T, ws string) {
				if err := os.Symlink(filepath.Join(ws, "nowhere"), filepath.Join(ws, "holder/missing")); err != nil {
					t.Fatal(err)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ws := newReplayPackage(t)
			writeFiles(t, ws, map[string]string{
				"app/test/a_test.dart": "import 'dart:io';\nvoid main() {}\n",
			})
			obsLine := tc.setup(t, ws)
			testPath := filepath.Join(ws, "app", "test", "a_test.dart")
			tester := filepath.Join(os.Getenv("FLUTTER_ROOT"), "bin/cache/artifacts/engine",
				testrunner.HostEngineDir(runtime.GOOS, runtime.GOARCH), "flutter_tester")
			script := strings.Replace(fakeTesterScript, "\n",
				"\nif [ -n \"$DARTGO_OBSERVE_DIR\" ]; then cat > \"$DARTGO_OBSERVE_DIR/r\" <<'EOF'\n"+
					`["suite","","`+testPath+`"]`+"\n"+obsLine+"\nEOF\nfi\n", 1)
			if err := os.WriteFile(tester, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			args := []string{"--no-pub", opt}
			if !record(t, filepath.Join(ws, "out"), args...) {
				t.Fatal("unchanged run is not replayed")
			}
			tc.change(t, ws)
			if replays(t, args...) {
				t.Error("replayed after observed change")
			}
		})
	}
}

func hardlinkSDK(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return os.Link(p, target)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReplayHandlesFlutterRootReadAndSymlinkMove(t *testing.T) {
	const opt = "--dartgo-result-cache"

	t.Run("test reading FLUTTER_ROOT is replayed", func(t *testing.T) {
		ws := newReplayPackage(t)
		writeFiles(t, ws, map[string]string{
			"app/test/a_test.dart": "void main() { Platform.environment['FLUTTER_ROOT']; }\n",
		})
		if !record(t, filepath.Join(ws, "out"), "--no-pub", opt) {
			t.Fatal("run reading FLUTTER_ROOT was not replayed")
		}
	})

	t.Run("symlink FLUTTER_ROOT retargeted to hardlinked SDK invalidates replay", func(t *testing.T) {
		ws := newReplayPackage(t)
		sdkA := os.Getenv("FLUTTER_ROOT")
		sdkB := filepath.Join(t.TempDir(), "sdk-b")
		hardlinkSDK(t, sdkA, sdkB)
		linkDir := t.TempDir()
		link := filepath.Join(linkDir, "flutter")
		if err := os.Symlink(sdkA, link); err != nil {
			t.Fatal(err)
		}
		t.Setenv("FLUTTER_ROOT", link)
		args := []string{"--no-pub", opt}
		if !record(t, filepath.Join(ws, "out"), args...) {
			t.Fatal("unchanged run with symlink FLUTTER_ROOT is not replayed")
		}
		if err := os.Remove(link); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(sdkB, link); err != nil {
			t.Fatal(err)
		}
		if replays(t, args...) {
			t.Error("replayed after FLUTTER_ROOT symlink moved to a hardlinked SDK")
		}
	})

	t.Run("directory FLUTTER_ROOT replaced by symlink to hardlinked SDK invalidates replay", func(t *testing.T) {
		ws := newReplayPackage(t)
		sdkA := os.Getenv("FLUTTER_ROOT")
		sdkB := filepath.Join(t.TempDir(), "sdk-b")
		hardlinkSDK(t, sdkA, sdkB)
		args := []string{"--no-pub", opt}
		if !record(t, filepath.Join(ws, "out"), args...) {
			t.Fatal("unchanged run is not replayed")
		}
		if err := os.Rename(sdkA, sdkA+".old"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(sdkB, sdkA); err != nil {
			t.Fatal(err)
		}
		if replays(t, args...) {
			t.Error("replayed after FLUTTER_ROOT directory was replaced by a symlink to a hardlinked SDK")
		}
	})
}
