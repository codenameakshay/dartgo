// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/key.dart.
package exhaustive

import (
	"fmt"

	"github.com/codenameakshay/dartgo/internal/project"
)

// Key identifies a property or additional property (list element, map entry)
// of a value. Keys compare with Equal; Go values of Key are not comparable.
type Key interface {
	Name() string
	CompareTo(other Key) int
	Equal(other Key) bool
	String() string
}

// ListKey tags HeadKey, RestKey and TailKey.
type ListKey interface {
	Key
	isListKey()
}

// RecordKey tags RecordIndexKey and RecordNameKey.
type RecordKey interface {
	Key
	isRecordKey()
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// MapKey is an entry in a map whose key is a constant Value. Value must be
// comparable with ==.
type MapKey struct {
	Value       any
	ValueAsText string
}

func NewMapKey(value any, valueAsText string) *MapKey { return &MapKey{value, valueAsText} }

func (k *MapKey) Name() string { return "[" + k.ValueAsText + "]" }
func (k *MapKey) Equal(other Key) bool {
	o, ok := other.(*MapKey)
	return ok && (k == o || k.Value == o.Value)
}
func (k *MapKey) String() string { return k.ValueAsText }
func (k *MapKey) CompareTo(other Key) int {
	switch o := other.(type) {
	case *MapKey:
		return project.CompareDartStrings(k.ValueAsText, o.ValueAsText)
	case *HeadKey, *RestKey, *TailKey:
		return 1
	}
	return -1
}

// HeadKey is an element in a list accessed by an Index from the start.
type HeadKey struct{ Index int }

func NewHeadKey(index int) *HeadKey { return &HeadKey{index} }

func (k *HeadKey) isListKey()   {}
func (k *HeadKey) Name() string { return fmt.Sprintf("[%d]", k.Index) }
func (k *HeadKey) Equal(other Key) bool {
	o, ok := other.(*HeadKey)
	return ok && k.Index == o.Index
}
func (k *HeadKey) String() string { return fmt.Sprintf("HeadKey(%d)", k.Index) }
func (k *HeadKey) CompareTo(other Key) int {
	if o, ok := other.(*HeadKey); ok {
		return cmpInt(k.Index, o.Index)
	}
	return -1
}

// TailKey is an element in a list accessed by an Index from the end.
type TailKey struct{ Index int }

func NewTailKey(index int) *TailKey { return &TailKey{index} }

func (k *TailKey) isListKey()   {}
func (k *TailKey) Name() string { return fmt.Sprintf("[%d]", -(k.Index + 1)) }
func (k *TailKey) Equal(other Key) bool {
	o, ok := other.(*TailKey)
	return ok && k.Index == o.Index
}
func (k *TailKey) String() string { return fmt.Sprintf("TailKey(%d)", k.Index) }
func (k *TailKey) CompareTo(other Key) int {
	switch o := other.(type) {
	case *TailKey:
		return -cmpInt(k.Index, o.Index)
	case *HeadKey, *RestKey:
		return 1
	}
	return -1
}

// RestKey is a sublist from the HeadSize'th index to the TailSize'th last.
type RestKey struct{ HeadSize, TailSize int }

func NewRestKey(headSize, tailSize int) *RestKey { return &RestKey{headSize, tailSize} }

func (k *RestKey) isListKey()   {}
func (k *RestKey) Name() string { return fmt.Sprintf("[%d:%d]", k.HeadSize, -k.TailSize) }
func (k *RestKey) Equal(other Key) bool {
	o, ok := other.(*RestKey)
	return ok && k.HeadSize == o.HeadSize && k.TailSize == o.TailSize
}
func (k *RestKey) String() string { return fmt.Sprintf("RestKey(%d,%d)", k.HeadSize, k.TailSize) }
func (k *RestKey) CompareTo(other Key) int {
	switch o := other.(type) {
	case *RestKey:
		r := cmpInt(k.HeadSize, o.HeadSize)
		if r == 0 {
			r = -cmpInt(k.TailSize, o.TailSize)
		}
		return r
	case *HeadKey:
		return 1
	}
	return -1
}

// NameKey is the key for a regular object member.
type NameKey struct{ name string }

func NewNameKey(name string) *NameKey { return &NameKey{name} }

// nameKeyName reports the name of k when k is a NameKey, RecordIndexKey or
// RecordNameKey (the Dart NameKey hierarchy).
func nameKeyName(k Key) (string, bool) {
	switch o := k.(type) {
	case *NameKey:
		return o.name, true
	case *RecordIndexKey:
		return o.name, true
	case *RecordNameKey:
		return o.name, true
	}
	return "", false
}

func (k *NameKey) Name() string { return k.name }
func (k *NameKey) Equal(other Key) bool {
	n, ok := nameKeyName(other)
	return ok && n == k.name
}
func (k *NameKey) String() string { return "NameKey(" + k.name + ")" }
func (k *NameKey) CompareTo(other Key) int {
	switch o := other.(type) {
	case *RecordIndexKey:
		return 1
	case *NameKey:
		return project.CompareDartStrings(k.name, o.name)
	case *RecordNameKey:
		return project.CompareDartStrings(k.name, o.name)
	case *ExtensionKey:
		return -1
	}
	return 1
}

// RecordIndexKey is the NameKey for an indexed record field.
type RecordIndexKey struct {
	NameKey
	Index int
}

func NewRecordIndexKey(index int) *RecordIndexKey {
	return &RecordIndexKey{NameKey{fmt.Sprintf("$%d", index+1)}, index}
}

func (k *RecordIndexKey) isRecordKey() {}
func (k *RecordIndexKey) CompareTo(other Key) int {
	switch o := other.(type) {
	case *RecordIndexKey:
		return cmpInt(k.Index, o.Index)
	case *NameKey, *RecordNameKey, *ExtensionKey:
		return -1
	}
	return 1
}

// RecordNameKey is the NameKey for a named record field.
type RecordNameKey struct{ NameKey }

func NewRecordNameKey(name string) *RecordNameKey { return &RecordNameKey{NameKey{name}} }

func (k *RecordNameKey) isRecordKey() {}

// ExtensionKey is the key for an extension member.
type ExtensionKey struct {
	ReceiverType StaticType
	name         string
	Type         StaticType
}

func NewExtensionKey(receiverType StaticType, name string, typ StaticType) *ExtensionKey {
	return &ExtensionKey{receiverType, name, typ}
}

func (k *ExtensionKey) Name() string { return k.name }
func (k *ExtensionKey) Equal(other Key) bool {
	o, ok := other.(*ExtensionKey)
	return ok && (k == o || (k.ReceiverType.Equal(o.ReceiverType) && k.name == o.name))
}
func (k *ExtensionKey) String() string {
	return fmt.Sprintf("ExtensionKey(%s.%s:%s)", k.ReceiverType, k.name, k.Type)
}
func (k *ExtensionKey) CompareTo(other Key) int {
	if o, ok := other.(*ExtensionKey); ok {
		r := project.CompareDartStrings(k.ReceiverType.Name(), o.ReceiverType.Name())
		if r == 0 {
			r = project.CompareDartStrings(k.name, o.name)
		}
		return r
	}
	return 1
}

// KeyEntry is one entry of a KeyMap.
type KeyEntry[V any] struct {
	Key   Key
	Value V
}

// KeyMap is an insertion-ordered map keyed by Key equality, matching the
// iteration order of Dart's LinkedHashMap. A nil *KeyMap is an empty map.
type KeyMap[V any] struct {
	entries []KeyEntry[V]
	index   map[uint64][]int
}

func NewKeyMap[V any]() *KeyMap[V] { return &KeyMap[V]{} }

func (m *KeyMap[V]) Len() int {
	if m == nil {
		return 0
	}
	return len(m.entries)
}

// Entries returns a read-only view in insertion order.
func (m *KeyMap[V]) Entries() []KeyEntry[V] {
	if m == nil {
		return nil
	}
	return m.entries
}

func (m *KeyMap[V]) Keys() []Key {
	keys := make([]Key, 0, m.Len())
	for _, e := range m.Entries() {
		keys = append(keys, e.Key)
	}
	return keys
}

func (m *KeyMap[V]) Get(key Key) (V, bool) {
	if i := m.indexOf(key); i >= 0 {
		return m.entries[i].Value, true
	}
	var zero V
	return zero, false
}

func (m *KeyMap[V]) Has(key Key) bool {
	_, ok := m.Get(key)
	return ok
}

// Put sets key, keeping the position of an existing equal key.
func (m *KeyMap[V]) Put(key Key, value V) {
	if i := m.indexOf(key); i >= 0 {
		m.entries[i].Value = value
		return
	}
	m.insert(key, value)
}

func (m *KeyMap[V]) PutIfAbsent(key Key, create func() V) V {
	if v, ok := m.Get(key); ok {
		return v
	}
	v := create()
	m.insert(key, v)
	return v
}

func (m *KeyMap[V]) indexOf(key Key) int {
	if m == nil {
		return -1
	}
	if m.index == nil {
		for i, e := range m.entries {
			if e.Key.Equal(key) {
				return i
			}
		}
	} else {
		for _, i := range m.index[keyHash(key)] {
			if m.entries[i].Key.Equal(key) {
				return i
			}
		}
	}
	return -1
}

func (m *KeyMap[V]) insert(key Key, value V) {
	const linearLimit = 8
	if m.index == nil && len(m.entries) == linearLimit {
		m.index = make(map[uint64][]int, len(m.entries)+1)
		for i, e := range m.entries {
			h := keyHash(e.Key)
			m.index[h] = append(m.index[h], i)
		}
	}
	if m.index != nil {
		h := keyHash(key)
		m.index[h] = append(m.index[h], len(m.entries))
	}
	m.entries = append(m.entries, KeyEntry[V]{key, value})
}
