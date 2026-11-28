package exhaustive

import (
	"fmt"
	"testing"
)

type scaleEnumOps struct {
	envEnumOperations
	typ      *envType
	elements []string
	values   map[string]string
}

func (o scaleEnumOps) GetEnumElements(*envClass) []string {
	return o.elements
}
func (o scaleEnumOps) GetEnumElementType(string) *envType {
	return o.typ
}
func (o scaleEnumOps) GetEnumElementName(e string) string {
	return e
}
func (o scaleEnumOps) GetEnumElementValue(e string) (string, bool) {
	if v, ok := o.values[e]; ok {
		return v, true
	}
	return e, true
}

func scaleEnum(n int) (*testEnv, scaleEnumOps) {
	env := newTestEnv()
	cls := &envClass{name: "E", isEnum: true}
	env.addClass(cls)
	ops := scaleEnumOps{typ: env.iface(cls), elements: make([]string, n)}
	for i := range ops.elements {
		ops.elements[i] = fmt.Sprintf("E.e%d", i)
	}
	return env, ops
}

func TestEnumAliasesKeepDeclarationOrder(t *testing.T) {
	env, ops := scaleEnum(3)
	ops.values = map[string]string{"E.e2": "E.e0"}
	info := NewEnumInfo(&envTypeOperations{env}, env.cache, ops, ops.typ.cls)
	elems := info.enumElementTypes()
	if len(elems) != 2 || elems[0].Name() != "E.e2" || elems[1].Name() != "E.e1" || info.GetEnumElement("E.e0") != elems[0] {
		t.Fatalf("unexpected enum order or alias lookup: %v", elems)
	}
}

func TestMissingEnumValueFailsAtLookup(t *testing.T) {
	env, ops := scaleEnum(1)
	info := NewEnumInfo(&envTypeOperations{env}, env.cache, ops, ops.typ.cls)
	defer func() {
		if recover() == nil {
			t.Error("missing enum value did not fail at lookup")
		}
	}()
	info.GetEnumElement("E.missing")
}

func BenchmarkSubtypeScale(b *testing.B) {
	for _, n := range []int{250, 500} {
		b.Run(fmt.Sprintf("sealed/%d", n), func(b *testing.B) {
			env := newTestEnv()
			root := env.createClass("S", sealed())
			for i := range n {
				env.createClass(fmt.Sprintf("S%d", i), inherits(root))
			}
			root.GetSubtypes(nil)
			b.ResetTimer()
			for range b.N {
				if len(ExpandSealedSubtypes(root, nil)) != n {
					b.Fatal("missing sealed subtypes")
				}
			}
		})
	}
	for _, n := range []int{1000, 2000} {
		b.Run(fmt.Sprintf("enum/%d", n), func(b *testing.B) {
			env, ops := scaleEnum(n)
			b.ResetTimer()
			for range b.N {
				info := NewEnumInfo(&envTypeOperations{env}, env.cache, ops, ops.typ.cls)
				root := NewEnumStaticType(&envTypeOperations{env}, env.cache, ops.typ, info)
				if len(ExpandSealedSubtypes(root, nil)) != n {
					b.Fatal("missing enum values")
				}
			}
		})
	}
}

func BenchmarkMapRestrictionScale(b *testing.B) {
	for _, n := range []int{500, 2000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			forward, backward := make([]*MapKey, n), make([]*MapKey, n)
			for i := range n {
				forward[i] = NewMapKey(i, fmt.Sprint(i))
				backward[n-1-i] = NewMapKey(i, fmt.Sprint(i))
			}
			b.ResetTimer()
			for range b.N {
				left := NewMapTypeRestriction("int", "Object", forward, "<int,Object>")
				right := NewMapTypeRestriction("int", "Object", backward, "<int,Object>")
				if !left.EqualRestriction(right) {
					b.Fatal("restriction equality depended on key order")
				}
			}
		})
	}
}
