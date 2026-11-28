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

// RecursiveTypeVisitor is the analyzer's RecursiveTypeVisitor. Embed it, set Self
// to the embedding visitor so its overrides see the nested types, and override
// Visit methods; a Visit method returns false to stop the walk.
type RecursiveTypeVisitor struct {
	LinkTypeVisitorBase
	Self                      TypeVisitor
	IncludeTypeAliasArguments bool
}

func (v *RecursiveTypeVisitor) visitChildren(types []DartType) bool {
	for _, t := range types {
		if !t.Accept(v.Self).(bool) {
			return false
		}
	}
	return true
}

func (v *RecursiveTypeVisitor) aliasArguments(t DartType) []DartType {
	if v.IncludeTypeAliasArguments {
		if a := t.Alias(); !isNilNode(a) {
			return a.TypeArguments()
		}
	}
	return nil
}

func (v *RecursiveTypeVisitor) visitDartType(t DartType) any {
	v.visitChildren(v.aliasArguments(t))
	return true
}

func (v *RecursiveTypeVisitor) VisitDynamicType(t DynamicType) any { return v.visitDartType(t) }
func (v *RecursiveTypeVisitor) VisitInvalidType(t InvalidType) any { return v.visitDartType(t) }
func (v *RecursiveTypeVisitor) VisitNeverType(t NeverType) any     { return v.visitDartType(t) }
func (v *RecursiveTypeVisitor) VisitVoidType(t VoidType) any       { return v.visitDartType(t) }
func (v *RecursiveTypeVisitor) VisitTypeParameterType(t TypeParameterType) any {
	return v.visitDartType(t)
}

func (v *RecursiveTypeVisitor) VisitFunctionType(t FunctionType) any {
	if !v.visitChildren(v.aliasArguments(t)) || !t.ReturnType().Accept(v.Self).(bool) {
		return false
	}
	for _, tp := range t.TypeParameters() {
		if b := tp.Bound(); !isNilNode(b) && !b.Accept(v.Self).(bool) {
			return false
		}
	}
	for _, p := range t.FormalParameters() {
		if !p.Type().Accept(v.Self).(bool) {
			return false
		}
	}
	return true
}

func (v *RecursiveTypeVisitor) VisitInterfaceType(t InterfaceType) any {
	return v.visitChildren(v.aliasArguments(t)) && v.visitChildren(t.TypeArguments())
}

func (v *RecursiveTypeVisitor) VisitRecordType(t RecordType) any {
	if !v.visitChildren(v.aliasArguments(t)) {
		return false
	}
	for _, f := range t.PositionalFields() {
		if !f.Type().Accept(v.Self).(bool) {
			return false
		}
	}
	for _, f := range t.NamedFields() {
		if !f.Type().Accept(v.Self).(bool) {
			return false
		}
	}
	return true
}

// RecursiveAstVisitor is the analyzer's RecursiveAstVisitor: a visitor that
// implements it visits the children of every node it has no Visit method for.
type RecursiveAstVisitor[R any] interface {
	ast.NodeVisitor
}
