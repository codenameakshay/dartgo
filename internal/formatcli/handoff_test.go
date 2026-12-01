package formatcli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if err := os.WriteFile(dart, []byte("#!/bin/sh\n"+versionScript(DartSDKVersion)+"\nexit 99\n"), 0o755); err != nil {
		panic(err)
	}
	os.Setenv("DARTGO_DART", dart)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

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
	write(t, dart, "#!/bin/sh\n"+script+"\n")
	if err := os.Chmod(dart, 0o755); err != nil {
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
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "previous"), "3.13.7", "exit 0"))
	if got := guardReason(); !strings.Contains(got, "3.13.7") || !strings.Contains(got, DartSDKVersion) {
		t.Errorf("previous SDK must hand off: %q", got)
	}
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "other"), "3.0.1", "exit 0"))
	if got := guardReason(); !strings.Contains(got, "3.0.1") || !strings.Contains(got, DartSDKVersion) {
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
		!strings.Contains(stderr.String(), "Dart SDK 3.0.1 is not the pinned") {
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
	t.Setenv("DARTGO_DART", "")
	t.Setenv("FLUTTER_ROOT", "")
	t.Setenv("PATH", filepath.Join(testHome, "empty"))
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{"--version"}, os.Stdin, &stdout, &stderr); rc != 42 || stdout.Len() != 0 ||
		!strings.Contains(stderr.String(), "Dart SDK 3.0.1 is not the pinned") {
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
		"short json":      {[]string{"-o", "json"}, "// @dart=3.6\nvoid  f() {}\n", "short style"},
		"short selection": {[]string{"--selection=1:2"}, "// @dart=3.6\nvoid  f() {}\n", "short style"},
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
	want := `{"path":"` + path + `","source":"void f() {\n  print(\"é😀\\\"\\t\");\n}\n","selection":{"offset":-1,"length":-1}}` + "\n"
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

// A short-style package hands the whole run to one dart format, before anything is written,
// instead of starting dart format once per file.
func TestShortStylePackageHandsOffOnce(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "sdk"), DartSDKVersion, `echo "$*" >> `+log+"\nexit 0"))
	pkg := filepath.Join(dir, "pkg")
	write(t, filepath.Join(pkg, ".dart_tool", "package_config.json"),
		`{"configVersion":2,"packages":[{"name":"p","rootUri":"../","packageUri":"lib/","languageVersion":"3.6"}]}`)
	for _, f := range []string{"a.dart", "b.dart", "c.dart"} {
		write(t, filepath.Join(pkg, "lib", f), "void  main( ) {}\n")
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--output=none", filepath.Join(pkg, "lib")}, nil, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "short style") {
		t.Fatalf("no short-style hand-off: %q", stderr.String())
	}
	b, _ := os.ReadFile(log)
	if calls := strings.Count(string(b), "format"); calls != 1 {
		t.Fatalf("dart format ran %d times, want 1:\n%s", calls, b)
	}
	if src, _ := os.ReadFile(filepath.Join(pkg, "lib", "a.dart")); string(src) != "void  main( ) {}\n" {
		t.Fatal("a file was written before the hand-off")
	}
}

func TestShortStyleOverrideHandsOffBeforeAnyOutput(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "sdk"), DartSDKVersion, "echo delegated"))
	a, b := filepath.Join(dir, "a.dart"), filepath.Join(dir, "b.dart")
	write(t, a, "void  f( ) {}\n")
	write(t, b, "// @dart=3.6\nvoid  g( ) {}\n")
	var out, err bytes.Buffer
	if code := Run([]string{filepath.Join(dir, "missing"), a, b}, nil, &out, &err); code != 0 ||
		out.String() != "delegated\n" || strings.Contains(err.String(), "No file or directory") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &out, &err)
	}
	if got, _ := os.ReadFile(a); string(got) != "void  f( ) {}\n" {
		t.Fatalf("wrote before hand-off: %q", got)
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
