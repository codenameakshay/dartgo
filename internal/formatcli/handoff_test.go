package formatcli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	write(t, a, "// @dart=3.6\nvoid  f( ) {}\n")
	write(t, b, "// @dart=2.9\nvoid  g( ) {}\n")
	var out, err bytes.Buffer
	if code := Run([]string{filepath.Join(dir, "missing"), a, b}, nil, &out, &err); code != 0 ||
		out.String() != "delegated\n" || strings.Contains(err.String(), "No file or directory") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &out, &err)
	}
	if got, _ := os.ReadFile(a); string(got) != "// @dart=3.6\nvoid  f( ) {}\n" {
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

// mockShortDart builds a fake dart script that logs every `format` call to logPath
// and formats simple `void  name( ) {}` / `var x = f(a, b,);` fixtures in both
// batch (`--output=json -- <paths...>`) and stdin (`--output=show`) modes.
func mockShortDart(t *testing.T, dir, logPath string) string {
	t.Helper()
	script := `echo "$*" >> ` + logPath + `
mode=stdin
paths=""
in_paths=0
for arg in "$@"; do
  if [ "$in_paths" = 1 ]; then
    paths="$paths
$arg"
    continue
  fi
  case "$arg" in
    --output=json) mode=json ;;
    --) in_paths=1 ;;
  esac
done
format_text() {
  sed 's/void  \([a-zA-Z0-9_]*\)( ) {}/void \1() {}/g; s/var x = f(a, b,);/var x = f(\n  a,\n  b,\n);/g'
}
if [ "$mode" = json ]; then
  rc=0
  printf '%s\n' "$paths" | while IFS= read -r p; do
    [ -z "$p" ] && continue
    if grep -q 'SYNTAX_ERROR' "$p"; then
      rc=65
      echo "syntax" > "` + logPath + `.err"
      continue
    fi
    src=$(format_text < "$p" | awk '{gsub(/\\/,"\\\\"); gsub(/"/,"\\\""); printf "%s\\n", $0}')
    printf '{"path":"%s","source":"%s","selection":{"offset":-1,"length":-1}}\n' "$p" "$src"
  done
  if [ -f "` + logPath + `.err" ]; then
    rm -f "` + logPath + `.err"
    exit 65
  fi
  exit 0
fi
input=$(cat)
if printf '%s' "$input" | grep -q 'SYNTAX_ERROR'; then
  printf 'Could not format because the source could not be parsed:\n\nline 2, column 1 of broken.dart: Expected something.\n' >&2
  exit 65
fi
printf '%s\n' "$input" | format_text
`
	return sdkAt(t, dir, DartSDKVersion, script)
}

func TestMixedTallAndShortOverrideFormatsTallNatively(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	t.Setenv("DARTGO_DART", mockShortDart(t, filepath.Join(dir, "sdk"), log))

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
	callsLog, _ := os.ReadFile(log)
	if calls := strings.Count(string(callsLog), "format"); calls != 1 {
		t.Fatalf("dart format ran %d times, want 1 (only for b.dart):\n%s", calls, callsLog)
	}
	if strings.Contains(string(callsLog), a) || strings.Contains(string(callsLog), c) {
		t.Fatalf("tall files were sent to dart format:\n%s", callsLog)
	}
}

func TestMixedTallAndShortSubpackageBatchesShortFiles(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	t.Setenv("DARTGO_DART", mockShortDart(t, filepath.Join(dir, "sdk"), log))

	pkg := filepath.Join(dir, "pkg")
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
	callsLog, _ := os.ReadFile(log)
	if calls := strings.Count(string(callsLog), "format"); calls != 1 {
		t.Fatalf("dart format ran %d times, want 1 batched call:\n%s", calls, callsLog)
	}
	if !strings.Contains(string(callsLog), "--output=json") {
		t.Fatalf("expected batched --output=json call, got:\n%s", callsLog)
	}
	if strings.Contains(string(callsLog), "lib/a.dart") || strings.Contains(string(callsLog), "lib/b.dart") {
		t.Fatalf("tall files were sent to dart format:\n%s", callsLog)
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

func TestMixedShortFirstThenTallBatchesShortFiles(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	t.Setenv("DARTGO_DART", mockShortDart(t, filepath.Join(dir, "sdk"), log))

	work := filepath.Join(dir, "work")
	write(t, filepath.Join(work, "a.dart"), "// @dart=3.6\nvoid  a( ) {}\n")
	write(t, filepath.Join(work, "b.dart"), "void  b( ) {}\n")
	write(t, filepath.Join(work, "c.dart"), "// @dart=3.6\nvoid  c( ) {}\n")
	write(t, filepath.Join(work, "d.dart"), "// @dart=3.6\nSYNTAX_ERROR\n")

	var stdout, stderr bytes.Buffer
	code := Run([]string{work}, nil, &stdout, &stderr)
	if code != 65 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
	if strings.Contains(stderr.String(), "handing off") {
		t.Fatalf("unexpected whole-run handoff: %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "Could not format because the source could not be parsed:") {
		t.Fatalf("missing syntax error in stderr: %q", stderr.String())
	}
	wantPrefix := "Formatted " + filepath.Join(work, "a.dart") + "\nFormatted " + filepath.Join(work, "b.dart") + "\nFormatted " + filepath.Join(work, "c.dart") + "\nFormatted 3 files (3 changed) in "
	if !strings.HasPrefix(stdout.String(), wantPrefix) {
		t.Fatalf("stdout %q, want prefix %q", &stdout, wantPrefix)
	}
	callsLog, _ := os.ReadFile(log)
	// 1 batched --output=json call for {a, c, d} + 1 fallback call for broken d.dart.
	if calls := strings.Count(string(callsLog), "format"); calls != 2 {
		t.Fatalf("dart format ran %d times, want 2 (1 batch + 1 broken fallback):\n%s", calls, callsLog)
	}
}

func TestMixedShortPackageWithTallOverrideStaysMixed(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	t.Setenv("DARTGO_DART", mockShortDart(t, filepath.Join(dir, "sdk"), log))

	pkg := filepath.Join(dir, "pkg")
	write(t, filepath.Join(pkg, ".dart_tool", "package_config.json"),
		`{"configVersion":2,"packages":[{"name":"p","rootUri":"../","packageUri":"lib/","languageVersion":"3.6"}]}`)
	write(t, filepath.Join(pkg, "lib", "a.dart"), "// @dart=3.9\nvoid  a( ) {}\n")
	write(t, filepath.Join(pkg, "lib", "b.dart"), "void  b( ) {}\n")
	write(t, filepath.Join(pkg, "lib", "c.dart"), "void  c( ) {}\n")

	var stdout, stderr bytes.Buffer
	code := Run([]string{filepath.Join(pkg, "lib")}, nil, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
	callsLog, _ := os.ReadFile(log)
	if calls := strings.Count(string(callsLog), "format"); calls != 1 {
		t.Fatalf("dart format ran %d times, want 1:\n%s", calls, callsLog)
	}
	if strings.Contains(string(callsLog), "a.dart") {
		t.Fatalf("tall override a.dart was sent to dart format:\n%s", callsLog)
	}
}

func TestMixedSubpackageAllOverridesShortHandsOffOnce(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "sdk"), DartSDKVersion, `echo "$*" >> `+log+"\nexit 0"))

	pkg := filepath.Join(dir, "pkg")
	write(t, filepath.Join(pkg, ".dart_tool", "package_config.json"),
		`{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.9"}]}`)
	write(t, filepath.Join(pkg, "example", ".dart_tool", "package_config.json"),
		`{"configVersion":2,"packages":[{"name":"example","rootUri":"../","packageUri":"lib/","languageVersion":"3.6"}]}`)
	write(t, filepath.Join(pkg, "lib", "a.dart"), "// @dart=3.6\nvoid  a( ) {}\n")
	write(t, filepath.Join(pkg, "example", "lib", "b.dart"), "void  b( ) {}\n")

	var stdout, stderr bytes.Buffer
	code := Run([]string{pkg}, nil, &stdout, &stderr)
	if code != 0 || !strings.Contains(stderr.String(), "handing off to dart format:") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
	callsLog, _ := os.ReadFile(log)
	if calls := strings.Count(string(callsLog), "format"); calls != 1 {
		t.Fatalf("dart format ran %d times, want 1:\n%s", calls, callsLog)
	}
	if got, _ := os.ReadFile(filepath.Join(pkg, "lib", "a.dart")); string(got) != "// @dart=3.6\nvoid  a( ) {}\n" {
		t.Fatalf("wrote before hand-off: %q", got)
	}
}

func TestMixedDuplicateAliasShortFileWriteOrder(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	t.Setenv("DARTGO_DART", mockShortDart(t, filepath.Join(dir, "sdk"), log))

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
	t.Skipf("pinned Dart SDK %s not found", SupportedSDKs)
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

func TestMixedShortStyleWithoutDartHandsOffBeforeWriting(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", "")
	t.Setenv("FLUTTER_ROOT", "")
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	a, b := filepath.Join(dir, "a.dart"), filepath.Join(dir, "b.dart")
	write(t, a, "void  a( ) {}\n")
	write(t, b, "// @dart=3.6\nvoid  b( ) {}\n")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{a, b}, nil, &stdout, &stderr); code == 0 || code == 65 {
		t.Fatalf("exit %d, want a hand-off failure; stderr %q", code, &stderr)
	}
	if !strings.Contains(stderr.String(), "handing off") || strings.Contains(stderr.String(), "bug") {
		t.Fatalf("stderr %q", &stderr)
	}
	for path, want := range map[string]string{a: "void  a( ) {}\n", b: "// @dart=3.6\nvoid  b( ) {}\n"} {
		if got, _ := os.ReadFile(path); string(got) != want {
			t.Errorf("%s was written: %q", path, got)
		}
	}
}

func TestSupportsSDK(t *testing.T) {
	for v, want := range map[string]bool{
		"3.14.0": true, "3.14.1": true, "3.14.2": true, "3.14.3": true, "3.14.4": true,
		"": false, "3.13.7": false, "3.14.5": false, "3.14.4-dev": false, "3.15.0": false,
	} {
		if got := SupportsSDK(v); got != want {
			t.Errorf("SupportsSDK(%q) = %v, want %v", v, got, want)
		}
	}
	if got := supportedSDKsLabel("3.15.0", nil); got != "3.15.0" {
		t.Errorf("supportedSDKsLabel(empty) = %q, want %q", got, "3.15.0")
	}
	if got := supportedSDKsLabel("3.14.4", []string{"3.14.0", "3.14.1"}); got != "3.14.0 to 3.14.4" {
		t.Errorf("supportedSDKsLabel(range) = %q, want %q", got, "3.14.0 to 3.14.4")
	}
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "older-same"), "3.14.0", "exit 0"))
	if got := guardReason(); got != "" {
		t.Errorf("supported older patch SDK 3.14.0 handed off: %q", got)
	}
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "newer-unsupported"), "3.14.5", "exit 0"))
	if got := guardReason(); !strings.Contains(got, "3.14.5") || !strings.Contains(got, SupportedSDKs) {
		t.Errorf("unsupported patch SDK 3.14.5 reason = %q, want 3.14.5 and %q", got, SupportedSDKs)
	}
}
