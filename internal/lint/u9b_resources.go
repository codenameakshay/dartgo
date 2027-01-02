package lint

import (
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bResources() {
	for _, code := range []*diagnostic.Code{codeCancelSubscriptions, codeCloseSinks} {
		define(code.Name, func(r *registry) {
			check := func(c *context, n ast.Node, e model.VariableElement, root ast.Node, field bool) {
				var methods []string
				if code == codeCancelSubscriptions {
					if implementsInterface(e.Type(), "StreamSubscription", "dart.async") {
						methods = append(methods, "cancel")
					}
				} else {
					if implementsInterface(e.Type(), "Socket", "dart.io") {
						methods = append(methods, "destroy")
					}
					if implementsInterface(e.Type(), "Sink", "dart.core") {
						methods = append(methods, "close")
					}
				}
				if len(methods) > 0 && !validResourceUse(root, n, e, methods, field) {
					c.report(code, n)
				}
			}
			checkList := func(c *context, n *ast.VariableDeclarationList, root ast.Node, field bool) {
				if root == nil {
					return
				}
				for _, v := range n.Variables().Slice() {
					if _, id := v.Initializer().(*ast.SimpleIdentifier); id && v.Equals() != nil {
						continue
					}
					if f := v.DeclaredFragment(); f != nil {
						if e, ok := f.Element().(model.VariableElement); ok {
							check(c, v, e, root, field)
						}
					}
				}
			}
			on(r, func(c *context, n *ast.VariableDeclarationStatement) {
				checkList(c, n.Variables(), ancestor[ast.FunctionBody](n), false)
			})
			on(r, func(c *context, n *ast.FieldDeclaration) { checkList(c, n.Fields(), c.file.Unit, true) })
			if !sdkver.Before(3, 12, 0) {
				// Before Dart 3.12, primary constructors were not checked.
				on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
					if _, ext := n.Parent().(*ast.ExtensionTypeDeclaration); ext {
						return
					}
					for _, p := range n.FormalParameters().Parameters().Slice() {
						if f := p.DeclaredFragment(); f != nil {
							if e, ok := f.Element().(model.FieldFormalParameterElement); ok && e.IsDeclaring() && e.Field() != nil {
								check(c, p, e.Field(), c.file.Unit, true)
							}
						}
					}
				})
			}
		})
	}
}

func validResourceUse(root, declaration ast.Node, e model.VariableElement, methods []string, field bool) bool {
	valid := false
	matches := func(el model.Element) bool { return canonical(el) == e.BaseElement() }
	idMatches := func(n ast.Node) bool { id, ok := n.(*ast.SimpleIdentifier); return ok && matches(id.Element()) }
	ast.Walk(root, func(n ast.Node) bool {
		if valid {
			return false
		}
		switch n := n.(type) {
		case *ast.AssignmentExpression:
			if rhs, ok := n.RightHandSide().(*ast.SimpleIdentifier); ok {
				valid = matches(n.WriteElement()) || n.WriteElement() == nil && matches(rhs.Element())
				if left, ok := n.LeftHandSide().(*ast.PropertyAccess); ok && left.PropertyName().Name() == e.DisplayName() {
					valid = true
				}
			}
		case *ast.ConstructorFieldInitializer:
			valid = n.FieldName().Element() == e
		case *ast.FieldFormalParameter:
			if field && n.DeclaredFragment() != nil {
				if p, ok := n.DeclaredFragment().Element().(model.FieldFormalParameterElement); ok {
					valid = p.Field() == e
				}
			}
		case *ast.MethodInvocation:
			target := n.RealTarget()
			if slices.Contains(methods, n.MethodName().Name()) {
				valid = idMatches(target)
				switch target := target.(type) {
				case *ast.PostfixExpression:
					valid = valid || idMatches(target.Operand())
				case *ast.PropertyAccess:
					if _, self := target.RealTarget().(*ast.ThisExpression); self {
						valid = valid || matches(target.PropertyName().Element())
					}
				}
				if target != nil {
					for a := n.Parent(); a != nil; a = a.Parent() {
						if a == declaration {
							valid = true
							break
						}
					}
				}
			}
			if id, ok := target.(*ast.SimpleIdentifier); ok && id.Element() != e {
				valid = valid || matches(id.Element())
			}
			for _, arg := range n.ArgumentList().Arguments().Slice() {
				if id, ok := arg.(*ast.SimpleIdentifier); ok && id.Element() == e {
					valid = true
				}
			}
		case *ast.PrefixedIdentifier:
			valid = n.Prefix().Element() == e && slices.Contains(methods, n.Identifier().Name())
		case *ast.ReturnStatement:
			valid = !field && idMatches(n.Expression())
		}
		return !valid
	})
	return valid
}
