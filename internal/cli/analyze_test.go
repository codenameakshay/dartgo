package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

func mockAnalyzeFlutter(t *testing.T, want []string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("FLUTTER_ROOT", root)
	engine := testrunner.HostEngineDir(runtime.GOOS, runtime.GOARCH)
	for path, content := range map[string]string{
		"bin/flutter":                "#!/bin/sh\nprintf 'standalone pub ran\\n'\nexit 42\n",
		"bin/cache/dart-sdk/version": formatcli.DartSDKVersion,
		proc.Exe("bin/cache/dart-sdk/bin/dartaotruntime"):                         "",
		"bin/cache/dart-sdk/bin/snapshots/frontend_server_aot.dart.snapshot":      "",
		"bin/cache/artifacts/engine/common/flutter_patched_sdk/.keep":             "",
		"bin/cache/artifacts/engine/" + engine + "/" + proc.Exe("flutter_tester"): "",
	} {
		p := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0755); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(root, "bin", "flutter")
	if proc.Windows { // runs the script with the sh of Git Bash
		if err := os.WriteFile(bin+".bat", []byte("@sh \"%~dpn0\" %*\r\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	bin = proc.Script(bin)
	orig := execFlutter
	t.Cleanup(func() { execFlutter = orig })
	execFlutter = func(path string, argv []string) int {
		if path != bin || strings.Join(argv[1:], " ") != strings.Join(want, " ") {
			t.Fatalf("handoff: %q %q", path, argv)
		}
		return 77
	}
}

func fakeTerminal(t *testing.T, term *termInfo) {
	t.Helper()
	orig := analyzeTerm
	t.Cleanup(func() { analyzeTerm = orig })
	analyzeTerm = func(io.Writer) *termInfo { return term }
}

var ansiCodes = regexp.MustCompile("\x1b\\[[0-9;]*m")

func TestAnalyzeTerminalColorsAndWraps(t *testing.T) {
	args := []string{"--no-pub", "--no-preamble"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	fakeTerminal(t, &termInfo{color: true, columns: 40})
	t.Chdir(writeDiagsFixture(t, map[string]string{"pubspec.yaml": "name: sample\nauthor: a\n"}))
	var stdout, stderr bytes.Buffer
	code := runAnalyze(args, &stdout, &stderr)
	const plain = "warning • The 'author' field is no longer used and can be removed. Try removing the field • pubspec.yaml:2:1 • deprecated_field"
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n\n"), "\n")
	if code != 1 || !strings.HasPrefix(stdout.String(), "\x1b[33mwarning\x1b[39m • The 'author'") ||
		!strings.HasSuffix(stdout.String(), "\n\n") || len(lines) < 3 ||
		strings.Join(strings.Fields(ansiCodes.ReplaceAllString(stdout.String(), "")), " ") != plain ||
		!regexp.MustCompile("^\x1b\\[31m1 issue found\\. \\(ran in [0-9.]+s\\)\x1b\\[39m\n$").MatchString(stderr.String()) {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	for i, l := range lines {
		if n := len([]rune(ansiCodes.ReplaceAllString(l, ""))); n > 40 || i > 0 && !strings.HasPrefix(l, "       ") {
			t.Errorf("line %d is not wrapped at 40 with a hanging indent of 7: %q", i, l)
		}
	}
}

func TestAnalyzeTerminalWithoutColor(t *testing.T) {
	args := []string{"--no-pub"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	fakeTerminal(t, &termInfo{columns: 100})
	t.Chdir(writeDiagsFixture(t, nil))
	var stdout, stderr bytes.Buffer
	code := runAnalyze(args, &stdout, &stderr)
	want := "Analyzing " + filepath.Base(mustGetwd(t)) + "..."
	if code != 0 || !strings.HasPrefix(stdout.String(), want+strings.Repeat(" ", 59-len(want)+5)+"\n") ||
		!strings.Contains(stdout.String(), "No issues found! (ran in ") || strings.Contains(stdout.String(), "\x1b") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func mustGetwd(t *testing.T) string {
	t.Helper()
	d, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestAnalyzeTerminalShowsSpinnerAndClearsIt(t *testing.T) {
	args := []string{"--no-pub"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	fakeTerminal(t, &termInfo{color: true, columns: 100})
	t.Chdir(writeDiagsFixture(t, nil))
	var stdout, stderr bytes.Buffer
	code := runAnalyze(args, &stdout, &stderr)
	name := "Analyzing " + filepath.Base(mustGetwd(t)) + "..."
	if code != 0 || !strings.HasPrefix(stdout.String(), name+strings.Repeat(" ", 59-len(name)+12)+"\\") ||
		!strings.Contains(stdout.String(), "\b \b\nNo issues found!") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzeTerminalHandOffFinishesProgressLine(t *testing.T) {
	args := []string{"--no-pub"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	fakeTerminal(t, &termInfo{columns: 100})
	t.Chdir(writeDiagsFixture(t, map[string]string{"main.dart": "void main() {}\n"}))
	orig := analyzeContext
	t.Cleanup(func() { analyzeContext = orig })
	analyzeContext = func(*diagsSession, diagsRoot) (map[string]*diagsFile, error) {
		return nil, errors.New("pipeline failed")
	}
	var stdout, stderr bytes.Buffer
	if code := runAnalyze(args, &stdout, &stderr); code != 77 || !strings.HasPrefix(stdout.String(), "Analyzing ") ||
		!strings.HasSuffix(stdout.String(), "     \n") || !strings.Contains(stderr.String(), "pipeline failed") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzePreambleUsesUTF16Width(t *testing.T) {
	args := []string{"--no-pub", "--no-congratulate"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	root := filepath.Join(t.TempDir(), "🚀")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	var stdout, stderr bytes.Buffer
	if code := runAnalyze(args, &stdout, &stderr); code != 0 || stderr.Len() != 0 ||
		stdout.String() != "Analyzing 🚀..."+strings.Repeat(" ", 49)+"\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzeRunsPubGetInlineAndForwardsExitCode(t *testing.T) {
	mockAnalyzeFlutter(t, []string{"analyze"})
	t.Chdir(t.TempDir())
	if err := os.WriteFile("pubspec.yaml", []byte("name: sample\n"), 0644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	// mockAnalyzeFlutter's bin/flutter prints "standalone pub ran\n" and exits 42.
	if code := runAnalyze(nil, &stdout, &stderr); code != 42 ||
		stdout.String() != "standalone pub ran\n" || stderr.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzeRunsPubGetInlineAndContinuesNatively(t *testing.T) {
	mockAnalyzeFlutter(t, []string{"analyze"})
	root := t.TempDir()
	t.Chdir(root)
	if err := os.WriteFile("pubspec.yaml", []byte("name: sample\n"), 0644); err != nil {
		t.Fatal(err)
	}
	origPub := runAnalyzePubGet
	t.Cleanup(func() { runAnalyzePubGet = origPub })
	var gotSuppress bool
	runAnalyzePubGet = func(flutter, dir string, suppressAnalytics bool, stdout, stderr io.Writer) error {
		gotSuppress = suppressAnalytics
		io.WriteString(stdout, "Resolving dependencies...\nGot dependencies!\n")
		return nil
	}
	var stdout, stderr bytes.Buffer
	if code := runAnalyze([]string{"--suppress-analytics", "--no-preamble"}, &stdout, &stderr); code != 0 ||
		!gotSuppress || stderr.Len() != 0 ||
		!strings.HasPrefix(stdout.String(), "Resolving dependencies...\nGot dependencies!\nNo issues found!") {
		t.Fatalf("exit %d, suppress=%v, stdout %q, stderr %q", code, gotSuppress, stdout.String(), stderr.String())
	}
}

func TestAnalyzeHandsOffFlutterManifestValidation(t *testing.T) {
	for _, tc := range []struct{ path, content string }{
		{"pubspec.yaml", "name: one\nname: two\n"},
		{"pubspec.yaml", "%IGNORED\n---\nname: sample\n"},
		{"pubspec.yaml", "name: 12\n"},
		{"pubspec.yaml", "flutter: {unexpected-key: true}\n"},
		{"pubspec.yaml", "flutter: {assets: [null]}\n"},
		{"pubspec.yaml", "flutter: {fonts: [{fonts: [{weight: 123}]}]}\n"},
		{"pubspec.yaml", "flutter: {plugin: {platforms: {ios: {pluginClass: false}}}}\n"},
		{"pubspec.yaml", "workspace: ['packages/[']\n"},
		{"example/pubspec.yaml", "flutter: 1\n"},
		{"../pubspec.yaml", "not a map\n"},
	} {
		t.Run(tc.content, func(t *testing.T) {
			args := []string{"--no-pub", "--no-current-package", "."}
			mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
			root := filepath.Join(t.TempDir(), "project")
			if err := os.MkdirAll(filepath.Join(root, "example"), 0755); err != nil {
				t.Fatal(err)
			}
			t.Chdir(root)
			if err := os.WriteFile(tc.path, []byte(tc.content), 0644); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			if code := runAnalyze(args, &stdout, &stderr); code != 77 || stdout.Len() != 0 ||
				!strings.Contains(stderr.String(), "Flutter manifest") {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestAnalyzeLiteralPubWorkspace(t *testing.T) {
	args := []string{"--no-pub"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	t.Chdir(writeDiagsFixture(t, map[string]string{
		".dart_tool/package_config.json":        `{"configVersion":2,"packages":[{"name":"sample","rootUri":"../","packageUri":"lib/","languageVersion":"3.13"},{"name":"member","rootUri":"../packages/member","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"pubspec.yaml":                          "name: sample\nworkspace: [packages/member]\n",
		"packages/member/pubspec.yaml":          "name: member\nresolution: workspace\n",
		"packages/member/analysis_options.yaml": "include: missing.yaml\n",
	}))
	var stdout, stderr bytes.Buffer
	if code := runAnalyze(args, &stdout, &stderr); code != 1 ||
		!strings.Contains(stdout.String(), " • packages/member/analysis_options.yaml:1:10 • include_file_not_found") ||
		!strings.HasPrefix(stderr.String(), "1 issue found.") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzeNativeApplePluginManifest(t *testing.T) {
	args := []string{"--no-pub"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	t.Chdir(writeDiagsFixture(t, map[string]string{
		"pubspec.yaml": "name: sheet\nflutter:\n  plugin:\n    platforms:\n      ios:\n        pluginClass: SheetPlugin\n",
	}))
	var stdout, stderr bytes.Buffer
	if code := runAnalyze(args, &stdout, &stderr); code != 0 || stderr.Len() != 0 ||
		!strings.Contains(stdout.String(), "No issues found!") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzeFailureDoesNotPrintPartialOutput(t *testing.T) {
	for _, kind := range []string{"discovery panic", "graph error", "missing result"} {
		t.Run(kind, func(t *testing.T) {
			args := []string{"--no-pub"}
			mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
			t.Chdir(t.TempDir())
			for name, content := range map[string]string{
				"analysis_options.yaml": "analyzer: {unknown-option: true}\n",
				"main.dart":             "void main() {}\n",
			} {
				if err := os.WriteFile(name, []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "discovery panic" {
				path := "dart/config/ide/flutter.json"
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, nil, 0644); err != nil {
					t.Fatal(err)
				}
			}
			orig := analyzeContext
			t.Cleanup(func() { analyzeContext = orig })
			analyzeContext = func(*diagsSession, diagsRoot) (map[string]*diagsFile, error) {
				if kind == "graph error" {
					return nil, errors.New("pipeline failed\nsecond line")
				}
				return nil, nil
			}
			var stdout, stderr bytes.Buffer
			if code := runAnalyze(args, &stdout, &stderr); code != 77 || stdout.Len() != 0 ||
				!strings.HasPrefix(stderr.String(), "dartgo analyze: handing off to flutter analyze: ") ||
				strings.Count(stderr.String(), "\n") != 1 {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestAnalyzeRelativePathFromSymlinkedCWD(t *testing.T) {
	args := []string{"--no-current-package", "../outside folder/main file.dart", "--no-preamble"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	root := writeDiagsFixture(t, map[string]string{
		"real/project/.keep":                 "",
		"real/outside folder/main file.dart": "void main() {}\n",
	})
	alias := filepath.Join(root, "logical")
	if err := os.Symlink(filepath.Join(root, "real/project"), alias); err != nil {
		t.Fatal(err)
	}
	t.Chdir(alias)
	t.Setenv("PWD", alias)
	orig := analyzeContext
	t.Cleanup(func() { analyzeContext = orig })
	analyzeContext = func(_ *diagsSession, dr diagsRoot) (map[string]*diagsFile, error) {
		paths := dr.analyzed
		files := map[string]*diagsFile{}
		for _, path := range paths {
			files[path] = &diagsFile{diagnostics: []*diagnostic.Diagnostic{{Code: diagnostic.DeadCode, Message: "Dead code."}}}
		}
		return files, nil
	}
	var stdout, stderr bytes.Buffer
	want := "warning • Dead code • ../outside folder/main file.dart:1:1 • dead_code\n\n"
	if code := runAnalyze(args, &stdout, &stderr); code != 1 || stdout.String() != want ||
		!strings.HasPrefix(stderr.String(), "1 issue found.") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzeHandsOffAnExplicitlyExcludedFile(t *testing.T) {
	args := []string{"--no-pub", "excluded/main.dart"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	t.Chdir(writeDiagsFixture(t, map[string]string{
		"pubspec.yaml":          "name: project\n",
		"analysis_options.yaml": "analyzer: {exclude: [excluded/**]}\n",
		"excluded/main.dart":    "void main() => missing();\n",
	}))
	var stdout, stderr bytes.Buffer
	if code := runAnalyze(args, &stdout, &stderr); code != 77 || stdout.Len() != 0 ||
		!strings.Contains(stderr.String(), "explicit file") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzeSortsAbsolutePathsBeforeRelativizing(t *testing.T) {
	args := []string{"--no-pub", "--no-preamble", ".."}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	root := writeDiagsFixture(t, map[string]string{
		"a/analysis_options.yaml":   "formatter: {page_width: 0}\n",
		"cwd/analysis_options.yaml": "formatter: {page_width: 0}\n",
		"z/analysis_options.yaml":   "formatter: {page_width: 0}\n",
	})
	t.Chdir(filepath.Join(root, "cwd"))
	var stdout, stderr bytes.Buffer
	code := runAnalyze(args, &stdout, &stderr)
	got := stdout.String()
	a := strings.Index(got, " • ../a/analysis_options.yaml:")
	cwd := strings.Index(got, " • analysis_options.yaml:")
	z := strings.Index(got, " • ../z/analysis_options.yaml:")
	if code != 1 || a < 0 || !(a < cwd && cwd < z) {
		t.Fatalf("exit %d, want absolute path order:\n%s\n%s", code, got, stderr.String())
	}
}

func TestAnalyzeUsesExplicitOptionsFileContext(t *testing.T) {
	args := []string{"--no-pub", "nested/analysis_options.yaml"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	t.Chdir(writeDiagsFixture(t, map[string]string{
		"pubspec.yaml":                 "name: sample\n",
		"nested/analysis_options.yaml": "include: missing.yaml\n",
	}))
	var stdout, stderr bytes.Buffer
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	cwd, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		t.Fatal(err)
	}
	want := "when analyzing '" + filepath.Join(cwd, "nested") + "' • nested/analysis_options.yaml:1:10"
	if code := runAnalyze(args, &stdout, &stderr); code != 1 || !strings.Contains(stdout.String(), want) ||
		!strings.HasPrefix(stderr.String(), "1 issue found.") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzeYAMLOnlyOutputAndFatalFlags(t *testing.T) {
	for _, tc := range []struct {
		name, manifest, options string
		args                    []string
		code                    int
		stdout                  string
		stderr                  string
	}{
		{"empty", "", "", nil, 0, "No issues found! (ran in Xs)\n", ""},
		{"quiet", "", "", []string{"--no-congratulate"}, 0, "", ""},
		{"warning", "name: sample\nauthor: a\n", "", nil, 1, "warning", "1 issue found. (ran in Xs)\n"},
		{"nonfatal warning", "name: sample\nauthor: a\n", "", []string{"--no-fatal-warnings"}, 0, "warning", "1 issue found. (ran in Xs)\n"},
		{"info", "name: sample\nauthor: a\n", "info", []string{"--no-fatal-warnings"}, 1, "   info", "1 issue found. (ran in Xs)\n"},
		{"nonfatal info", "name: sample\nauthor: a\n", "info", []string{"--no-fatal-infos"}, 0, "   info", "1 issue found. (ran in Xs)\n"},
		{"error", "name: sample\nauthor: a\n", "error", []string{"--no-fatal-infos", "--no-fatal-warnings"}, 1, "  error", "1 issue found. (ran in Xs)\n"},
		{"ignored", "name: sample\nauthor: a\n", "ignore", []string{"--no-congratulate"}, 0, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"--no-pub", "--no-preamble"}, tc.args...)
			mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
			files := map[string]string{}
			if tc.manifest != "" {
				files["pubspec.yaml"] = tc.manifest
			}
			if tc.options != "" {
				files["analysis_options.yaml"] = "analyzer: {errors: {deprecated_field: " + tc.options + "}}\n"
			}
			t.Chdir(writeDiagsFixture(t, files))
			var stdout, stderr bytes.Buffer
			code := runAnalyze(args, &stdout, &stderr)
			normalize := regexp.MustCompile(`ran in [0-9.]+s`)
			want := tc.stdout
			if tc.stderr != "" {
				want += " • The 'author' field is no longer used and can be removed. Try removing the field • pubspec.yaml:2:1 • deprecated_field\n\n"
			}
			if code != tc.code || normalize.ReplaceAllString(stdout.String(), "ran in Xs") != want ||
				normalize.ReplaceAllString(stderr.String(), "ran in Xs") != tc.stderr {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestParseAnalyze(t *testing.T) {
	c, reason := parseAnalyze([]string{
		"--no-pub", "--no-fatal-infos", "--fatal-warnings", "--no-preamble",
		"--suppress-analytics", "--no-plugins", "--write=out.txt", "lib", "test",
	})
	if reason != "" || c.pub || c.fatalInfos || !c.fatalWarnings || c.preamble || !c.congratulate ||
		!c.suppressAnalytics || c.plugins || !c.hasWrite || c.writePath != "out.txt" ||
		len(c.paths) != 2 || c.paths[0] != "lib" || c.paths[1] != "test" {
		t.Fatalf("got %+v %q", c, reason)
	}
	if c, reason := parseAnalyze([]string{"--write", "file.txt", "--no-current-package"}); reason != "" ||
		!c.hasWrite || c.writePath != "file.txt" || c.currentPackage {
		t.Fatalf("got %+v %q", c, reason)
	}
	if c, _ := parseAnalyze([]string{"--", "--watch"}); len(c.paths) != 1 || c.paths[0] != "--watch" {
		t.Fatalf("a path after -- is not an option: %+v", c)
	}
	for _, args := range [][]string{{"--watch"}, {"--write"}, {"--machine"}, {"-v"}, {"--no-watch"}, {"--pub=false"},
		{"--no-preamble=true"}, {"--no-pream"}, {"--no-suppress-analytics"}, {"-h"}, {"--help"}} {
		if _, reason := parseAnalyze(args); reason == "" {
			t.Errorf("%v must hand off", args)
		}
	}
}

func TestUnsupportedOptions(t *testing.T) {
	// flutter analyze does not print legacy plugin diagnostics (checked with a
	// custom_lint ERROR rule on Flutter 3.47.8), so they need no hand-off.
	for _, o := range []*project.Options{nil, {}, {Lint: true}, {Lint: true, LintRules: []string{"avoid_empty_else"}}, {LegacyPlugins: []string{"custom_lint"}}} {
		if r := unsupportedOptions(o); r != "" {
			t.Errorf("%+v: %s", o, r)
		}
	}
	for want, o := range map[string]*project.Options{
		"lint rule analyzer_public_api is not ported": {Lint: true, LintRules: []string{"avoid_empty_else", "always_specify_types", "avoid_as", "analyzer_public_api"}},
		"plugins":    {Plugins: []project.PluginConfig{{}}},
		"experiment": {ExperimentFlags: []string{"macros"}},
		"Chrome OS":  {ChromeOSManifestChecks: true},
	} {
		if r := unsupportedOptions(o); !strings.Contains(r, want) {
			t.Errorf("%s: got %q", want, r)
		}
	}
	// --no-plugins bypasses analyzer plugin handoff.
	if r := unsupportedOptionsWithPlugins(&project.Options{Plugins: []project.PluginConfig{{}}}, false); r != "" {
		t.Errorf("expected empty reason with usePlugins=false, got %q", r)
	}
}

func TestAnalyzeFixDataNative(t *testing.T) {
	args := []string{"--no-pub", "--no-preamble"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))

	t.Run("valid fix_data runs natively with 0 issues", func(t *testing.T) {
		t.Chdir(writeDiagsFixture(t, map[string]string{
			"pubspec.yaml":             "name: sample\n",
			"lib/fix_data.yaml":        "version: 1\ntransforms: []\n",
			"lib/fix_data/nested.yaml": "version: 1\ntransforms: []\n",
		}))
		var stdout, stderr bytes.Buffer
		if code := runAnalyze(args, &stdout, &stderr); code != 0 || stderr.Len() != 0 ||
			!strings.Contains(stdout.String(), "No issues found!") {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
	})

	t.Run("invalid fix_data reports diagnostics and bypasses exclude", func(t *testing.T) {
		t.Chdir(writeDiagsFixture(t, map[string]string{
			"pubspec.yaml":          "name: sample\n",
			"analysis_options.yaml": "analyzer:\n  exclude: [lib/fix_data.yaml, lib/fix_data/**]\n",
			"lib/fix_data.yaml":     "version: 2\ntransforms: []\n",
			"lib/fix_data/sub.yaml": "version: 1\ntransforms: []\nextra: true\n",
		}))
		var stdout, stderr bytes.Buffer
		if code := runAnalyze(args, &stdout, &stderr); code != 1 ||
			!strings.Contains(stdout.String(), "  error • Only version '1' is supported at this time • lib/fix_data.yaml:1:10 • unsupported_version") ||
			!strings.Contains(stdout.String(), "  error • The key 'extra' isn't supported • lib/fix_data/sub.yaml:3:1 • unsupported_key") ||
			!strings.HasPrefix(stderr.String(), "2 issues found.") {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
	})

	t.Run("single file target does not analyze unrelated fix_data", func(t *testing.T) {
		singleArgs := []string{"--no-pub", "--no-preamble", "lib/fix_data.yaml"}
		mockAnalyzeFlutter(t, append([]string{"analyze"}, singleArgs...))
		// Without analysis_options.yaml or package_config.json, ContextLocator roots at lib/.
		t.Chdir(writeDiagsFixture(t, map[string]string{
			"pubspec.yaml":      "name: sample\n",
			"lib/fix_data.yaml": "version: 2\ntransforms: []\n",
		}))
		var stdout, stderr bytes.Buffer
		if code := runAnalyze(singleArgs, &stdout, &stderr); code != 0 || stderr.Len() != 0 ||
			!strings.Contains(stdout.String(), "No issues found!") {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
		// With analysis_options.yaml, targeting lib/fix_data.yaml directly analyzes it.
		if err := os.WriteFile("analysis_options.yaml", nil, 0644); err != nil {
			t.Fatal(err)
		}
		stdout.Reset()
		stderr.Reset()
		if code := runAnalyze(singleArgs, &stdout, &stderr); code != 1 ||
			!strings.Contains(stdout.String(), "lib/fix_data.yaml:1:10 • unsupported_version") {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
	})
}

func TestAnalyzeFixDataReportedForFileTargets(t *testing.T) {
	for _, target := range []string{"lib/main.dart", "lib/fix_data.yaml"} {
		args := []string{"--no-pub", "--no-preamble", target}
		mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
		t.Chdir(writeDiagsFixture(t, map[string]string{
			"pubspec.yaml":          "name: sample\n",
			"analysis_options.yaml": "",
			"lib/main.dart":         "void main() {}\n",
			"lib/fix_data.yaml":     "version: 2\ntransforms: []\n",
			"lib/fix_data/sub.yaml": "version: 1\ntransforms: []\nextra: true\n",
		}))
		orig := analyzeContext
		t.Cleanup(func() { analyzeContext = orig })
		analyzeContext = func(_ *diagsSession, dr diagsRoot) (map[string]*diagsFile, error) {
			files := map[string]*diagsFile{}
			for _, path := range dr.analyzed {
				files[path] = &diagsFile{}
			}
			return files, nil
		}
		var stdout, stderr bytes.Buffer
		if code := runAnalyze(args, &stdout, &stderr); code != 1 ||
			!strings.Contains(stdout.String(), "lib/fix_data.yaml:1:10 • unsupported_version") ||
			!strings.Contains(stdout.String(), "lib/fix_data/sub.yaml:3:1 • unsupported_key") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", target, code, stdout.String(), stderr.String())
		}
	}
}

func TestCollectFixDataFilesScansSiblingSymlinks(t *testing.T) {
	root := writeDiagsFixture(t, map[string]string{
		"pubspec.yaml":           "name: sample\n",
		"shared/bad.yaml":        "version: 2\n",
		"lib/fix_data/keep.yaml": "version: 1\n",
	})
	for _, name := range []string{"a", "b"} {
		if err := os.Symlink(filepath.Join(root, "shared"), filepath.Join(root, "lib", "fix_data", name)); err != nil {
			t.Fatal(err)
		}
	}
	got := collectFixDataFiles(root)
	if len(got) != 3 {
		t.Fatalf("got %v, want keep.yaml plus bad.yaml via both symlinks", got)
	}
}

func TestAnalyzeNoCurrentPackageNothingToAnalyze(t *testing.T) {
	args := []string{"--no-pub", "--no-current-package"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	t.Chdir(writeDiagsFixture(t, map[string]string{"pubspec.yaml": "name: sample\n"}))
	var stdout, stderr bytes.Buffer
	if code := runAnalyze(args, &stdout, &stderr); code != 0 || stdout.Len() != 0 ||
		stderr.String() != "Nothing to analyze.\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzeMultiPathDeduplicatesAndFormatsPreamble(t *testing.T) {
	root := writeDiagsFixture(t, map[string]string{
		"pubspec.yaml":            "name: sample\n",
		"a/analysis_options.yaml": "formatter: {page_width: 0}\n",
		"b/analysis_options.yaml": "formatter: {page_width: 0}\n",
	})
	t.Chdir(root)

	t.Run("two distinct paths show 2 items", func(t *testing.T) {
		args := []string{"--no-pub", "a", "b"}
		mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
		var stdout, stderr bytes.Buffer
		code := runAnalyze(args, &stdout, &stderr)
		if code != 1 || !strings.HasPrefix(stdout.String(), "Analyzing 2 items...") ||
			!strings.Contains(stdout.String(), " • a/analysis_options.yaml:1:25 • ") ||
			!strings.Contains(stdout.String(), " • b/analysis_options.yaml:1:25 • ") ||
			!strings.HasPrefix(stderr.String(), "2 issues found.") {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
	})

	t.Run("duplicate path deduplicates to single item", func(t *testing.T) {
		args := []string{"--no-pub", "a", "a"}
		mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
		var stdout, stderr bytes.Buffer
		code := runAnalyze(args, &stdout, &stderr)
		if code != 1 || !strings.HasPrefix(stdout.String(), "Analyzing a...") ||
			!strings.HasPrefix(stderr.String(), "1 issue found.") {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
	})

	t.Run("overlapping paths deduplicate diagnostics", func(t *testing.T) {
		args := []string{"--no-pub", ".", "a"}
		mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
		var stdout, stderr bytes.Buffer
		code := runAnalyze(args, &stdout, &stderr)
		if code != 1 || !strings.HasPrefix(stdout.String(), "Analyzing 2 items...") ||
			strings.Count(stdout.String(), "a/analysis_options.yaml") != 1 ||
			!strings.HasPrefix(stderr.String(), "2 issues found.") {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
	})
}

func TestAnalyzeWriteFile(t *testing.T) {
	root := writeDiagsFixture(t, map[string]string{
		"pubspec.yaml": "name: sample\nauthor: a\n",
	})
	t.Chdir(root)
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(t.TempDir(), "results.txt")
	args := []string{"--no-pub", "--no-preamble", "--write=" + outPath}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	var stdout, stderr bytes.Buffer
	code := runAnalyze(args, &stdout, &stderr)
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "[warning] The 'author' field is no longer used and can be removed. Try removing the field (" + filepath.Join(realRoot, "pubspec.yaml") + ":2:1)"
	if code != 1 || string(data) != want {
		t.Fatalf("exit %d, written %q, want %q", code, string(data), want)
	}
}

func TestAnalyzeNoPluginsAndGlobWorkspace(t *testing.T) {
	args := []string{"--no-pub", "--no-plugins", "--no-preamble"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	t.Chdir(writeDiagsFixture(t, map[string]string{
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"sample","rootUri":"../","packageUri":"lib/","languageVersion":"3.13"},{"name":"member","rootUri":"../packages/member","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"pubspec.yaml":                   "name: sample\nworkspace: [packages/*]\n",
		"analysis_options.yaml":          "plugins:\n  my_plugin: ^1.0.0\n",
		"packages/member/pubspec.yaml":   "name: member\nresolution: workspace\n",
	}))
	var stdout, stderr bytes.Buffer
	if code := runAnalyze(args, &stdout, &stderr); code != 0 || stderr.Len() != 0 ||
		!strings.Contains(stdout.String(), "No issues found!") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestAnalyzeManifestChecksWithoutDartOrYAMLTargets(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := t.TempDir()
	options := "analyzer:\n  exclude: [analysis_options.yaml]\n  optional-checks: chrome-os-manifest-checks\n"
	for name, content := range map[string]string{
		"analysis_options.yaml": options,
		"AndroidManifest.xml":   "<manifest />",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	reason := analyzeSupport(locateDiags(root, "", sdk, nil, true))
	if !strings.Contains(reason, "Chrome OS manifest checks") {
		t.Fatalf("expected manifest handoff, got %q", reason)
	}
}

func TestAnalyzeNamesFirstEnabledUnportedLint(t *testing.T) {
	args := []string{"--no-pub"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	t.Chdir(writeDiagsFixture(t, map[string]string{
		"base.yaml": "linter:\n  rules:\n" +
			"    always_declare_return_types: true\n" +
			"    always_specify_types: true\n" +
			"    avoid_as: true\n" +
			"    analyzer_public_api: true\n" +
			"    erase_dart_type_extension_types: true\n",
		"analysis_options.yaml": "include: base.yaml\nlinter:\n  rules: {always_declare_return_types: false, annotate_overrides: true}\n",
		"main.dart":             "void main() {}",
	}))
	var stdout, stderr bytes.Buffer
	want := "dartgo analyze: handing off to flutter analyze: lint rule analyzer_public_api is not ported\n"
	if code := runAnalyze(args, &stdout, &stderr); code != 77 || stdout.Len() != 0 || stderr.String() != want {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestLintRestRulesDoNotTriggerHandoff(t *testing.T) {
	names := lintUnitRuleNames(t, "lint_rest")
	if len(names) != 14 {
		t.Fatalf("got %d rules, want 14", len(names))
	}
	if reason := unsupportedOptions(&project.Options{Lint: true, LintRules: names}); reason != "" {
		t.Fatal(reason)
	}
}

func TestAnalyzeMultiPathMergesSameContextRootPreservingPartOf(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeDiagsFixture(t, map[string]string{
		"pubspec.yaml":      "name: part_pkg\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"lib/foo.dart":      "library foo;\npart 'sub/part.dart';\nint x = 1;\n",
		"lib/sub/part.dart": "part of foo;\nint y = x;\n",
	})
	calls := 0
	var seenLists [][]string
	orig := analyzeContext
	t.Cleanup(func() { analyzeContext = orig })
	analyzeContext = func(s *diagsSession, dr diagsRoot) (map[string]*diagsFile, error) {
		calls++
		seenLists = append(seenLists, append([]string(nil), dr.analyzed...))
		return orig(s, dr)
	}
	items, err := collectAnalyze([]string{filepath.Join(root, "lib", "foo.dart"), root}, sdk, true)
	if err != nil {
		t.Fatalf("collectAnalyze failed: %v", err)
	}
	if calls != 1 {
		t.Fatalf("analyzeContext called %d times, want 1 (merged root); lists=%v", calls, seenLists)
	}
	if len(seenLists[0]) != 2 {
		t.Fatalf("merged analyzed list = %v, want both lib/foo.dart and lib/sub/part.dart", seenLists[0])
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 diagnostics (part of foo resolved), got %+v", items)
	}
}

func TestAnalyzeAcceptsSupportedSameSDKAndHandsOffUnsupported(t *testing.T) {
	args := []string{"--no-pub", "--no-preamble"}
	mockAnalyzeFlutter(t, append([]string{"analyze"}, args...))
	fakeTerminal(t, &termInfo{columns: 100})
	t.Chdir(writeDiagsFixture(t, nil))

	verPath := filepath.Join(os.Getenv("FLUTTER_ROOT"), "bin", "cache", "dart-sdk", "version")
	if err := os.WriteFile(verPath, []byte("3.14.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := runAnalyze(args, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("3.14.0 should run natively: code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	if err := os.WriteFile(verPath, []byte("3.10.9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	want := "dartgo analyze: handing off to flutter analyze: the Dart SDK is not " + formatcli.SupportedSDKs() + "\n"
	if code := runAnalyze(args, &stdout, &stderr); code != 77 || stdout.Len() != 0 || stderr.String() != want {
		t.Fatalf("3.10.9 handoff: code=%d stdout=%q stderr=%q, want %q", code, stdout.String(), stderr.String(), want)
	}
}
