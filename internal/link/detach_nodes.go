package link

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// detachRetainedNodes is the linker's in-memory part of detach_nodes.dart:
// retained syntax leaves its unit, and expressions a summary cannot hold become
// marker identifiers, as they read back from a summary.
func detachRetainedNodes(library LibraryElementImpl) {
	detach := func(value any) {
		if node, ok := value.(ast.Node); ok && !isNilNode(node) {
			ast.DetachFromUnit(node)
		}
	}
	detachMetadata := func(metadata Metadata) {
		for _, annotation := range metadata.Annotations() {
			node := annotation.(ElementAnnotationImpl).AnnotationAst()
			detach(node)
			if a, ok := node.(*ast.Annotation); ok && a != nil && a.Arguments() != nil {
				sanitizeArguments(a.Arguments())
			}
		}
	}
	var visit func(Fragment)
	visit = func(fragment Fragment) {
		detachMetadata(fragment.Metadata())
		switch f := fragment.(type) {
		case VariableFragmentImpl:
			detach(f.ConstantInitializer())
			if e, ok := f.ConstantInitializer().(ast.Expression); ok && !isNilNode(e) {
				if replacement := replaceNotSerializableExpression(e); replacement != e {
					f.SetConstantInitializer(replacement)
				}
			}
			if e, ok := f.Element().(VariableElementImpl); ok {
				e.ResetConstantInitializer()
			}
		case ConstructorFragmentImpl:
			for _, initializer := range f.ConstantInitializers() {
				detach(initializer)
				switch i := initializer.(type) {
				case *ast.AssertInitializer:
					i.SetCondition(replaceNotSerializableExpression(i.Condition()))
					if i.Message() != nil {
						i.SetMessage(replaceNotSerializableExpression(i.Message()))
					}
				case *ast.ConstructorFieldInitializer:
					i.SetExpression(replaceNotSerializableExpression(i.Expression()))
					ast.LinkNodeTokens(i)
				case *ast.RedirectingConstructorInvocation:
					sanitizeArguments(i.ArgumentList())
				case *ast.SuperConstructorInvocation:
					sanitizeArguments(i.ArgumentList())
					if f.IsOriginMixinApplication() {
						refreshMixinApplicationArguments(i.ArgumentList())
					}
				}
			}
		}
		for _, child := range fragment.Children() {
			visit(child)
		}
	}
	detachMetadata(library.Metadata())
	for _, fragment := range library.Internal().Fragments() {
		visit(fragment)
		for _, directive := range fragment.LibraryImports() {
			detachMetadata(directive.Metadata())
		}
		for _, directive := range fragment.LibraryExports() {
			detachMetadata(directive.Metadata())
		}
		for _, directive := range fragment.Parts() {
			detachMetadata(directive.Metadata())
		}
	}
}

const notSerializableName = "_notSerializableExpression"

// replaceNotSerializableExpression is not_serializable_nodes.dart: a constant
// initializer the summary cannot hold becomes a marker identifier.
func replaceNotSerializableExpression(node ast.Expression) ast.Expression {
	serializable := true
	ast.Walk(node, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.ForElement, *ast.FunctionExpression, *ast.PatternAssignment, *ast.SwitchExpression:
			serializable = false
		}
		return serializable
	})
	if serializable {
		return node
	}
	return ast.NewSimpleIdentifier(scanner.NewStringTokenImplFromString(scanner.TokenTypeString, notSerializableName, -1, nil))
}

// sanitizeArguments is _sanitizeArguments: each argument expression the summary
// cannot hold becomes the marker.
func sanitizeArguments(list *ast.ArgumentList) {
	arguments := list.Arguments()
	for i, argument := range arguments.Slice() {
		switch a := argument.(type) {
		case *ast.NamedArgument:
			a.SetArgumentExpression(replaceNotSerializableExpression(a.ArgumentExpression()))
		case ast.Expression:
			if r := replaceNotSerializableExpression(a); r != a {
				arguments.Set(i, r)
			}
		}
	}
}

// refreshMixinApplicationArguments gives each argument of a mixin application
// constructor's `super(...)` the final type of its parameter. The constructor
// is built before top-level inference, while a field formal's type may still be
// dynamic; the analyzer rebuilds it from the summary, after inference.
func refreshMixinApplicationArguments(list *ast.ArgumentList) {
	for _, argument := range list.Arguments().Slice() {
		if id, ok := argument.(*ast.SimpleIdentifier); ok {
			if p, ok := id.Element().(FormalParameterElementImpl); ok {
				if t, ok := p.Type().(TypeImpl); ok {
					id.SetStaticType(t)
				}
			}
		}
	}
}
