package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerSdk314Rules() {
	define(codeFutureSyncValue.Name, func(r *registry) {
		check := func(c *context, name *scanner.Token, instance model.DartType, args *ast.ArgumentList) {
			if c.library.Element == nil || !c.library.Element.LanguageVersion().Effective().OpGe(model.NewVersion(3, 10, 0)) || name == nil || name.Lexeme() != "value" || instance == nil || !instance.IsDartAsyncFuture() || args.Arguments().IsEmpty() {
				return
			}
			t := args.Arguments().First().ArgumentExpression().StaticType()
			if dynamicType(t) || futureLike(t, c.library.Element.TypeProvider(), true) {
				return
			}
			if e, ok := instance.Element().(model.ClassElement); ok {
				for _, ctor := range e.Constructors() {
					if ctor.Name() != nil && *ctor.Name() == "syncValue" {
						c.report(codeFutureSyncValue, name)
						return
					}
				}
			}
		}
		on(r, func(c *context, n *ast.InstanceCreationExpression) {
			if name := n.ConstructorName().Name(); name != nil {
				check(c, name.Token(), n.StaticType(), n.ArgumentList())
			}
		})
		on(r, func(c *context, n *ast.DotShorthandConstructorInvocation) {
			check(c, n.ConstructorName().Token(), n.StaticType(), n.ArgumentList())
		})
	})
	defineNode(codeUnnecessaryThisAlias, func(c *context, n *ast.VariableDeclaration) {
		if !c.feature(features.FeatureThis_promotion) || n.Initializer() == nil || n.DeclaredFragment() == nil {
			return
		}
		init, ok := n.Initializer().UnParenthesized().(*ast.ThisExpression)
		if !ok {
			return
		}
		e, ok := n.DeclaredFragment().Element().(model.LocalVariableElement)
		if !ok {
			return
		}
		if list, ok := n.Parent().(*ast.VariableDeclarationList); ok && list.IsLate() {
			return
		}
		if e.Type() == nil || init.StaticType() == nil || !e.Type().Equal(init.StaticType()) {
			return
		}
		body := ancestor[ast.FunctionBody](n)
		if body == nil || isMutated(body, e) {
			return
		}
		found := false
		ast.Walk(body, func(node ast.Node) bool {
			if found {
				return false
			}
			id, ok := node.(*ast.SimpleIdentifier)
			if !ok || id.Element() != e {
				return true
			}
			var expr ast.Expression = id
			for {
				p, ok := expr.Parent().(*ast.ParenthesizedExpression)
				if !ok {
					break
				}
				expr = p
			}
			switch p := expr.Parent().(type) {
			case *ast.AsExpression:
				found = p.Expression() == expr
			case *ast.IsExpression:
				found = p.Expression() == expr
			case *ast.IfStatement:
				found = p.Expression() == expr && p.CaseClause() != nil
			case *ast.SwitchStatement:
				found = p.Expression() == expr
			case *ast.SwitchExpression:
				found = p.Expression() == expr
			case *ast.PostfixExpression:
				found = p.Operand() == expr && p.Operator().Lexeme() == "!"
			case *ast.BinaryExpression:
				if op := p.Operator().Lexeme(); op == "==" || op == "!=" {
					_, left := p.LeftOperand().UnParenthesized().(*ast.NullLiteral)
					_, right := p.RightOperand().UnParenthesized().(*ast.NullLiteral)
					found = left && p.RightOperand() == expr || right && p.LeftOperand() == expr
				}
			case *ast.AnonymousMethodInvocation:
				found = p.IsNullAware()
			case *ast.CascadeExpression:
				found = p.IsNullAware()
			case *ast.MethodInvocation:
				found = p.IsNullAware()
			case *ast.PropertyAccess:
				found = p.IsNullAware()
			case *ast.IndexExpression:
				found = p.IsNullAware()
			}
			return true
		})
		if found {
			c.report(codeUnnecessaryThisAlias, n.Name())
		}
	})
}
