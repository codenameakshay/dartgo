package lint

import (
	"slices"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bTypeRules() {
	defineNode(codeNoRawTypes, func(c *context, n *ast.NamedType) {
		t, e := n.Type(), n.Element()
		if n.TypeArguments() != nil || t == nil || e == nil || e.Metadata().HasOptionalTypeArgs() {
			return
		}
		if ctor, ok := n.Parent().(*ast.ConstructorName); ok {
			if _, instance := ctor.Parent().(*ast.InstanceCreationExpression); instance {
				return
			}
		}
		var args []model.DartType
		if alias := t.Alias(); alias != nil {
			args = alias.TypeArguments()
		} else if i, ok := t.(model.InterfaceType); ok {
			args = i.TypeArguments()
		}
		if !slices.ContainsFunc(args, dynamicType) {
			return
		}
		for p := n.Parent(); p != nil; p = p.Parent() {
			switch p.(type) {
			case *ast.TypeArgumentList, *ast.NamedType:
				continue
			case *ast.AsExpression, *ast.CastPattern, *ast.IsExpression, *ast.ObjectPattern, *ast.TypeLiteral:
				return
			}
			break
		}
		c.report(codeNoRawTypes, n, t.GetDisplayString(false, true, true))
	})
	defineNode(codePreferMixin, func(c *context, n *ast.WithClause) {
		for _, mixin := range n.MixinTypes().Slice() {
			if t := mixin.Type(); t != nil {
				if e, ok := t.Element().(model.ClassElement); ok && !e.IsMixinClass() {
					c.report(codePreferMixin, mixin, mixin.Name().Lexeme())
				}
			}
		}
	})
	define(codeUnnecessaryNullChecks.Name, func(r *registry) {
		on(r, func(c *context, n *ast.PostfixExpression) {
			if n.Operator().Lexeme() == "!" && c.library.Element != nil {
				if t := nullCheckExpectedType(n, false); t != nil && c.library.Element.TypeSystem().IsNullable(t) {
					c.report(codeUnnecessaryNullChecks, n.Operator())
				}
			}
		})
		on(r, func(c *context, n *ast.NullAssertPattern) {
			if t := n.MatchedValueType(); t == nil || c.library.Element == nil || !c.library.Element.TypeSystem().IsNullable(t) {
				return
			}
			if !sdkver.Before(3, 12, 0) {
				for p := n.Parent(); p != nil; p = p.Parent() {
					switch p.(type) {
					case *ast.PatternVariableDeclaration, *ast.ForEachPartsWithPattern, *ast.GuardedPattern:
						return
					case *ast.PatternAssignment:
						c.report(codeUnnecessaryNullChecks, n.Operator())
						return
					}
				}
			}
			c.report(codeUnnecessaryNullChecks, n.Operator())
		})
	})
	defineNode(codePreferVoidToNull, func(c *context, n *ast.NamedType) {
		if t := n.Type(); t == nil || !t.IsDartCoreNull() {
			return
		}
		switch p := n.Parent().(type) {
		case *ast.TypeLiteral, *ast.GenericFunctionType, *ast.CastPattern, *ast.AsExpression, *ast.ExtensionOnClause:
			return
		case *ast.RegularFormalParameter:
			if list, ok := p.Parent().(*ast.FormalParameterList); ok {
				switch g := list.Parent().(type) {
				case *ast.GenericFunctionType:
					return
				case *ast.PrimaryConstructorDeclaration:
					if _, ext := g.Parent().(*ast.ExtensionTypeDeclaration); ext {
						return
					}
				}
			}
		case *ast.VariableDeclarationList:
			if _, field := p.Parent().(*ast.FieldDeclaration); !field && p.Type() == n {
				return
			}
		case *ast.TypeArgumentList:
			switch e := p.Parent().(type) {
			case *ast.ListLiteral:
				if e.Elements().IsEmpty() {
					return
				}
			case *ast.SetOrMapLiteral:
				if e.Elements().IsEmpty() {
					return
				}
			}
		case *ast.MethodDeclaration:
			if p.ReturnType() == n {
				for _, inherited := range overriddenExecutables(p.DeclaredFragment()) {
					if t := inherited.ReturnType(); !isVoidType(t) && !(t.IsDartAsyncFutureOr() && isVoidType(typeArgument(t, 0))) {
						return
					}
					break
				}
			}
		}
		for parent := n.Parent(); parent != nil; parent = parent.Parent() {
			if _, decl := parent.(ast.Declaration); decl {
				if augmented(parent) {
					return
				}
				break
			}
		}
		c.report(codePreferVoidToNull, n.Name())
	})
	define(codeAvoidPositionalBooleanParameters.Name, func(r *registry) {
		check := func(c *context, list *ast.FormalParameterList) {
			if list == nil {
				return
			}
			// Before Dart 3.14, the first positional bool parameter was reported even when alone.
			threshold := 2
			if sdkver.Before(3, 14, 0) {
				threshold = 1
			}
			count := 0
			for _, n := range list.Parameters().Slice() {
				if f := n.DeclaredFragment(); !n.IsNamed() && f != nil {
					if e, ok := f.Element().(model.FormalParameterElement); ok && e.Type().IsDartCoreBool() {
						count++
						if count == threshold {
							c.report(codeAvoidPositionalBooleanParameters, n)
							return
						}
					}
				}
			}
		}
		on(r, func(c *context, n *ast.FunctionDeclaration) {
			if !augmented(n) && n.DeclaredFragment() != nil && !n.DeclaredFragment().Element().IsPrivate() {
				check(c, n.FunctionExpression().Parameters())
			}
		})
		on(r, func(c *context, n *ast.GenericFunctionType) {
			if !sdkver.Before(3, 14, 0) {
				// Before Dart 3.14, function types in overriding/augmenting method signatures were also checked.
				for p := n.Parent(); p != nil; p = p.Parent() {
					if _, ok := p.(ast.FunctionBody); ok {
						break
					}
					if m, ok := p.(*ast.MethodDeclaration); ok {
						if augmented(m) || len(overriddenExecutables(m.DeclaredFragment())) != 0 {
							return
						}
						break
					}
				}
			}
			check(c, n.Parameters())
		})
		on(r, func(c *context, n *ast.MethodDeclaration) {
			if !augmented(n) && !n.IsSetter() && !n.IsOperator() && n.DeclaredFragment() != nil &&
				!n.DeclaredFragment().Element().IsPrivate() && len(overriddenExecutables(n.DeclaredFragment())) == 0 {
				check(c, n.Parameters())
			}
		})
		onConstructors(r, func(c *context, n ast.Node, f model.ConstructorFragmentImpl, list *ast.FormalParameterList, _ []ast.ConstructorInitializer) {
			// Before Dart 3.12, primary constructors were not checked.
			if _, primary := n.(*ast.PrimaryConstructorDeclaration); primary && sdkver.Before(3, 12, 0) {
				return
			}
			if !augmented(n) && f != nil && !f.Element().IsPrivate() {
				check(c, list)
			}
		})
	})
	define(codeTypeAnnotatePublicApis.Name, func(r *registry) {
		checkParams := func(c *context, list *ast.FormalParameterList) {
			if list == nil {
				return
			}
			ast.Walk(list, func(n ast.Node) bool {
				if p, ok := n.(*ast.RegularFormalParameter); ok {
					if p.Type() == nil && p.Name() != nil && !underscores(p.Name().Lexeme()) {
						c.report(codeTypeAnnotatePublicApis, p)
					}
					return false
				}
				return true
			})
		}
		checkVars := func(c *context, list *ast.VariableDeclarationList) {
			if list.Type() != nil || list.IsConst() {
				return
			}
			for _, v := range list.Variables().Slice() {
				if strings.HasPrefix(v.Name().Lexeme(), "_") {
					continue
				}
				if value := v.Initializer(); list.IsFinal() && value != nil {
					if t := value.StaticType(); t != nil && !dynamicType(t) && !t.IsDartCoreNull() {
						continue
					}
				}
				c.report(codeTypeAnnotatePublicApis, v.Name())
			}
		}
		on(r, func(c *context, n *ast.FunctionDeclaration) {
			if _, top := n.Parent().(*ast.CompilationUnit); !top || augmented(n) || strings.HasPrefix(n.Name().Lexeme(), "_") {
				return
			}
			if n.ReturnType() == nil && !n.IsSetter() {
				c.report(codeTypeAnnotatePublicApis, n.Name())
			} else {
				checkParams(c, n.FunctionExpression().Parameters())
			}
		})
		on(r, func(c *context, n *ast.FunctionTypeAlias) {
			if strings.HasPrefix(n.Name().Lexeme(), "_") {
				return
			}
			if n.ReturnType() == nil {
				c.report(codeTypeAnnotatePublicApis, n.Name())
			} else {
				checkParams(c, n.Parameters())
			}
		})
		on(r, func(c *context, n *ast.MethodDeclaration) {
			name := n.Name().Lexeme()
			if augmented(n) || strings.HasPrefix(name, "_") {
				return
			}
			if sdkver.Before(3, 13, 0) {
				// Before Dart 3.13, operator []= was not skipped and parameters were only checked in the else branch.
				if n.ReturnType() == nil && !n.IsSetter() {
					c.report(codeTypeAnnotatePublicApis, n.Name())
				} else {
					checkParams(c, n.Parameters())
				}
				return
			}
			if n.ReturnType() == nil && !n.IsSetter() && n.Name().Type != scanner.TokenTypeIndexEq {
				c.report(codeTypeAnnotatePublicApis, n.Name())
			}
			checkParams(c, n.Parameters())
		})
		on(r, func(c *context, n *ast.FieldDeclaration) {
			if !augmented(n) {
				checkVars(c, n.Fields())
			}
		})
		on(r, func(c *context, n *ast.TopLevelVariableDeclaration) {
			if !augmented(n) {
				checkVars(c, n.Variables())
			}
		})
		if !sdkver.Before(3, 12, 0) {
			// Before Dart 3.12, constructor parameters were not checked.
			onConstructors(r, func(c *context, n ast.Node, f model.ConstructorFragmentImpl, list *ast.FormalParameterList, _ []ast.ConstructorInitializer) {
				if augmented(n) || f == nil || f.Element().IsPrivate() {
					return
				}
				if owner := f.Element().EnclosingElement(); owner != nil && !owner.IsPrivate() {
					if _, enum := owner.(model.EnumElement); !enum {
						checkParams(c, list)
					}
				}
			})
		}
	})
}

func overriddenExecutables(f model.ExecutableFragmentImpl) []model.ExecutableElement {
	if f != nil {
		if e, ok := f.Element().(model.ExecutableElement); ok {
			if owner, ok := e.EnclosingElement().(model.InterfaceElement); ok {
				if name := model.Name_forElement(e); name != nil {
					return owner.GetOverridden(name)
				}
			}
		}
	}
	return nil
}

func onConstructors(r *registry, check func(*context, ast.Node, model.ConstructorFragmentImpl, *ast.FormalParameterList, []ast.ConstructorInitializer)) {
	on(r, func(c *context, n *ast.ConstructorDeclaration) {
		check(c, n, n.DeclaredFragment(), n.Parameters(), n.Initializers().Slice())
	})
	on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
		var init []ast.ConstructorInitializer
		if body := n.Body(); body != nil {
			init = body.Initializers().Slice()
		}
		check(c, n, n.DeclaredFragment(), n.FormalParameters(), init)
	})
}
