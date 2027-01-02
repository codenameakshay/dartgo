package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"github.com/codenameakshay/dartgo/internal/verify"
)

func registerConstants() {
	define(codeUnnecessaryConst.Name, func(r *registry) {
		check := func(c *context, n ast.Expression, k *scanner.Token) {
			if k != nil && k.Keyword() == scanner.KeywordConst && n.InConstantContext() {
				c.report(codeUnnecessaryConst, k)
			}
		}
		typed := func(c *context, n ast.TypedLiteral) {
			if _, casePattern := n.Parent().(*ast.ConstantPattern); !casePattern {
				check(c, n, n.ConstKeyword())
			}
		}
		on(r, func(c *context, n *ast.InstanceCreationExpression) { check(c, n, n.Keyword()) })
		on(r, func(c *context, n *ast.DotShorthandConstructorInvocation) { check(c, n, n.ConstKeyword()) })
		on(r, func(c *context, n *ast.RecordLiteral) { check(c, n, n.ConstKeyword()) })
		on(r, func(c *context, n *ast.ListLiteral) { typed(c, n) })
		on(r, func(c *context, n *ast.SetOrMapLiteral) { typed(c, n) })
	})
	define(codePreferConstConstructors.Name, func(r *registry) {
		on(r, func(c *context, n *ast.InstanceCreationExpression) {
			typ := n.ConstructorName().Type()
			if n.IsConst() || deferredType(typ) {
				return
			}
			e := n.ConstructorName().Element()
			// Before Dart 3.12, constructor declarations did not provide approximateContextType, so
			// explicit type variables inside constructor bodies were still reported as prefer_const_constructors.
			if !sdkver.Before(3, 12, 0) && hasExplicitTypeVariable(n) {
				return
			}
			if e != nil && typ.TypeArguments() == nil {
				if ct, ok := contextType(n).(model.InterfaceType); ok {
					if owner, ok := e.EnclosingElement().(model.InterfaceElement); ok {
						if as := ct.AsInstanceOf(owner); as != nil {
							for _, arg := range as.TypeArguments() {
								if _, ok := arg.(model.TypeParameterType); ok {
									return
								}
							}
						}
					}
				}
			}
			preferConst(c, n, e)
		})
		on(r, func(c *context, n *ast.DotShorthandConstructorInvocation) {
			if !n.IsConst() {
				e, _ := n.ConstructorName().Element().(model.ConstructorElement)
				preferConst(c, n, e)
			}
		})
	})
	define(codePreferConstLiteralsToCreateImmutables.Name, func(r *registry) {
		check := func(c *context, lit ast.TypedLiteral) {
			if lit.ConstKeyword() != nil || lit.InConstantContext() {
				return
			}
			for n := lit.Parent(); n != nil; n = n.Parent() {
				switch p := n.(type) {
				case *ast.InstanceCreationExpression:
					t, _ := p.StaticType().(model.InterfaceType)
					if immutable(t) && verify.CanBeConst != nil && verify.CanBeConst(lit) {
						c.report(codePreferConstLiteralsToCreateImmutables, lit)
					}
					return
				case *ast.ParenthesizedExpression, *ast.ArgumentList, *ast.ListLiteral, *ast.SetOrMapLiteral, *ast.MapLiteralEntry, *ast.NamedArgument:
				default:
					return
				}
			}
		}
		on(r, func(c *context, n *ast.ListLiteral) { check(c, n) })
		on(r, func(c *context, n *ast.SetOrMapLiteral) { check(c, n) })
	})
	defineNode(codeTypeLiteralInConstantPattern, func(c *context, n *ast.ConstantPattern) {
		if n.ConstKeyword() != nil || c.library.Element == nil {
			return
		}
		lib := c.library.Element
		if !sdkver.Before(3, 13, 0) {
			// Before Dart 3.13, raw type literals were reported even when matched against Type.
			if t := n.MatchedValueType(); t != nil && lib.TypeSystem().IsSubtypeOf(t, lib.TypeProvider().TypeType()) {
				return
			}
		}
		if t := n.Expression().StaticType(); t != nil && t.IsDartCoreType() {
			c.report(codeTypeLiteralInConstantPattern, n)
		}
	})
}

func immutable(t model.InterfaceType) bool {
	for ; t != nil; t = t.Superclass() {
		if t.Element().Metadata().HasImmutable() {
			return true
		}
	}
	return false
}

func preferConst(c *context, n ast.Expression, e model.ConstructorElement) {
	if e != nil && e.IsConst() && !e.Metadata().HasLiteral() &&
		!elementIs(e.EnclosingElement(), "Object", "dart:core") &&
		verify.CanBeConst != nil && verify.CanBeConst(n) {
		c.report(codePreferConstConstructors, n)
	}
}

func deferredType(n *ast.NamedType) bool {
	if p := n.ImportPrefix(); p != nil {
		if e, ok := p.Element().(model.PrefixElement); ok {
			for _, f := range e.Fragments() {
				if f.(model.PrefixFragment).IsDeferred() {
					return true
				}
			}
		}
	}
	return false
}

// contextType mirrors the linter's approximateContextType.
func contextType(n ast.Expression) model.DartType {
	child, parent := n, n.Parent()
	for {
		switch p := parent.(type) {
		case *ast.ParenthesizedExpression:
			child, parent = p, p.Parent()
			continue
		case *ast.CascadeExpression:
			if p.Target() == child {
				child, parent = p, p.Parent()
				continue
			}
		}
		break
	}
	switch p := parent.(type) {
	case *ast.ArgumentList:
		if param := ast.CorrespondingParameter(n); param != nil {
			return param.Type()
		}
		return model.InvalidTypeImpl_instance
	case *ast.NamedArgument:
		if p := ast.ArgumentCorrespondingParameter(p); p != nil {
			return p.Type()
		}
		return model.InvalidTypeImpl_instance
	case *ast.BinaryExpression:
		if !sdkver.Before(3, 14, 0) && p.Operator().Lexeme() == "??" {
			return contextType(p)
		}
	case *ast.ConditionalExpression:
		return p.StaticType()
	case *ast.VariableDeclaration:
		if vs, ok := p.Parent().(*ast.VariableDeclarationList); ok && vs.Type() != nil {
			return vs.Type().Type()
		}
	case *ast.AssignmentExpression:
		return p.StaticType()
	case *ast.ConstructorFieldInitializer:
		if f, ok := p.FieldName().Element().(model.VariableElement); ok {
			return f.Type()
		}
	case *ast.ExpressionFunctionBody:
		switch f := p.Parent().(type) {
		case *ast.FunctionExpression:
			if decl, ok := f.Parent().(*ast.FunctionDeclaration); ok {
				return annotationType(decl.ReturnType())
			}
			if ft, ok := contextType(f).(model.FunctionType); ok {
				return ft.ReturnType()
			}
		case *ast.ConstructorDeclaration:
			// Before Dart 3.12, constructor declarations did not provide approximateContextType.
			if !sdkver.Before(3, 12, 0) {
				if fr := f.DeclaredFragment(); fr != nil {
					return fr.Element().(model.ExecutableElement).ReturnType()
				}
			}
		case *ast.FunctionDeclaration:
			return annotationType(f.ReturnType())
		case *ast.MethodDeclaration:
			return annotationType(f.ReturnType())
		}
	case *ast.ReturnStatement, *ast.YieldStatement:
		if b := ancestor[ast.FunctionBody](p); b != nil {
			var t model.DartType
			if f, ok := b.Parent().(*ast.FunctionExpression); ok {
				if d, ok := f.Parent().(*ast.FunctionDeclaration); ok {
					t = executableReturnType(d.DeclaredFragment())
				} else if ft, ok := contextType(f).(model.FunctionType); ok {
					t = ft.ReturnType()
				}
			} else if m, ok := b.Parent().(*ast.MethodDeclaration); ok {
				t = executableReturnType(m.DeclaredFragment())
			}
			it, ok := t.(model.InterfaceType)
			if !ok {
				return nil
			}
			if len(it.TypeArguments()) != 0 &&
				(b.IsAsynchronous() && !b.IsGenerator() && it.IsDartAsyncFuture() ||
					b.IsAsynchronous() && b.IsGenerator() && it.IsDartAsyncStream() ||
					!b.IsAsynchronous() && b.IsGenerator() && it.IsDartCoreIterable()) {
				return it.TypeArguments()[0]
			}
			return t
		}
	}
	return nil
}

func annotationType(n ast.TypeAnnotation) model.DartType {
	if n == nil {
		return nil
	}
	return n.Type()
}

func executableReturnType(fr model.ExecutableFragmentImpl) model.DartType {
	if fr != nil {
		if e, ok := fr.Element().(model.ExecutableElement); ok {
			return e.ReturnType()
		}
	}
	return nil
}

// Const expressions cannot use a type parameter as an explicit type argument,
// including those of a nested collection literal.
func hasExplicitTypeVariable(n ast.Node) bool {
	found := false
	ast.Walk(n, func(node ast.Node) bool {
		if _, arguments := node.Parent().(*ast.TypeArgumentList); arguments {
			if t, ok := node.(ast.TypeAnnotation); ok {
				if _, variable := t.Type().(model.TypeParameterType); variable {
					found = true
				}
			}
		}
		return !found
	})
	return found
}
