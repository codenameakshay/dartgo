package constant

import (
	"math"
	"math/bits"
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// Extensions of the analyzer's AST and elements the evaluator uses.

func ExpressionImplExtension_typeOrThrow(e ast.Expression) TypeImpl {
	t := e.StaticType()
	if t == nil {
		panic("No type: " + e.ToSource())
	}
	return t
}

func ExpressionExtension_typeOrThrow(e ast.Expression) TypeImpl {
	return ExpressionImplExtension_typeOrThrow(e)
}

func TypeAnnotationExtension_typeOrThrow(t ast.TypeAnnotation) TypeImpl {
	ty := t.Type()
	if ty == nil {
		panic("No type")
	}
	return ty
}

func RecordTypeAnnotationExtension_fields(node *ast.RecordTypeAnnotation) []ast.RecordTypeAnnotationField {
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

func identifierElement(id ast.Identifier) Element {
	switch id := id.(type) {
	case *ast.SimpleIdentifier:
		return id.Element()
	case *ast.PrefixedIdentifier:
		return id.Element()
	}
	return nil
}

func prefixIsDeferred(e Element) bool {
	p, ok := e.(PrefixElement)
	if !ok || isNilNode(p) {
		return false
	}
	for _, f := range p.Fragments() {
		if f.(PrefixFragment).IsDeferred() {
			return true
		}
	}
	return false
}

// prefixedIsDeferred is PrefixedIdentifierImpl.isDeferred.
func prefixedIsDeferred(node *ast.PrefixedIdentifier) bool {
	return prefixIsDeferred(node.Prefix().Element())
}

// namedTypeIsDeferred is NamedTypeImpl.isDeferred.
func namedTypeIsDeferred(node *ast.NamedType) bool {
	if p := node.ImportPrefix(); p != nil {
		return prefixIsDeferred(p.Element())
	}
	return false
}

// declaredGet is DeclaredVariables.get: the -D value of name, or nil.
func declaredGet(dv DeclaredVariables, name string) *string {
	if m, ok := dv.(map[string]string); ok {
		if v, ok := m[name]; ok {
			return &v
		}
	}
	return nil
}

// constructorInitializers is ConstructorElementImpl.constantInitializers as nodes.
func constructorInitializers(c ConstructorElementImpl) []ast.ConstructorInitializer {
	var out []ast.ConstructorInitializer
	for _, i := range c.ConstantInitializers() {
		out = append(out, i.(ast.ConstructorInitializer))
	}
	return out
}

// ConstantContextForExpressionImpl is the analyzer's wrapper of a linked constant
// initializer; the Go linker keeps initializers under their declarations.
type ConstantContextForExpressionImpl = *constantContextForExpression

type constantContextForExpression struct{ ast.Node }

// recordTypeOf is the record type of a constant record literal's values.
func recordTypeOf(named *rtOrderedMap[string, CDartObjectImpl], positional []CDartObjectImpl) RecordTypeImpl {
	var namedFields []RecordTypeNamedFieldImpl
	for _, e := range named.Entries() {
		namedFields = append(namedFields, NewRecordTypeNamedFieldImpl(e.Key, e.Value.Type()))
	}
	var positionalFields []RecordTypePositionalFieldImpl
	for _, v := range positional {
		positionalFields = append(positionalFields, NewRecordTypePositionalFieldImpl(v.Type()))
	}
	return NewRecordTypeImpl(nil, namedFields, NullabilitySuffix_none, positionalFields)
}

func typedLiteralIsConst(node ast.TypedLiteral) bool {
	return node.(interface{ IsConst() bool }).IsConst()
}

func entityOffset(e SyntacticEntity) int {
	if t, ok := e.(*scanner.Token); ok {
		return t.Offset
	}
	return e.(ast.Node).Offset()
}

func entityLength(e SyntacticEntity) int {
	if t, ok := e.(*scanner.Token); ok {
		return t.Length()
	}
	return e.(ast.Node).Length()
}

// InvocationTarget is the part of type_instantiation_target.dart the evaluator uses.
type InvocationTarget interface {
	WrongNumberOfTypeArgumentsError(typeArgumentCount int, typeParameterCount int) LocatableDiagnostic
}

type invocationTargetExecutableElement struct{ element ExecutableElement }

func NewInvocationTargetExecutableElement(element ExecutableElement) InvocationTarget {
	return invocationTargetExecutableElement{element}
}

func (t invocationTargetExecutableElement) WrongNumberOfTypeArgumentsError(typeArgumentCount int, typeParameterCount int) LocatableDiagnostic {
	return WrongNumberOfTypeArgumentsElement.WithArguments()(t.element.DisplayName(), t.element.Kind().DisplayName(), typeArgumentCount, typeParameterCount)
}

type invocationTargetFunctionTypedExpression struct{ type_ FunctionTypeImpl }

func NewInvocationTargetFunctionTypedExpression(type_ FunctionTypeImpl) InvocationTarget {
	return invocationTargetFunctionTypedExpression{type_}
}

func (t invocationTargetFunctionTypedExpression) WrongNumberOfTypeArgumentsError(typeArgumentCount int, typeParameterCount int) LocatableDiagnostic {
	return WrongNumberOfTypeArgumentsFunction.WithArguments()(t.type_, typeArgumentCount, typeParameterCount)
}

// ToSetValue is DartObject.toSetValue as the element model reads it.
func (this *dartObjectImplObj) ToSetValue() map[DartObject]struct{} {
	s := this.self.ToSetValueRt()
	if s == nil {
		return nil
	}
	out := make(map[DartObject]struct{}, s.Len())
	for _, v := range s.Items() {
		out[v] = struct{}{}
	}
	return out
}

func isFinite(f float64) bool { return !math.IsInf(f, 0) && !math.IsNaN(f) }

// intBitLength is int.bitLength.
func intBitLength(n int) int {
	if n < 0 {
		n = ^n
	}
	return bits.Len64(uint64(n))
}

// DoubleToString is Dart's double.toString.
func DoubleToString(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0 && math.Signbit(f):
		return "-0.0"
	}
	if a := math.Abs(f); a == 0 || (a >= 1e-6 && a < 1e21) {
		s := strconv.FormatFloat(f, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}
	s := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, exp, _ := strings.Cut(s, "e")
	sign := exp[0]
	exp = strings.TrimLeft(exp[1:], "0")
	return mantissa + "e" + string(sign) + exp
}

// utf16Len is String.length.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// isConstNode is the node's isConst, where a detached constant initializer of
// the linker counts as a constant context: the analyzer wraps those in a
// ConstantContextForExpressionImpl, the Go linker leaves them without a parent.
func isConstNode(n interface {
	ast.Node
	IsConst() bool
}) bool {
	if n.IsConst() {
		return true
	}
	if c, ok := n.(*ast.InstanceCreationExpression); ok && c.Keyword() != nil {
		return false
	}
	for cur := n.Parent(); ; cur = cur.Parent() {
		if isNilNode(cur) {
			return true
		}
		switch cur.(type) {
		case *ast.ArgumentList, ast.Expression, *ast.ForElement, *ast.IfElement, *ast.InterpolationExpression,
			*ast.MapLiteralEntry, *ast.NamedArgument, *ast.RecordLiteralNamedField, *ast.NullAwareElement,
			*ast.SpreadElement:
		default:
			return false
		}
	}
}

// constructorErrorRange is ConstructorDeclarationImpl.errorRange.
func constructorErrorRange(node *ast.ConstructorDeclaration) sourceRange {
	var start, end span2
	if t := node.TypeName(); t != nil {
		start = span2{t.Offset(), t.End()}
	} else if k := node.NewKeyword(); k != nil {
		start = span2{k.Offset, k.End()}
	} else {
		k := node.FactoryKeyword()
		start = span2{k.Offset, k.End()}
	}
	end = start
	if n := node.Name(); n != nil {
		end = span2{n.Offset, n.End()}
	}
	return sourceRange{start.offset, end.end - start.offset}
}

type span2 struct{ offset, end int }

// classMembers is AstNodeNullableExtension.classMembers.
func classMembers(n ast.Node) []ast.ClassMember {
	switch n := n.(type) {
	case *ast.BlockClassBody:
		return n.Members().Slice()
	case *ast.BlockEnumBody:
		return n.Members().Slice()
	case *ast.ClassDeclaration:
		return classMembers(n.Body())
	case *ast.EnumDeclaration:
		return classMembers(n.Body())
	case *ast.ExtensionDeclaration:
		return classMembers(n.Body())
	case *ast.ExtensionTypeDeclaration:
		return classMembers(n.Body())
	case *ast.MixinDeclaration:
		return classMembers(n.Body())
	}
	return nil
}
