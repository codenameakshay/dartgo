package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerCollections() {
	defineNode(codePreferIsNotEmpty, func(c *context, n *ast.PrefixExpression) {
		if n.Operator().Type != scanner.TokenTypeBang {
			return
		}
		operand := n.Operand().UnParenthesized()
		var id *ast.SimpleIdentifier
		switch operand := operand.(type) {
		case *ast.PrefixedIdentifier:
			id = operand.Identifier()
		case *ast.PropertyAccess:
			id = operand.PropertyName()
		}
		if id == nil {
			return
		}
		if e := id.Element(); e != nil && e.Name() != nil && *e.Name() == "isEmpty" {
			if owner, ok := e.EnclosingElement().(model.InterfaceElement); ok && owner.GetGetter("isNotEmpty") != nil {
				c.report(codePreferIsNotEmpty, n)
			}
		}
	})
	defineNode(codePreferSpreadCollections, func(c *context, n *ast.MethodInvocation) {
		if n.MethodName().Name() != "addAll" || n.ArgumentList().Arguments().Len() != 1 {
			return
		}
		if target := listCascade(n); target != nil && !target.InConstantContext() {
			if _, list := n.ArgumentList().Arguments().First().(*ast.ListLiteral); !list {
				c.report(codePreferSpreadCollections, n.MethodName())
			}
		}
	})
	defineNode(codePreferInlinedAddsSingle, func(c *context, n *ast.MethodInvocation) {
		if n.ArgumentList().Arguments().Len() != 1 || listCascade(n) == nil {
			return
		}
		switch n.MethodName().Name() {
		case "add":
			c.report(codePreferInlinedAddsSingle, n.MethodName())
		case "addAll":
			if _, list := n.ArgumentList().Arguments().First().(*ast.ListLiteral); list {
				c.report(codePreferInlinedAddsMultiple, n.MethodName())
			}
		}
	})
	defineNode(codePreferForElementsToMapFromiterable, func(c *context, n *ast.InstanceCreationExpression) {
		e := n.ConstructorName().Element()
		if e == nil || e.Name() == nil || *e.Name() != "fromIterable" || !elementIs(e.EnclosingElement(), "Map", "dart:core") {
			return
		}
		args := n.ArgumentList().Arguments()
		if args.Len() != 3 {
			return
		}
		a, b := namedUnaryClosure(args.At(1)), namedUnaryClosure(args.At(2))
		if a == "key" && b == "value" || a == "value" && b == "key" {
			c.report(codePreferForElementsToMapFromiterable, n)
		}
	})
	defineNode(codePreferIterableWheretype, func(c *context, n *ast.MethodInvocation) {
		if n.MethodName().Name() != "where" || n.ArgumentList().Arguments().Len() != 1 {
			return
		}
		target := realTarget(n)
		if target == nil || !implementsInterface(target.StaticType(), "Iterable", "dart.core") {
			return
		}
		f, ok := n.ArgumentList().Arguments().First().(*ast.FunctionExpression)
		if !ok || f.Parameters() == nil || f.Parameters().Parameters().Len() != 1 {
			return
		}
		if expr := singleBodyExpression(f.Body()); expr != nil {
			if is, ok := expr.UnParenthesized().(*ast.IsExpression); ok && is.NotOperator() == nil {
				p := f.Parameters().Parameters().First().Name()
				if id, ok := is.Expression().(*ast.SimpleIdentifier); ok && p != nil && id.Name() == p.Lexeme() {
					c.report(codePreferIterableWheretype, n.MethodName())
				}
			}
		}
	})
	defineNode(codeAvoidFunctionLiteralsInForeachCalls, func(c *context, n *ast.MethodInvocation) {
		if n.Target() == nil || n.MethodName().Name() != "forEach" || !implementsInterface(n.Target().StaticType(), "Iterable", "dart.core") {
			return
		}
		if _, ok := n.ArgumentList().Arguments().FirstOrNull().(*ast.FunctionExpression); !ok || nullAwareInvocationInChain(n) {
			return
		}
		for n := n.Target(); n != nil; {
			switch p := n.(type) {
			case *ast.MethodInvocation:
				return
			case *ast.PrefixedIdentifier:
				n = p.Prefix()
			case *ast.PropertyAccess:
				n = p.Target()
			default:
				n = nil
			}
		}
		for p := n.Parent(); p != nil; p = p.Parent() {
			if _, cascade := p.(*ast.CascadeExpression); cascade {
				return
			}
			if _, stmt := p.(ast.Statement); stmt {
				break
			}
		}
		c.report(codeAvoidFunctionLiteralsInForeachCalls, n.MethodName())
	})
	define(codePreferCollectionLiterals.Name, func(r *registry) {
		on(r, func(c *context, n *ast.InstanceCreationExpression) {
			if _, alias := n.ConstructorName().Type().Element().(model.TypeAliasElement); alias {
				return
			}
			t := n.StaticType()
			if t == nil {
				return
			}
			hashMap := hashCollection(t, "LinkedHashMap")
			hashSet := hashCollection(t, "LinkedHashSet")
			if hashMap || hashSet {
				context := contextType(n)
				if _, bad := context.(model.InvalidType); bad ||
					hashMap && hashCollection(context, "LinkedHashMap") ||
					hashSet && hashCollection(context, "LinkedHashSet") {
					return
				}
			}
			name, args := n.ConstructorName().Name(), n.ArgumentList().Arguments()
			if t.IsDartCoreMap() || hashMap || t.IsDartCoreSet() || hashSet {
				if name == nil && args.IsEmpty() {
					c.report(codePreferCollectionLiterals, n)
					return
				}
			}
			if (t.IsDartCoreSet() || hashSet) && name != nil && (name.Name() == "from" || name.Name() == "of") && args.Len() == 1 {
				if _, list := args.First().(*ast.ListLiteral); list {
					c.report(codePreferCollectionLiterals, n)
				}
			}
		})
		on(r, func(c *context, n *ast.MethodInvocation) {
			if _, ok := n.Target().(*ast.ListLiteral); ok && n.MethodName().Name() == "toSet" {
				c.report(codePreferCollectionLiterals, n)
			}
		})
	})
}

func hashCollection(t model.DartType, name string) bool {
	it, ok := t.(model.InterfaceType)
	return ok && elementInNamedLibrary(it.Element(), name, "dart.collection")
}

func nullAwareInvocationInChain(e ast.Expression) bool {
	for e != nil {
		switch n := e.(type) {
		case *ast.PropertyAccess:
			if n.IsNullAware() {
				return true
			}
			e = n.Target()
		case *ast.MethodInvocation:
			if n.IsNullAware() {
				return true
			}
			e = n.Target()
		case *ast.IndexExpression:
			if n.IsNullAware() {
				return true
			}
			e = n.Target()
		default:
			return false
		}
	}
	return false
}

func listCascade(n *ast.MethodInvocation) *ast.ListLiteral {
	if !n.IsCascaded() {
		return nil
	}
	if c := ancestor[*ast.CascadeExpression](n); c != nil && c.CascadeSections().FirstOrNull() == n {
		l, _ := c.Target().(*ast.ListLiteral)
		return l
	}
	return nil
}

func realTarget(n *ast.MethodInvocation) ast.Expression {
	if !n.IsCascaded() {
		return n.Target()
	}
	if c := ancestor[*ast.CascadeExpression](n); c != nil {
		return c.Target()
	}
	return nil
}

func singleBodyExpression(b ast.FunctionBody) ast.Expression {
	switch b := b.(type) {
	case *ast.ExpressionFunctionBody:
		return b.Expression()
	case *ast.BlockFunctionBody:
		if s := b.Block().Statements(); s.Len() == 1 {
			if r, ok := s.First().(*ast.ReturnStatement); ok {
				return r.Expression()
			}
		}
	}
	return nil
}

func namedUnaryClosure(a ast.Argument) string {
	n, ok := a.(*ast.NamedArgument)
	if !ok {
		return ""
	}
	f, ok := n.ArgumentExpression().UnParenthesized().(*ast.FunctionExpression)
	if !ok || f.Parameters() == nil || f.Parameters().Parameters().Len() != 1 || !f.Parameters().Parameters().First().IsRequired() {
		return ""
	}
	switch b := f.Body().(type) {
	case *ast.ExpressionFunctionBody:
		return n.Name().Lexeme()
	case *ast.BlockFunctionBody:
		if s := b.Block().Statements(); s.Len() == 1 {
			if _, ok := s.First().(*ast.ReturnStatement); ok {
				return n.Name().Lexeme()
			}
		}
	}
	return ""
}
