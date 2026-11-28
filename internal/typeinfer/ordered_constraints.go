package typeinfer

import . "github.com/codenameakshay/dartgo/internal/flow"

// ConstraintMap maps type parameters to their merged constraints in the order the parameters were first
// constrained, which is how Dart's map iterates.
type ConstraintMap[V any] struct {
	index map[SharedTypeParameter]int
	keys  []SharedTypeParameter
	vals  []V
}

func NewConstraintMap[V any]() *ConstraintMap[V] {
	return &ConstraintMap[V]{index: map[SharedTypeParameter]int{}}
}

func (m *ConstraintMap[V]) Put(k SharedTypeParameter, v V) {
	if i, ok := m.index[k]; ok {
		m.vals[i] = v
		return
	}
	m.index[k] = len(m.keys)
	m.keys = append(m.keys, k)
	m.vals = append(m.vals, v)
}

func (m *ConstraintMap[V]) Get(k SharedTypeParameter) V {
	var z V
	if m == nil {
		return z
	}
	if i, ok := m.index[k]; ok {
		return m.vals[i]
	}
	return z
}

func (m *ConstraintMap[V]) Has(k SharedTypeParameter) bool {
	if m == nil {
		return false
	}
	_, ok := m.index[k]
	return ok
}

func (m *ConstraintMap[V]) Len() int {
	if m == nil {
		return 0
	}
	return len(m.keys)
}

// Keys returns a copy of the keys in insertion order.
func (m *ConstraintMap[V]) Keys() []SharedTypeParameter {
	if m == nil {
		return nil
	}
	return append([]SharedTypeParameter(nil), m.keys...)
}

// ToMap is the entries as a Go map; the order is lost.
func (m *ConstraintMap[V]) ToMap() map[SharedTypeParameter]V {
	r := make(map[SharedTypeParameter]V, m.Len())
	if m != nil {
		for i, k := range m.keys {
			r[k] = m.vals[i]
		}
	}
	return r
}
