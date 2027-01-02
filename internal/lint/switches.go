package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"github.com/codenameakshay/dartgo/internal/tosource"
	"github.com/codenameakshay/dartgo/internal/verify"
)

type knownConstant interface {
	HasKnownValue() bool
	Equal(any) bool
}

func registerSwitches() {
	defineNode(codeExhaustiveCases, checkExhaustiveCases)
	defineNode(codeNoDuplicateCaseValues, func(c *context, n *ast.SwitchStatement) {
		if verify.ComputeConstantValue == nil {
			return
		}
		type entry struct {
			value knownConstant
			expr  ast.Expression
		}
		var values []entry
		for _, m := range n.Members().Slice() {
			clause, ok := m.(*ast.SwitchCase)
			if !ok {
				continue
			}
			e := clause.Expression()
			result := verify.ComputeConstantValue(e)
			if result == nil {
				continue
			}
			v, ok := result.Value().(knownConstant)
			if !ok || !v.HasKnownValue() {
				continue
			}
			duplicate := false
			for _, earlier := range values {
				if v.Equal(earlier.value) {
					c.report(codeNoDuplicateCaseValues, e, tosource.ToSource(e), tosource.ToSource(earlier.expr))
					duplicate = true
					break
				}
			}
			if !duplicate {
				values = append(values, entry{v, e})
			}
		}
	})
}

func checkExhaustiveCases(c *context, n *ast.SwitchStatement) {
	t, ok := n.Expression().StaticType().(model.InterfaceType)
	if !ok {
		return
	}
	e, ok := t.Element().(model.InterfaceElement)
	if !ok {
		return
	}
	switch e := e.(type) {
	case model.ClassElement:
		if e.IsAbstract() {
			return
		}
	case model.ExtensionTypeElement:
		// Before Dart 3.14, only enum-like classes were checked, not extension types.
		if sdkver.Before(3, 14, 0) {
			return
		}
	default:
		return
	}
	for _, ctor := range e.Constructors() {
		if !ctor.IsPrivate() || ctor.IsFactory() {
			return
		}
	}
	type enumConstant struct {
		value knownConstant
		field model.FieldElement
		found bool
	}
	var values []enumConstant
	count := 0
	for _, f := range e.Fields() {
		if f.IsOriginGetterSetter() || !f.IsConst() || !f.IsStatic() || !f.Type().Equal(e.ThisType()) {
			continue
		}
		v, ok := f.ComputeConstantValue().(knownConstant)
		if !ok {
			continue
		}
		count++
		duplicate := false
		for i := range values {
			if v.Equal(values[i].value) {
				if values[i].field.Metadata().HasDeprecated() && !f.Metadata().HasDeprecated() {
					values[i].field = f
				}
				duplicate = true
				break
			}
		}
		if !duplicate {
			values = append(values, enumConstant{value: v, field: f})
		}
	}
	if count < 2 {
		return
	}
	for _, cls := range e.Library().Classes() {
		for s := cls.Supertype(); s != nil && !s.IsDartCoreObject(); s = s.Superclass() {
			if s.Equal(e.ThisType()) {
				return
			}
		}
	}
	for _, m := range n.Members().Slice() {
		var expr ast.Expression
		switch m := m.(type) {
		case *ast.SwitchDefault:
			return
		case *ast.SwitchCase:
			expr = m.Expression()
		case *ast.SwitchPatternCase:
			p := m.GuardedPattern().Pattern()
			for {
				wrapper, ok := p.(*ast.ParenthesizedPattern)
				if !ok {
					break
				}
				p = wrapper.Pattern()
			}
			if p, ok := p.(*ast.ConstantPattern); ok {
				expr = p.Expression()
			}
		}
		if expr == nil {
			continue
		}
		var elem model.Element
		switch x := expr.UnParenthesized().(type) {
		case *ast.PropertyAccess:
			elem = x.PropertyName().Element()
		case *ast.DotShorthandPropertyAccess:
			elem = x.PropertyName().Element()
		default:
			elem = elementOf(x)
		}
		if v, ok := canonical(elem).(model.VariableElement); ok {
			if cv := v.ComputeConstantValue(); cv != nil {
				for i := range values {
					if values[i].value.Equal(cv) {
						values[i].found = true
					}
				}
			}
		}
	}
	for _, v := range values {
		if !v.found && v.field.Name() != nil {
			c.reportSpan(codeExhaustiveCases, n.Offset(), n.RightParenthesis().End(), *v.field.Name())
		}
	}
}
