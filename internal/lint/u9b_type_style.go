package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bTypeStyle() {
	define(codeAlwaysSpecifyTypesAddType.Name, func(r *registry) {
		typeText := func(t model.DartType) string { return t.GetDisplayString(false, true, true) }
		keyword := func(c *context, k *scanner.Token, t model.DartType) {
			if t == nil {
				return
			}
			if k.Lexeme() == "var" {
				c.report(codeAlwaysSpecifyTypesReplaceKeyword, k, k.Lexeme(), typeText(t))
			} else {
				c.report(codeAlwaysSpecifyTypesSpecifyType, k, typeText(t))
			}
		}
		on(r, func(c *context, n *ast.DeclaredIdentifier) {
			if t, k, f := n.Type(), n.Keyword(), n.DeclaredFragment(); t == nil && k != nil && f != nil {
				keyword(c, k, f.Element().(model.VariableElement).Type())
			}
		})
		on(r, func(c *context, n *ast.DeclaredVariablePattern) {
			if n.Type() == nil && n.MatchedValueType() != nil {
				if k := n.Keyword(); k != nil {
					keyword(c, k, n.MatchedValueType())
				} else {
					c.report(codeAlwaysSpecifyTypesSpecifyType, n.Name(), typeText(n.MatchedValueType()))
				}
			}
		})
		on(r, func(c *context, n *ast.NamedType) {
			if _, is := n.Parent().(*ast.IsExpression); is || n.TypeArguments() != nil {
				return
			}
			if _, i := n.Type().(model.InterfaceType); i {
				if e, ok := n.Element().(model.TypeParameterizedElement); ok && len(e.TypeParameters()) > 0 && !e.Metadata().HasOptionalTypeArgs() {
					c.report(codeAlwaysSpecifyTypesAddType, n)
				}
			}
		})
		on(r, func(c *context, n *ast.RegularFormalParameter) {
			if n.Name() == nil || n.Type() != nil || underscores(n.Name().Lexeme()) || n.DeclaredFragment() == nil {
				return
			}
			t := n.DeclaredFragment().Element().(model.FormalParameterElement).Type()
			if k := n.ConstFinalOrVarKeyword(); k != nil {
				if k.Lexeme() == "var" && t != nil && !dynamicType(t) {
					keyword(c, k, t)
				} else {
					c.report(codeAlwaysSpecifyTypesAddType, k)
				}
			} else if t != nil {
				if dynamicType(t) {
					c.report(codeAlwaysSpecifyTypesAddType, n)
				} else {
					c.report(codeAlwaysSpecifyTypesSpecifyType, n, typeText(t))
				}
			}
		})
		checkLiteral := func(c *context, n ast.TypedLiteral) {
			if n.TypeArguments() == nil {
				c.report(codeAlwaysSpecifyTypesAddType, n.BeginToken())
			}
		}
		on(r, func(c *context, n *ast.ListLiteral) { checkLiteral(c, n) })
		on(r, func(c *context, n *ast.SetOrMapLiteral) { checkLiteral(c, n) })
		on(r, func(c *context, n *ast.VariableDeclarationList) {
			k := n.Keyword()
			if n.Type() != nil || k == nil {
				return
			}
			types := map[string]bool{}
			var text string
			for _, v := range n.Variables().Slice() {
				if e := v.Initializer(); e != nil {
					var t model.DartType = e.StaticType()
					if _, id := e.(ast.Identifier); id {
						if v, ok := elementOf(e).(model.LocalVariableElement); ok {
							t = v.Type()
						}
					}
					if t != nil {
						text = typeText(t)
						types[text] = true
					}
				}
			}
			switch {
			case len(types) == 0:
				c.report(codeAlwaysSpecifyTypesAddType, k)
			case len(types) > 1 && k.Lexeme() == "var":
				c.report(codeAlwaysSpecifyTypesSplitToTypes, k)
			case len(types) > 1:
				c.report(codeAlwaysSpecifyTypesAddType, k)
			case k.Lexeme() == "var":
				c.report(codeAlwaysSpecifyTypesReplaceKeyword, k, k.Lexeme(), text)
			default:
				c.report(codeAlwaysSpecifyTypesSpecifyType, k, text)
			}
		})
	})
	defineNode(codeSimplifyVariablePattern, func(c *context, n *ast.PatternField) {
		if !c.feature(features.FeaturePatterns) || n.Name() == nil || n.Name().Name() == nil || c.library.Element == nil {
			return
		}
		name := n.Name().Name()
		pattern := n.Pattern()
		if !sdkver.Before(3, 13, 0) {
			pattern = pattern.UnParenthesized()
		}
		v, ok := pattern.(*ast.DeclaredVariablePattern)
		if !ok || name.IsSynthetic() || v.Name().Lexeme() != name.Lexeme() {
			return
		}
		var t model.DartType
		accessor := "field"
		switch p := n.Parent().(type) {
		case *ast.RecordPattern:
			if sdkver.Before(3, 13, 0) {
				rt, ok := p.MatchedValueType().(model.RecordType)
				if !ok {
					return
				}
				for _, f := range rt.NamedFields() {
					if f.Name() == name.Lexeme() {
						c.report(codeSimplifyVariablePattern, name, name.Lexeme(), accessor)
						return
					}
				}
				return
			}
			t = p.MatchedValueType()
		case *ast.ObjectPattern:
			if sdkver.Before(3, 13, 0) {
				// Before Dart 3.13, ObjectPattern required the written NamedType's element itself to be an InstanceElement
				// (so dynamic and typedef aliases were skipped).
				if _, ok := p.Type().Element().(model.InstanceElement); !ok {
					return
				}
			}
			t = p.Type().Type()
			if t != nil && !sdkver.Before(3, 13, 0) {
				t = c.library.Element.TypeSystem().ResolveToBound(t)
			}
			switch n.Element().(type) {
			case model.MethodElement:
				accessor = "method"
			case model.GetterElement:
				accessor = "getter"
			}
		}
		var exists bool
		if sdkver.Before(3, 14, 0) {
			// Before Dart 3.14, only direct getters/methods on InstanceElement were checked (not inherited members).
			if t != nil && dynamicType(t) {
				exists = true
			} else if t != nil {
				if e, ok := t.Element().(model.InstanceElement); ok {
					for _, g := range e.Getters() {
						if g.Name() != nil && *g.Name() == name.Lexeme() {
							exists = true
							break
						}
					}
					for _, m := range e.Methods() {
						if m.Name() != nil && *m.Name() == name.Lexeme() {
							exists = true
							break
						}
					}
					if t.IsDartCoreFunction() && name.Lexeme() == "call" {
						exists = true
					}
				} else if !sdkver.Before(3, 13, 0) {
					switch t := t.(type) {
					case model.RecordType:
						for _, f := range t.NamedFields() {
							if f.Name() == name.Lexeme() {
								exists = true
							}
						}
					case model.FunctionType:
						exists = name.Lexeme() == "call"
					}
				}
			}
		} else {
			switch t := t.(type) {
			case model.DynamicType:
				exists = true
			case model.RecordType:
				for _, f := range t.NamedFields() {
					if f.Name() == name.Lexeme() {
						exists = true
					}
				}
			case model.FunctionType:
				exists = name.Lexeme() == "call"
			case model.InterfaceType:
				exists = t.LookUpGetter(name.Lexeme(), c.library.Element, false, false, false) != nil || t.LookUpMethod(name.Lexeme(), c.library.Element, false, false, false) != nil || t.IsDartCoreFunction() && name.Lexeme() == "call"
			}
		}
		if exists {
			c.report(codeSimplifyVariablePattern, name, name.Lexeme(), accessor)
		}
	})
	define(codeSpecifyNonobviousLocalVariableTypes.Name, func(r *registry) {
		code := codeSpecifyNonobviousLocalVariableTypes
		on(r, func(c *context, n *ast.VariableDeclarationStatement) { checkObviousList(c, n.Variables(), code, false) })
		on(r, func(c *context, n *ast.ForStatement) {
			switch p := n.ForLoopParts().(type) {
			case *ast.ForPartsWithDeclarations:
				checkObviousList(c, p.Variables(), code, false)
			case *ast.ForEachPartsWithDeclaration:
				t := annotationType(p.LoopVariable().Type())
				if (t == nil || dynamicType(t)) && !obviousType(c, p.Iterable()) {
					c.report(code, p.LoopVariable())
				}
			}
		})
		check := func(c *context, n ast.DartPattern) {
			ast.Walk(n, func(n ast.Node) bool {
				if v, ok := n.(*ast.DeclaredVariablePattern); ok {
					if t := annotationType(v.Type()); t == nil || dynamicType(t) || t.IsDartCoreNull() {
						c.report(code, v)
					}
				}
				return true
			})
		}
		on(r, func(c *context, n *ast.PatternVariableDeclarationStatement) {
			d := n.Declaration()
			if !obviousType(c, d.Expression()) {
				check(c, d.Pattern())
			}
		})
		on(r, func(c *context, n *ast.SwitchExpression) {
			if !obviousType(c, n.Expression()) {
				for _, a := range n.Cases().Slice() {
					check(c, a.GuardedPattern().Pattern())
				}
			}
		})
		on(r, func(c *context, n *ast.SwitchStatement) {
			if !obviousType(c, n.Expression()) {
				for _, a := range n.Members().Slice() {
					if a, ok := a.(*ast.SwitchPatternCase); ok {
						check(c, a.GuardedPattern().Pattern())
					}
				}
			}
		})
	})
	define(codeSpecifyNonobviousPropertyTypes.Name, func(r *registry) {
		code := codeSpecifyNonobviousPropertyTypes
		on(r, func(c *context, n *ast.TopLevelVariableDeclaration) { checkObviousList(c, n.Variables(), code, false) })
		on(r, func(c *context, n *ast.FieldDeclaration) { checkObviousList(c, n.Fields(), code, !n.IsStatic()) })
	})
}

func checkObviousList(c *context, n *ast.VariableDeclarationList, code *diagnostic.Code, instance bool) {
	if t := annotationType(n.Type()); t != nil && !t.IsDartCoreNull() {
		return
	}
	for _, v := range n.Variables().Slice() {
		if instance && v.DeclaredFragment() != nil {
			if owner, ok := v.DeclaredFragment().Element().EnclosingElement().(model.InterfaceElement); ok {
				name := v.Name().Lexeme()
				inferred := false
				for _, t := range owner.AllSupertypes() {
					if t.GetGetter(name) != nil || t.GetSetter(name) != nil {
						inferred = true
						break
					}
				}
				if inferred {
					continue
				}
			}
		}
		if !obviousType(c, v.Initializer()) {
			if n.Variables().Len() == 1 {
				c.report(code, n)
			} else {
				c.report(code, v)
			}
		}
	}
}

func obviousType(c *context, e ast.Expression) bool {
	switch e := e.(type) {
	case *ast.ListLiteral:
		return e.TypeArguments() != nil || obviousCollection(c, e.Elements().Slice(), e.StaticType())
	case *ast.SetOrMapLiteral:
		return e.TypeArguments() != nil || obviousCollection(c, e.Elements().Slice(), e.StaticType())
	case *ast.RecordLiteral:
		for _, field := range e.Fields().Slice() {
			if _, named := field.(*ast.RecordLiteralNamedField); named || !obviousType(c, field.FieldExpression()) {
				return false
			}
		}
		return true
	case *ast.IntegerLiteral:
		return e.StaticType() != nil && !e.StaticType().IsDartCoreDouble()
	case ast.Literal, *ast.AsExpression, *ast.IsExpression, *ast.ThrowExpression, *ast.ThisExpression, *ast.TypeLiteral:
		return true
	case *ast.SimpleIdentifier:
		if e.IsQualified() {
			return false
		}
		if v, ok := e.Element().(model.VariableElement); ok {
			switch v.(type) {
			case model.LocalVariableElement, model.FormalParameterElement:
				return e.StaticType() != nil && e.StaticType().Equal(v.Type())
			}
		}
	case *ast.InstanceCreationExpression:
		n := e.ConstructorName().Type()
		if t, ok := n.Type().(model.InterfaceType); ok && n.TypeArguments() == nil {
			if owner, ok := t.Element().(model.InterfaceElement); ok {
				return len(owner.TypeParameters()) == 0
			}
		}
		return true
	case *ast.PrefixExpression:
		if e.Operator().Lexeme() == "-" {
			switch e.Operand().(type) {
			case *ast.IntegerLiteral, *ast.DoubleLiteral:
				return obviousType(c, e.Operand())
			}
		}
	case *ast.CascadeExpression:
		return obviousType(c, e.Target())
	case *ast.ConditionalExpression:
		a, b := e.ThenExpression(), e.ElseExpression()
		if !obviousType(c, a) || !obviousType(c, b) {
			return false
		}
		x, y := a.StaticType(), b.StaticType()
		return x == nil && y == nil || x != nil && x.Equal(y)
	case *ast.ParenthesizedExpression:
		return obviousType(c, e.Expression())
	case *ast.PropertyAccess:
		return e.PropertyName().Name() == "hashCode"
	case *ast.PrefixedIdentifier:
		return e.Identifier().Name() == "hashCode"
	case *ast.MethodInvocation:
		return e.MethodName().Name() == "toString"
	case *ast.BinaryExpression:
		return e.Operator().Lexeme() == "==" || e.Operator().Lexeme() == "!="
	}
	return false
}

func obviousCollection(c *context, elements []ast.CollectionElement, t model.DartType) bool {
	var candidate, key, value model.DartType
	merge := func(current *model.DartType, next model.DartType) bool {
		if *current == nil {
			*current = next
			return true
		}
		return next == nil || (*current).Equal(next)
	}
	for _, e := range elements {
		if next, ok := obviousCollectionElement(c, e); !ok || !merge(&candidate, next) {
			return false
		}
		if entry, ok := e.(*ast.MapLiteralEntry); ok &&
			(!merge(&key, entry.Key().StaticType()) || !merge(&value, entry.Value().StaticType())) {
			return false
		}
	}
	if candidate != nil {
		return candidate.Equal(typeArgument(obviousInterface(t, model.DartType.IsDartCoreIterable), 0))
	}
	if key != nil && value != nil {
		m := obviousInterface(t, model.DartType.IsDartCoreMap)
		return key.Equal(typeArgument(m, 0)) && value.Equal(typeArgument(m, 1))
	}
	return false
}

func obviousCollectionElement(c *context, e ast.CollectionElement) (model.DartType, bool) {
	switch e := e.(type) {
	case ast.Expression:
		return e.StaticType(), obviousType(c, e)
	case *ast.MapLiteralEntry:
		return nil, obviousType(c, e.Key()) && obviousType(c, e.Value())
	case *ast.IfElement:
		candidate, ok := obviousCollectionElement(c, e.ThenElement())
		if ok && e.ElseElement() != nil {
			_, ok = obviousCollectionElement(c, e.ElseElement())
		}
		return candidate, ok
	case *ast.SpreadElement:
		return typeArgument(obviousInterface(e.Expression().StaticType(), model.DartType.IsDartCoreIterable), 0), obviousType(c, e.Expression())
	case *ast.NullAwareElement:
		return nil, obviousType(c, e.Value())
	}
	return nil, false
}

func obviousInterface(t model.DartType, matches func(model.DartType) bool) model.InterfaceType {
	it, ok := t.(model.InterfaceType)
	if !ok {
		return nil
	}
	var found model.InterfaceType
	if matches(it) {
		found = it
	}
	for _, super := range it.AllSupertypes() {
		if matches(super) {
			if found == nil {
				found = super
			} else if found.Element() != super.Element() {
				return nil
			}
		}
	}
	return found
}
