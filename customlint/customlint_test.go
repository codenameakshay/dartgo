package customlint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestIgnored(t *testing.T) {
	const rule = "my_rule"
	for _, tc := range []struct {
		name, source string // the hit is at HIT
		want         bool
	}{
		{"line above", "// ignore: my_rule\nHIT", true},
		{"one of several names", "// ignore: other, my_rule\n  HIT", true},
		{"all lints", "// ignore: type=lint\nHIT", true},
		{"after code on the line above", "f(); // ignore: my_rule\nHIT", true},
		{"after the hit", "\nHIT // ignore: my_rule", false},
		{"two lines above", "// ignore: my_rule\n\nHIT", false},
		{"another rule", "// ignore: my_rule_2\nHIT", false},
		{"first line", "HIT", false},
		{"after text outside ASCII", "'•••••••••• 😀😀😀';\n// ignore: my_rule\nHIT", true},
		{"windows line ends", "f();\r\n// ignore: my_rule\r\nHIT", true},
		{"cr line ends", "f();\r// ignore: my_rule\rHIT", true},
		{"cr line ends after hit", "\rHIT // ignore: my_rule", false},
	} {
		f := &File{source: tc.source, rule: rule, starts: []int{0}}
		units := utf16.Encode([]rune(tc.source))
		for i, u := range units {
			if u == '\n' || (u == '\r' && (i+1 == len(units) || units[i+1] != '\n')) {
				f.starts = append(f.starts, i+1)
			}
		}
		at := len(utf16.Encode([]rune(tc.source[:strings.Index(tc.source, "HIT")])))
		if got := f.ignored(at); got != tc.want {
			t.Errorf("%s: ignored = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestIgnoredInFile(t *testing.T) {
	if !IgnoredInFile("// ignore_for_file: a, my_rule\n", "my_rule") || !IgnoredInFile("// ignore_for_file: type=lint", "my_rule") {
		t.Error("an ignore_for_file comment was not found")
	}
	if IgnoredInFile("// ignore: my_rule\n// ignore_for_file: my_rule_2\n", "my_rule") {
		t.Error("found a comment for another rule, or for one line")
	}
}

func TestActive(t *testing.T) {
	root := t.TempDir()
	write := func(path, text string) {
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pubspec.yaml", "name: app\ndev_dependencies:\n  my_lint:\n    path: x\n")
	write(".dart_tool/package_config.json", "{}")
	write("packages/member/pubspec.yaml", "name: member\n") // of the workspace: uses its package_config
	write("packages/member/analysis_options.yaml", "")
	write("packages/alone/pubspec.yaml", "name: alone\n")
	write("packages/alone/.dart_tool/package_config.json", "{}")
	write("packages/indented/pubspec.yaml", "name: indented\ndev_dependencies:\n    my_lint: any\n")
	write("packages/indented/.dart_tool/package_config.json", "{}")
	write("packages/wrong_section/pubspec.yaml", "name: wrong\nflutter:\n  my_lint: true\n")
	write("packages/wrong_section/.dart_tool/package_config.json", "{}")
	write("packages/override/pubspec.yaml", "name: override\ndependency_overrides:\n  my_lint:\n    path: x\n")
	write("packages/override/.dart_tool/package_config.json", "{}")
	active := activeFor("my_lint")
	for file, want := range map[string]bool{
		"lib/a.dart":                     true,
		"packages/member/lib/a.dart":     true,
		"packages/alone/lib/a.dart":      false,
		"packages/indented/lib/a.dart":   true,
		"packages/wrong_section/a.dart":  false,
		"packages/override/lib/a.dart":   true,
	} {
		if got := active(filepath.Join(root, file), func(string) {}); got != want {
			t.Errorf("%s: active = %v, want %v", file, got, want)
		}
	}
	write("packages/alone/pubspec.yaml", "name: alone\ndev_dependencies:\n  my_lint: any\n")
	recorded := 0
	if !active(filepath.Join(root, "packages/alone/lib/a.dart"), func(string) { recorded++ }) {
		t.Error("active kept stale result after pubspec.yaml changed")
	}
	if recorded == 0 {
		t.Error("active did not record inputs on second call")
	}
	if activeFor("other_lint")(filepath.Join(root, "lib/a.dart"), func(string) {}) {
		t.Error("active without the dependency")
	}
}
