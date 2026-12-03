package resolve

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// Static dispatch for resolveExpression, resolveElement and resolveBody: the
// analyzer's node.resolveX(resolver, ...) double dispatch. Each returns false (or
// ok false) for a kind it does not list, and the caller falls back to reflection.

func dispatchExpression(node ast.Expression, resolver ResolverVisitor, contextType TypeImpl) bool {
	switch node.NodeKind() {
	case ast.KindAdjacentStrings:
		resolver.VisitAdjacentStrings(node.(AdjacentStringsImpl), contextType)
	case ast.KindAnonymousMethodInvocation:
		resolver.VisitAnonymousMethodInvocation(node.(AnonymousMethodInvocationImpl), contextType)
	case ast.KindAsExpression:
		resolver.VisitAsExpression(node.(AsExpressionImpl), contextType)
	case ast.KindAssignmentExpression:
		resolver.VisitAssignmentExpression(node.(AssignmentExpression), contextType)
	case ast.KindAwaitExpression:
		resolver.VisitAwaitExpression(node.(AwaitExpressionImpl), contextType)
	case ast.KindBinaryExpression:
		resolver.VisitBinaryExpression(node.(BinaryExpression), contextType)
	case ast.KindBooleanLiteral:
		resolver.VisitBooleanLiteral(node.(BooleanLiteralImpl), contextType)
	case ast.KindCascadeExpression:
		resolver.VisitCascadeExpression(node.(CascadeExpressionImpl), contextType)
	case ast.KindConditionalExpression:
		resolver.VisitConditionalExpression(node.(ConditionalExpressionImpl), contextType)
	case ast.KindConstructorReference:
		resolver.VisitConstructorReference(node.(ConstructorReferenceImpl), contextType)
	case ast.KindDotShorthandConstructorInvocation:
		resolver.VisitDotShorthandConstructorInvocation(node.(DotShorthandConstructorInvocationImpl), contextType)
	case ast.KindDotShorthandInvocation:
		resolver.VisitDotShorthandInvocation(node.(DotShorthandInvocationImpl), contextType)
	case ast.KindDotShorthandPropertyAccess:
		resolver.VisitDotShorthandPropertyAccess(node.(DotShorthandPropertyAccessImpl), contextType)
	case ast.KindDoubleLiteral:
		resolver.VisitDoubleLiteral(node.(DoubleLiteral), contextType)
	case ast.KindExtensionOverride:
		resolver.VisitExtensionOverride(node.(ExtensionOverrideImpl), contextType)
	case ast.KindFunctionExpression:
		resolver.VisitFunctionExpression(node.(FunctionExpressionImpl), contextType)
	case ast.KindFunctionExpressionInvocation:
		resolver.VisitFunctionExpressionInvocation(node.(FunctionExpressionInvocationImpl), contextType)
	case ast.KindFunctionReference:
		resolver.VisitFunctionReference(node.(FunctionReferenceImpl), contextType)
	case ast.KindImplicitCallReference:
		resolver.VisitImplicitCallReference(node.(ImplicitCallReferenceImpl), contextType)
	case ast.KindIndexExpression:
		resolver.VisitIndexExpression(node.(IndexExpressionImpl), contextType)
	case ast.KindInstanceCreationExpression:
		resolver.VisitInstanceCreationExpression(node.(InstanceCreationExpressionImpl), contextType)
	case ast.KindIntegerLiteral:
		resolver.VisitIntegerLiteral(node.(IntegerLiteral), contextType)
	case ast.KindIsExpression:
		resolver.VisitIsExpression(node.(IsExpressionImpl), contextType)
	case ast.KindListLiteral:
		resolver.VisitListLiteral(node.(ListLiteralImpl), contextType)
	case ast.KindMethodInvocation:
		resolver.VisitMethodInvocation(node.(MethodInvocationImpl), contextType)
	case ast.KindNullLiteral:
		resolver.VisitNullLiteral(node.(NullLiteral), contextType)
	case ast.KindParenthesizedExpression:
		resolver.VisitParenthesizedExpression(node.(ParenthesizedExpressionImpl), contextType)
	case ast.KindPatternAssignment:
		resolver.VisitPatternAssignment(node.(PatternAssignmentImpl), contextType)
	case ast.KindPostfixExpression:
		resolver.VisitPostfixExpression(node.(PostfixExpressionImpl), contextType)
	case ast.KindPrefixedIdentifier:
		resolver.VisitPrefixedIdentifier(node.(PrefixedIdentifierImpl), contextType)
	case ast.KindPrefixExpression:
		resolver.VisitPrefixExpression(node.(PrefixExpression), contextType)
	case ast.KindPropertyAccess:
		resolver.VisitPropertyAccess(node.(PropertyAccessImpl), contextType)
	case ast.KindRecordLiteral:
		resolver.VisitRecordLiteral(node.(RecordLiteralImpl), contextType)
	case ast.KindRethrowExpression:
		resolver.VisitRethrowExpression(node.(RethrowExpression), contextType)
	case ast.KindSetOrMapLiteral:
		resolver.VisitSetOrMapLiteral(node.(SetOrMapLiteral), contextType)
	case ast.KindSimpleIdentifier:
		resolver.VisitSimpleIdentifier(node.(ASTSimpleIdentifierImpl), contextType)
	case ast.KindSimpleStringLiteral:
		resolver.VisitSimpleStringLiteral(node.(SimpleStringLiteral), contextType)
	case ast.KindStringInterpolation:
		resolver.VisitStringInterpolation(node.(StringInterpolation), contextType)
	case ast.KindSuperExpression:
		resolver.VisitSuperExpression(node.(SuperExpression), contextType)
	case ast.KindSwitchExpression:
		resolver.VisitSwitchExpression(node.(SwitchExpressionImpl), contextType)
	case ast.KindSymbolLiteral:
		resolver.VisitSymbolLiteral(node.(SymbolLiteral), contextType)
	case ast.KindThisExpression:
		resolver.VisitThisExpression(node.(ThisExpression), contextType)
	case ast.KindThrowExpression:
		resolver.VisitThrowExpression(node.(ThrowExpressionImpl), contextType)
	case ast.KindTypeLiteral:
		resolver.VisitTypeLiteral(node.(TypeLiteralImpl), contextType)
	default:
		return false
	}
	return true
}

func dispatchElement(node ast.CollectionElement, resolver ResolverVisitor, context CollectionLiteralContext) bool {
	switch node.NodeKind() {
	case ast.KindForElement:
		resolver.VisitForElement(node.(ForElementImpl), context)
	case ast.KindIfElement:
		resolver.VisitIfElement(node.(IfElementImpl), context)
	case ast.KindMapLiteralEntry:
		resolver.VisitMapLiteralEntry(node.(MapLiteralEntryImpl), context)
	case ast.KindNullAwareElement:
		resolver.VisitNullAwareElement(node.(NullAwareElementImpl), context)
	case ast.KindSpreadElement:
		resolver.VisitSpreadElement(node.(SpreadElementImpl), context)
	default:
		return false
	}
	return true
}

func dispatchBody(node ast.Node, resolver ResolverVisitor, imposedType TypeImpl) (TypeImpl, bool) {
	var t TypeImpl
	switch node.NodeKind() {
	case ast.KindAnonymousBlockBody:
		t = resolver.VisitAnonymousBlockBody(node.(AnonymousBlockBodyImpl), imposedType)
	case ast.KindAnonymousExpressionBody:
		t = resolver.VisitAnonymousExpressionBody(node.(AnonymousExpressionBodyImpl), imposedType)
	case ast.KindBlockFunctionBody:
		t = resolver.VisitBlockFunctionBody(node.(BlockFunctionBodyImpl), imposedType)
	case ast.KindEmptyFunctionBody:
		t = resolver.VisitEmptyFunctionBody(node.(EmptyFunctionBody), imposedType)
	case ast.KindExpressionFunctionBody:
		t = resolver.VisitExpressionFunctionBody(node.(ExpressionFunctionBodyImpl), imposedType)
	case ast.KindNativeFunctionBody:
		t = resolver.VisitNativeFunctionBody(node.(NativeFunctionBodyImpl), imposedType)
	default:
		return nil, false
	}
	return t, true
}
