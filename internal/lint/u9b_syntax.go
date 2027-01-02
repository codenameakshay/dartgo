package lint

import (
	"path/filepath"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bSyntax() {
	define(codeAlwaysDeclareReturnTypesOfFunctions.Name, func(r *registry) {
		on(r, func(c *context, n *ast.FunctionDeclaration) {
			if n.ReturnType() == nil && !n.IsSetter() && !augmented(n) {
				c.report(codeAlwaysDeclareReturnTypesOfFunctions, n.Name(), n.Name().Lexeme())
			}
		})
		on(r, func(c *context, n *ast.FunctionTypeAlias) {
			if n.ReturnType() == nil {
				c.report(codeAlwaysDeclareReturnTypesOfFunctions, n.Name(), n.Name().Lexeme())
			}
		})
		on(r, func(c *context, n *ast.MethodDeclaration) {
			name := n.Name().Lexeme()
			if n.ReturnType() != nil || n.IsSetter() || name == "[]=" || augmented(n) {
				return
			}
			if inTestDirectory(c) && (strings.HasPrefix(name, "test_") || strings.HasPrefix(name, "solo_test_")) {
				return
			}
			c.report(codeAlwaysDeclareReturnTypesOfMethods, n.Name(), name)
		})
	})
	define(codeAlwaysPutControlBodyOnNewLine.Name, func(r *registry) {
		check := func(c *context, body ast.Statement, keyword *scanner.Token) {
			offset := body.Offset()
			if block, ok := body.(*ast.Block); ok {
				if block.Statements().IsEmpty() {
					return
				}
				offset = block.Statements().First().Offset()
			}
			if c.line(keyword.End()) == c.line(offset) {
				c.report(codeAlwaysPutControlBodyOnNewLine, body.BeginToken())
			}
		}
		on(r, func(c *context, n *ast.DoStatement) { check(c, n.Body(), n.DoKeyword()) })
		on(r, func(c *context, n *ast.ForStatement) { check(c, n.Body(), n.RightParenthesis()) })
		on(r, func(c *context, n *ast.WhileStatement) { check(c, n.Body(), n.RightParenthesis()) })
		on(r, func(c *context, n *ast.IfStatement) {
			check(c, n.ThenStatement(), n.RightParenthesis())
			if body := n.ElseStatement(); body != nil {
				if _, chained := body.(*ast.IfStatement); !chained {
					check(c, body, n.ElseKeyword())
				}
			}
		})
	})
	defineNode(codeAlwaysPutRequiredNamedParametersFirst, func(c *context, n *ast.FormalParameterList) {
		superInOrder := !sdkver.Before(3, 14, 0) && namedSuperParametersInOrder(n)
		optional := false
		for _, p := range n.Parameters().Slice() {
			if !p.IsNamed() {
				continue
			}
			var required bool
			if f := p.DeclaredFragment(); f != nil {
				e := f.Element().(model.FormalParameterElement)
				required = e.IsRequiredNamed() || e.Metadata().HasRequired()
			}
			if required {
				if optional && p.Name() != nil {
					c.report(codeAlwaysPutRequiredNamedParametersFirst, p.Name())
				}
			} else {
				if _, super := p.(*ast.SuperFormalParameter); super && superInOrder {
					continue
				}
				optional = true
			}
		}
	})
	define(codeAvoidAnnotatingWithDynamic.Name, func(r *registry) {
		onParameters(r, func(c *context, n ast.FormalParameter) {
			for p := n.Parent(); p != nil; p = p.Parent() {
				if augmented(p) {
					return
				}
				switch p.(type) {
				case *ast.Block, ast.Declaration:
					goto check
				}
			}
		check:
			if t, ok := n.Type().(*ast.NamedType); ok && dynamicType(t.Type()) {
				// Before Dart 3.13, DefaultFormalParameter excluded the default value from the reported range.
				if sdkver.Before(3, 13, 0) && n.DefaultClause() != nil && n.Name() != nil {
					c.reportSpan(codeAvoidAnnotatingWithDynamic, n.Offset(), n.Name().End())
				} else {
					c.report(codeAvoidAnnotatingWithDynamic, n)
				}
			}
		})
	})
	define(codeAvoidFinalParameters.Name, func(r *registry) {
		onParameters(r, func(c *context, n ast.FormalParameter) {
			if c.feature(features.FeaturePrimary_constructors) {
				return
			}
			list, ok := n.Parent().(*ast.FormalParameterList)
			if !ok {
				return
			}
			if _, generic := list.Parent().(*ast.GenericFunctionType); generic {
				return
			}
			if _, regular := n.(*ast.RegularFormalParameter); !regular && !sdkver.Before(3, 13, 0) {
				return
			}
			if sdkver.Before(3, 12, 0) {
				// Before Dart 3.12, only constructor, function expression, and method parameters were checked,
				// and the diagnostic was reported on the whole parameter instead of the 'final' keyword.
				switch list.Parent().(type) {
				case *ast.ConstructorDeclaration, *ast.FunctionExpression, *ast.MethodDeclaration:
				default:
					return
				}
			}
			if t := n.ConstFinalOrVarKeyword(); t != nil && t.Lexeme() == "final" && (sdkver.Before(3, 12, 0) || n.FunctionTypedSuffix() == nil) {
				if sdkver.Before(3, 12, 0) {
					c.report(codeAvoidFinalParameters, n)
				} else {
					c.report(codeAvoidFinalParameters, t)
				}
			}
		})
	})
	defineNode(codeAvoidMultipleDeclarationsPerLine, func(c *context, n *ast.VariableDeclarationList) {
		if _, loop := n.Parent().(*ast.ForPartsWithDeclarations); !loop && n.Variables().Len() > 1 {
			c.report(codeAvoidMultipleDeclarationsPerLine, n.Variables().At(1).Name())
		}
	})
	define(codeAvoidVoidAsync.Name, func(r *registry) {
		check := func(c *context, n ast.FunctionBody, fr model.Fragment, name *scanner.Token) {
			if fr == nil || !n.IsAsynchronous() || n.IsGenerator() {
				return
			}
			if e, ok := fr.Element().(model.ExecutableElement); ok && isVoidType(e.ReturnType()) {
				c.report(codeAvoidVoidAsync, name)
			}
		}
		on(r, func(c *context, n *ast.FunctionDeclaration) {
			if _, top := n.Parent().(*ast.CompilationUnit); !top || n.Name().Lexeme() != "main" {
				check(c, n.FunctionExpression().Body(), n.DeclaredFragment(), n.Name())
			}
		})
		on(r, func(c *context, n *ast.MethodDeclaration) { check(c, n.Body(), n.DeclaredFragment(), n.Name()) })
	})
	define(codePreferAssertsWithMessage.Name, func(r *registry) {
		on(r, func(c *context, n *ast.AssertInitializer) {
			if n.Message() == nil {
				c.report(codePreferAssertsWithMessage, n)
			}
		})
		on(r, func(c *context, n *ast.AssertStatement) {
			if n.Message() == nil {
				c.report(codePreferAssertsWithMessage, n)
			}
		})
	})
	defineNode(codeUnnecessaryBreaks, func(c *context, n *ast.BreakStatement) {
		if member, ok := n.Parent().(ast.SwitchMember); ok && n.Label() == nil && c.feature(features.FeaturePatterns) &&
			member.Statements().Len() > 1 && member.Statements().Last() == n {
			c.report(codeUnnecessaryBreaks, n)
		}
	})
	define(codeUnnecessaryConstInEnumConstructor.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			if _, ok := n.Parent().(*ast.BlockEnumBody); ok && n.ConstKeyword() != nil &&
				c.feature(features.FeaturePrimary_constructors) {
				c.report(codeUnnecessaryConstInEnumConstructor, n.ConstKeyword())
			}
		})
		on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
			if _, ok := n.Parent().(*ast.EnumDeclaration); ok && n.ConstKeyword() != nil &&
				c.feature(features.FeaturePrimary_constructors) {
				c.report(codeUnnecessaryConstInEnumConstructor, n.ConstKeyword())
			}
		})
	})
	defineNode(codeUnnecessaryLibraryDirective, func(c *context, n *ast.LibraryDirective) {
		if n.DocumentationComment() != nil || !n.Metadata().IsEmpty() {
			return
		}
		for _, d := range n.Parent().(*ast.CompilationUnit).Directives().Slice() {
			if _, part := d.(*ast.PartDirective); part {
				return
			}
		}
		c.report(codeUnnecessaryLibraryDirective, n)
	})
	defineNode(codeUnnecessaryPrimaryConstructorBody, func(c *context, n *ast.PrimaryConstructorBody) {
		if !n.Metadata().IsEmpty() || n.DocumentationComment() != nil || !n.Initializers().IsEmpty() {
			return
		}
		switch b := n.Body().(type) {
		case *ast.EmptyFunctionBody:
			c.report(codeUnnecessaryPrimaryConstructorBody, n.ThisKeyword())
		case *ast.BlockFunctionBody:
			if b.Block().Statements().IsEmpty() {
				c.report(codeUnnecessaryPrimaryConstructorBody, n.ThisKeyword())
			}
		}
	})
}

func inTestDirectory(c *context) bool {
	state := c.file.State
	if state == nil || state.Package == nil {
		return false
	}
	rel, err := filepath.Rel(state.Package.Root, c.file.Path)
	return err == nil && strings.HasPrefix(filepath.ToSlash(rel), "test/")
}

func dynamicType(t model.DartType) bool {
	_, ok := t.(model.DynamicType)
	return ok
}

func namedSuperParametersInOrder(n *ast.FormalParameterList) bool {
	var params []*ast.SuperFormalParameter
	for _, p := range n.Parameters().Slice() {
		if p, ok := p.(*ast.SuperFormalParameter); ok && p.IsNamed() {
			params = append(params, p)
		}
	}
	if len(params) <= 1 {
		return true
	}
	previous := -1
	for _, p := range params {
		if p.DeclaredFragment() == nil {
			return false
		}
		e, ok := p.DeclaredFragment().Element().(model.SuperFormalParameterElement)
		if !ok {
			return false
		}
		super := e.SuperConstructorParameter()
		if super == nil {
			return false
		}
		enclosing, ok := super.EnclosingElement().(model.FunctionTypedElement)
		if !ok {
			return false
		}
		index := -1
		for i, other := range enclosing.FormalParameters() {
			if other == super {
				index = i
				break
			}
		}
		if index < 0 || index < previous {
			return false
		}
		previous = index
	}
	return true
}
