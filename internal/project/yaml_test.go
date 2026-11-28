package project

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestYAMLFixtures compares the reader with package:yaml's loadYamlNode through
// the .want dumps tool/yaml-conformance.sh generates with oracle/bin/yaml.dart.
func TestYAMLFixtures(t *testing.T) {
	files, err := filepath.Glob("../../testdata/yaml/*.yaml")
	if err != nil || len(files) == 0 {
		t.Fatal("no fixtures", err)
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(strings.TrimSuffix(f, ".yaml") + ".want")
		if err != nil {
			t.Fatal(err)
		}
		if got := DumpYAML(string(src)); got != string(want) {
			t.Errorf("%s:\ngot:\n%s\nwant:\n%s", filepath.Base(f), got, want)
		}
	}
}

func TestYAMLDartString(t *testing.T) {
	for src, want := range map[string]string{
		"{a: 1, b: [x, y]}":         "{a: 1, b: [x, y]}",
		"[1, 2]":                    "[1, 2]",
		"~":                         "null",
		"'it''s'":                   "it's",
		"[1.0, 1e20, 1e21, 1.5e-7]": "[1.0, 100000000000000000000.0, 1e+21, 1.5e-7]",
		"[.inf, -.inf, .nan, -0.0]": "[Infinity, -Infinity, NaN, -0.0]",
		"[0.000001, 123.456, 9223372036854775808]": "[0.000001, 123.456, 9223372036854776000.0]",
		"{true: [], ~: {}}":                        "{true: [], null: {}}",
		"a:\n  - b: c\n":                           "{a: [{b: c}]}",
	} {
		n, err := ParseYAMLNode(src)
		if err != nil {
			t.Fatal(src, err)
		}
		if got := n.DartString(); got != want {
			t.Errorf("%q: got %q, want %q", src, got, want)
		}
	}
	if got := (*Node)(nil).DartString(); got != "null" {
		t.Errorf("nil: got %q", got)
	}
	if got := dartDoubleString(math.MaxFloat64); got != "1.7976931348623157e+308" {
		t.Errorf("max float: got %q", got)
	}
}

func TestYAMLAliasesShareNodes(t *testing.T) {
	n, err := ParseYAMLNode("a: &x [1]\nb: *x\n")
	if err != nil || n.ValueAt("a") != n.ValueAt("b") {
		t.Fatal(n, err)
	}
}

func TestYAMLDiagnosticLocations(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"formatter: *missing\n", "line 1, column 12: Undefined alias."},
		{"linter:\n  rules:\n    avoid_print: true\n    avoid_print: false\n", "line 4, column 5: Duplicate mapping key."},
		{"analyzer:\n  exclude: [one, two\n", "line 3, column 1: While parsing a flow sequence, expected ',' or ']'."},
		{"analyzer:\n\texclude: []\n", "line 2, column 1: Tab characters are not allowed as indentation."},
		{"formatter: {page_width: !!int no}\n", "line 1, column 25: Invalid int scalar."},
	} {
		if _, err := ParseYAMLNode(tc.src); err == nil || err.Error() != tc.want {
			t.Errorf("ParseYAMLNode(%q) error = %v, want %q", tc.src, err, tc.want)
		}
	}
}

func TestYAMLScannerDiagnostics(t *testing.T) {
	for name, want := range map[string]string{
		"block_deeper_key_after_scalar":  "line 2, column 4: Mapping values are not allowed here. Did you miss a colon earlier?",
		"block_indent_zero":              "line 1, column 4: 0 may not be used as an indentation indicator.",
		"directive_junk":                 "line 1, column 1: Expected comment or line break after directive.",
		"directive_yaml_10":              "line 1, column 1: Incompatible YAML document. This parser only supports YAML 1.1 and 1.2.",
		"directive_yaml_dup":             "line 2, column 1: Duplicate %YAML directive.",
		"double_quoted_bad_hex":          "line 1, column 5: Expected 2-digit hexidecimal number.",
		"double_quoted_surrogate_escape": "line 1, column 5: Invalid Unicode character escape code.",
		"edge_directive_tag_bad_handle":  `line 1, column 6: expected "!".`,
		"edge_version_big":               "FormatException: Positive input exceeds the limit of integer\n99999999999999999999",
		"tag_duplicate_directive":        "line 2, column 1: Duplicate %TAG directive.",
		"tag_empty_value_seq":            "RangeError (length): Invalid value: Valid value range is empty: 0",
		"tag_float_single_digit":         "RangeError (length): Invalid value: Only valid value is 0: 1",
		"tag_percent_bad":                "Invalid argument(s): Invalid URL encoding",
	} {
		src, err := os.ReadFile("../../testdata/yaml/" + name + ".yaml")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseYAMLNode(string(src)); err == nil || err.Error() != want {
			t.Errorf("%s: error = %v, want %q", name, err, want)
		}
	}
}

func TestYAMLScalesAcrossWideMaps(t *testing.T) {
	testYAMLScaling(t, 20_000, func(n int) string {
		var src strings.Builder
		for i := range n {
			fmt.Fprintf(&src, "rule_%d: true\n", i)
		}
		return src.String()
	}, func(node *Node, n int) {
		if len(node.Keys) != n || node.ValueAt(fmt.Sprintf("rule_%d", n-1)).Value != true {
			t.Fatalf("wide map did not retain %d rules", n)
		}
	})
}

func TestYAMLScalesAcrossDeepFlowLists(t *testing.T) {
	testYAMLScaling(t, 24_000, func(n int) string {
		return strings.Repeat("[", n) + "rule" + strings.Repeat("]", n)
	}, func(node *Node, n int) {
		for i := range n {
			if node.Kind != ListNode || len(node.List) != 1 {
				t.Fatalf("expected a single-element list at depth %d", i)
			}
			node = node.List[0]
		}
		if value, ok := node.String(); !ok || value != "rule" {
			t.Fatalf("deepest value = %q (%t)", value, ok)
		}
	})
}

func TestYAMLScalesAcrossDeepFlowKeys(t *testing.T) {
	testYAMLScaling(t, 12_000, func(n int) string {
		return strings.Repeat("[", n) + "[rule]" + strings.Repeat(": v]", n)
	}, func(node *Node, n int) {
		for i := range n {
			if node.Kind != ListNode || len(node.List) != 1 || node.List[0].Kind != MapNode || len(node.List[0].Keys) != 1 {
				t.Fatalf("expected a mapping with a list key at depth %d", i)
			}
			node = node.List[0].Keys[0]
		}
		if value, ok := node.List[0].String(); !ok || value != "rule" {
			t.Fatalf("deepest key = %q (%t)", value, ok)
		}
	})
}

func testYAMLScaling(t *testing.T, size int, input func(int) string, check func(*Node, int)) {
	t.Helper()
	parse := func(n int) time.Duration {
		src := input(n)
		start := time.Now()
		node, err := ParseYAMLNode(src)
		took := time.Since(start)
		if err != nil {
			t.Fatal(err)
		}
		check(node, n)
		return took
	}
	small, large := parse(size/8), parse(size)
	// Allow for noisy CI, but reject quadratic growth for eight times the input.
	if large > max(750*time.Millisecond, 24*small) {
		t.Fatalf("parse grew from %s to %s for 8x the input", small, large)
	}
}

func TestYAMLDoesNotRoundLargeIntegerKeys(t *testing.T) {
	n, err := ParseYAMLNode("9007199254740993: int\n9007199254740992.0: double\n")
	if err != nil || len(n.Keys) != 2 {
		t.Fatalf("distinct numeric keys were rejected: %v", err)
	}
}

func TestYAMLRejectsExcessiveAliasingThroughKeys(t *testing.T) {
	var src strings.Builder
	src.WriteString("a0: &a0 [rule, rule]\n")
	for i := 1; i < 20; i++ {
		fmt.Fprintf(&src, "a%d: &a%d {? [*a%d, *a%d] : true}\n", i, i, i-1, i-1)
	}
	if _, err := ParseYAMLNode(src.String()); err == nil || !strings.Contains(err.Error(), "alias expansion") {
		t.Fatalf("expected bounded alias expansion through mapping keys, got %v", err)
	}
}

func BenchmarkParseYAMLNode(b *testing.B) {
	src, err := os.ReadFile("../../testdata/yaml/real_splitfast_shared.yaml")
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(src)))
	for b.Loop() {
		if _, err := ParseYAMLNode(string(src)); err != nil {
			b.Fatal(err)
		}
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
	got, err := ParseYAML(src)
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
	got, err := ParseYAML("a:\n  - x: 1\n    y: 2\n  - z\n  -\n    - q\nb: |\n  text\n  more\nc: after\n")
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

func TestYAMLRejectsExcessiveAliasExpansion(t *testing.T) {
	var src strings.Builder
	src.WriteString("a0: &a0 [one, two]\n")
	for i := 1; i <= 18; i++ {
		fmt.Fprintf(&src, "a%d: &a%d [*a%d, *a%d]\n", i, i, i-1, i-1)
	}
	if _, err := ParseYAML(src.String()); err == nil || !strings.Contains(err.Error(), "alias expansion") {
		t.Fatalf("expected bounded alias expansion, got %v", err)
	}
}

func TestParseYAMLNonMapAndErrors(t *testing.T) {
	if v, err := ParseYAML("# nothing\n"); v != nil || err != nil {
		t.Fatal(v, err)
	}
	if v, _ := ParseYAML("just text"); v != "just text" {
		t.Fatal(v)
	}
	if _, err := ParseYAML("a:\n    b: 1\n  c: 2\n"); err == nil {
		t.Fatal("expected indentation error")
	}
	if _, err := ParseYAML("a: 1\n---\nb: 2\n"); err == nil {
		t.Fatal("expected one-document error")
	}
	if _, err := ParseYAML("a: \xff\n"); err == nil {
		t.Fatal("expected invalid UTF-8 error")
	}
	if v, err := ParseYAML("\ufeffa: 1\nb: 2\n"); err != nil || len(v.(map[string]any)) != 2 {
		t.Fatal("leading BOM:", v, err)
	}
}
