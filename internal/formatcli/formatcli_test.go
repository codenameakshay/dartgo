package formatcli

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/format"
)

func TestShortStyleHandoff(t *testing.T) {
	const source = "// @dart=3.6\nvoid  f() {}\n"
	const formatted = "// @dart=3.6\n  void f() {}\n"
	dir := t.TempDir()
	file, dart := filepath.Join(dir, "input.dart"), filepath.Join(dir, "dart")
	t.Setenv("DARTGO_DART", dart)
	for _, tc := range []struct {
		name, child, want string
		code              int
	}{
		{"missing", "", source, 65},
		{"syntax error", "printf 'partial output'; echo 'parse error' >&2; exit 65", source, 65},
		{"unexpected exit", "printf 'partial output'; exit 2", source, 65},
		{"empty success", "exit 0", source, 65},
		{"unrelated success", "printf 'unexpected output\\n'", source, 65},
		{"success", "printf '// @dart=3.6\\n  void f() {}\\n'", formatted, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write(t, file, source)
			if tc.child != "" {
				script := "#!/bin/sh\n" +
					`[ "$*" = "format --output=show --show=none --summary=none --language-version=3.9 --page-width=40 --indent=2 --trailing-commas=preserve --stdin-name=$INPUT --enable-experiment=records --enable-experiment=patterns" ] || exit 99` +
					"\n" + `[ "$(cat)" = "$(cat "$INPUT")" ] || exit 98` + "\n" + tc.child + "\n"
				if err := os.WriteFile(dart, []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("INPUT", file)
			var stdout, stderr bytes.Buffer
			got := Run([]string{"--language-version=3.9", "--page-width=40", "--indent=2", "--trailing-commas=preserve", "--enable-experiment=records,patterns", file}, os.Stdin, &stdout, &stderr)
			data, err := os.ReadFile(file)
			if got != tc.code || err != nil || string(data) != tc.want {
				t.Fatalf("exit %d, file %q (%v), stderr %q; want exit %d, file %q", got, data, err, stderr.String(), tc.code, tc.want)
			}
		})
	}
}

func TestParseYAML(t *testing.T) {
	src := `# comment
include: package:lints/recommended.yaml   # trailing
analyzer:
  exclude:
    - "build/**"
    - 'lib/gen/*.dart'
  errors: {a: ignore, b: "x # y"}
linter:
  rules:
  - one
  - two: false
formatter:
  page_width: 120
  trailing_commas: preserve
empty:
list: [1, 2.5, true, null, 'a''b']
`
	got, err := parseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"include": "package:lints/recommended.yaml",
		"analyzer": map[string]any{
			"exclude": []any{"build/**", "lib/gen/*.dart"},
			"errors":  map[string]any{"a": "ignore", "b": "x # y"},
		},
		"linter":    map[string]any{"rules": []any{"one", map[string]any{"two": false}}},
		"formatter": map[string]any{"page_width": 120, "trailing_commas": "preserve"},
		"empty":     nil,
		"list":      []any{1, 2.5, true, nil, "a'b"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func TestParseYAMLNested(t *testing.T) {
	got, err := parseYAML("a:\n  - x: 1\n    y: 2\n  - z\n  -\n    - q\nb: |\n  text\n  more\nc: after\n")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"a": []any{map[string]any{"x": 1, "y": 2}, "z", []any{"q"}},
		"b": "text\nmore\n",
		"c": "after",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func TestConfigYAMLEncodings(t *testing.T) {
	for name, src := range map[string]string{
		"bom":     "\ufeffformatter:\n  page_width: 30\n",
		"bare CR": "formatter:\r  page_width: 30\r",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir+"/analysis_options.yaml", src)
			c := newConfigCache(func(f string, a ...any) { t.Errorf(f, a...) })
			if o := c.findFormatterOptions(dir + "/input.dart"); o.pageWidth != 30 {
				t.Fatalf("width %d, want 30", o.pageWidth)
			}
		})
	}
}

func TestConfigYAMLAnchors(t *testing.T) {
	dir := t.TempDir()
	write(t, dir+"/options.yaml", "formatter:\n  trailing_commas: preserve\n")
	write(t, dir+"/analysis_options.yaml", "base: &base options.yaml\ninclude: [*base]\nsettings: &settings\n  page_width: 30\nformatter: *settings\n")
	c := newConfigCache(func(f string, a ...any) { t.Errorf(f, a...) })
	o := c.findFormatterOptions(dir + "/input.dart")
	if o.pageWidth != 30 || o.trailingCommas == nil || *o.trailingCommas != format.TrailingCommasPreserve {
		t.Fatalf("options %+v", o)
	}
}

func TestYAMLRejectsExcessiveAliasExpansion(t *testing.T) {
	var src strings.Builder
	src.WriteString("a0: &a0 [one, two]\n")
	for i := 1; i <= 18; i++ {
		fmt.Fprintf(&src, "a%d: &a%d [*a%d, *a%d]\n", i, i, i-1, i-1)
	}
	if _, err := parseYAML(src.String()); err == nil || !strings.Contains(err.Error(), "alias expansion") {
		t.Fatalf("expected bounded alias expansion, got %v", err)
	}
}

func TestParseYAMLNonMapAndErrors(t *testing.T) {
	if v, err := parseYAML("# nothing\n"); v != nil || err != nil {
		t.Fatal(v, err)
	}
	if v, _ := parseYAML("just text"); v != "just text" {
		t.Fatal(v)
	}
	if _, err := parseYAML("a:\n    b: 1\n  c: 2\n"); err == nil {
		t.Fatal("expected indentation error")
	}
}

func TestMerge(t *testing.T) {
	d := map[string]any{"f": map[string]any{"page_width": 100, "trailing_commas": "preserve"}, "l": []any{"a", "b"}, "r": []any{"x"}}
	o := map[string]any{"f": map[string]any{"page_width": 120, "trailing_commas": nil}, "l": []any{"b", "c"}, "r": map[string]any{"y": true}}
	got := merge(d, o).(map[string]any)
	want := map[string]any{"f": map[string]any{"page_width": 120, "trailing_commas": "preserve"}, "l": []any{"a", "b", "c"}, "r": map[string]any{"x": true, "y": true}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestConfigResolution(t *testing.T) {
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, dir+"/pkg/.dart_tool/package_config.json", `{"configVersion":2,"packages":[
	  {"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.9"},
	  {"name":"shared","rootUri":"../../shared","packageUri":"lib/","languageVersion":"3.2"}]}`)
	write(t, dir+"/pkg/analysis_options.yaml", "include: package:shared/base.yaml\nformatter:\n  page_width: 90\n")
	write(t, dir+"/shared/lib/base.yaml", "include: ../inner.yaml\nformatter:\n  page_width: 70\n  trailing_commas: preserve\n")
	write(t, dir+"/shared/inner.yaml", "formatter:\n  page_width: 60\n")
	write(t, dir+"/pkg/lib/a.dart", "")
	var warnings []string
	c := newConfigCache(func(f string, a ...any) { warnings = append(warnings, f) })
	file := dir + "/pkg/lib/a.dart"
	if v := c.findLanguageVersion(file, file); v == nil || *v != (format.Version{Major: 3, Minor: 9}) {
		t.Fatalf("version %v", v)
	}
	o := c.findFormatterOptions(file)
	if o.pageWidth != 90 || o.trailingCommas == nil || *o.trailingCommas != format.TrailingCommasPreserve {
		t.Fatalf("options %+v", o)
	}
	if len(warnings) != 0 {
		t.Fatal(warnings)
	}
	// A file outside any package has no version and no options.
	other := dir + "/none/x.dart"
	write(t, other, "")
	if v := c.findLanguageVersion(other, other); v != nil {
		t.Fatalf("version %v", v)
	}
	if o := c.findFormatterOptions(other); o.pageWidth != 0 || o.trailingCommas != nil {
		t.Fatalf("options %+v", o)
	}
}

func TestConfigUnresolvedPackageInclude(t *testing.T) {
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, dir+"/analysis_options.yaml", "include: package:nope/x.yaml\nformatter:\n  page_width: 90\n")
	write(t, dir+"/a.dart", "")
	var warnings []string
	c := newConfigCache(func(f string, a ...any) { warnings = append(warnings, f) })
	if o := c.findFormatterOptions(dir + "/a.dart"); o.pageWidth != 0 {
		t.Fatalf("options %+v", o)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "Package resolution error") {
		t.Fatal(warnings)
	}
}

func TestConfigWithEscapedPackageInclude(t *testing.T) {
	dir := t.TempDir()
	write(t, dir+"/.dart_tool/package_config.json", `{"configVersion":2,"packages":[
	  {"name":"shared","rootUri":"../rules%20root/","packageUri":"shared%20lib/","languageVersion":"3.7"}]}`)
	write(t, dir+"/analysis_options.yaml", "include: package:shared/narrow%20rules.yaml\nformatter:\n  trailing_commas: preserve\n")
	write(t, dir+"/rules root/shared lib/narrow rules.yaml", "formatter:\n  page_width: 30\n")
	c := newConfigCache(func(f string, a ...any) { t.Errorf(f, a...) })
	o := c.findFormatterOptions(dir + "/input.dart")
	if o.pageWidth != 30 || o.trailingCommas == nil || *o.trailingCommas != format.TrailingCommasPreserve {
		t.Fatalf("options %+v", o)
	}
}

func TestConfigIncludeCycle(t *testing.T) {
	// Run this in a subprocess so a regression fails with a bounded stack.
	const child = "DARTGO_TEST_CONFIG_CYCLE"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestConfigIncludeCycle$")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("cycle check: %v\n%s", err, out[:min(len(out), 1000)])
		}
		return
	}
	debug.SetMaxStack(256 << 10)
	dir := t.TempDir()
	write(t, dir+"/analysis_options.yaml", "include: inner.yaml\n")
	write(t, dir+"/inner.yaml", "include: alias.yaml\n")
	if err := os.Symlink("analysis_options.yaml", dir+"/alias.yaml"); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	c := newConfigCache(func(f string, a ...any) { fmt.Fprintf(&stderr, f, a...) })
	c.findFormatterOptions(dir + "/input.dart")
	if !strings.Contains(stderr.String(), "Cyclic analysis options include") {
		t.Fatalf("expected cycle warning, got %q", &stderr)
	}
}

func TestParseArgs(t *testing.T) {
	p, msg := parseArgs([]string{"lib", "-o", "none", "--page-width=100", "-hv", "--set-exit-if-changed", "--", "-x"})
	if msg != "" {
		t.Fatal(msg)
	}
	if p.opt("output", "") != "none" || p.opt("page-width", "") != "100" || !p.flags["help"] || !p.flags["verbose"] || !p.flags["set-exit-if-changed"] {
		t.Fatalf("%+v", p)
	}
	if !reflect.DeepEqual(p.rest, []string{"lib", "-x"}) {
		t.Fatal(p.rest)
	}
	for in, want := range map[string]string{
		"--bogus":                 `Could not find an option named "--bogus".`,
		"-x":                      `Could not find an option or flag "-x".`,
		"--output=foo":            `"foo" is not an allowed value for option "--output".`,
		"-ofoo":                   `"foo" is not an allowed value for option "-o".`,
		"--set-exit-if-changed=1": `Flag option "--set-exit-if-changed" should not be given a value.`,
		"--language-version":      `Missing argument for "--language-version".`,
	} {
		if _, msg := parseArgs([]string{in}); msg != want {
			t.Errorf("%s: got %q want %q", in, msg, want)
		}
	}
}

func TestListDartFiles(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"b.dart", "a.dart", "z/c.dart", ".hid/d.dart", "lib/.x/e.dart", "n.txt", "Q.dart", "a/b.dart"} {
		write(t, filepath.Join(dir, f), "")
	}
	os.Symlink(filepath.Join(dir, "z"), filepath.Join(dir, "link"))
	os.Symlink(filepath.Join(dir, "a.dart"), filepath.Join(dir, "l.dart"))
	rel := func(fs []string) (out []string) {
		for _, f := range fs {
			out = append(out, strings.TrimPrefix(f, dir+"/"))
		}
		return
	}
	got := rel(listDartFiles(dir, false))
	want := []string{"Q.dart", "a.dart", "a/b.dart", "b.dart", "z/c.dart"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	got = rel(listDartFiles(dir, true))
	want = []string{"Q.dart", "a.dart", "a/b.dart", "b.dart", "l.dart", "link/c.dart", "z/c.dart"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("follow: got %v want %v", got, want)
	}
}
