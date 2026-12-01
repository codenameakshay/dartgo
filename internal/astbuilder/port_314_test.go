package astbuilder

import (
	"reflect"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
)

func Test314FusedSends(t *testing.T) {
	for _, source := range []string{
		"var x = a;", "var x = a.b;", "var x = a();", "var x = a.b(1);",
		"var x = (a.b)(1);", "var x = a<int>(1);", "var x = a..b()..c = d;",
	} {
		t.Run(source, func(t *testing.T) {
			r := ParseString([]byte(source))
			if err := inspectTree(r); err != nil || len(r.Diagnostics) != 0 {
				t.Fatalf("tree=%v diagnostics=%v", err, r.Diagnostics)
			}
		})
	}
}

func Test314SyntheticSelectorRecovery(t *testing.T) {
	for _, selector := range []string{"[0]", "{}", "\"s\"", "this", "(0)"} {
		t.Run(selector, func(t *testing.T) {
			r := ParseString([]byte("void f() { a." + selector + "; }"))
			if r.Threw || r.Unit == nil || len(r.Diagnostics) == 0 {
				t.Fatalf("result=%+v", r)
			}
			found := false
			ast.Walk(r.Unit, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.PropertyAccess:
					found = n.PropertyName().Token().IsSynthetic()
				case *ast.MethodInvocation:
					found = n.MethodName().Token().IsSynthetic()
				}
				return true
			})
			if !found {
				t.Fatal("missing synthetic selector name")
			}
		})
	}
}

func Test314PrimaryConstructorBody(t *testing.T) {
	r := ParseStringWith("class A() { augment this {} }", features.CurrentVersion, []string{"primary-constructors", "augmentations"})
	if err := inspectTree(r); err != nil {
		t.Fatal(err)
	}
	class := r.Unit.Declarations().First().(*ast.ClassDeclaration)
	body := class.Body().(*ast.BlockClassBody).Members().First().(*ast.PrimaryConstructorBody)
	if body.ThisKeyword().Lexeme() != "this" || body.AugmentKeyword() == nil || body.AugmentKeyword().Lexeme() != "augment" {
		t.Fatalf("this=%v augment=%v", body.ThisKeyword(), body.AugmentKeyword())
	}
}

func Test314DocLines(t *testing.T) {
	for _, source := range []string{"/**\r\n * ```dart\r\n * code\r\n */", "/**\n * ```dart\n * code\n */", "/** ```dart */"} {
		seq := newCharacterSequenceForTest(source)
		var lines []string
		for line, ok := seq.next(); ok; line, ok = seq.next() {
			lines = append(lines, fromUnits(line.content))
		}
		want := []string{"/**", "```dart", "code"}
		if source == "/** ```dart */" {
			want = []string{"/** ```dart "}
		}
		if !reflect.DeepEqual(lines, want) {
			t.Fatalf("%q: got %q want %q", source, lines, want)
		}
	}
}

func newCharacterSequenceForTest(source string) characterSequence {
	return &multiLineSequence{lexeme: toUnits(source), off: -1, end: -1}
}

func Test314DocReferences(t *testing.T) {
	r := ParseString([]byte("/// [new A], [new], [A.new], [p.A.new]\nvoid f() {}"))
	doc := functionDoc(t, r)
	if doc.References().Len() != 2 {
		t.Fatalf("got %d references; new prefixes must be ignored", doc.References().Len())
	}
	for i := 0; i < doc.References().Len(); i++ {
		ref := doc.References().At(i)
		if ref.NewKeyword() != nil {
			t.Fatal("obsolete new keyword")
		}
	}
}

func Test314IndentedMultilineDoc(t *testing.T) {
	r := ParseString([]byte("/**\n *     [notAReference]\n */\nvoid f() {}"))
	doc := functionDoc(t, r)
	if len(doc.CodeBlocks()) != 1 || doc.References().Len() != 0 {
		t.Fatalf("blocks=%v references=%d", doc.CodeBlocks(), doc.References().Len())
	}
}
