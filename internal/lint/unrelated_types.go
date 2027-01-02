package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerUnrelatedTypes() {
	define(codeCollectionMethodsUnrelatedType.Name, func(r *registry) {
		on(r, func(c *context, n *ast.IndexExpression) {
			checkCollectionArgument(c, targetType(n, n.RealTarget()), n.Index(), "[]")
		})
		on(r, func(c *context, n *ast.MethodInvocation) {
			args := n.ArgumentList().Arguments()
			if args.Len() == 1 {
				checkCollectionArgument(c, targetType(n, n.RealTarget()), args.At(0).ArgumentExpression(), n.MethodName().Name())
			}
		})
	})
	define(codeUnrelatedTypeEqualityChecksInExpression.Name, func(r *registry) {
		on(r, func(c *context, n *ast.BinaryExpression) {
			a, b := n.LeftOperand(), n.RightOperand()
			_, an := a.(*ast.NullLiteral)
			_, bn := b.(*ast.NullLiteral)
			if t := n.StaticType(); t != nil && t.IsDartCoreBool() && !an && !bn && equalityTest(n.Operator()) {
				checkEquality(c, codeUnrelatedTypeEqualityChecksInExpression, n.Operator(), a.StaticType(), b.StaticType())
			}
		})
		on(r, func(c *context, n *ast.RelationalPattern) {
			if equalityTest(n.Operator()) {
				checkEquality(c, codeUnrelatedTypeEqualityChecksInPattern, n, n.MatchedValueType(), n.Operand().StaticType())
			}
		})
	})
}

func equalityTest(t *scanner.Token) bool {
	return t.Type == scanner.TokenTypeEqEq || t.Type == scanner.TokenTypeBangEq
}

func checkEquality(c *context, code *diagnostic.Code, at any, left, right model.DartType) {
	if left == nil || right == nil {
		return
	}
	if e := left.Element(); right.IsDartCoreInt() && e != nil && e.Name() != nil && e.Library() != nil &&
		(*e.Name() == "Int32" || *e.Name() == "Int64") && strings.HasPrefix(e.Library().Uri(), "package:fixnum/") {
		return
	}
	if unrelatedTypes(c.library.Element.TypeSystem(), left, right) {
		c.report(code, at, right.GetDisplayString(false, false, true), left.GetDisplayString(false, false, true))
	}
}

func targetType(node ast.Node, target ast.Expression) model.DartType {
	if target != nil {
		return target.StaticType()
	}
	for n := node.Parent(); n != nil; n = n.Parent() {
		switch n := n.(type) {
		case *ast.ClassDeclaration:
			if f := n.DeclaredFragment(); f != nil {
				return f.Element().(model.InterfaceElement).ThisType()
			}
		case *ast.MixinDeclaration:
			if f := n.DeclaredFragment(); f != nil {
				return f.Element().(model.InterfaceElement).ThisType()
			}
		case *ast.EnumDeclaration:
			if f := n.DeclaredFragment(); f != nil {
				return f.Element().(model.InterfaceElement).ThisType()
			}
		case *ast.ExtensionDeclaration:
			if o := n.OnClause(); o != nil {
				return o.ExtendedType().Type()
			}
		}
	}
	return nil
}

func checkCollectionArgument(c *context, target model.DartType, arg ast.Expression, method string) {
	t, ok := target.(model.InterfaceType)
	if !ok || arg.StaticType() == nil {
		return
	}
	p := c.library.Element.TypeProvider()
	var candidates []model.InterfaceElement
	index := 0
	switch method {
	case "contains":
		candidates = []model.InterfaceElement{p.IterableElement()}
	case "[]", "containsKey":
		candidates = []model.InterfaceElement{p.MapElement()}
	case "containsValue":
		candidates, index = []model.InterfaceElement{p.MapElement()}, 1
	case "lookup":
		candidates = []model.InterfaceElement{p.SetElement()}
	case "remove":
		candidates = []model.InterfaceElement{p.ListElement(), p.MapElement()}
		for _, typ := range append([]model.InterfaceType{t}, t.AllSupertypes()...) {
			if e, ok := typ.Element().(model.InterfaceElement); ok && elementInNamedLibrary(e, "Queue", "dart.collection") {
				candidates = append(candidates, e)
				break
			}
		}
		candidates = append(candidates, p.SetElement())
	}
	for _, e := range candidates {
		if collection := t.AsInstanceOf(e); collection != nil && index < len(collection.TypeArguments()) {
			want, actual := collection.TypeArguments()[index], arg.StaticType()
			if unrelatedTypes(c.library.Element.TypeSystem(), actual, want) {
				c.report(codeCollectionMethodsUnrelatedType, arg, actual.GetDisplayString(false, false, true), want.GetDisplayString(false, false, true))
			}
			return
		}
	}
}

func unrelatedTypes(sys model.TypeSystem, a, b model.DartType) bool {
	return compareUnrelatedTypes(sys, a, b, map[[2]model.Element]bool{})
}

func compareUnrelatedTypes(sys model.TypeSystem, a, b model.DartType, bounds map[[2]model.Element]bool) bool {
	if !sdkver.Before(3, 13, 0) {
		// Before Dart 3.13, extension types were not erased and Null vs non-nullable was not treated as unrelated.
		a, b = a.ExtensionTypeErasure(), b.ExtensionTypeErasure()
	}
	_, ad := a.(model.DynamicType)
	_, bd := b.(model.DynamicType)
	if ad || bd || a.IsBottom() || b.IsBottom() {
		return false
	}
	if !sdkver.Before(3, 13, 0) && (a.IsDartCoreNull() && sys.IsNonNullable(b) || b.IsDartCoreNull() && sys.IsNonNullable(a)) {
		return true
	}
	a, b = sys.PromoteToNonNull(a), sys.PromoteToNonNull(b)
	if a.Equal(b) || sys.IsSubtypeOf(a, b) || sys.IsSubtypeOf(b, a) {
		return false
	}
	if x, ok := a.(model.InterfaceType); ok {
		if y, ok := b.(model.InterfaceType); ok {
			xe, ye := x.Element().(model.InterfaceElement), y.Element().(model.InterfaceElement)
			if xe == ye {
				xt, yt := x.TypeArguments(), y.TypeArguments()
				if len(xt) == len(yt) {
					for i := range xt {
						if compareUnrelatedTypes(sys, xt[i], yt[i], bounds) {
							return true
						}
					}
				}
				return false
			}
			s, other := xe.Supertype(), ye.Supertype()
			if s == nil || other == nil || !s.Equal(other) {
				return true
			}
			_, enum := xe.(model.EnumElement)
			if enum || s.IsDartCoreObject() {
				return true
			}
			// Before Dart 3.12, ProtobufEnum subclasses were not special-cased as unrelated.
			return !sdkver.Before(3, 12, 0) && elementIs(s.Element(), "ProtobufEnum", "package:protobuf/src/protobuf/protobuf_enum.dart")
		}
	}
	if x, ok := a.(model.TypeParameterType); ok {
		if y, ok := b.(model.TypeParameterType); ok {
			key := [2]model.Element{x.Element(), y.Element()}
			if bounds[key] {
				return false
			}
			bounds[key] = true
			defer delete(bounds, key)
			xb, yb := x.Element().(model.TypeParameterElement).Bound(), y.Element().(model.TypeParameterElement).Bound()
			return xb != nil && yb != nil && compareUnrelatedTypes(sys, xb, yb, bounds)
		}
	}
	if _, ok := a.(model.FunctionType); ok {
		return unrelatedToFunction(b)
	}
	if _, ok := b.(model.FunctionType); ok {
		return unrelatedToFunction(a)
	}
	_, ar := a.(model.RecordType)
	_, br := b.(model.RecordType)
	return (ar || br) && !sys.IsAssignableTo(a, b, false) && !sys.IsAssignableTo(b, a, false)
}

func unrelatedToFunction(t model.DartType) bool {
	if _, ok := t.(model.FunctionType); ok {
		return false
	}
	if e, ok := t.Element().(model.ClassElement); ok {
		return e.ThisType().(model.InterfaceType).LookUpMethod("call", e.Library(), true, false, false) == nil
	}
	return true
}
