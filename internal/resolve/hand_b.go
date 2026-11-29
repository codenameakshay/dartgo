package resolve

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// shouldIgnoreUndefinedIdentifier is LibraryFragmentImpl.shouldIgnoreUndefinedIdentifier.
func shouldIgnoreUndefinedIdentifier(f LibraryFragmentImpl, node ast.Identifier) bool {
	if p, ok := node.(*ast.PrefixedIdentifier); ok {
		prefix := p.Prefix().Name()
		return f.ShouldIgnoreUndefined(p.Identifier().Name(), &prefix)
	}
	return f.ShouldIgnoreUndefined(node.(*ast.SimpleIdentifier).Name(), nil)
}

// shouldIgnoreUndefinedNamedType is LibraryFragmentImpl.shouldIgnoreUndefinedNamedType.
func shouldIgnoreUndefinedNamedType(f LibraryFragmentImpl, node *ast.NamedType) bool {
	var prefix *string
	if p := node.ImportPrefix(); p != nil {
		s := p.Name().Lexeme()
		prefix = &s
	}
	return f.ShouldIgnoreUndefined(node.Name().Lexeme(), prefix)
}

// isMethodReferenceExpression is `node is MethodReferenceExpression`.
func isMethodReferenceExpression(node any) bool {
	switch node.(type) {
	case *ast.AssignmentExpression, *ast.BinaryExpression, *ast.ImplicitCallReference, *ast.IndexExpression, *ast.PostfixExpression, *ast.PrefixExpression:
		return true
	}
	return false
}

// entityOffset and entityEnd are SyntacticEntity.offset and .end for a node or token.
func entityOffset(e any) int {
	if t, ok := e.(*scanner.Token); ok {
		return t.Offset
	}
	return e.(ast.Node).Offset()
}

func entityEnd(e any) int {
	if t, ok := e.(*scanner.Token); ok {
		return t.End()
	}
	return e.(ast.Node).End()
}

// nonNullParameterFragments is FormalParameterList.parameterFragments.nonNulls.
func nonNullParameterFragments(list *ast.FormalParameterList) []FormalParameterFragment {
	var out []FormalParameterFragment
	for _, p := range list.Parameters().Slice() {
		if f := p.DeclaredFragment(); f != nil {
			out = append(out, f)
		}
	}
	return out
}

// invocationFunction is InvocationExpression.function.
func invocationFunction(n ast.Node) ast.Expression {
	switch n := n.(type) {
	case *ast.MethodInvocation:
		return n.MethodName()
	case *ast.FunctionExpressionInvocation:
		return n.Function()
	case *ast.DotShorthandInvocation:
		return n.MemberName()
	case *ast.DotShorthandConstructorInvocation:
		return n.ConstructorName()
	}
	panic("resolve: not an invocation expression")
}

// argumentCorrespondingParameter is ArgumentImpl.correspondingParameter.
func argumentCorrespondingParameter(argument ast.Argument) InternalFormalParameterElement {
	switch parent := argument.Parent().(type) {
	case *ast.ArgumentList:
		ps := parent.CorrespondingStaticParameters()
		args := parent.Arguments().Slice()
		if ps == nil || len(ps) != len(args) {
			return nil
		}
		for i, a := range args {
			if a == argument {
				return ps[i]
			}
		}
	case *ast.IndexExpression:
		if ast.Node(parent.Index()) != ast.Node(argument) {
			return nil
		}
		var element Element
		if parent.Element() != nil {
			element = parent.Element()
		}
		if c, ok := parent.Parent().(interface {
			WriteElement() Element
			ReadElement() Element
		}); ok {
			element = c.WriteElement()
			if element == nil {
				element = c.ReadElement()
			}
		}
		return firstParameter(element, 0)
	case *ast.BinaryExpression:
		if ast.Node(parent.RightOperand()) != ast.Node(argument) || parent.StaticInvokeType() == nil {
			return nil
		}
		if ps := parent.StaticInvokeType().FormalParameters(); len(ps) > 0 {
			p, _ := ps[0].(InternalFormalParameterElement)
			return p
		}
	case *ast.AssignmentExpression:
		if ast.Node(parent.RightHandSide()) != ast.Node(argument) {
			return nil
		}
		var element Element
		if parent.Operator().Type != scanner.TokenTypeEq {
			if parent.Element() != nil {
				element = parent.Element()
			}
		} else {
			element = parent.WriteElement()
		}
		if parent.Operator().Type == scanner.TokenTypeEq {
			if _, ok := parent.LeftHandSide().(*ast.IndexExpression); ok {
				if e, ok := element.(ExecutableElement); ok && e != nil && len(e.FormalParameters()) != 2 {
					return nil
				}
				return firstParameter(element, 1)
			}
		}
		return firstParameter(element, 0)
	case *ast.PrefixExpression:
		if parent.Element() != nil {
			return firstParameter(parent.Element(), 0)
		}
	case *ast.PostfixExpression:
		if parent.Element() != nil {
			return firstParameter(parent.Element(), 0)
		}
	}
	return nil
}

// firstParameter is element.formalParameters[i] when element is executable and has one.
func firstParameter(element Element, i int) InternalFormalParameterElement {
	e, ok := element.(ExecutableElement)
	if !ok || e == nil {
		return nil
	}
	ps := e.FormalParameters()
	if len(ps) <= i {
		return nil
	}
	p, _ := ps[i].(InternalFormalParameterElement)
	return p
}

// typesOrThrow is typeArguments.map((a) => a.typeOrThrow).toList().
func typesOrThrow(arguments *ast.NodeList[ast.TypeAnnotation]) []TypeImpl {
	out := make([]TypeImpl, arguments.Len())
	for i, a := range arguments.Slice() {
		out[i] = TypeAnnotationImplExtension_typeOrThrow(a)
	}
	return out
}

// parameterMapKeys is the keys of _computeParameterMap(parameters) in the Dart
// map's insertion order.
func parameterMapKeys(parameters []FormalParameterElement) []any {
	var keys []any
	seen := map[any]bool{}
	unnamed := 0
	for _, p := range parameters {
		var key any
		if p.IsNamed() {
			key = ""
			if n := p.Name(); n != nil {
				key = *n
			}
		} else {
			key = unnamed
			unnamed++
		}
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys
}
