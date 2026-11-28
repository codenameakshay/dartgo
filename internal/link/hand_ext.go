//go:build wip

package link

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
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

// CorrespondingPublicName is the public name of a private identifier, or nil
// when it has none.
func CorrespondingPublicName(identifier string) *string {
	if len(identifier) < 2 || identifier[0] != '_' {
		return nil
	}
	if c := identifier[1]; c == '_' || ('0' <= c && c <= '9') {
		return nil
	}
	publicName := identifier[1:]
	if k, ok := scanner.Keywords[publicName]; ok && k.KeywordStyle == scanner.KeywordStyleReserved {
		return nil
	}
	return &publicName
}

// MethodDeclarationExtension_invokesSuperSelf reports whether the method's body
// invokes the same-named member of super: a write for a setter, a read otherwise.
func MethodDeclarationExtension_invokesSuperSelf(node *ast.MethodDeclaration) bool {
	name, writing := node.Name().Lexeme(), node.IsSetter()
	isSuper := func(e ast.Expression) bool { _, ok := e.(*ast.SuperExpression); return ok }
	found := false
	ast.Walk(node.Body(), func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignmentExpression:
			if left, ok := n.LeftHandSide().(*ast.PropertyAccess); writing && ok && isSuper(left.Target()) && left.PropertyName().Name() == name {
				found = true
				return false
			}
		case *ast.BinaryExpression:
			if !writing && isSuper(n.LeftOperand()) && n.Operator().Lexeme() == name {
				found = true
				return false
			}
		case *ast.MethodInvocation:
			if !writing && isSuper(n.Target()) && n.MethodName().Name() == name {
				found = true
				return false
			}
		case *ast.PropertyAccess:
			if a, ok := n.Parent().(*ast.AssignmentExpression); ok && a.LeftHandSide() == ast.Expression(n) {
				break
			}
			if !writing && isSuper(n.Target()) && n.PropertyName().Name() == name {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

// The analyzer's Tokens: unlinked tokens at offset 0 for synthetic nodes.
func Tokens_closeParenthesis() *scanner.Token {
	return scanner.NewToken(scanner.TokenTypeCloseParen, 0, nil)
}
func Tokens_closeSquareBracket() *scanner.Token {
	return scanner.NewToken(scanner.TokenTypeCloseSquareBracket, 0, nil)
}
func Tokens_eq() *scanner.Token { return scanner.NewToken(scanner.TokenTypeEq, 0, nil) }
func Tokens_gt() *scanner.Token { return scanner.NewToken(scanner.TokenTypeGt, 0, nil) }
func Tokens_lt() *scanner.Token { return scanner.NewToken(scanner.TokenTypeLt, 0, nil) }
func Tokens_openParenthesis() *scanner.Token {
	return scanner.NewToken(scanner.TokenTypeOpenParen, 0, nil)
}
func Tokens_openSquareBracket() *scanner.Token {
	return scanner.NewToken(scanner.TokenTypeOpenSquareBracket, 0, nil)
}
func Tokens_period() *scanner.Token { return scanner.NewToken(scanner.TokenTypePeriod, 0, nil) }
func Tokens_const_() *scanner.Token { return scanner.NewKeywordToken(scanner.KeywordConst, 0, nil) }

func newStringToken(typ *scanner.TokenType, value string, offset int, precedingComment *scanner.Token) *scanner.Token {
	return scanner.NewStringTokenImplFromString(typ, value, offset, precedingComment)
}
