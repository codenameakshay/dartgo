package lint

import (
	"regexp"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"github.com/codenameakshay/dartgo/internal/tosource"
)

var camelCase = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^_*(?:\$+_+)*[$?A-Z][$?a-zA-Z\d]*$`) })
var libraryPrefix = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\$?_*[a-z][_a-z\d]*$`) })

func registerDeclarations() {
	define(codeAvoidReturnTypesOnSetters.Name, func(r *registry) {
		on(r, func(c *context, n *ast.FunctionDeclaration) { setterType(c, n.IsSetter(), n.ReturnType()) })
		on(r, func(c *context, n *ast.MethodDeclaration) { setterType(c, n.IsSetter(), n.ReturnType()) })
	})
	define(codeEmptyConstructorBodies.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			if n.FactoryKeyword() == nil {
				emptyConstructorBody(c, n.Body())
			}
		})
		if !sdkver.Before(3, 12, 0) {
			// Before Dart 3.12, primary constructor bodies were not checked.
			on(r, func(c *context, n *ast.PrimaryConstructorBody) { emptyConstructorBody(c, n.Body()) })
		}
	})
	defineNode(codeProvideDeprecationMessage, func(c *context, n *ast.Annotation) {
		if a := n.ElementAnnotation(); a != nil && a.IsDeprecated() && n.Arguments() == nil {
			c.report(codeProvideDeprecationMessage, n)
		}
	})
	defineNode(codePreferTypingUninitializedVariablesForField, func(c *context, n *ast.VariableDeclarationList) {
		if n.Type() != nil {
			return
		}
		code := codePreferTypingUninitializedVariablesForLocalVariable
		if _, field := n.Parent().(*ast.FieldDeclaration); field {
			code = codePreferTypingUninitializedVariablesForField
		}
		for _, v := range n.Variables().Slice() {
			if v.Initializer() == nil && !augmentedVariable(n) {
				c.report(code, v)
			}
		}
	})
	define(codeUnnecessaryLate.Name, func(r *registry) {
		on(r, func(c *context, n *ast.FieldDeclaration) {
			if n.IsStatic() {
				checkLate(c, n.Fields())
			}
		})
		on(r, func(c *context, n *ast.TopLevelVariableDeclaration) { checkLate(c, n.Variables()) })
	})
	defineNode(codePreferFunctionDeclarationsOverVariables, func(c *context, n *ast.VariableDeclaration) {
		if _, ok := n.Initializer().(*ast.FunctionExpression); !ok {
			return
		}
		b := ancestor[ast.FunctionBody](n)
		if b == nil {
			if n.IsFinal() {
				c.report(codePreferFunctionDeclarationsOverVariables, n)
			}
			return
		}
		if fr := n.DeclaredFragment(); fr != nil {
			if info := b.LocalVariableInfo(); info == nil || !info.IsPotentiallyMutatedInScope(fr.Element().(model.VariableElement)) {
				c.report(codePreferFunctionDeclarationsOverVariables, n)
			}
		}
	})
	defineNode(codeCamelCaseExtensions, func(c *context, n *ast.ExtensionDeclaration) {
		if name := n.Name(); n.AugmentKeyword() == nil && name != nil {
			checkName(c, codeCamelCaseExtensions, name, camelCase().MatchString)
		}
	})
	defineNode(codeLibraryPrefixes, func(c *context, n *ast.ImportDirective) {
		if p := n.Prefix(); p != nil && !wildcardPrefix(c, p) && !libraryPrefix().MatchString(p.Name()) {
			c.report(codeLibraryPrefixes, p, p.Name())
		}
	})
	defineNode(codeNoLeadingUnderscoresForLibraryPrefixes, func(c *context, n *ast.ImportDirective) {
		if p := n.Prefix(); p != nil && !wildcardPrefix(c, p) && strings.HasPrefix(p.Name(), "_") {
			code := codeNoLeadingUnderscoresForLibraryPrefixes
			// Before Dart 3.14, shadowed library prefixes used the single code.
			if !sdkver.Before(3, 14, 0) && lintRenameShadows(n, p.Element(), strings.TrimPrefix(p.Name(), "_")) {
				code = codeNoLeadingUnderscoresForLibraryPrefixesShadowed
			}
			c.report(code, p, p.Name())
		}
	})
	defineNode(codeNoWildcardVariableUses, func(c *context, n *ast.SimpleIdentifier) {
		if c.feature(features.FeatureWildcard_variables) || !underscores(n.Name()) {
			return
		}
		switch n.Element().(type) {
		case model.LocalVariableElement, model.FormalParameterElement:
			c.report(codeNoWildcardVariableUses, n)
		}
	})
	defineNode(codePreferGenericFunctionTypeAliases, func(c *context, n *ast.FunctionTypeAlias) {
		if n.Semicolon().IsSyntheticToken() {
			return
		}
		replacement := ""
		if t := n.ReturnType(); t != nil {
			replacement = tosource.ToSource(t) + " "
		}
		replacement += "Function"
		if t := n.TypeParameters(); t != nil {
			replacement += tosource.ToSource(t)
		}
		c.report(codePreferGenericFunctionTypeAliases, n.Name(), replacement+tosource.ToSource(n.Parameters()))
	})
	define(codeUseFunctionTypeSyntaxForParameters.Name, func(r *registry) {
		onParameters(r, func(c *context, n ast.FormalParameter) {
			if _, regular := n.(*ast.RegularFormalParameter); !regular && sdkver.Before(3, 13, 0) {
				// Before Dart 3.13, only FunctionTypedFormalParameter (regular parameters) were checked.
				return
			}
			if n.FunctionTypedSuffix() != nil {
				name := ""
				if t := n.Name(); t != nil {
					name = t.Lexeme()
				}
				c.report(codeUseFunctionTypeSyntaxForParameters, n, name)
			}
		})
	})
	define(codeAvoidInitToNull.Name, func(r *registry) {
		on(r, func(c *context, n *ast.VariableDeclaration) {
			if fr := n.DeclaredFragment(); fr != nil && !n.IsConst() && !n.IsFinal() && nullLiteral(n.Initializer()) {
				if e, ok := fr.Element().(model.VariableElement); ok && c.library.Element.TypeSystem().IsNullable(e.Type()) {
					c.report(codeAvoidInitToNull, n)
				}
			}
		})
		onParameters(r, func(c *context, n ast.FormalParameter) {
			if n.DefaultClause() == nil || n.DeclaredFragment() == nil || !nullLiteral(n.DefaultClause().Value()) {
				return
			}
			e, ok := n.DeclaredFragment().Element().(model.FormalParameterElement)
			if !ok {
				return
			}
			if sp, ok := e.(model.SuperFormalParameterElement); ok {
				target := sp.SuperConstructorParameter()
				if target == nil || (target.DefaultValueCode() != nil && *target.DefaultValueCode() != "null") {
					return
				}
			}
			if c.library.Element.TypeSystem().IsNullable(e.Type()) {
				c.report(codeAvoidInitToNull, n)
			}
		})
	})
	define(codeTypeInitFormals.Name, func(r *registry) {
		on(r, func(c *context, n *ast.FieldFormalParameter) {
			t, fr := n.Type(), n.DeclaredFragment()
			if t == nil || fr == nil {
				return
			}
			if p, ok := fr.Element().(model.FieldFormalParameterElement); ok && p.Field() != nil {
				reportEqualParameterType(c, t, p.Field().Type())
			}
		})
		on(r, func(c *context, n *ast.SuperFormalParameter) {
			t, fr := n.Type(), n.DeclaredFragment()
			if t == nil || fr == nil {
				return
			}
			if p, ok := fr.Element().(model.SuperFormalParameterElement); ok && p.SuperConstructorParameter() != nil {
				reportEqualParameterType(c, t, p.SuperConstructorParameter().Type())
			}
		})
	})
}

func reportEqualParameterType(c *context, t ast.TypeAnnotation, target model.DartType) {
	if actual := t.Type(); actual != nil && actual.Equal(target) {
		c.report(codeTypeInitFormals, t)
	}
}

func augmentedVariable(n *ast.VariableDeclarationList) bool {
	p, ok := n.Parent().(interface{ AugmentKeyword() *scanner.Token })
	return ok && p.AugmentKeyword() != nil
}

func wildcardPrefix(c *context, id *ast.SimpleIdentifier) bool {
	return id.Name() == "_" && c.feature(features.FeatureWildcard_variables)
}

func setterType(c *context, setter bool, typ ast.TypeAnnotation) {
	if setter && typ != nil {
		c.report(codeAvoidReturnTypesOnSetters, typ)
	}
}

func emptyConstructorBody(c *context, body ast.FunctionBody) {
	if b, ok := body.(*ast.BlockFunctionBody); ok && b.Block().Statements().IsEmpty() && b.Block().EndToken().PrecedingComments() == nil {
		c.report(codeEmptyConstructorBodies, b.Block())
	}
}

func checkLate(c *context, vs *ast.VariableDeclarationList) {
	k := vs.LateKeyword()
	if k == nil {
		return
	}
	for _, v := range vs.Variables().Slice() {
		if v.Initializer() == nil {
			return
		}
	}
	c.report(codeUnnecessaryLate, k)
}

func checkName(c *context, code *diagnostic.Code, name *scanner.Token, valid func(string) bool) {
	if name != nil && !valid(name.Lexeme()) {
		c.report(code, name, name.Lexeme())
	}
}
