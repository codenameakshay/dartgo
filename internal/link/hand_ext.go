package link

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/flow"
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

// replacementTypeArguments is ReplacementVisitor._typeArguments.
type replacementTypeArguments interface {
	TypeArguments(parameters []TypeParameterElementImpl, arguments []TypeImpl) []TypeImpl
}

// The analyzer's ReplacementVisitor implements LinkingTypeVisitor; the element
// model cannot see the builders, so a linker ReplacementVisitor calls these.

func replacementVisitFunctionTypeBuilder(v ReplacementVisitor, node FunctionTypeBuilder) TypeImpl {
	newNullability := v.VisitNullability(node)
	var newTypeParameters []TypeParameterElementImpl
	for i, typeParameter := range node.TypeParameters() {
		if bound := rtAsNil[TypeImpl](typeParameter.Bound()); bound != nil {
			if newBound := v.VisitTypeParameterBound(bound); !isNilNode(newBound) {
				if newTypeParameters == nil {
					newTypeParameters = rtCopy(node.TypeParameters())
				}
				fresh := TypeParameterElement2Extension_freshCopy(typeParameter)
				fresh.SetBound(newBound.(TypeImpl))
				newTypeParameters[i] = fresh
			}
		}
	}
	var substitution Substitution
	if newTypeParameters != nil {
		map_ := NewOrderedMap[TypeParameterElement, DartType]()
		for i, newTypeParameter := range newTypeParameters {
			map_.Put(node.TypeParameters()[i], newTypeParameter.Instantiate(NullabilitySuffix_none))
		}
		substitution = Substitution_fromMap(map_)
		for _, newTypeParameter := range newTypeParameters {
			if bound := rtAsNil[TypeImpl](newTypeParameter.Bound()); bound != nil {
				newTypeParameter.SetBound(substitution.SubstituteType(bound, false))
			}
		}
	}
	visitType := func(type_ TypeImpl) TypeImpl {
		if type_ == nil {
			return nil
		}
		result := rtAsNil[TypeImpl](type_.Accept(v))
		if substitution != nil {
			if result == nil {
				result = type_
			}
			result = substitution.SubstituteType(result, false)
		}
		return result
	}
	newReturnType := visitType(node.ReturnType())
	v.ChangeVariance()
	var newFormalParameters []FormalParameterElementImpl
	for i, parameter := range node.FormalParameters() {
		newType := visitType(parameter.Type().(TypeImpl))
		newKind := v.VisitParameterKind(parameter.ParameterKind())
		if newType != nil || newKind != nil {
			if newFormalParameters == nil {
				newFormalParameters = rtCopy(node.FormalParameters())
			}
			newFormalParameters[i] = FormalParameterElementMixinExtension_copyWith(parameter, nil, newKind, newType)
		}
	}
	v.ChangeVariance()
	if newNullability == nil && newReturnType == nil && newFormalParameters == nil {
		return nil
	}
	typeParameters, formalParameters, returnType, nullability := node.TypeParameters(), node.FormalParameters(), node.ReturnType(), node.NullabilitySuffix()
	if newTypeParameters != nil {
		typeParameters = newTypeParameters
	}
	if newFormalParameters != nil {
		formalParameters = newFormalParameters
	}
	if newReturnType != nil {
		returnType = newReturnType
	}
	if newNullability != nil {
		nullability = *newNullability
	}
	return NewFunctionTypeBuilder(formalParameters, nil, nullability, returnType, typeParameters)
}

func replacementVisitNamedTypeBuilder(v ReplacementVisitor, ta replacementTypeArguments, type_ NamedTypeBuilder) TypeImpl {
	newNullability := v.VisitNullability(type_)
	var parameters []TypeParameterElementImpl
	switch e := type_.Element().(type) {
	case InterfaceElementImpl:
		parameters = rtConvSlice[TypeParameterElementImpl, TypeParameterElement](e.TypeParameters())
	case TypeAliasElementImpl:
		parameters = rtConvSlice[TypeParameterElementImpl, TypeParameterElement](e.TypeParameters())
	}
	newArguments := ta.TypeArguments(parameters, type_.Arguments())
	if newArguments == nil && newNullability == nil {
		return nil
	}
	arguments, nullability := type_.Arguments(), type_.NullabilitySuffix()
	if newArguments != nil {
		arguments = newArguments
	}
	if newNullability != nil {
		nullability = *newNullability
	}
	return NewNamedTypeBuilder(arguments, type_.Element(), type_.Linker(), nil, nullability, type_.TypeSystem())
}

func replacementVisitRecordTypeBuilder(v ReplacementVisitor, type_ RecordTypeBuilder) TypeImpl {
	var newFieldTypes []DartType
	for i, fieldType := range type_.FieldTypes() {
		if newFieldType := rtAsNil[TypeImpl](fieldType.Accept(v)); newFieldType != nil {
			if newFieldTypes == nil {
				newFieldTypes = rtCopy(type_.FieldTypes())
			}
			newFieldTypes[i] = newFieldType
		}
	}
	newNullability := v.VisitNullability(type_)
	if newFieldTypes == nil && newNullability == nil {
		return nil
	}
	fieldTypes, nullability := type_.FieldTypes(), type_.NullabilitySuffix()
	if newFieldTypes != nil {
		fieldTypes = newFieldTypes
	}
	if newNullability != nil {
		nullability = *newNullability
	}
	return NewRecordTypeBuilder(fieldTypes, type_.Node(), nullability, type_.TypeSystem())
}

// nilIfNilType keeps a nil TypeImpl a nil any, as a Dart null visit result.
func nilIfNilType(t TypeImpl) any {
	if t == nil {
		return nil
	}
	return t
}

// nameKey keys a Dart String? map by value; nil gets a key no name can have.
func nameKey(name *string) string {
	if name == nil {
		return "\x00"
	}
	return *name
}

// orderedLibraryFragments is the keys of a library's fragment map in the
// library's fragment order, which is the order the Dart map was filled in.
func orderedLibraryFragments[V any](library LibraryElementImpl, m map[LibraryFragmentImpl]V) []LibraryFragmentImpl {
	var out []LibraryFragmentImpl
	for _, f := range library.Fragments() {
		if lf := f.(LibraryFragmentImpl); rtHasKey(m, lf) {
			out = append(out, lf)
		}
	}
	if len(out) != len(m) {
		panic("link: fragment map has a key outside the library")
	}
	return out
}

// varianceFromKeywordString is Variance.fromKeywordString.
func varianceFromKeywordString(keyword string) flow.Variance {
	switch keyword {
	case "in":
		return flow.Variance_contravariant
	case "inout":
		return flow.Variance_invariant
	case "out":
		return flow.Variance_covariant
	case "unrelated":
		return flow.Variance_unrelated
	}
	panic("Invalid keyword string for variance: " + keyword)
}

// Keep the linking-only base compatible with TypeImpl's display options.
type linkTypeBase struct{ LinkTypeBase }

func (b linkTypeBase) GetDisplayString(includePositionalParameterNames, preferTypeAlias, withNullability bool) string {
	return b.LinkTypeBase.GetDisplayString(preferTypeAlias, withNullability)
}
