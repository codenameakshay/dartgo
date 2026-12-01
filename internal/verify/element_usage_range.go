package verify

import . "github.com/codenameakshay/dartgo/internal/model"

type elementUsageKind uint8

const (
	elementUsageExplicit elementUsageKind = iota
	elementUsageImplicitSuper
	elementUsageImplicitType
)

// V1 nodes retain the syntax needed by V2's explicit usageRange arguments.
func elementUsageRange(element Element, node ASTAstNode, fallback SyntacticEntity) (SyntacticEntity, elementUsageKind) {
	between := func(start, end SyntacticEntity) SourceRange {
		return NewSourceRange(nodeOffset(start), nodeEnd(end)-nodeOffset(start))
	}
	switch n := node.(type) {
	case ConstructorDeclaration:
		return nodeErrorRange(n), elementUsageImplicitSuper
	case DotShorthandConstructorInvocation:
		if rtIs[InterfaceElement](element) {
			return between(n.Period(), n.ConstructorName().Name()), elementUsageImplicitType
		}
		return n.ConstructorName().Name(), elementUsageExplicit
	case DotShorthandInvocation:
		if rtIs[InterfaceElement](element) {
			return between(n.Period(), n.MemberName()), elementUsageImplicitType
		}
		return n.MemberName(), elementUsageExplicit
	case DotShorthandPropertyAccess:
		if rtIs[InterfaceElement](element) {
			return between(n.Period(), n.PropertyName()), elementUsageImplicitType
		}
		return n.PropertyName(), elementUsageExplicit
	case AssignmentExpression:
		return n.Operator(), elementUsageExplicit
	case BinaryExpression:
		return n.Operator(), elementUsageExplicit
	case PrefixExpression:
		return n.Operator(), elementUsageExplicit
	case PostfixExpression:
		return n.Operator(), elementUsageExplicit
	case MethodInvocation:
		return n.MethodName(), elementUsageExplicit
	case SuperConstructorInvocation:
		end := SyntacticEntity(n.SuperKeyword())
		if n.ConstructorName() != nil {
			end = n.ConstructorName()
		}
		return between(n.SuperKeyword(), end), elementUsageExplicit
	case RedirectingConstructorInvocation:
		end := SyntacticEntity(n.ThisKeyword())
		if n.ConstructorName() != nil {
			end = n.ConstructorName()
		}
		return between(n.ThisKeyword(), end), elementUsageExplicit
	}
	return fallback, elementUsageExplicit
}
