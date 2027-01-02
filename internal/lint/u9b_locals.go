package lint

import (
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bLocals() {
	define(codePreferFinalLocals.Name, func(r *registry) {
		on(r, func(c *context, n *ast.VariableDeclarationList) {
			body := ancestor[ast.FunctionBody](n)
			if body == nil || n.IsFinal() || n.IsConst() || n.Variables().IsEmpty() {
				return
			}
			for _, v := range n.Variables().Slice() {
				if v.Initializer() == nil || v.Equals() == nil ||
					v.Name().Lexeme() == "_" && c.feature(features.FeatureWildcard_variables) {
					return
				}
				if f := v.DeclaredFragment(); f != nil {
					if e, ok := f.Element().(model.VariableElement); ok && isMutated(body, e) {
						return
					}
				}
			}
			if token := n.Keyword(); token != nil {
				c.report(codePreferFinalLocals, token)
			} else if t := n.Type(); t != nil {
				c.report(codePreferFinalLocals, t)
			}
		})
		on(r, func(c *context, n *ast.PatternVariableDeclaration) {
			if body := ancestor[ast.FunctionBody](n); body != nil && !finalKeyword(n.Keyword()) &&
				!onlyWildcardPatterns(n.Pattern()) && !anyMutatedPattern(body, n.Pattern()) {
				c.report(codePreferFinalLocals, n.Keyword())
			}
		})
		on(r, func(c *context, n *ast.DeclaredVariablePattern) {
			body := ancestor[ast.FunctionBody](n)
			if body == nil || finalKeyword(n.Keyword()) || ancestor[*ast.PatternVariableDeclaration](n) != nil {
				return
			}
			if !sdkver.Before(3, 14, 0) {
				// Before Dart 3.14, final locals in switch expression cases were also reported.
				for p := n.Parent(); p != nil && p != body; p = p.Parent() {
					if _, ok := p.(*ast.SwitchExpressionCase); ok {
						return
					}
				}
			}
			if loop := ancestor[*ast.ForEachPartsWithPattern](n); loop != nil {
				if !finalKeyword(loop.Keyword()) && !anyMutatedPattern(body, loop.Pattern()) {
					c.report(codePreferFinalLocals, n)
				}
				return
			}
			if fr := n.DeclaredFragment(); fr != nil {
				e := fr.Element().(model.PatternVariableElement)
				if join := e.Join(); join != nil && !sdkver.Before(3, 13, 0) {
					// Before Dart 3.13, join pattern variables were checked individually with no context messages.
					vars := join.Variables()
					if len(vars) == 0 || e != vars[0] || isMutated(body, join) {
						return
					}
					var notes []diagnostic.DiagnosticMessage
					if ancestor[*ast.CaseClause](n) != nil {
						for _, v := range vars[1:] {
							f := v.FirstFragment()
							length := 0
							if name := f.Name(); name != nil {
								length = len(utf16.Encode([]rune(*name)))
							}
							notes = append(notes, diagnostic.DiagnosticMessage{
								FilePath: c.file.Path, Offset: f.Offset(), Length: length,
								Message: "This variable is also declared here.",
							})
						}
					}
					c.file.Reporter.AtEntity(n, codePreferFinalLocals, nil, notes)
				} else if !isMutated(body, e) {
					c.report(codePreferFinalLocals, n)
				}
			}
		})
	})
	define(codePreferFinalInForEachVariable.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ForEachPartsWithDeclaration) {
			v, body := n.LoopVariable(), ancestor[ast.FunctionBody](n)
			if body != nil && !v.IsFinal() && v.DeclaredFragment() != nil {
				if e, ok := v.DeclaredFragment().Element().(model.VariableElement); ok && !isMutated(body, e) {
					c.report(codePreferFinalInForEachVariable, v.Name(), v.Name().Lexeme())
				}
			}
		})
		on(r, func(c *context, n *ast.ForEachPartsWithPattern) {
			body := ancestor[ast.FunctionBody](n)
			if body == nil || finalKeyword(n.Keyword()) {
				return
			}
			mutable := func(p ast.Node) bool {
				v, ok := p.(*ast.DeclaredVariablePattern)
				return !ok || v.DeclaredFragment() == nil ||
					isMutated(body, v.DeclaredFragment().Element().BaseElement().(model.VariableElement))
			}
			pattern := n.Pattern()
			switch p := pattern.(type) {
			case *ast.RecordPattern:
				for _, f := range p.Fields().Slice() {
					if mutable(f.Pattern()) {
						return
					}
				}
			case *ast.ObjectPattern:
				for _, f := range p.Fields().Slice() {
					if mutable(f.Pattern()) {
						return
					}
				}
			case *ast.ListPattern:
				for _, elem := range p.Elements().Slice() {
					if mutable(elem) {
						return
					}
				}
			case *ast.MapPattern:
				for _, elem := range p.Elements().Slice() {
					if entry, ok := elem.(*ast.MapPatternEntry); !ok || mutable(entry.Value()) {
						return
					}
				}
			default:
				return
			}
			c.report(codePreferFinalInForEachPattern, pattern)
		})
	})
	defineNode(codePreferExpressionFunctionBodies, func(c *context, n *ast.BlockFunctionBody) {
		if n.Block().Statements().Len() == 1 {
			if ret, ok := n.Block().Statements().First().(*ast.ReturnStatement); ok && ret.Expression() != nil {
				c.report(codePreferExpressionFunctionBodies, n)
			}
		}
	})
	defineNode(codePreferIfElementsToConditionalExpressions, func(c *context, n *ast.ConditionalExpression) {
		var outer ast.Node = n
		for {
			p, ok := outer.Parent().(*ast.ParenthesizedExpression)
			if !ok {
				break
			}
			outer = p
		}
		switch p := outer.Parent().(type) {
		case *ast.ListLiteral:
		case *ast.SetOrMapLiteral:
			if !p.IsSet() {
				return
			}
		case *ast.IfElement:
			// Before Dart 3.13, conditional expressions inside if/for elements were not reported.
			if sdkver.Before(3, 13, 0) || outer != p.ThenElement() && outer != p.ElseElement() {
				return
			}
		case *ast.ForElement:
			if sdkver.Before(3, 13, 0) || outer != p.Body() {
				return
			}
		default:
			return
		}
		c.report(codePreferIfElementsToConditionalExpressions, outer)
	})
}

func finalKeyword(t *scanner.Token) bool { return t != nil && t.Lexeme() == "final" }

func isMutated(body ast.FunctionBody, e model.VariableElement) bool {
	return body.LocalVariableInfo() != nil && body.LocalVariableInfo().IsPotentiallyMutatedInScope(e)
}

func anyMutatedPattern(body ast.FunctionBody, p ast.DartPattern) bool {
	found := false
	ast.Walk(p, func(n ast.Node) bool {
		if v, ok := n.(*ast.DeclaredVariablePattern); ok && v.DeclaredFragment() != nil {
			found = found || isMutated(body, v.DeclaredFragment().Element().(model.VariableElement))
		}
		return !found
	})
	return found
}

func onlyWildcardPatterns(pattern ast.DartPattern) bool {
	switch p := pattern.(type) {
	case *ast.WildcardPattern:
		return true
	case *ast.ParenthesizedPattern:
		return onlyWildcardPatterns(p.Pattern())
	case *ast.ListPattern:
		for _, elem := range p.Elements().Slice() {
			if pat, ok := elem.(ast.DartPattern); !ok || !onlyWildcardPatterns(pat) {
				return false
			}
		}
		return true
	case *ast.MapPattern:
		for _, elem := range p.Elements().Slice() {
			if entry, ok := elem.(*ast.MapPatternEntry); !ok {
				return false
			} else if _, ok := entry.Value().(*ast.WildcardPattern); !ok {
				return false
			}
		}
		return true
	case interface {
		Fields() *ast.NodeList[*ast.PatternField]
	}:
		for _, field := range p.Fields().Slice() {
			if !onlyWildcardPatterns(field.Pattern()) {
				return false
			}
		}
		return true
	}
	return false
}
