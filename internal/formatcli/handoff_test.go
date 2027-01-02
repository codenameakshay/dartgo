package formatcli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/format"
	"github.com/codenameakshay/dartgo/internal/proc"
)

func TestMain(m *testing.M) {
	switch os.Getenv("DARTGO_TEST_REENTRY") {
	case "1":
		os.Exit(Run(nil, os.Stdin, os.Stdout, os.Stderr))
	case "reject":
		os.Exit(98)
	}
	dir, err := os.MkdirTemp("", "dartgo-sdk")
	if err != nil {
		panic(err)
	}
	dart := filepath.Join(dir, "bin", "dart")
	if err := os.MkdirAll(filepath.Dir(dart), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "version"), []byte(DartSDKVersion+"\n"), 0o644); err != nil {
		panic(err)
	}
	if err := writeScript(dart, "#!/bin/sh\n"+versionScript(DartSDKVersion)+"\nexit 99\n"); err != nil {
		panic(err)
	}
	os.Setenv("DARTGO_DART", dart)
	cacheDir, err := os.MkdirTemp("", "dartgo-fmt-cache")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CACHE_HOME", cacheDir)
	code := m.Run()
	os.RemoveAll(cacheDir)
	os.RemoveAll(dir)
	os.Exit(code)
}

// writeScript writes an executable shell script. On Windows, a .bat file beside it runs it with
// the sh of Git Bash.
func writeScript(path, script string) error {
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		return err
	}
	if !proc.Windows {
		return os.Chmod(path, 0o755)
	}
	if sh, err := exec.LookPath("sh"); err == nil {
		testShell = sh
	}
	return os.WriteFile(path+".bat", []byte("@\""+testShell+"\" \"%~dpn0\" %*\r\n"), 0o755)
}

// testShell keeps the path of sh for tests that change PATH.
var testShell string

func versionScript(version string) string {
	return `if [ "$1" = --version ]; then echo 'Dart SDK version: ` + version + ` (stable) on "macos_arm64"' >&2; exit 0; fi`
}

// sdkAt writes a stand-in dart that runs script into dir/bin of an SDK whose version
// file says version, and returns its path.
func sdkAt(t *testing.T, dir, version, script string) string {
	t.Helper()
	if version != "" {
		write(t, filepath.Join(dir, "version"), version+"\n")
		script = versionScript(version) + "\n" + script
	}
	dart := filepath.Join(dir, "bin", "dart")
	write(t, dart, "")
	if err := writeScript(dart, "#!/bin/sh\n"+script+"\n"); err != nil {
		t.Fatal(err)
	}
	return dart
}

func guardReason() string { return versionGuard(locateDart()) }

func TestVersionGuard(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "same"), DartSDKVersion, "exit 0"))
	if got := guardReason(); got != "" {
		t.Errorf("pinned SDK: %q", got)
	}
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "previous"), "3.10.9", "exit 0"))
	if got := guardReason(); !strings.Contains(got, "3.10.9") || !strings.Contains(got, SupportedSDKs()) {
		t.Errorf("previous SDK must hand off: %q", got)
	}
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "other"), "3.0.1", "exit 0"))
	if got := guardReason(); !strings.Contains(got, "3.0.1") || !strings.Contains(got, SupportedSDKs()) {
		t.Errorf("other SDK: %q", got)
	}
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "unknown"), "", "exit 0"))
	if got := guardReason(); !strings.Contains(got, "cannot read") {
		t.Errorf("unreadable version: %q", got)
	}
}

func TestVersionGuardUsesFlutterRootThenPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", "")
	t.Setenv("FLUTTER_ROOT", "")
	t.Setenv("PATH", filepath.Join(dir, "path", "bin"))
	if got := versionGuard(""); got != "" {
		t.Errorf("no dart at all must not hand off: %q", got)
	}
	sdkAt(t, filepath.Join(dir, "path"), "3.1.0", "exit 0")
	if got := guardReason(); !strings.Contains(got, "3.1.0") {
		t.Errorf("dart in PATH: %q", got)
	}
	flutter := filepath.Join(dir, "flutter")
	t.Setenv("FLUTTER_ROOT", flutter)
	sdk := filepath.Join(flutter, "bin", "cache", "dart-sdk")
	write(t, filepath.Join(sdk, "version"), DartSDKVersion+"\n")
	if got := guardReason(); !strings.Contains(got, "3.1.0") {
		t.Errorf("incomplete FLUTTER_ROOT must not hide PATH: %q", got)
	}
	sdkAt(t, sdk, "3.2.0", "exit 0")
	if got := guardReason(); !strings.Contains(got, "3.2.0") {
		t.Errorf("FLUTTER_ROOT must win over PATH: %q", got)
	}
	sdkAt(t, sdk, DartSDKVersion, "exit 0")
	if got := guardReason(); got != "" {
		t.Errorf("pinned FLUTTER_ROOT: %q", got)
	}
}

func TestVersionGuardFollowsFlutterWrapperLink(t *testing.T) {
	if proc.Windows {
		t.Skip("a link without an extension does not run on Windows")
	}
	dir := t.TempDir()
	flutter := filepath.Join(dir, "flutter")
	dart := sdkAt(t, flutter, "3.3.0", "exit 0")
	if err := os.MkdirAll(filepath.Join(dir, "link"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dart, filepath.Join(dir, "link", "dart")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARTGO_DART", filepath.Join(dir, "link", "dart"))
	if got := guardReason(); !strings.Contains(got, "3.3.0") {
		t.Errorf("wrapper link: %q", got)
	}
}

func TestHandoffUsesVersionOfWrappedDart(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "version"), DartSDKVersion+"\n")
	dart := sdkAt(t, dir, "", `
if [ "$1" = --version ]; then
  echo 'Dart SDK version: 3.0.1 (stable) on "macos_arm64"' >&2
  exit 0
fi
printf '<%s>\n' "$@"
cat
exit 65`)
	t.Setenv("DARTGO_DART", dart)
	input := filepath.Join(dir, "stdin.dart")
	write(t, input, "void  f() {}\n")
	stdin, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	var stdout, stderr bytes.Buffer
	rc := Run([]string{"--new-option", "two words", ""}, stdin, &stdout, &stderr)
	if rc != 65 || stdout.String() != "<format>\n<--new-option>\n<two words>\n<>\nvoid  f() {}\n" ||
		!strings.Contains(stderr.String(), "Dart SDK 3.0.1 is not 3.11.0 to") {
		t.Fatalf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
	}
}

func TestHandoffRejectsDartgoAlias(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dart := filepath.Join(t.TempDir(), "dart")
	if err := os.Symlink(exe, dart); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARTGO_DART", dart)
	t.Setenv("DARTGO_TEST_REENTRY", "reject")
	var stdout, stderr bytes.Buffer
	if rc := Run(nil, os.Stdin, &stdout, &stderr); rc != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "dart resolves to dartgo") {
		t.Fatalf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
	}
}

func TestHandoffRejectsWrapperReentry(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARTGO_TEST_BINARY", exe)
	t.Setenv("DARTGO_DART", sdkAt(t, t.TempDir(), "3.0.1", `
if [ "$DARTGO_TEST_REENTRY" = 1 ]; then exit 99; fi
export DARTGO_TEST_REENTRY=1
exec "$DARTGO_TEST_BINARY"`))
	var stdout, stderr bytes.Buffer
	if rc := Run(nil, os.Stdin, &stdout, &stderr); rc != 1 || stdout.Len() != 0 ||
		!strings.Contains(stderr.String(), "dart invoked dartgo format recursively") {
		t.Fatalf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
	}
}

const echoDart = `echo "args: $*"; cat`

func TestHandoffWholeRun(t *testing.T) {
	t.Setenv("DARTGO_DART", sdkAt(t, t.TempDir(), "3.0.1", echoDart))
	var stdout, stderr bytes.Buffer
	rc := Run([]string{"--bogus", "a.dart"}, os.Stdin, &stdout, &stderr)
	if rc != 0 || stdout.String() != "args: format --bogus a.dart\n" || !strings.HasPrefix(stderr.String(), "dartgo: handing off to dart format: Dart SDK 3.0.1 ") || strings.Count(stderr.String(), "\n") != 1 {
		t.Fatalf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
	}
}

func TestHandoffKeepsExitCode(t *testing.T) {
	t.Setenv("DARTGO_DART", sdkAt(t, t.TempDir(), "3.0.1", "exit 65"))
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{"x.dart"}, os.Stdin, &stdout, &stderr); rc != 65 {
		t.Fatalf("exit %d", rc)
	}
}

func TestHandoffKeepsTerminationStatus(t *testing.T) {
	if proc.Windows {
		t.Skip("Windows has no signals")
	}
	t.Setenv("DARTGO_DART", sdkAt(t, t.TempDir(), "3.0.1", "kill -TERM $$"))
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{"--version"}, os.Stdin, &stdout, &stderr); rc != 143 || stdout.Len() != 0 ||
		strings.Count(stderr.String(), "\n") != 1 {
		t.Fatalf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
	}
}

func TestVersionGuardDoesNotSkipRelativePathDart(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	sdkAt(t, dir, "3.0.1", "exit 99")
	t.Setenv("DARTGO_DART", "")
	t.Setenv("FLUTTER_ROOT", "")
	t.Setenv("PATH", "bin")
	t.Setenv("GODEBUG", "execerrdot=1")
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{"--version"}, os.Stdin, &stdout, &stderr); rc != 1 || stdout.Len() != 0 ||
		!strings.Contains(stderr.String(), "executable found relative to current directory") {
		t.Fatalf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
	}
}

func TestVersionGuardFindsTheUsersFVMDefault(t *testing.T) {
	testHome := t.TempDir()
	dart := sdkAt(t, filepath.Join(testHome, "fvm", "default"), "3.0.1", "exit 42")
	t.Setenv("HOME", testHome)
	t.Setenv("USERPROFILE", testHome)
	t.Setenv("DARTGO_DART", "")
	t.Setenv("FLUTTER_ROOT", "")
	t.Setenv("PATH", filepath.Join(testHome, "empty"))
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{"--version"}, os.Stdin, &stdout, &stderr); rc != 42 || stdout.Len() != 0 ||
		!strings.Contains(stderr.String(), "Dart SDK 3.0.1 is not 3.11.0 to") {
		t.Fatalf("want hand-off to %s: exit %d, stdout %q, stderr %q", dart, rc, &stdout, &stderr)
	}
}

func TestHandoffReplaysStdin(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", sdkAt(t, dir, DartSDKVersion, echoDart))
	input := filepath.Join(dir, "in.dart")
	for name, tc := range map[string]struct {
		args  []string
		src   string
		match string
	}{
		"invalid utf-8":   {nil, "// \xff\nvoid  f() {}\n", "stdin is not valid UTF-8"},
		"negative start":  {[]string{"--selection=-1:2"}, "void  f() {}\n", "selection is outside the text"},
		"start past end":  {[]string{"--selection=100:2"}, "void  f() {}\n", "selection is outside the text"},
		"length past end": {[]string{"--selection=3:100"}, "void  f() {}\n", "selection is outside the text"},
		"negative length": {[]string{"--selection=3:-1"}, "void  f() {}\n", "selection is outside the text"},
	} {
		t.Run(name, func(t *testing.T) {
			write(t, input, tc.src)
			stdin, err := os.Open(input)
			if err != nil {
				t.Fatal(err)
			}
			defer stdin.Close()
			var stdout, stderr bytes.Buffer
			rc := Run(tc.args, stdin, &stdout, &stderr)
			want := strings.TrimSuffix("args: format "+strings.Join(tc.args, " "), " ") + "\n" + tc.src
			if rc != 0 || stdout.String() != want || !strings.Contains(stderr.String(), tc.match) {
				t.Fatalf("exit %d, stdout %q, stderr %q; want stdout %q", rc, &stdout, &stderr, want)
			}
		})
	}
}

func TestHandoffForProfileAndConfigCrashes(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "sdk"), DartSDKVersion, echoDart))
	write(t, filepath.Join(dir, "a.dart"), "void  f() {}\n")
	for name, tc := range map[string]struct {
		args []string
		yaml string
	}{
		"profile":      {[]string{"--summary=profile", filepath.Join(dir, "a.dart")}, ""},
		"invalid yaml": {[]string{filepath.Join(dir, "a.dart")}, "formatter: [oops\n"},
	} {
		t.Run(name, func(t *testing.T) {
			os.Remove(filepath.Join(dir, "analysis_options.yaml"))
			if tc.yaml != "" {
				write(t, filepath.Join(dir, "analysis_options.yaml"), tc.yaml)
			}
			var stdout, stderr bytes.Buffer
			rc := Run(tc.args, os.Stdin, &stdout, &stderr)
			if rc != 0 || stdout.String() != "args: format "+strings.Join(tc.args, " ")+"\n" || !strings.HasPrefix(stderr.String(), "dartgo: handing off") {
				t.Fatalf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
			}
			if got, _ := os.ReadFile(filepath.Join(dir, "a.dart")); string(got) != "void  f() {}\n" {
				t.Fatalf("file touched before the hand-off: %q", got)
			}
		})
	}
}

func TestJSONOutput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.dart")
	write(t, path, "void  f( ){print(\"é😀\\\"\\t\");}\n")
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{"-o", "json", path}, os.Stdin, &stdout, &stderr); rc != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d: %s", rc, &stderr)
	}
	want := `{"path":` + jsonString(path) + `,"source":"void f() {\n  print(\"é😀\\\"\\t\");\n}\n","selection":{"offset":-1,"length":-1}}` + "\n"
	if stdout.String() != want {
		t.Fatalf("got %q\nwant %q", &stdout, want)
	}
	stdin, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	stdout.Reset()
	if rc := Run([]string{"-o", "json", "--selection=17:2"}, stdin, &stdout, &stderr); rc != 0 {
		t.Fatalf("stdin: exit %d: %s", rc, &stderr)
	}
	if !strings.HasSuffix(stdout.String(), `,"selection":{"offset":19,"length":2}}`+"\n") || !strings.HasPrefix(stdout.String(), `{"path":"stdin",`) {
		t.Fatalf("stdin: got %q", &stdout)
	}
	stdout.Reset()
	stderr.Reset()
	if rc := Run([]string{"-o", "json", "--summary=line", path}, os.Stdin, &stdout, &stderr); rc != 64 || !strings.HasPrefix(stderr.String(), "Cannot print a summary with JSON output.\n\nUsage: ") {
		t.Fatalf("exit %d, stderr %q", rc, &stderr)
	}
}

func TestJSONStringEscapes(t *testing.T) {
	if got, want := jsonString("a\"b\\c\n\r\t\b\f\x01\x1f\u2028\x7f/<>&é"), `"a\"b\\c\n\r\t\b\f\u0001\u001f`+"\u2028\x7f"+`/<>&é"`; got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestSelectionFlagErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.dart")
	write(t, path, "void f() {}\n")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--selection=1:2", path}, "Can only use --selection when reading from stdin."},
		{[]string{"--selection=1"}, `--selection must be a colon-separated pair of integers, was "1".`},
		{[]string{"--selection=1:2:3"}, `--selection must be a colon-separated pair of integers, was "1:2:3".`},
		{[]string{"--selection=a:2"}, `--selection must be a colon-separated pair of integers, was "a:2".`},
	} {
		stdin, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		rc := Run(tc.args, stdin, &stdout, &stderr)
		stdin.Close()
		if rc != 64 || !strings.HasPrefix(stderr.String(), tc.want+"\n\nUsage: dart format") {
			t.Errorf("%q: exit %d, stderr %q", tc.args, rc, &stderr)
		}
	}
}

// withoutDartFormat sets DARTGO_DART to an SDK whose dart fails the test when it runs.
func withoutDartFormat(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	t.Setenv("DARTGO_DART", sdkAt(t, dir, DartSDKVersion, `echo "$*" >> `+log+"\nexit 99"))
	t.Cleanup(func() {
		if calls, err := os.ReadFile(log); err == nil {
			t.Errorf("dart ran:\n%s", calls)
		}
	})
}

func TestShortStylePackageStaysNative(t *testing.T) {
	withoutDartFormat(t)
	pkg := t.TempDir()
	write(t, filepath.Join(pkg, ".dart_tool", "package_config.json"),
		`{"configVersion":2,"packages":[{"name":"p","rootUri":"../","packageUri":"lib/","languageVersion":"3.6"}]}`)
	// The short style keeps the trailing comma of the last file, the tall style removes it.
	for name, src := range map[string]string{"a.dart": "void  a( ) {}\n", "b.dart": "var b = f(a, b,);\n"} {
		write(t, filepath.Join(pkg, "lib", name), src)
	}
	var stdout, stderr bytes.Buffer
	code := Run([]string{filepath.Join(pkg, "lib")}, nil, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 || !strings.Contains(stdout.String(), "Formatted 2 files (2 changed) in ") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
	for name, want := range map[string]string{"a.dart": "void a() {}\n", "b.dart": "var b = f(\n  a,\n  b,\n);\n"} {
		if got, _ := os.ReadFile(filepath.Join(pkg, "lib", name)); string(got) != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

// A crash of the short style formatter is left to dart, one of the tall style is not.
func TestShortStyleCrashRunsDart(t *testing.T) {
	original := formatSource
	t.Cleanup(func() { formatSource = original })
	formatSource = func(*format.SourceCode, format.Options) (*format.SourceCode, error) {
		return nil, &format.InternalError{Value: "crash"}
	}
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "sdk"), DartSDKVersion, "cat; echo"))
	short, tall := filepath.Join(dir, "short.dart"), filepath.Join(dir, "tall.dart")
	write(t, short, "// @dart=3.6")
	write(t, tall, "// @dart=3.7")
	// The first comment decides the style, even with a version that does not exist.
	first, future := filepath.Join(dir, "first.dart"), filepath.Join(dir, "future.dart")
	write(t, first, "// @dart=3.6\n// @dart=3.7")
	write(t, future, "// @dart=3.99\n// @dart=3.6")

	for _, tc := range []struct {
		path string
		code int
		want string
	}{
		{short, 0, "// @dart=3.6\n"},
		{tall, 65, "// @dart=3.7"},
		{first, 0, "// @dart=3.6\n// @dart=3.7\n"},
		{future, 65, "// @dart=3.99\n// @dart=3.6"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run([]string{tc.path}, nil, &stdout, &stderr); code != tc.code {
			t.Errorf("%s: exit %d, want %d, stderr %q", tc.path, code, tc.code, &stderr)
		}
		if got, _ := os.ReadFile(tc.path); string(got) != tc.want {
			t.Errorf("%s = %q, want %q", tc.path, got, tc.want)
		}
	}

	stdin, err := os.Open(short)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	var stdout, stderr bytes.Buffer
	if code := Run(nil, stdin, &stdout, &stderr); code != 0 || stdout.String() != "// @dart=3.6\n\n" ||
		!strings.Contains(stderr.String(), "handing off to dart format: the short style formatter failed") {
		t.Errorf("stdin: exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}

// Without the patterns feature, dart_style 3.1.14 loses the guard of this case. Such output
// must never reach the file. dart refuses it too, so it is not asked again.
func TestShortStyleRefusesToLoseCode(t *testing.T) {
	withoutDartFormat(t)
	const src = "f() {\n  switch (a) {\n    case [b,] when [b,]:\n      c;\n  }\n}\n"
	path := filepath.Join(t.TempDir(), "a.dart")
	write(t, path, src)
	for _, args := range [][]string{{path}, {"-o", "none", path}, {"-o", "show", path}} {
		var stdout, stderr bytes.Buffer
		code := Run(append([]string{"--language-version=2.17"}, args...), nil, &stdout, &stderr)
		if code != 65 || strings.Contains(stdout.String(), "case") || !strings.Contains(stderr.String(), "\nThe formatter produced unexpected output. Input was:\n") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, code, &stdout, &stderr)
		}
		if got, _ := os.ReadFile(path); string(got) != src {
			t.Fatalf("%q changed the file to %q", args, got)
		}
	}
}

func TestShortStyleStdinStaysNative(t *testing.T) {
	withoutDartFormat(t)
	input := filepath.Join(t.TempDir(), "in.dart")
	write(t, input, "// @dart=3.6\nvoid  f() {}\n")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "// @dart=3.6\nvoid f() {}\n"},
		{[]string{"-o", "json"}, `{"path":"stdin","source":"// @dart=3.6\nvoid f() {}\n","selection":{"offset":0,"length":0}}` + "\n"},
		{[]string{"-o", "json", "--selection=19:1"}, `{"path":"stdin","source":"// @dart=3.6\nvoid f() {}\n","selection":{"offset":18,"length":1}}` + "\n"},
	} {
		stdin, err := os.Open(input)
		if err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		if code := Run(tc.args, stdin, &stdout, &stderr); code != 0 || stderr.Len() != 0 || stdout.String() != tc.want {
			t.Errorf("%q: exit %d, stdout %q, stderr %q, want %q", tc.args, code, &stdout, &stderr, tc.want)
		}
		stdin.Close()
	}
}

func TestTallStyleOverrideInShortPackageStaysNative(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.dart")
	write(t, path, "// @dart=3.9\nvoid  f( ) {}\n")
	var out, err bytes.Buffer
	code := Run([]string{"--language-version=3.6", "--output=show", "--summary=none", path}, nil, &out, &err)
	if code != 0 || err.Len() != 0 || out.String() != "// @dart=3.9\nvoid f() {}\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &out, &err)
	}
}

func TestMixedTallAndShortOverrideStaysNative(t *testing.T) {
	withoutDartFormat(t)
	dir := t.TempDir()

	a, b, c := filepath.Join(dir, "a.dart"), filepath.Join(dir, "b.dart"), filepath.Join(dir, "c.dart")
	write(t, a, "void  a( ) {}\n")
	write(t, b, "// @dart=3.6\nvoid  b( ) {}\n")
	write(t, c, "void  c( ) {}\n")

	var stdout, stderr bytes.Buffer
	code := Run([]string{filepath.Join(dir, "missing"), a, b, c}, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
	if strings.Contains(stderr.String(), "handing off") {
		t.Fatalf("unexpected whole-run handoff: %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), `No file or directory found at "`) {
		t.Fatalf("missing path diagnostic lost: %q", stderr.String())
	}
	wantPrefix := "Formatted " + a + "\nFormatted " + b + "\nFormatted " + c + "\nFormatted 3 files (3 changed) in "
	if !strings.HasPrefix(stdout.String(), wantPrefix) {
		t.Fatalf("stdout %q, want prefix %q", &stdout, wantPrefix)
	}
	for path, want := range map[string]string{
		a: "void a() {}\n",
		b: "// @dart=3.6\nvoid b() {}\n",
		c: "void c() {}\n",
	} {
		if got, _ := os.ReadFile(path); string(got) != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
}

func TestMixedTallAndShortSubpackageStaysNative(t *testing.T) {
	withoutDartFormat(t)
	pkg := t.TempDir()
	write(t, filepath.Join(pkg, ".dart_tool", "package_config.json"),
		`{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.9"}]}`)
	write(t, filepath.Join(pkg, "example", ".dart_tool", "package_config.json"),
		`{"configVersion":2,"packages":[{"name":"example","rootUri":"../","packageUri":"lib/","languageVersion":"3.6"}]}`)
	write(t, filepath.Join(pkg, "lib", "a.dart"), "void  a( ) {}\n")
	write(t, filepath.Join(pkg, "lib", "b.dart"), "void  b( ) {}\n")
	write(t, filepath.Join(pkg, "example", "lib", "x.dart"), "void  x( ) {}\n")
	write(t, filepath.Join(pkg, "example", "lib", "y.dart"), "void  y( ) {}\n")
	write(t, filepath.Join(pkg, "example", "lib", "z.dart"), "void  z( ) {}\n")

	var stdout, stderr bytes.Buffer
	code := Run([]string{"--set-exit-if-changed", pkg}, nil, &stdout, &stderr)
	if code != 1 || stderr.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
	if !strings.Contains(stdout.String(), "Formatted 5 files (5 changed) in ") {
		t.Fatalf("unexpected summary: %q", stdout.String())
	}
	for rel, want := range map[string]string{
		"lib/a.dart":         "void a() {}\n",
		"lib/b.dart":         "void b() {}\n",
		"example/lib/x.dart": "void x() {}\n",
		"example/lib/y.dart": "void y() {}\n",
		"example/lib/z.dart": "void z() {}\n",
	} {
		if got, _ := os.ReadFile(filepath.Join(pkg, rel)); string(got) != want {
			t.Errorf("%s = %q, want %q", rel, got, want)
		}
	}
}

func TestMixedShortSyntaxErrorStaysNative(t *testing.T) {
	withoutDartFormat(t)
	work := t.TempDir()
	write(t, filepath.Join(work, "a.dart"), "// @dart=3.6\nvoid  a( ) {}\n")
	write(t, filepath.Join(work, "b.dart"), "void  b( ) {}\n")
	write(t, filepath.Join(work, "d.dart"), "// @dart=3.6\nSYNTAX_ERROR\n")

	var stdout, stderr bytes.Buffer
	code := Run([]string{work}, nil, &stdout, &stderr)
	if code != 65 || !strings.HasPrefix(stderr.String(), "Could not format because the source could not be parsed:") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
	wantPrefix := "Formatted " + filepath.Join(work, "a.dart") + "\nFormatted " + filepath.Join(work, "b.dart") + "\nFormatted 2 files (2 changed) in "
	if !strings.HasPrefix(stdout.String(), wantPrefix) {
		t.Fatalf("stdout %q, want prefix %q", &stdout, wantPrefix)
	}
}

func TestMixedDuplicateAliasShortFileWriteOrder(t *testing.T) {
	withoutDartFormat(t)
	dir := t.TempDir()

	shortFile := filepath.Join(dir, "s.dart")
	tallFile := filepath.Join(dir, "t.dart")
	write(t, shortFile, "// @dart=3.6\nvoid  s( ) {}\n")
	write(t, tallFile, "void  t( ) {}\n")

	var stdout, stderr bytes.Buffer
	code := Run([]string{"--show=all", shortFile, tallFile, shortFile}, nil, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
	wantPrefix := "Formatted " + shortFile + "\nFormatted " + tallFile + "\nUnchanged " + shortFile + "\nFormatted 3 files (2 changed) in "
	if !strings.HasPrefix(stdout.String(), wantPrefix) {
		t.Fatalf("stdout %q, want prefix %q", &stdout, wantPrefix)
	}
}

func realPinnedDart(t *testing.T) string {
	t.Helper()
	var candidates []string
	if sdk := os.Getenv("DARTGO_SDK"); sdk != "" {
		candidates = append(candidates, filepath.Join(sdk, "bin", "dart"))
	}
	if p, err := exec.LookPath("dart"); err == nil {
		candidates = append(candidates, p)
	}
	for _, p := range candidates {
		if versionGuard(p) == "" {
			return p
		}
	}
	t.Skipf("pinned Dart SDK %s not found", SupportedSDKs())
	return ""
}

var summaryTimeRe = regexp.MustCompile(`(Formatted .* in )[0-9]+\.[0-9]+( seconds\.)`)

func TestMixedTallAndShortRealDartParity(t *testing.T) {
	dart := realPinnedDart(t)
	t.Setenv("DARTGO_DART", dart)

	setupOverride := func(root string) {
		write(t, filepath.Join(root, "a_short.dart"), "// @dart=3.6\nvar x = f(a, b,);\n")
		write(t, filepath.Join(root, "b_tall.dart"), "var x = f(a, b,);\n")
		write(t, filepath.Join(root, "c_short_ok.dart"), "// @dart=3.6\nvoid ok() {}\n")
		write(t, filepath.Join(root, "d_tall_ok.dart"), "void ok() {}\n")
		write(t, filepath.Join(root, "e_short_other.dart"), "// @dart=2.19\nvoid  g( ){print( 1 );}\n")
	}
	setupSubpackage := func(root string) {
		write(t, filepath.Join(root, ".dart_tool", "package_config.json"),
			`{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.9"}]}`)
		write(t, filepath.Join(root, "analysis_options.yaml"), "formatter:\n  page_width: 60\n")
		write(t, filepath.Join(root, "lib", "tall.dart"), "var x = f(a, b,);\nvoid main() { print( 1 ); }\n")
		write(t, filepath.Join(root, "example", ".dart_tool", "package_config.json"),
			`{"configVersion":2,"packages":[{"name":"example","rootUri":"../","packageUri":"lib/","languageVersion":"3.6"}]}`)
		write(t, filepath.Join(root, "example", "analysis_options.yaml"), "formatter:\n  page_width: 40\n")
		write(t, filepath.Join(root, "example", "lib", "legacy1.dart"), "var x = f(a, b,);\n")
		write(t, filepath.Join(root, "example", "lib", "legacy2.dart"), "void  h( ){print( 2 );}\n")
		write(t, filepath.Join(root, "example", "lib", "tall_override.dart"), "// @dart=3.9\nvar x = f(a, b,);\n")
	}
	setupWithSyntaxError := func(root string) {
		setupOverride(root)
		write(t, filepath.Join(root, "f_short_bad.dart"), "// @dart=3.6\nvoid main( {\n")
	}

	cases := []struct {
		name  string
		setup func(string)
		args  []string
	}{
		{"override_write", setupOverride, []string{"."}},
		{"override_show_all", setupOverride, []string{"--show=all", "."}},
		{"override_output_show", setupOverride, []string{"-o", "show", "."}},
		{"override_output_json", setupOverride, []string{"-o", "json", "."}},
		{"override_output_none_exit", setupOverride, []string{"-o", "none", "--set-exit-if-changed", "."}},
		{"override_flags", setupOverride, []string{"-o", "show", "--page-width=40", "--trailing-commas=preserve", "--indent=2", "."}},
		{"subpackage_write", setupSubpackage, []string{"."}},
		{"subpackage_json", setupSubpackage, []string{"-o", "json", "."}},
		{"subpackage_show_all_exit", setupSubpackage, []string{"--show=all", "--set-exit-if-changed", "."}},
		{"subpackage_summary_none", setupSubpackage, []string{"--summary=none", "."}},
		{"syntax_error_write", setupWithSyntaxError, []string{"."}},
		{"syntax_error_json", setupWithSyntaxError, []string{"-o", "json", "."}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dartDir := t.TempDir()
			goDir := t.TempDir()
			tc.setup(dartDir)
			tc.setup(goDir)

			cmd := exec.Command(dart, append([]string{"format"}, tc.args...)...)
			cmd.Dir = dartDir
			var dartOut, dartErr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &dartOut, &dartErr
			err := cmd.Run()
			dartRC := 0
			if err != nil {
				if ee, ok := err.(*exec.ExitError); ok {
					dartRC = ee.ExitCode()
				} else {
					t.Fatal(err)
				}
			}

			origWD, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chdir(goDir); err != nil {
				t.Fatal(err)
			}
			var goOut, goErr bytes.Buffer
			goRC := Run(tc.args, os.Stdin, &goOut, &goErr)
			_ = os.Chdir(origWD)

			if strings.Contains(goErr.String(), "handing off") {
				t.Fatalf("unexpected whole-run handoff: %q", goErr.String())
			}
			norm := func(s string) string { return summaryTimeRe.ReplaceAllString(s, "${1}T${2}") }
			if goRC != dartRC {
				t.Errorf("exit code: dartgo=%d dart=%d\ndartgo stderr: %s\ndart stderr: %s", goRC, dartRC, &goErr, &dartErr)
			}
			if norm(goOut.String()) != norm(dartOut.String()) {
				t.Errorf("stdout differs:\n--- dartgo ---\n%s\n--- dart ---\n%s", norm(goOut.String()), norm(dartOut.String()))
			}
			if goErr.String() != dartErr.String() {
				t.Errorf("stderr differs:\n--- dartgo ---\n%s\n--- dart ---\n%s", &goErr, &dartErr)
			}
			// Compare every file on disk byte for byte.
			err = filepath.WalkDir(dartDir, func(p string, d os.DirEntry, werr error) error {
				if werr != nil || d.IsDir() {
					return werr
				}
				rel, _ := filepath.Rel(dartDir, p)
				want, err1 := os.ReadFile(p)
				got, err2 := os.ReadFile(filepath.Join(goDir, rel))
				if err1 != nil || err2 != nil || !bytes.Equal(got, want) {
					t.Errorf("file %s differs:\n--- dartgo (%v) ---\n%q\n--- dart (%v) ---\n%q", rel, err2, got, err1, want)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestShortStyleWithoutDart(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", "")
	t.Setenv("FLUTTER_ROOT", "")
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(dir, "a.dart")
	write(t, path, "// @dart=3.6\nvoid  a( ) {}\n")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{path}, nil, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d, stderr %q", code, &stderr)
	}
	if got, _ := os.ReadFile(path); string(got) != "// @dart=3.6\nvoid a() {}\n" {
		t.Errorf("got %q", got)
	}
}

func TestSupportsSDK(t *testing.T) {
	t.Cleanup(func() { UseSDK(DartSDKVersion) })
	for v, want := range map[string]string{
		"3.14.0": "3.1.14", "3.14.4": "3.1.14", "3.14.5": "3.1.14", "3.13.7": "3.1.13", "3.13.0": "3.1.10",
		"3.12.2": "3.1.6", "3.11.0": "3.1.4",
		"": "", "3.10.9": "", "3.14.4-dev": "", "3.15.0": "",
	} {
		if got := SupportsSDK(v); got != (want != "") {
			t.Errorf("SupportsSDK(%q) = %v", v, got)
		}
		UseSDK(DartSDKVersion)
		if got := UseSDK(v); got != (want != "") {
			t.Errorf("UseSDK(%q) = %v", v, got)
		}
		if want != "" && DartStyleVersion != want {
			t.Errorf("dart_style of %s = %s, want %s", v, DartStyleVersion, want)
		}
	}
	if got := supportedSDKsLabel([]string{"3.15.0"}); got != "3.15.0" {
		t.Errorf("supportedSDKsLabel(one) = %q", got)
	}
	if got := supportedSDKsLabel([]string{"3.14.2", "3.9.1", "3.14.10"}); got != "3.9.1 to 3.14.10" {
		t.Errorf("supportedSDKsLabel(range) = %q", got)
	}
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "older"), "3.12.2", "exit 0"))
	if got := guardReason(); got != "" {
		t.Errorf("supported older SDK 3.12.2 handed off: %q", got)
	}
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "unsupported"), "3.10.9", "exit 0"))
	if got := guardReason(); !strings.Contains(got, "3.10.9") || !strings.Contains(got, SupportedSDKs()) {
		t.Errorf("unsupported SDK 3.10.9 reason = %q, want 3.10.9 and %q", got, SupportedSDKs())
	}
}
