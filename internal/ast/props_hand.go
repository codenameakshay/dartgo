// Hand-maintained companion of props_g.go: the property getters whose Dart bodies
// are not plain expressions over the node's fields, ported from pkg/analyzer's
// ast.dart, and the helpers the generated code calls.

package ast

import (
	"math"
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// PropKind says how a Prop value is printed.
type PropKind int

const (
	PropBool PropKind = iota
	PropInt
	PropBits
	PropText
	PropEnum
)

// Prop is one builder-determined property of a node.
type Prop struct {
	Name string
	Kind PropKind
	Bool bool
	Int  *int
	Bits uint64
	Text string
}

func propBool(name string, v bool) Prop { return Prop{Name: name, Kind: PropBool, Bool: v} }

func propInt(name string, v *int) Prop { return Prop{Name: name, Kind: PropInt, Int: v} }

func propBits(name string, v float64) Prop {
	return Prop{Name: name, Kind: PropBits, Text: strconv.FormatUint(math.Float64bits(v), 16)}
}

func propText(name string, v string) Prop { return Prop{Name: name, Kind: PropText, Text: v} }

func propEnum(name string, v string) Prop { return Prop{Name: name, Kind: PropEnum, Text: v} }

// Name is the name of the Dart ParameterKind constant.
func (k ParameterKind) Name() string {
	switch k {
	case ParameterKindRequired:
		return "REQUIRED"
	case ParameterKindPositional:
		return "POSITIONAL"
	case ParameterKindNamedRequired:
		return "NAMED_REQUIRED"
	}
	return "NAMED"
}

func isType[T any](x any) bool {
	_, ok := x.(T)
	return ok
}

func nodeIsSynthetic(n Node) bool {
	if s, ok := n.(interface{ propIsSynthetic() bool }); ok {
		return s.propIsSynthetic()
	}
	return false
}

func isConstKeyword(t *scanner.Token) bool { return t != nil && t.Keyword() == scanner.KeywordConst }

func ancestorCascade(n Node) *CascadeExpression {
	for a := n.Parent(); a != nil; a = a.Parent() {
		if c, ok := a.(*CascadeExpression); ok {
			return c
		}
	}
	panic("no ancestor cascade")
}

func isNullAwareToken(t *scanner.Token) bool {
	return t.Type == scanner.TokenTypeQuestionPeriod || t.Type == scanner.TokenTypeQuestionPeriodPeriod
}

func handAnonymousMethodInvocation_isNullAware(n *AnonymousMethodInvocation) bool {
	if n.propIsCascaded() {
		return ancestorCascade(n).propIsNullAware()
	}
	return isNullAwareToken(n.operator)
}

func handMethodInvocation_isNullAware(n *MethodInvocation) bool {
	if n.propIsCascaded() {
		return ancestorCascade(n).propIsNullAware()
	}
	return n.operator != nil && isNullAwareToken(n.operator)
}

func handPropertyAccess_isNullAware(n *PropertyAccess) bool {
	if n.propIsCascaded() {
		return ancestorCascade(n).propIsNullAware()
	}
	return isNullAwareToken(n.operator)
}

func handIndexExpression_isNullAware(n *IndexExpression) bool {
	if n.propIsCascaded() {
		return ancestorCascade(n).propIsNullAware()
	}
	return n.question != nil ||
		(n.leftBracket.Type == scanner.TokenTypeOpenSquareBracket &&
			n.period != nil &&
			n.period.Type == scanner.TokenTypeQuestionPeriodPeriod)
}

func handCascadeExpression_isNullAware(n *CascadeExpression) bool {
	return n.target.EndToken().Next.Type == scanner.TokenTypeQuestionPeriodPeriod
}

func handExtensionOverride_isNullAware(n *ExtensionOverride) bool {
	next := n.argumentList.EndToken().Next.Type
	return next == scanner.TokenTypeQuestionPeriod || next == scanner.TokenTypeQuestion
}

func handConstructorDeclaration_isComplete(n *ConstructorDeclaration) bool {
	if n.externalKeyword != nil {
		return true
	}
	if !isType[*EmptyFunctionBody](n.body) {
		return true
	}
	if n.redirectedConstructor != nil || len(n.initializers.elems) != 0 {
		return true
	}
	for _, p := range n.parameters.parameters.elems {
		if isType[*FieldFormalParameter](p) || isType[*SuperFormalParameter](p) {
			return true
		}
	}
	return false
}

func handConstructorDeclaration_isTrivial(n *ConstructorDeclaration) bool {
	return n.redirectedConstructor == nil &&
		len(n.parameters.parameters.elems) == 0 &&
		len(n.initializers.elems) == 0 &&
		isType[*EmptyFunctionBody](n.body) &&
		n.externalKeyword == nil
}

func handPrimaryConstructorDeclaration_isTrivial(n *PrimaryConstructorDeclaration) bool {
	if !n.formalParameters.parameters.IsEmpty() {
		return false
	}
	var body Node
	switch p := n.Parent().(type) {
	case *ClassDeclaration:
		body = p.body
	case *EnumDeclaration:
		body = p.body
	case *ExtensionTypeDeclaration:
		body = p.body
	}
	if members, ok := body.(interface{ Members() *NodeList[ClassMember] }); ok {
		for _, member := range members.Members().Slice() {
			if constructor, ok := member.(*PrimaryConstructorBody); ok {
				return constructor.initializers.IsEmpty() && isType[*EmptyFunctionBody](constructor.body)
			}
		}
	}
	return true
}

func handFunctionDeclaration_isComplete(n *FunctionDeclaration) bool {
	return n.externalKeyword != nil || !isType[*EmptyFunctionBody](n.functionExpression.body)
}

func handMethodDeclaration_isAbstract(n *MethodDeclaration) bool {
	body, ok := n.body.(*EmptyFunctionBody)
	return n.externalKeyword == nil && ok && !body.semicolon.IsSynthetic()
}

// handExpression_inConstantContext is ExpressionImpl.constantContext(includeSelf: false) != null.
func handExpression_inConstantContext(n Node) bool {
	for cur := n.Parent(); cur != nil; cur = cur.Parent() {
		switch c := cur.(type) {
		case *Annotation, *EnumConstantArguments, *SwitchCase:
			return true
		case *ConstantPattern:
			return c.constKeyword != nil
		case *DotShorthandConstructorInvocation:
			if c.constKeyword != nil {
				return true
			}
		case *InstanceCreationExpression:
			if isConstKeyword(c.keyword) {
				return true
			}
		case *RecordLiteral:
			if c.constKeyword != nil {
				return true
			}
		case *ListLiteral:
			if c.constKeyword != nil {
				return true
			}
		case *SetOrMapLiteral:
			if c.constKeyword != nil {
				return true
			}
		case *VariableDeclarationList:
			return isConstKeyword(c.keyword)
		case *ArgumentList, Expression, *ForElement, *IfElement, *InterpolationExpression,
			*MapLiteralEntry, *NamedArgument, *RecordLiteralNamedField, *NullAwareElement,
			*SpreadElement, *VariableDeclaration:
		default:
			return false
		}
	}
	// The analyzer puts a linked initializer, which left its unit, in a
	// ConstantContextForExpressionImpl. The linker leaves it without a parent instead.
	return true
}

func handInstanceCreationExpression_isConst(n *InstanceCreationExpression) bool {
	if n.keyword != nil {
		return n.keyword.Keyword() == scanner.KeywordConst
	}
	return n.propInConstantContext()
}

func handIntegerLiteral_immediatelyNegated(n *IntegerLiteral) bool {
	p, ok := n.Parent().(*PrefixExpression)
	return ok && p.operator.Type == scanner.TokenTypeMinus
}

func handSimpleIdentifier_isQualified(n *SimpleIdentifier) bool {
	switch p := n.Parent().(type) {
	case *PrefixedIdentifier:
		return p.identifier == n
	case *PropertyAccess:
		return p.propertyName == n
	case *ConstructorName:
		return p.name == n
	case *MethodInvocation:
		if p.methodName != n {
			return false
		}
		return p.propIsCascaded() || p.target != nil
	}
	return false
}

func handVariableDeclaration_isConst(n *VariableDeclaration) bool {
	p, ok := n.Parent().(*VariableDeclarationList)
	return ok && p.propIsConst()
}

func handVariableDeclaration_isFinal(n *VariableDeclaration) bool {
	p, ok := n.Parent().(*VariableDeclarationList)
	return ok && p.propIsFinal()
}

func handVariableDeclaration_isLate(n *VariableDeclaration) bool {
	p, ok := n.Parent().(*VariableDeclarationList)
	return ok && p.propIsLate()
}

// lexemeFlags is the part of StringLexemeHelper(lexeme, isFirst: true) that reads the quotes.
func lexemeFlags(lexeme string) (raw, single, multi bool) {
	start := 0
	if strings.HasPrefix(lexeme, "r") {
		raw = true
		start++
	}
	switch {
	case strings.HasPrefix(lexeme[start:], "'''"):
		return raw, true, true
	case strings.HasPrefix(lexeme[start:], `"""`):
		return raw, false, true
	case start < len(lexeme) && lexeme[start] == '\'':
		return raw, true, false
	}
	return raw, false, false
}

func firstContentsLexeme(n *StringInterpolation) string {
	return n.elements.elems[0].(*InterpolationString).contents.Lexeme()
}

func handSimpleStringLiteral_isRaw(n *SimpleStringLiteral) bool {
	r, _, _ := lexemeFlags(n.literal.Lexeme())
	return r
}

func handSimpleStringLiteral_isSingleQuoted(n *SimpleStringLiteral) bool {
	_, s, _ := lexemeFlags(n.literal.Lexeme())
	return s
}

func handSimpleStringLiteral_isMultiline(n *SimpleStringLiteral) bool {
	_, _, m := lexemeFlags(n.literal.Lexeme())
	return m
}

func handStringInterpolation_isSingleQuoted(n *StringInterpolation) bool {
	_, s, _ := lexemeFlags(firstContentsLexeme(n))
	return s
}

func handStringInterpolation_isMultiline(n *StringInterpolation) bool {
	_, _, m := lexemeFlags(firstContentsLexeme(n))
	return m
}

func handDotShorthandConstructorInvocation_isConst(n *DotShorthandConstructorInvocation) bool {
	return n.constKeyword != nil || handExpression_inConstantContext(n)
}

func handExpressionStatement_isSynthetic(n *ExpressionStatement) bool {
	return nodeIsSynthetic(n.expression)
}

func handIndexExpression_isCascaded(n *IndexExpression) bool { return n.target == nil }

func handInstanceCreationExpression_isImplicit(n *InstanceCreationExpression) bool {
	return n.keyword == nil
}

func handPrimaryConstructorDeclaration_isComplete(n *PrimaryConstructorDeclaration) bool {
	var classBody Node
	switch p := n.Parent().(type) {
	case *ClassDeclaration:
		classBody = p.body
	case *EnumDeclaration:
		classBody = p.body
	case *ExtensionTypeDeclaration:
		return true
	}
	if members, ok := classBody.(interface{ Members() *NodeList[ClassMember] }); ok {
		for _, member := range members.Members().Slice() {
			if body, ok := member.(*PrimaryConstructorBody); ok {
				if _, empty := body.body.(*EmptyFunctionBody); !empty {
					return true
				}
				if !body.initializers.IsEmpty() {
					return true
				}
				break
			}
		}
	}
	for _, param := range n.formalParameters.parameters.Slice() {
		switch p := param.(type) {
		case *FieldFormalParameter, *SuperFormalParameter:
			return true
		case *RegularFormalParameter:
			if p.FinalOrVarKeyword() != nil {
				return true
			}
		}
	}
	return false
}

func handRegularFormalParameter_isDeclaringFieldTypeInferred(n *RegularFormalParameter) bool {
	if n.declaredFragment == nil {
		return false
	}
	param, ok := n.declaredFragment.Element().(model.FieldFormalParameterElement)
	if !ok || !param.IsDeclaring() {
		return false
	}
	field := param.Field()
	if inferred, ok := field.(interface{ IsTypeInferredFromInitializer() bool }); ok && inferred.IsTypeInferredFromInitializer() {
		return true
	}
	// The override flag is introduced by the 3.14 element-model port.
	inferred, ok := field.(interface{ IsTypeInferredFromOverride() bool })
	return ok && inferred.IsTypeInferredFromOverride()
}
