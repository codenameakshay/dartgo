//go:build wip

package link

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
)

type TypeBuilder interface {
	TypeImpl
	Build() TypeImpl
}

type LinkingTypeVisitor interface {
	VisitFunctionTypeBuilder(type_ FunctionTypeBuilder) any
	VisitNamedTypeBuilder(type_ NamedTypeBuilder) any
	VisitRecordTypeBuilder(type_ RecordTypeBuilder) any
}

func typeOrThrow(node ast.TypeAnnotation) TypeImpl {
	t := node.Type()
	if t == nil {
		panic("No type: " + ToSource(node))
	}
	return t
}

func asImplParameters(list *ast.NodeList[ast.FormalParameter]) []ast.FormalParameter {
	return list.Slice()
}

func recordFields(node *ast.RecordTypeAnnotation) []ast.RecordTypeAnnotationField {
	var out []ast.RecordTypeAnnotationField
	for _, f := range node.PositionalFields().Slice() {
		out = append(out, f)
	}
	if nf := node.NamedFields(); nf != nil {
		for _, f := range nf.Fields().Slice() {
			out = append(out, f)
		}
	}
	return out
}

// ToSource is a token-wise rendering for diagnostics; the linker never compares it.
func ToSource(n ast.Node) string {
	var b strings.Builder
	for t := n.BeginToken(); t != nil; t = t.Next {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(t.Lexeme())
		if t == n.EndToken() {
			break
		}
	}
	return b.String()
}

func modelParameterKind(k ast.ParameterKind) ParameterKind {
	switch k {
	case ast.ParameterKindRequired:
		return ParameterKind_REQUIRED
	case ast.ParameterKindPositional:
		return ParameterKind_POSITIONAL
	case ast.ParameterKindNamed:
		return ParameterKind_NAMED
	default:
		return ParameterKind_NAMED_REQUIRED
	}
}

func (this *functionTypeBuilderObj) Equal(o any) bool { return any(this.self) == o }
func (this *functionTypeBuilderObj) Hash() int        { return rtHash(any(this.self)) }
func (this *namedTypeBuilderObj) Equal(o any) bool    { return any(this.self) == o }
func (this *namedTypeBuilderObj) Hash() int           { return rtHash(any(this.self)) }
func (this *recordTypeBuilderObj) Equal(o any) bool   { return any(this.self) == o }
func (this *recordTypeBuilderObj) Hash() int          { return rtHash(any(this.self)) }
func (this *recordTypeBuilderObj) WithNullability(NullabilitySuffix) TypeImpl {
	panic("record type builder has no withNullability")
}
