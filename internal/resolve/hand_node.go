package resolve

import (
	"reflect"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/flow"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// Methods of the analyzer's AST classes that call back into the resolver
// (ast.dart); postgen.py turns node.m(args) into m(node, args).

func recordStaticType(node ast.Expression, t DartType, resolver ResolverVisitor) {
	ty, _ := t.(TypeImpl)
	node.SetStaticType(ty)
	if ty != nil && ty.IsBottom() {
		if flow := resolver.FlowAnalysis().Flow(); flow != nil {
			flow.HandleExit()
		}
	}
}

func setPseudoExpressionStaticType(node ast.Expression, t DartType) {
	ty, _ := t.(TypeImpl)
	node.SetStaticType(ty)
}

func replaceWith(node ast.Node, newNode ast.Node) {
	if node == newNode {
		return
	}
	parent := node.Parent()
	if parent == nil {
		panic("The node is not a child of another node.")
	}
	parent.ReplaceChild(node, newNode)
}

// resolveExpression is ExpressionImpl.resolveExpression: resolver.visit<Kind>(node, contextType).
func resolveExpression(node ast.Expression, resolver ResolverVisitor, contextType TypeImpl) {
	if dispatchExpression(node, resolver, contextType) {
		return
	}
	m := reflect.ValueOf(resolver).MethodByName("Visit" + node.NodeKind().String())
	if !m.IsValid() {
		panic("resolve: no visit method for " + node.NodeKind().String())
	}
	m.Call([]reflect.Value{reflect.ValueOf(node), reflect.ValueOf(&contextType).Elem()})
}

// resolveElement is CollectionElementImpl.resolveElement.
func resolveElement(element ast.CollectionElement, resolver ResolverVisitor, context CollectionLiteralContext) {
	if e, ok := element.(ast.Expression); ok {
		var contextType TypeImpl
		if context != nil {
			contextType = context.ElementType()
			if contextType == nil {
				contextType = context.KeyType()
			}
		}
		if contextType == nil {
			contextType = UnknownInferredType_instance
		}
		resolver.AnalyzeExpression(e, NewSharedTypeSchemaView(contextType), false, false, false)
		return
	}
	if !dispatchElement(element, resolver, context) {
		m := reflect.ValueOf(resolver).MethodByName("Visit" + element.NodeKind().String())
		m.Call([]reflect.Value{reflect.ValueOf(element), reflect.ValueOf(&context).Elem()})
	}
	resolver.PushRewrite(nil)
}

// identifierElement is Identifier.element: a prefixed identifier's is its identifier's.
func identifierElement(id ast.Node) Element {
	switch n := id.(type) {
	case *ast.SimpleIdentifier:
		return n.Element()
	case *ast.PrefixedIdentifier:
		return n.Identifier().Element()
	}
	return nil
}

// thisOrAncestorOfType is AstNode.thisOrAncestorOfType<T>().
func thisOrAncestorOfType[T any](node ast.Node) T {
	for n := node; n != nil; n = n.Parent() {
		if t, ok := n.(T); ok {
			return t
		}
	}
	var zero T
	return zero
}

// inDeclarationContext is SimpleIdentifierImpl.inDeclarationContext.
func inDeclarationContext(id *ast.SimpleIdentifier) bool {
	switch p := id.Parent().(type) {
	case *ast.ImportDirective:
		return ast.Node(p.Prefix()) == ast.Node(id)
	case *ast.Label:
		switch p.Parent().(type) {
		case ast.Statement, ast.SwitchMember:
			return true
		}
	}
	return false
}

// ancestorCascade is SimpleIdentifierImpl.ancestorCascade.
func ancestorCascade(id *ast.SimpleIdentifier) *ast.CascadeExpression {
	if prev := id.Token().Previous; prev != nil && (prev.Type == scanner.TokenTypePeriodPeriod || prev.Type == scanner.TokenTypeQuestionPeriodPeriod) {
		return thisOrAncestorOfType[*ast.CascadeExpression](id)
	}
	return nil
}

// isInValueExpressionSlot is AstNodeImpl.isInValueExpressionSlot.
func isInValueExpressionSlot(parent ast.Node, child ast.Node) bool {
	switch p := parent.(type) {
	case *ast.Annotation, *ast.PrefixedIdentifier, *ast.MethodInvocation, *ast.PropertyAccess,
		*ast.InstanceCreationExpression, *ast.NamedType, *ast.ConstructorName,
		*ast.FunctionExpressionInvocation, *ast.ExtensionOverride, *ast.FunctionReference,
		*ast.ConstructorReference, *ast.TypeLiteral, *ast.TypeArgumentList, *ast.DotShorthandInvocation,
		*ast.DotShorthandPropertyAccess, *ast.DotShorthandConstructorInvocation, *ast.CommentReference:
		return false
	case *ast.ArgumentList:
		return true
	case *ast.NamedArgument:
		return ast.Node(p.ArgumentExpression()) == child
	case *ast.ListLiteral:
		return child != ast.Node(p.TypeArguments())
	case *ast.SetOrMapLiteral:
		return child != ast.Node(p.TypeArguments())
	case *ast.MapLiteralEntry:
		return ast.Node(p.Key()) == child || ast.Node(p.Value()) == child
	case *ast.VariableDeclaration:
		return ast.Node(p.Initializer()) == child
	case *ast.AssignmentExpression:
		return ast.Node(p.RightHandSide()) == child
	case *ast.BinaryExpression:
		return ast.Node(p.LeftOperand()) == child || ast.Node(p.RightOperand()) == child
	case *ast.ConditionalExpression:
		return ast.Node(p.Condition()) == child || ast.Node(p.ThenExpression()) == child || ast.Node(p.ElseExpression()) == child
	case *ast.ReturnStatement:
		return ast.Node(p.Expression()) == child
	case *ast.ExpressionStatement:
		return ast.Node(p.Expression()) == child
	case *ast.ExpressionFunctionBody:
		return ast.Node(p.Expression()) == child
	case *ast.ParenthesizedExpression:
		return ast.Node(p.Expression()) == child
	case *ast.InterpolationExpression:
		return ast.Node(p.Expression()) == child
	case *ast.FormalParameterDefaultClause:
		return ast.Node(p.Value()) == child
	case *ast.ConstructorFieldInitializer:
		return ast.Node(p.Expression()) == child
	case *ast.IndexExpression:
		return ast.Node(p.Target()) == child || ast.Node(p.Index()) == child
	case *ast.AsExpression:
		return ast.Node(p.Expression()) == child
	case *ast.IsExpression:
		return ast.Node(p.Expression()) == child
	case *ast.AwaitExpression:
		return ast.Node(p.Expression()) == child
	case *ast.CascadeExpression:
		return ast.Node(p.Target()) == child
	case *ast.PostfixExpression:
		if p.Operator().Type.IsIncrementOperator() {
			return false
		}
		return ast.Node(p.Operand()) == child
	case *ast.PrefixExpression:
		if p.Operator().Type.IsIncrementOperator() {
			return false
		}
		return ast.Node(p.Operand()) == child
	case *ast.IfStatement:
		return ast.Node(p.Expression()) == child
	case *ast.IfElement:
		return ast.Node(p.Expression()) == child || ast.Node(p.ThenElement()) == child || ast.Node(p.ElseElement()) == child
	case *ast.SpreadElement:
		return ast.Node(p.Expression()) == child
	case *ast.SwitchExpression:
		return ast.Node(p.Expression()) == child
	case *ast.SwitchExpressionCase:
		return ast.Node(p.Expression()) == child
	case *ast.RecordLiteral:
		return true
	case *ast.RecordLiteralNamedField:
		return ast.Node(p.FieldExpression()) == child
	case *ast.AdjacentStrings:
		return true
	case *ast.ThrowExpression:
		return ast.Node(p.Expression()) == child
	case *ast.AssertStatement:
		return ast.Node(p.Condition()) == child || ast.Node(p.Message()) == child
	case *ast.AssertInitializer:
		return ast.Node(p.Condition()) == child || ast.Node(p.Message()) == child
	}
	for _, e := range parent.ChildEntities() {
		if e.Node == child {
			return valueSlots[valueSlot{parent.NodeKind(), e.Name}]
		}
	}
	return false
}

// variablePattern is DartPatternImpl.variablePattern.
func variablePattern(p ast.DartPattern) ast.VariablePattern {
	switch n := p.(type) {
	case ast.VariablePattern:
		return n
	case *ast.CastPattern:
		return variablePattern(n.Pattern())
	case *ast.NullAssertPattern:
		return variablePattern(n.Pattern())
	case *ast.NullCheckPattern:
		return variablePattern(n.Pattern())
	case *ast.ParenthesizedPattern:
		return variablePattern(n.Pattern())
	}
	return nil
}

// omap is an ordered map of the syntax tree as the shared analyzer's map.
// ponytail: Go maps lose the insertion order; the analyzer only looks names up.
func omap[W any, V any](m *OrderedMap[string, V]) map[string]W {
	out := make(map[string]W, m.Len())
	for _, k := range m.Keys() {
		v := m.Get(k)
		out[k] = any(v).(W)
	}
	return out
}

// tryCast is the analyzer's Object.tryCast<T>(): v as a T, or the zero value.
func tryCast[T any](v any) T {
	t, _ := v.(T)
	return t
}
