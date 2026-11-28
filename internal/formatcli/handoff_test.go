package formatcli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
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
	if err := os.WriteFile(dart, []byte("#!/bin/sh\nexit 99\n"), 0o755); err != nil {
		panic(err)
	}
	os.Setenv("DARTGO_DART", dart)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// sdkAt writes a stand-in dart that runs script into dir/bin of an SDK whose version
// file says version, and returns its path.
func sdkAt(t *testing.T, dir, version, script string) string {
	t.Helper()
	if version != "" {
		write(t, filepath.Join(dir, "version"), version+"\n")
	}
	dart := filepath.Join(dir, "bin", "dart")
	write(t, dart, "#!/bin/sh\n"+script+"\n")
	if err := os.Chmod(dart, 0o755); err != nil {
		t.Fatal(err)
	}
	return dart
}

func TestVersionGuard(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "same"), DartSDKVersion, "exit 0"))
	if got := versionGuard(); got != "" {
		t.Errorf("pinned SDK: %q", got)
	}
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "other"), "3.0.1", "exit 0"))
	if got := versionGuard(); !strings.Contains(got, "3.0.1") || !strings.Contains(got, DartSDKVersion) {
		t.Errorf("other SDK: %q", got)
	}
	t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(dir, "unknown"), "", "exit 0"))
	if got := versionGuard(); !strings.Contains(got, "cannot read") {
		t.Errorf("unreadable version: %q", got)
	}
}

func TestVersionGuardUsesFlutterRootThenPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DARTGO_DART", "")
	t.Setenv("PATH", filepath.Join(dir, "path", "bin"))
	if got := versionGuard(); got != "" {
		t.Errorf("no dart at all must not hand off: %q", got)
	}
	sdkAt(t, filepath.Join(dir, "path"), "3.1.0", "exit 0")
	if got := versionGuard(); !strings.Contains(got, "3.1.0") {
		t.Errorf("dart in PATH: %q", got)
	}
	flutter := filepath.Join(dir, "flutter")
	write(t, filepath.Join(flutter, "bin", "cache", "dart-sdk", "version"), "3.2.0\n")
	t.Setenv("FLUTTER_ROOT", flutter)
	if got := versionGuard(); !strings.Contains(got, "3.2.0") {
		t.Errorf("FLUTTER_ROOT must win over PATH: %q", got)
	}
	write(t, filepath.Join(flutter, "bin", "cache", "dart-sdk", "version"), DartSDKVersion+"\n")
	if got := versionGuard(); got != "" {
		t.Errorf("pinned FLUTTER_ROOT: %q", got)
	}
}

func TestVersionGuardFollowsFlutterWrapperLink(t *testing.T) {
	dir := t.TempDir()
	flutter := filepath.Join(dir, "flutter")
	write(t, filepath.Join(flutter, "bin", "cache", "dart-sdk", "version"), "3.3.0\n")
	write(t, filepath.Join(flutter, "bin", "dart"), "#!/bin/sh\n")
	if err := os.MkdirAll(filepath.Join(dir, "link"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(flutter, "bin", "dart"), filepath.Join(dir, "link", "dart")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARTGO_DART", filepath.Join(dir, "link", "dart"))
	if got := versionGuard(); !strings.Contains(got, "3.3.0") {
		t.Errorf("wrapper link: %q", got)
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
