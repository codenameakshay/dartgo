package project

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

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
}
