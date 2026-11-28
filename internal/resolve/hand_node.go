//go:build resolvewip

package resolve

import (
	"reflect"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/flow"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// Methods of the analyzer's AST classes that call back into the resolver
// (ast.dart); postgen.py turns node.m(args) into m(node, args).

var droppedDiagnostic = DiagnosticWithoutArguments{Code: "unknown"}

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
	m := reflect.ValueOf(resolver).MethodByName("Visit" + element.NodeKind().String())
	m.Call([]reflect.Value{reflect.ValueOf(element), reflect.ValueOf(&context).Elem()})
	resolver.PushRewrite(nil)
}
