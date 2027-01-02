package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// On a machine with a Dart SDK and no Flutter, analyze prints what `dart analyze` prints.
func TestAnalyzeWithoutFlutter(t *testing.T) {
	sdk := dartSDK("")
	if !project.IsFile(filepath.Join(sdk, "bin", "dart")) {
		t.Skip("no Dart SDK")
	}
	dir := filepath.Join(writeDiagsFixture(t, map[string]string{
		"app/pubspec.yaml":          "name: app\nenvironment:\n  sdk: ^3.11.0\n",
		"app/analysis_options.yaml": "linter:\n  rules: [avoid_print]\n",
		"app/lib/a.dart":            "import 'dart:io';\nvoid f() { print(1); }\n",
	}), "app")
	t.Chdir(dir)
	t.Setenv("FLUTTER_ROOT", "")
	t.Setenv("DARTGO_DART", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", filepath.Join(sdk, "bin"))
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	var handedOff []string
	old := execFlutter
	execFlutter = func(path string, argv []string) int { handedOff = argv[1:]; return 7 }
	t.Cleanup(func() { execFlutter = old })

	run := func(args ...string) (int, string) {
		handedOff = nil
		var out, errOut bytes.Buffer
		code := runAnalyze(args, &out, &errOut)
		return code, out.String()
	}
	const want = `Analyzing app...

warning - lib/a.dart:1:8 - Unused import: 'dart:io'. Try removing the import directive. - unused_import
   info - lib/a.dart:2:12 - Don't invoke 'print' in production code. Try using a logging framework. - avoid_print

2 issues found.
`
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{nil, 2, want},
		{[]string{"--no-fatal-warnings"}, 0, want},
		{[]string{"--no-fatal-warnings", "--fatal-infos"}, 1, want},
		{[]string{"lib"}, 2, strings.NewReplacer("lib/", "", "Analyzing app", "Analyzing lib").Replace(want)},
	} {
		if code, out := run(c.args...); code != c.code || out != c.want || handedOff != nil {
			t.Errorf("%v: exit %d, hand-off %v, output\n%s", c.args, code, handedOff, out)
		}
	}
	// An error can have more lines, which only dart analyze prints.
	if err := os.WriteFile("lib/b.dart", []byte("int x = 'a';\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := run("lib"); code != 7 || out != "" || strings.Join(handedOff, " ") != "analyze lib" {
		t.Errorf("exit %d, hand-off %v, output %q", code, handedOff, out)
	}
}

func TestWrapDartText(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"aaa bbb ccc", "aaa bbb\nccc"},
		{"aaaaaaaaaa bbb", "aaaaaaaaaa\nbbb"},
		{"\x1b[1maaa bbb\x1b[0m ccc", "\x1b[1maaa bbb\x1b[0m\nccc"},
		{"short", "short"},
	} {
		if got := wrapDartText(c.in, 8); got != c.want {
			t.Errorf("%q: %q, want %q", c.in, got, c.want)
		}
	}
}
