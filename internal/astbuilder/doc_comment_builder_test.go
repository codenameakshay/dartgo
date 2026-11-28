package astbuilder

import (
	"reflect"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
)

func functionDoc(t *testing.T, r Result) *ast.Comment {
	t.Helper()
	if r.Threw || r.Unit == nil || r.Unit.Declarations().Len() != 1 {
		t.Fatalf("failed to parse documented function: %+v", r)
	}
	doc := r.Unit.Declarations().First().(*ast.FunctionDeclaration).DocumentationComment()
	if doc == nil {
		t.Fatal("function has no documentation")
	}
	return doc
}

func TestUnterminatedDocFenceUTF16(t *testing.T) {
	r := ParseString([]byte("/// ``` dart\r\n///\t😀\r\n/// [ignored]\r\nvoid f() {}"))
	doc := functionDoc(t, r)
	if len(r.Diagnostics) != 0 || len(doc.CodeBlocks()) != 1 || doc.References().Len() != 0 {
		t.Fatalf("diagnostics=%v, blocks=%v, references=%d", r.Diagnostics, doc.CodeBlocks(), doc.References().Len())
	}
	block := doc.CodeBlocks()[0]
	want := []ast.MdCodeBlockLine{{Offset: 3, Length: 9}, {Offset: 17, Length: 3}, {Offset: 25, Length: 10}}
	if block.Type != ast.CodeBlockFenced || block.InfoString == nil || *block.InfoString != "dart" || !reflect.DeepEqual(block.Lines, want) {
		t.Fatalf("want a fenced Dart block with lines %v, got %+v", want, block)
	}
}

func TestNestedDocDirectiveRecovery(t *testing.T) {
	r := ParseString([]byte("/// {@template x}\n/// {@macro y}\n/// {@tool z}\n/// {@endtemplate}\nvoid f() {}"))
	doc := functionDoc(t, r)
	directives := doc.DocDirectives()
	if len(directives) != 3 || len(r.Diagnostics) != 1 || r.Diagnostics[0].Code.Name != "doc_directive_missing_closing_tag" {
		t.Fatalf("directives=%v, diagnostics=%v", directives, r.Diagnostics)
	}
	template := directives[0].(*ast.BlockDocDirective)
	macro := directives[1].(*ast.SimpleDocDirective)
	tool := directives[2].(*ast.BlockDocDirective)
	if template.DirectiveType().Name != "template" || template.ClosingTag == nil || template.ClosingTag.Type.Name != "endtemplate" ||
		macro.DirectiveType().Name != "macro" || tool.DirectiveType().Name != "tool" || tool.ClosingTag != nil {
		t.Fatalf("unexpected recovered directive chain: %v", directives)
	}
}

func TestMalformedDocImportAndReferenceChain(t *testing.T) {
	r := ParseString([]byte("/// 😀 [List<int>], [p.C.new]\r\n// ordinary\r\n/// @docImport 'dart:math' as ;\r\nvoid f() {}"))
	doc := functionDoc(t, r)
	if len(r.Diagnostics) != 1 || r.Diagnostics[0].Code.Name != "missing_identifier" || r.Diagnostics[0].Offset != 74 {
		t.Fatalf("unexpected doc import diagnostics: %+v", r.Diagnostics)
	}
	imports := doc.DocImports()
	if len(imports) != 1 || imports[0].Import.Uri().BeginToken().Lexeme() != "'dart:math'" || !imports[0].Import.Prefix().Token().IsSynthetic() {
		t.Fatalf("unexpected doc imports: %v", imports)
	}
	if doc.References().Len() != 1 {
		t.Fatalf("type-argument reference must be ignored; got %d references", doc.References().Len())
	}
	ref := doc.References().First()
	target := ref.Expression().(*ast.PropertyAccess)
	if ref.Offset() != 21 || target.PropertyName().Token().Lexeme() != "new" {
		t.Fatalf("unexpected reference: offset=%d, name=%s", ref.Offset(), target.PropertyName().Token().Lexeme())
	}
	f := r.Unit.Declarations().First().(*ast.FunctionDeclaration)
	comments := f.ReturnType().BeginToken().PrecedingComments()
	if len(doc.Tokens()) != 2 || comments != doc.Tokens()[0] ||
		comments.Next.Lexeme() != "// ordinary" || comments.Next.Next != doc.Tokens()[1] || doc.Tokens()[1].Next != nil {
		t.Fatal("token comment chain must retain the ordinary comment between doc lines")
	}
}

func TestMultilineDocCommentAllocations(t *testing.T) {
	source := []byte("/**\n" + strings.Repeat(" * text\n", 128) + " */\nvoid f() {}")
	allocs := testing.AllocsPerRun(5, func() {
		r := ParseString(source)
		doc := functionDoc(t, r)
		if len(doc.Tokens()) != 1 || doc.EndToken().Lexeme() != string(source[:len(source)-12]) {
			t.Fatal("block comment token did not preserve the source")
		}
	})
	if allocs > 100 {
		t.Fatalf("one 128-line comment took %.0f allocations; want at most 100", allocs)
	}
}

func TestDocReferenceWithLeadingBOM(t *testing.T) {
	doc := functionDoc(t, ParseString([]byte("/// [\uFEFFhidden], [visible]\nvoid f() {}")))
	if refs := doc.References(); refs.Len() != 1 || refs.First().BeginToken().Lexeme() != "visible" {
		t.Fatalf("only [visible] should be a reference, got %d references", refs.Len())
	}
}
