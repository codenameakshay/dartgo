package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

const jsInteropURI = "dart:js_interop"

func registerJsInterop() {
	define(codeInvalidRuntimeCheckWithJsInteropTypesDartIsJs.Name, func(r *registry) {
		on(r, func(c *context, n *ast.IsExpression) {
			checkInterop(c, n, n.Expression().StaticType(), n.Type().Type(), true)
		})
		on(r, func(c *context, n *ast.AsExpression) {
			checkInterop(c, n, n.Expression().StaticType(), n.Type().Type(), false)
		})
		if !sdkver.Before(3, 12, 0) {
			// Before Dart 3.12, catch clauses were not checked for JS interop types.
			on(r, func(c *context, n *ast.CatchClause) {
				if t := n.ExceptionType(); t != nil && containsInterop(t.Type(), map[model.Element]bool{}) {
					c.report(codeInvalidRuntimeCheckWithJsInteropTypesCatchClauseJsInteropType, t, t.Type().GetDisplayString(false, false, true))
				}
			})
		}
	})
}

type interopKind int

const (
	notInterop interopKind = iota
	sdkInterop
	userInterop
)

func interopType(t model.DartType, seen map[model.Element]bool) interopKind {
	switch t := t.(type) {
	case model.TypeParameterType:
		e := t.Element()
		if !seen[e] {
			seen[e] = true
			defer delete(seen, e)
			return interopType(t.Bound(), seen)
		}
	case model.InterfaceType:
		e := t.Element()
		if seen[e] {
			return notInterop
		}
		if _, ok := e.(model.ExtensionTypeElement); ok {
			if e.Library().Uri() == jsInteropURI {
				return sdkInterop
			}
			if typ, ok := t.(model.InterfaceTypeImpl); ok && typ.RepresentationType() != nil {
				seen[e] = true
				defer delete(seen, e)
				if interopType(typ.RepresentationType(), seen) != notInterop {
					return userInterop
				}
			}
		} else if staticInterop(t) != nil {
			return userInterop
		}
	}
	return notInterop
}

func staticInterop(t model.InterfaceType) model.TypeImpl {
	e, ok := t.Element().(model.ClassElement)
	if !ok || !e.Metadata().HasJS() {
		return nil
	}
	var lib model.LibraryElement
	marked := false
	for _, a := range e.Metadata().Annotations() {
		switch x := a.Element().(type) {
		case model.ConstructorElement:
			if elementIs(x.EnclosingElement(), "JS", jsInteropURI) {
				lib = x.Library()
			}
		case model.GetterElement:
			marked = marked || elementIs(x, "staticInterop", jsInteropURI)
		}
	}
	if lib != nil && marked {
		for _, x := range lib.ExtensionTypes() {
			if elementIs(x, "JSObject", jsInteropURI) {
				return x.ThisType().(model.TypeImpl)
			}
		}
	}
	return nil
}

func containsInterop(t model.DartType, seen map[model.Element]bool) bool {
	if interopType(t, map[model.Element]bool{}) != notInterop {
		return true
	}
	switch t := t.(type) {
	case model.TypeParameterType:
		e := t.Element()
		if !seen[e] {
			seen[e] = true
			defer delete(seen, e)
			return containsInterop(t.Bound(), seen)
		}
	case model.InterfaceType:
		for _, a := range t.TypeArguments() {
			if containsInterop(a, seen) {
				return true
			}
		}
	case model.FunctionType:
		if containsInterop(t.ReturnType(), seen) {
			return true
		}
		for _, p := range t.FormalParameters() {
			if containsInterop(p.Type(), seen) {
				return true
			}
		}
		for _, p := range t.TypeParameters() {
			if containsInterop(p.Bound(), seen) {
				return true
			}
		}
	case model.RecordType:
		for _, f := range t.PositionalFields() {
			if containsInterop(f.Type(), seen) {
				return true
			}
		}
		for _, f := range t.NamedFields() {
			if containsInterop(f.Type(), seen) {
				return true
			}
		}
	}
	return false
}

func wasmIncompatible(t model.DartType) bool {
	seen := map[model.Element]bool{}
	for {
		p, ok := t.(model.TypeParameterType)
		if !ok {
			break
		}
		if seen[p.Element()] {
			return false
		}
		seen[p.Element()] = true
		t = p.Bound()
	}
	e := t.Element()
	if e == nil || e.Library() == nil {
		return false
	}
	switch e.Library().Uri() {
	case "dart:html", "dart:indexed_db", "dart:svg", "dart:web_audio", "dart:web_gl", "dart:js":
		return true
	}
	for _, a := range e.Metadata().Annotations() {
		if ctor, ok := a.Element().(model.ConstructorElement); ok && elementIs(ctor.EnclosingElement(), "JS", "dart:_js_annotations") {
			return true
		}
	}
	return false
}

func eraseInterop(t model.TypeImpl, keepUser bool) model.TypeImpl {
	return model.EraseExtensionTypesWith(t, func(i model.InterfaceTypeImpl) model.TypeImpl {
		k := interopType(i, map[model.Element]bool{})
		if k == sdkInterop || keepUser && k == userInterop {
			e := i.Element().(model.InterfaceElementImpl)
			if sdkver.Before(3, 13, 0) {
				// Before Dart 3.13, interop types were erased to their raw thisType.
				return e.ThisType().(model.TypeImpl)
			}
			var args []model.TypeImpl
			for _, p := range e.TypeParameters() {
				b, _ := p.Bound().(model.TypeImpl)
				if b == nil {
					b = model.DynamicTypeImpl_instance
				}
				args = append(args, b)
			}
			alias, _ := i.Alias().(model.InstantiatedTypeAliasElementImpl)
			return model.NewInterfaceTypeImpl(alias, e, model.NullabilitySuffix_none, args)
		}
		return staticInterop(i)
	})
}

func checkInterop(c *context, n ast.Node, left, right model.TypeImpl, isTest bool) {
	if left == nil || right == nil ||
		!containsInterop(left, map[model.Element]bool{}) && !containsInterop(right, map[model.Element]bool{}) {
		return
	}
	sys := c.library.Element.TypeSystem().(model.TypeSystemImpl)
	var code *diagnostic.Code
	sys.CanBeSubtypeOf(left, right, func(a, b model.TypeImpl) model.Rec_F0_TypeImpl_F1_TypeImpl {
		x := sys.PromoteToNonNull(eraseInterop(a, false)).(model.TypeImpl)
		y := sys.PromoteToNonNull(eraseInterop(b, false)).(model.TypeImpl)
		ix := interopType(x, map[model.Element]bool{}) == sdkInterop
		iy := interopType(y, map[model.Element]bool{}) == sdkInterop
		if code == nil && (ix || iy) && !wasmIncompatible(x) && !wasmIncompatible(y) {
			forward := sys.IsSubtypeOf(x, y)
			_, yd := y.(model.DynamicType)
			_, xd := x.(model.DynamicType)
			if isTest {
				switch {
				case !forward && !yd && ix && iy:
					code = codeInvalidRuntimeCheckWithJsInteropTypesJsIsInconsistentJs
				case !forward && !yd && ix:
					code = codeInvalidRuntimeCheckWithJsInteropTypesJsIsDart
				case !forward && !yd:
					code = codeInvalidRuntimeCheckWithJsInteropTypesDartIsJs
				case forward && ix && iy && interopType(b, map[model.Element]bool{}) == userInterop &&
					!sys.IsSubtypeOf(eraseInterop(a, true), eraseInterop(b, true)):
					code = codeInvalidRuntimeCheckWithJsInteropTypesJsIsUnrelatedJs
				}
			} else if !forward && !xd && !yd && !sys.IsSubtypeOf(y, x) {
				switch {
				case ix && iy:
					code = codeInvalidRuntimeCheckWithJsInteropTypesJsAsIncompatibleJs
				case ix:
					code = codeInvalidRuntimeCheckWithJsInteropTypesJsAsDart
				default:
					code = codeInvalidRuntimeCheckWithJsInteropTypesDartAsJs
				}
			}
		}
		if ix {
			x = a.ExtensionTypeErasure().(model.TypeImpl)
		}
		if iy {
			y = b.ExtensionTypeErasure().(model.TypeImpl)
		}
		return model.Rec_F0_TypeImpl_F1_TypeImpl{F0: x, F1: y}
	})
	if code != nil {
		c.report(code, n, left.GetDisplayString(false, false, true), right.GetDisplayString(false, false, true))
	}
}
