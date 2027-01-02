package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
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
	// Empty path must hand off so dart analyze reports "Directory or file doesn't exist:".
	if code, out := run(""); code != 7 || out != "" || len(handedOff) != 2 || handedOff[0] != "analyze" || handedOff[1] != "" {
		t.Errorf("empty path: exit %d, hand-off %q, output %q", code, handedOff, out)
	}
	// incompatible_lint is a warning with context lines in dart analyze, so it must hand off.
	if err := os.Remove("lib/b.dart"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("analysis_options.yaml", []byte("linter:\n  rules:\n    - prefer_final_locals\n    - unnecessary_final\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := run(); code != 7 || out != "" || strings.Join(handedOff, " ") != "analyze" {
		t.Errorf("incompatible_lint: exit %d, hand-off %v, output %q", code, handedOff, out)
	}
	// Restore analysis_options.yaml and check symlinked directory and cross-directory symlinked file targets.
	if err := os.WriteFile("analysis_options.yaml", []byte("linter:\n  rules: [avoid_print]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "lib"), filepath.Join(dir, "liblink")); err != nil {
		t.Fatal(err)
	}
	wantLinkDir := strings.NewReplacer("lib/", "", "Analyzing app", "Analyzing liblink").Replace(want)
	if code, out := run("liblink"); code != 2 || out != wantLinkDir || handedOff != nil {
		t.Errorf("liblink: exit %d, hand-off %v, output\n%s\nwant\n%s", code, handedOff, out, wantLinkDir)
	}
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "lib", "a.dart"), filepath.Join(dir, "sub", "link.dart")); err != nil {
		t.Fatal(err)
	}
	wantLinkFile := strings.NewReplacer("lib/a.dart", filepath.Join("..", "lib", "a.dart"), "Analyzing app", "Analyzing link.dart").Replace(want)
	if code, out := run(filepath.Join("sub", "link.dart")); code != 2 || out != wantLinkFile || handedOff != nil {
		t.Errorf("sub/link.dart: exit %d, hand-off %v, output\n%s\nwant\n%s", code, handedOff, out, wantLinkFile)
	}
}

func TestCompareDartItemsUsesProblemMessage(t *testing.T) {
	a := finalItem{
		file: "a.dart", line: 1, column: 1, severity: diagnostic.SeverityWarning,
		message: "Alpha\nZebra", diag: &diagnostic.Diagnostic{Message: "Alpha", Correction: "Zebra"},
	}
	b := finalItem{
		file: "a.dart", line: 1, column: 1, severity: diagnostic.SeverityWarning,
		message: "Alpha\nApple", diag: &diagnostic.Diagnostic{Message: "Alpha", Correction: "Apple"},
	}
	if got := compareDartItems(a, b); got != 0 {
		t.Errorf("compareDartItems compared correction messages: got %d, want 0", got)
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
