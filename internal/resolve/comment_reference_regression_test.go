package resolve

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	. "github.com/codenameakshay/dartgo/internal/model"
)

type commentMember struct{ InternalExecutableElement }

type commentExtension struct{ ExtensionElementImpl }

func (commentExtension) ExtendedType() DartType { return DynamicTypeImpl_instance }

type commentTypeSystem struct{ TypeSystemImpl }

func (commentTypeSystem) ResolveToBound(t DartType) DartType { return t }

type commentExtensions struct {
	ExtensionMemberResolver
	member InternalExecutableElement
}

func (e commentExtensions) FindExtension(t TypeImpl, _ SyntacticEntity, _ Name) ExtensionResolutionResult {
	if t != DynamicTypeImpl_instance {
		panic("unexpected receiver")
	}
	return NewSingleExtensionResolutionResult(e.member, nil)
}

type commentLibrary struct{ LibraryElementImpl }

func (commentLibrary) Uri() string { return "package:test/test.dart" }

type commentResolver struct {
	ResolverVisitor
	member InternalExecutableElement
}

func (commentResolver) EnclosingClass() InterfaceElementImpl     { return nil }
func (commentResolver) EnclosingExtension() ExtensionElementImpl { return commentExtension{} }
func (commentResolver) TypeSystem() TypeSystemImpl               { return commentTypeSystem{} }
func (r commentResolver) ExtensionResolver() ExtensionMemberResolver {
	return commentExtensions{member: r.member}
}
func (commentResolver) DefiningLibrary() LibraryElementImpl {
	return commentLibrary{}
}

func TestCommentReferenceOnNonInterfaceExtension(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("/// [other]\nvoid f() {}", fs, fs, features.CurrentVersion)
	var identifier ASTSimpleIdentifierImpl
	ast.Walk(parsed.Unit, func(n ast.Node) bool {
		if id, ok := n.(ASTSimpleIdentifierImpl); ok && id.Name() == "other" {
			identifier = id
		}
		return true
	})
	if identifier == nil {
		t.Fatal("missing comment reference")
	}
	identifier.SetScopeLookupResult(NewScopeLookupResultImpl(nil, nil))
	member := &commentMember{}
	resolver := &commentReferenceResolverObj{f__resolver: commentResolver{member: member}}
	resolver.self = resolver
	if got := resolver._resolveSimpleIdentifier(identifier); got != member {
		t.Fatalf("got %v, want extension member", got)
	}
}
