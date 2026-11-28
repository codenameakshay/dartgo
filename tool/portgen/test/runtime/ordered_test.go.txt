package rt

import (
	"reflect"
	"testing"
)

func TestOrderedMapKeepsInsertionOrder(t *testing.T) {
	m := rtNewOrderedMap[string, int]()
	m.Put("a", 1)
	m.Put("b", 2)
	m.Put("c", 3)
	m.Put("b", 20)
	if got := m.Keys(); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("replacing a value moved its key: %v", got)
	}
	m.Remove("a")
	m.Put("a", 4)
	if got := m.Keys(); !reflect.DeepEqual(got, []string{"b", "c", "a"}) {
		t.Fatalf("a removed key put again must go last: %v", got)
	}
	if got := m.Values(); !reflect.DeepEqual(got, []int{20, 3, 4}) {
		t.Fatalf("values: %v", got)
	}
	var es []string
	for _, e := range m.Entries() {
		es = append(es, e.Key)
	}
	if !reflect.DeepEqual(es, []string{"b", "c", "a"}) {
		t.Fatalf("entries: %v", es)
	}
	if m.Len() != 3 || !m.Has("c") || m.Has("zz") {
		t.Fatalf("len or has: %d", m.Len())
	}
}

func TestOrderedMapManyRemovals(t *testing.T) {
	m := rtNewOrderedMap[int, int]()
	for i := 0; i < 200; i++ {
		m.Put(i, i)
	}
	for i := 0; i < 200; i += 2 {
		m.Remove(i)
	}
	m.Put(0, 0)
	m.Put(1000, 1)
	var want []int
	for i := 1; i < 200; i += 2 {
		want = append(want, i)
	}
	want = append(want, 0, 1000)
	if got := m.Keys(); !reflect.DeepEqual(got, want) {
		t.Fatalf("order after compaction: %v", got)
	}
	if m.Get(199) != 199 || m.Get(0) != 0 || m.Len() != 102 {
		t.Fatalf("lookups after compaction")
	}
	m.Remove(1000)
	m.Remove(0)
	if got := m.Keys(); !reflect.DeepEqual(got, want[:100]) {
		t.Fatalf("removing the tail: %v", got)
	}
}

func TestOrderedMapAddAllPutIfAbsentForEach(t *testing.T) {
	a := rtNewOrderedMap[string, int]()
	a.Put("x", 1)
	a.Put("y", 2)
	b := rtNewOrderedMap[string, int]()
	b.Put("y", 20)
	b.Put("w", 5)
	a.AddAll(b)
	if got := a.Keys(); !reflect.DeepEqual(got, []string{"x", "y", "w"}) {
		t.Fatalf("addAll order: %v", got)
	}
	if v := a.PutIfAbsent("v", func() int { return 7 }); v != 7 {
		t.Fatalf("putIfAbsent value")
	}
	if v := a.PutIfAbsent("x", func() int { return 9 }); v != 1 {
		t.Fatalf("putIfAbsent must keep the old value")
	}
	var seen []string
	a.ForEach(func(k string, _ int) { seen = append(seen, k) })
	if !reflect.DeepEqual(seen, []string{"x", "y", "w", "v"}) {
		t.Fatalf("forEach order: %v", seen)
	}
	a.RemoveWhere(func(k string, _ int) bool { return k == "y" || k == "v" })
	if got := a.Keys(); !reflect.DeepEqual(got, []string{"x", "w"}) {
		t.Fatalf("removeWhere: %v", got)
	}
	var nilMap *rtOrderedMap[string, int]
	if nilMap.Len() != 0 || nilMap.Has("a") || nilMap.Get("a") != 0 || nilMap.Keys() != nil {
		t.Fatalf("a nil map reads as empty")
	}
}

func TestOrderedSetOrder(t *testing.T) {
	a := rtOrderedSetOf(3, 1, 2)
	b := rtOrderedSetOf(2, 5, 4, 1)
	if got := a.Union(b).Items(); !reflect.DeepEqual(got, []int{3, 1, 2, 5, 4}) {
		t.Fatalf("union: %v", got)
	}
	if got := a.Intersection(b).Items(); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("intersection: %v", got)
	}
	if got := b.Difference(a).Items(); !reflect.DeepEqual(got, []int{5, 4}) {
		t.Fatalf("difference: %v", got)
	}
	a.Remove(3)
	a.Add(3)
	if got := a.Items(); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("re-added item goes last: %v", got)
	}
	if a.Add(3) || !a.Add(9) {
		t.Fatalf("add reports whether the item was new")
	}
}

type rtKey struct{ id int }

func (k rtKey) Equal(o any) bool { x, ok := o.(rtKey); return ok && x.id == k.id }
func (k rtKey) Hash() int        { return k.id }

func TestHashedKeysKeepInsertionOrder(t *testing.T) {
	m := rtNewHashMap[rtKey, int]()
	for _, id := range []int{5, 3, 9, 1} {
		m.Put(rtKey{id}, id)
	}
	m.Remove(rtKey{3})
	m.Put(rtKey{3}, 33)
	m.Put(rtKey{5}, 55)
	var ids []int
	for _, k := range m.Keys() {
		ids = append(ids, k.id)
	}
	if !reflect.DeepEqual(ids, []int{5, 9, 1, 3}) {
		t.Fatalf("hashed map order: %v", ids)
	}
	s := rtHashSetOf(rtKey{2}, rtKey{1}, rtKey{2}, rtKey{0})
	ids = nil
	for _, k := range rtHashUnion(s, rtHashSetOf(rtKey{7}, rtKey{1})).Items() {
		ids = append(ids, k.id)
	}
	if !reflect.DeepEqual(ids, []int{2, 1, 0, 7}) {
		t.Fatalf("hashed union order: %v", ids)
	}
}
