package exhaustive

import (
	"fmt"
	"math"
	"testing"
)

type countedKey struct {
	Key
	name string
	hits *int
}

func (k countedKey) Equal(other Key) bool {
	(*k.hits)++
	o, ok := other.(countedKey)
	return ok && k.name == o.name
}

func (k countedKey) keyHash() uint64 { return hashValue(k.name) }

func TestKeyMapLookupDoesNotCompareEveryKey(t *testing.T) {
	const n = 2000
	var hits int
	m := NewKeyMap[int]()
	for i := range n {
		m.Put(countedKey{name: fmt.Sprint(i), hits: &hits}, i)
	}
	for i := range n {
		if got, ok := m.Get(countedKey{name: fmt.Sprint(i), hits: &hits}); !ok || got != i {
			t.Fatalf("lookup %d = %d, found %v", i, got, ok)
		}
	}
	if hits > 4*n {
		t.Fatalf("%d inserts and lookups used %d equality checks", n, hits)
	}
}

func TestKeyMapPreservesEqualityAndFirstKey(t *testing.T) {
	m := NewKeyMap[int]()
	for i := range 10 {
		m.Put(NewHeadKey(i), i)
	}
	name := NewNameKey("value")
	m.Put(name, 1)
	m.Put(NewRecordNameKey("value"), 2)
	if e := m.Entries()[10]; m.Len() != 11 || e.Key != name || e.Value != 2 {
		t.Fatalf("replacement lost the original key or position: %+v", e)
	}
	if got, ok := m.Get(NewRecordNameKey("value")); !ok || got != 2 {
		t.Fatalf("equal record-name lookup got %d, found %v", got, ok)
	}
	constant := NewMapKey("a", "'a'")
	m.Put(constant, 3)
	if got, ok := m.Get(NewMapKey("a", `"a"`)); !ok || got != 3 {
		t.Fatalf("map key lookup by value got %d, found %v", got, ok)
	}
	nan := NewMapKey(math.NaN(), "nan")
	m.Put(nan, 4)
	if !m.Has(nan) || m.Has(NewMapKey(math.NaN(), "nan")) {
		t.Fatal("non-reflexive map keys must only match by instance")
	}
	env := newTestEnv()
	a := env.createClass("A")
	equalA := env.cache.GetStaticType(env.typeFromStaticType(a))
	m.Put(NewExtensionKey(a, "x", a), 5)
	if got, ok := m.Get(NewExtensionKey(equalA, "x", StaticTypeNever)); !ok || got != 5 {
		t.Fatalf("extension key lookup by equal receiver got %d, found %v", got, ok)
	}
}

func TestMapRestrictionsCompareKeySetsButKeepTheirOrder(t *testing.T) {
	a := NewMapKey("a", "'a'")
	alias := NewMapKey("a", `"a"`)
	b := NewMapKey("b", "'b'")
	left := NewMapTypeRestriction("String", "Object", []*MapKey{a, b, alias}, "")
	right := NewMapTypeRestriction("String", "Object", []*MapKey{b, alias}, "")
	if len(left.Keys) != 2 || left.Keys[0] != a || left.Keys[1] != b || !left.EqualRestriction(right) {
		t.Fatal("restriction did not preserve order while comparing keys as a set")
	}
}
