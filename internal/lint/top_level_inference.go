package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerTopLevelInference() {
	define(codeStrictTopLevelInferenceAddType.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			checkInferenceParameters(c, n.Parameters(), nil)
		})
		on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
			checkInferenceParameters(c, n.FormalParameters(), nil)
		})
		on(r, func(c *context, n *ast.FunctionDeclaration) {
			if _, top := n.Parent().(*ast.CompilationUnit); top {
				// Before Dart 3.13, operator []= was not excluded.
				if n.ReturnType() == nil && !n.IsSetter() && (sdkver.Before(3, 13, 0) || n.Name().Type != scanner.TokenTypeIndexEq) {
					reportInference(c, n.Name(), nil)
				}
				checkInferenceParameters(c, n.FunctionExpression().Parameters(), nil)
			}
		})
		on(r, checkMethodInference)
		on(r, func(c *context, n *ast.VariableDeclarationList) {
			if n.Type() != nil {
				return
			}
			switch n.Parent().(type) {
			case *ast.TopLevelVariableDeclaration, *ast.FieldDeclaration:
			default:
				return
			}
			for _, v := range n.Variables().Slice() {
				if v.Initializer() != nil {
					continue
				}
				if f := v.DeclaredFragment(); f != nil && overriddenMember(f.Element()) != nil {
					continue
				}
				if n.Variables().Len() == 1 {
					reportInference(c, v.Name(), n.Keyword())
				} else {
					c.report(codeStrictTopLevelInferenceSplitToTypes, v.Name())
				}
			}
		})
	})
}

func reportInference(c *context, name, keyword *scanner.Token) {
	if keyword == nil || keyword.Keyword() == scanner.KeywordFinal {
		c.report(codeStrictTopLevelInferenceAddType, name)
	} else if keyword.Keyword() == scanner.KeywordVar {
		c.report(codeStrictTopLevelInferenceReplaceKeyword, name, keyword.Lexeme())
	}
}

func checkInferenceParameters(c *context, list *ast.FormalParameterList, inherited model.ExecutableElement) {
	if list == nil {
		return
	}
	for i, param := range list.Parameters().Slice() {
		name := param.Name()
		if name == nil || name.Lexeme() == "_" && c.feature(features.FeatureWildcard_variables) {
			continue
		}
		p, ok := param.(*ast.RegularFormalParameter)
		if !ok || p.FunctionTypedSuffix() != nil || p.Type() != nil {
			return
		}
		// Before Dart 3.14, inferred declaring formal parameters were still reported.
		if !sdkver.Before(3, 14, 0) && p.IsDeclaringFieldTypeInferred() {
			continue
		}
		missing := inherited == nil
		if !missing {
			params := inherited.FormalParameters()
			if p.IsPositional() {
				missing = i >= len(params) || params[i].IsNamed()
			} else {
				missing = true
				for _, q := range params {
					if q.IsNamed() {
						missing = false
						break
					}
				}
			}
		}
		if missing {
			reportInference(c, name, p.ConstFinalOrVarKeyword())
		}
	}
}

func checkMethodInference(c *context, n *ast.MethodDeclaration) {
	f := n.DeclaredFragment()
	if f == nil {
		return
	}
	e := f.Element()
	var inherited model.ExecutableElement
	_, ext := e.EnclosingElement().(model.ExtensionElement)
	_, extType := e.EnclosingElement().(model.ExtensionTypeElement)
	if !n.IsStatic() && !ext && !extType {
		inherited = overriddenMember(e)
	}
	if n.IsGetter() {
		if n.ReturnType() == nil && inherited == nil {
			reportInference(c, n.Name(), nil)
		}
		return
	}
	if n.IsSetter() {
		if list := n.Parameters(); list != nil && inherited == nil {
			if p, ok := list.Parameters().FirstOrNull().(*ast.RegularFormalParameter); ok && p.Type() == nil && p.FunctionTypedSuffix() == nil {
				reportInference(c, n.Name(), nil)
			}
		}
		return
	}
	if m, ok := e.(model.MethodElementImpl); ok && m.TypeInferenceError() != nil {
		return
	}
	reflective := false
	if owner, ok := e.EnclosingElement().(model.ClassElement); ok && !n.IsStatic() {
		for _, a := range owner.Metadata().Annotations() {
			if getter, ok := a.Element().(model.GetterElement); ok &&
				elementIs(getter, "reflectiveTest", "package:test_reflective_loader/test_reflective_loader.dart") {
				reflective = true
				break
			}
		}
	}
	name := n.Name()
	if inherited == nil && n.ReturnType() == nil && (sdkver.Before(3, 13, 0) || name.Type != scanner.TokenTypeIndexEq) &&
		(!reflective || !strings.HasPrefix(name.Lexeme(), "test_") && !strings.HasPrefix(name.Lexeme(), "solo_test_")) {
		reportInference(c, name, nil)
	}
	checkInferenceParameters(c, n.Parameters(), inherited)
}
