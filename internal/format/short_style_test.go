package format

import (
	"errors"
	"testing"
)

// The expected texts and selections of these tests are what dart_style 3.1.14 returns.

func TestLanguageVersionCommentDecidesStyle(t *testing.T) {
	// The short style splits a list with a trailing comma, the tall style removes the comma.
	const short, tall = "var b = f(\n  a,\n  b,\n);\n", "var b = f(a, b);\n"
	for _, tc := range []struct {
		version Version
		before  string
		want    string
	}{
		{Version{3, 0}, "", short},
		{Version{3, 0}, "// @dart=3.8\n", tall},
		// Newer than any supported version: the parser ignores it, the formatter does not.
		{Version{3, 0}, "// @dart=3.99\n", tall},
		{Version{3, 0}, "#!/bin/dart\n\n// @dart=3.99\n", tall},
		{Version{3, 8}, "// @dart=3.6\n// @dart=3.8\n", short},
	} {
		got, err := Format(tc.before+"var b = f(a, b,);\n", Options{LanguageVersion: tc.version})
		if want := tc.before + tc.want; err != nil || got != want {
			t.Errorf("%v %q: got %q, %v, want %q", tc.version, tc.before, got, err, want)
		}
	}
}

func TestInferLineEnding(t *testing.T) {
	for _, version := range []Version{{3, 6}, {3, 8}} {
		for src, want := range map[string]string{
			"var a\r\r\n= 1;\r\nvar b;\n":   "var a = 1;\r\nvar b;\r\n",
			"var a;\rvar b;\r\nvar c;\n":    "var a;\r\nvar b;\r\nvar c;\r\n",
			"var a = 1; // 😀\r\nvar b;\r\n": "var a = 1; // 😀\r\nvar b;\r\n",
			"var a = 1; // 😀 é\nvar b;\r\n": "var a = 1; // 😀 é\nvar b;\n",
			"var a;":                        "var a;\n",
			"\r\nvar a;":                    "var a;\r\n",
			"\nvar a;\r\n":                  "var a;\n",
		} {
			if got, err := Format(src, Options{LanguageVersion: version}); err != nil || got != want {
				t.Errorf("%v %q: got %q, %v, want %q", version, src, got, err, want)
			}
		}
	}
}

// A comment that ends up on the line before a split moves the start of the selection to
// before the chunk that it is relative to.
func TestShortStyleSelectionInMovedComment(t *testing.T) {
	const src = "typedef F  // line\n= Function(int);\n"
	for _, tc := range []struct{ start, length, wantStart, wantLength int }{
		{10, 7, 15, 1},
		{10, 20, 15, 18},
	} {
		out, err := FormatSource(NewSourceCode(src, true).WithSelection(tc.start, tc.length), Options{LanguageVersion: Version{3, 6}})
		if err != nil {
			t.Fatal(err)
		}
		if out.SelectionStart != tc.wantStart || out.SelectionLength != tc.wantLength {
			t.Errorf("%d:%d became %d:%d, want %d:%d", tc.start, tc.length, out.SelectionStart, out.SelectionLength, tc.wantStart, tc.wantLength)
		}
	}
}

// Dart crashes when the selection ends before it starts, so it must not be returned.
func TestShortStyleSwappedSelectionIsACrash(t *testing.T) {
	source := NewSourceCode("void foo() async { Function(a,// c\n[ b]) x;}\n", true).WithSelection(30, 2)
	out, err := FormatSource(source, Options{LanguageVersion: Version{3, 6}})
	var crash *InternalError
	if !errors.As(err, &crash) {
		t.Errorf("got %+v, %v", out, err)
	}
}
