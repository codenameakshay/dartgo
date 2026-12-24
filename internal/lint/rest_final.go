package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerRestFinal() {
	define(codePreferFinalParameters.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			checkPreferFinalParameters(c, n.Parameters(), n.Body())
		})
		on(r, func(c *context, n *ast.FunctionExpression) {
			checkPreferFinalParameters(c, n.Parameters(), n.Body())
		})
		on(r, func(c *context, n *ast.MethodDeclaration) {
			checkPreferFinalParameters(c, n.Parameters(), n.Body())
		})
	})
	define(codeUnnecessaryFinalWithType.Name, func(r *registry) {
		on(r, func(c *context, n *ast.DeclaredVariablePattern) {
			k := n.Keyword()
			if k == nil {
				if decl := ancestor[*ast.PatternVariableDeclaration](n); decl != nil {
					k = decl.Keyword()
				}
			}
			reportUnnecessaryFinal(c, k, n.MatchedValueType() != nil)
		})
		on(r, func(c *context, n *ast.FormalParameterList) {
			if !c.feature(features.FeaturePrimary_constructors) {
				for _, p := range n.Parameters().Slice() {
					reportUnnecessaryFinal(c, p.ConstFinalOrVarKeyword(), p.Type() != nil)
				}
			}
		})
		on(r, func(c *context, n *ast.ForStatement) {
			switch p := n.ForLoopParts().(type) {
			case *ast.ForEachPartsWithDeclaration:
				v := p.LoopVariable()
				reportUnnecessaryFinal(c, v.Keyword(), v.Type() != nil)
			case *ast.ForEachPartsWithPattern:
				reportUnnecessaryFinal(c, p.Keyword(), false)
			}
		})
		on(r, func(c *context, n *ast.VariableDeclarationStatement) {
			v := n.Variables()
			reportUnnecessaryFinal(c, v.Keyword(), v.Type() != nil)
		})
	})
}

func checkPreferFinalParameters(c *context, params *ast.FormalParameterList, body ast.FunctionBody) {
	if params == nil || c.feature(features.FeaturePrimary_constructors) {
		return
	}
	for _, p := range params.Parameters().Slice() {
		if k := p.ConstFinalOrVarKeyword(); k != nil && (k.Keyword() == scanner.KeywordFinal || k.Keyword() == scanner.KeywordConst) {
			continue
		}
		switch p.(type) {
		case *ast.FieldFormalParameter, *ast.SuperFormalParameter:
			continue
		}
		if f := p.DeclaredFragment(); f != nil {
			switch e := f.Element().(type) {
			case model.FieldFormalParameterElement:
				continue
			case model.FormalParameterElement:
				if name := p.Name(); name != nil &&
					!(name.Lexeme() == "_" && c.feature(features.FeatureWildcard_variables)) && !isMutated(body, e) {
					c.report(codePreferFinalParameters, p, name.Lexeme())
				}
			}
		}
	}
}

func reportUnnecessaryFinal(c *context, k *scanner.Token, hasType bool) {
	if k == nil || k.Keyword() != scanner.KeywordFinal {
		return
	}
	code := codeUnnecessaryFinalWithoutType
	if hasType {
		code = codeUnnecessaryFinalWithType
	}
	c.report(code, k)
}
