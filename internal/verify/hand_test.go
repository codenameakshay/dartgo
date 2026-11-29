package verify

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
)

func TestTodoMatcher(t *testing.T) {
	for _, c := range []struct{ comment, kind, text string }{
		{"// TODO: fix", "TODO", "TODO: fix"},
		{"// FIXME(x) later", "FIXME", "FIXME(x) later"},
		{"/* HACK\n *  more\n */", "HACK", "HACK\n *  more"},
		{"// TODOS are not todos", "", ""},
		{"//TODO", "TODO", "TODO"},
	} {
		m := &todoMatcher{s: c.comment, startAt: 1}
		if !m.moveNext() {
			if c.kind != "" {
				t.Errorf("%q: no match", c.comment)
			}
			continue
		}
		if m.kind != c.kind || m.text != c.text {
			t.Errorf("%q: got %q %q, want %q %q", c.comment, m.kind, m.text, c.kind, c.text)
		}
	}
}

func TestCommaSeparated(t *testing.T) {
	for _, c := range []struct {
		in   []string
		want string
	}{
		{nil, ""},
		{[]string{"a"}, "'a'"},
		{[]string{"a", "b"}, "'a' and 'b'"},
		{[]string{"a", "b", "c"}, "'a', 'b', and 'c'"},
	} {
		if got := IterableOfStringExtension_quotedAndCommaSeparatedWithAnd(c.in); got != c.want {
			t.Errorf("%v: got %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDocDirectiveArgumentFormats(t *testing.T) {
	for _, c := range []struct {
		number, uri string
		want        int
	}{
		{"08", "https://example.com/%xx", 0},
		{"0xFFFFFFFFFFFFFFFF", "relative", 0},
		{"1_0", "http://[bad]", 2},
	} {
		r := diagnostic.NewReporter()
		NewDocCommentVerifier(r).DocDirectiveTag(&ast.DocDirectiveTag{
			Type: ast.DocDirectiveTypeAnimation,
			PositionalArguments: []*ast.DocDirectiveArgument{
				{Value: c.number}, {Value: "1"}, {Value: c.uri, Offset: 10},
			},
		})
		if len(r.Diagnostics) != c.want {
			t.Errorf("number %q, URI %q: got %d format warnings, want %d", c.number, c.uri, len(r.Diagnostics), c.want)
		}
	}
}

func TestIntegerLiteralAsDoubleLeadingZeros(t *testing.T) {
	if !IntegerLiteralImpl_isValidAsDouble("0009007199254740992") {
		t.Error("decimal with leading zeros is exactly representable")
	}
	if IntegerLiteralImpl_isValidAsDouble("0009007199254740993") {
		t.Error("decimal with 54 significant bits is not exactly representable")
	}
	if got := nearestValidDoubleString("0009007199254740993"); got != "9007199254740992" {
		t.Errorf("nearest double = %s, want 9007199254740992", got)
	}
}

func TestTodoUTF16RangesAndMultilineSpace(t *testing.T) {
	const src = "/* 😀 TODO: é\u00a0\n *  done\u00a0*/\n// TODO: 😀\n"
	fs := features.Latest()
	res := astbuilder.ParseFile(src, fs, fs, features.CurrentVersion)
	r := diagnostic.NewReporter()
	NewTodoFinder(r).FindIn(res.Unit)
	if len(r.Diagnostics) != 2 {
		t.Fatalf("got %d TODO diagnostics, want 2", len(r.Diagnostics))
	}
	for i, want := range []struct {
		offset, length int
		message        string
	}{
		{6, 17, "TODO: é done"},
		{30, 8, "TODO: 😀"},
	} {
		got := r.Diagnostics[i]
		if got.Offset != want.offset || got.Length != want.length || got.Message != want.message {
			t.Errorf("TODO %d = (%d, %d) %q, want (%d, %d) %q", i, got.Offset, got.Length, got.Message, want.offset, want.length, want.message)
		}
	}
}

func TestDartStringForSharedOrderedCollections(t *testing.T) {
	set := model.NewOrderedSet[int]()
	set.Add(3)
	set.Add(1)
	m := model.NewOrderedMap[string, *model.OrderedSet[int]]()
	m.Put("b", set)
	m.Put("a", nil)
	if got := rtStr(m); got != "{b: {3, 1}, a: null}" {
		t.Errorf("Dart string for shared ordered map = %q", got)
	}
}

func TestFormatListRecognizesOnlyUnsignedPlaceholders(t *testing.T) {
	const template = "é {+0} {-1} {{01}} {0}"
	const want = "é {+0} {-1} {second} first"
	if got := FormatList(template, []any{"first", "second"}); got != want {
		t.Errorf("FormatList = %q, want %q", got, want)
	}
}
