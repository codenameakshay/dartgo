package verify

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
)

type protectedMetadata struct{ model.Metadata }

func (protectedMetadata) HasProtected() bool { return true }

type protectedClass struct{ model.InterfaceElement }

func (protectedClass) DisplayName() string             { return "C" }
func (protectedClass) Metadata() model.Metadata        { return model.MetadataImpl_empty }
func (protectedClass) EnclosingElement() model.Element { return nil }

type protectedMethod struct{ model.MethodElement }

func (protectedMethod) Metadata() model.Metadata        { return protectedMetadata{model.MetadataImpl_empty} }
func (protectedMethod) EnclosingElement() model.Element { return protectedClass{} }
func (protectedMethod) Library() model.LibraryElement   { return nil }

func TestProtectedCascadeMethodInvocation(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         int
	}{
		{"cascade", `void f() {
  final c = C(
    callback: () {},
    // ignore: invalid_use_of_protected_member
  )..addError(Exception());
  print(c);
}`, 0},
		{"null aware cascade", "void f(C? c) { c?..addError(Exception()); }", 0},
		{"ordinary call", "void f(C c) { c.addError(Exception()); }", 1},
		{"call in cascade argument", "void f(C c) { c..other(c.addError(Exception())); }", 1},
		{"tear off", "void f(C c) { c.addError; }", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := features.Latest()
			parsed := astbuilder.ParseFile(tc.source, fs, fs, features.CurrentVersion)
			r := diagnostic.NewReporter()
			v := &_invalidAccessVerifierObj{f__diagnosticReporter: r, f__library: model.NewLibraryElementImpl(nil, nil, "test", 0, 0, nil)}
			v.self = v
			var walk func(ast.Node)
			walk = func(n ast.Node) {
				if id, ok := n.(*ast.SimpleIdentifier); ok && id.Name() == "addError" {
					id.SetElement(protectedMethod{})
					v.Verify(id)
				}
				for _, child := range ast.NamedChildEntities(n) {
					if child.Node != nil {
						walk(child.Node)
					}
				}
			}
			walk(parsed.Unit)
			if len(r.Diagnostics) != tc.want {
				t.Fatalf("got %d diagnostics, want %d", len(r.Diagnostics), tc.want)
			}
			for _, d := range r.Diagnostics {
				if d.Code.DiagnosticCode().Name != "invalid_use_of_protected_member" || d.Length != len("addError") {
					t.Errorf("unexpected diagnostic: %+v", d)
				}
			}
		})
	}
}
