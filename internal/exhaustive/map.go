// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/types/map.dart.
package exhaustive

import "strings"

// MapPatternStaticType is the StaticType for a map pattern type using a
// MapTypeRestriction for its uniqueness.
type MapPatternStaticType[T comparable] struct {
	*RestrictedStaticType[T]
	mapRestriction *MapTypeRestriction[T]
}

func NewMapPatternStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, restriction *MapTypeRestriction[T], name string) *MapPatternStaticType[T] {
	m := &MapPatternStaticType[T]{newRestrictedStaticType[T](typeOperations, fieldLookup, typ, restriction, name), restriction}
	m.setSelf(m)
	return m
}

func (m *MapPatternStaticType[T]) SpaceToText(spaceProperties, additionalSpaceProperties *KeyMap[*Space]) string {
	var sb strings.Builder
	sb.WriteString(m.mapRestriction.TypeArgumentsText)
	sb.WriteString("{")
	for i, e := range additionalSpaceProperties.Entries() {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(e.Key.String() + ": " + e.Value.String())
	}
	sb.WriteString("}")
	return sb.String()
}

func (m *MapPatternStaticType[T]) WitnessToDart(buffer DartTemplateBuffer, witness *PropertyWitness, witnessFields *KeyMap[*PropertyWitness], forCorrection bool) {
	buffer.Write("{")
	comma := ""
	for _, key := range m.mapRestriction.Keys {
		buffer.Write(comma)
		buffer.Write(key.ValueAsText)
		buffer.Write(": ")
		if w, ok := witnessFields.Get(key); ok {
			w.WitnessToDart(buffer, forCorrection)
		} else {
			buffer.Write("_")
		}
		comma = ", "
	}
	buffer.Write("}")
	writeObjectFields(buffer, witnessFields, forCorrection, func(k Key) bool {
		_, isMap := k.(*MapKey)
		return !isMap
	})
}

// MapTypeRestriction is the Restriction used for creating a unique
// MapPatternStaticType for a map pattern. Uniqueness is defined by the key and
// value types and the key values of the map pattern, which lets overlap
// between map patterns with the same keys be detected.
type MapTypeRestriction[T comparable] struct {
	KeyType           T
	ValueType         T
	Keys              []*MapKey // read-only, in insertion order
	TypeArgumentsText string
	keySet            *KeyMap[struct{}]
}

// NewMapTypeRestriction keeps the first occurrence of each key.
func NewMapTypeRestriction[T comparable](keyType, valueType T, keys []*MapKey, typeArgumentsText string) *MapTypeRestriction[T] {
	keySet := restrictionKeySet(keys)
	unique := make([]*MapKey, 0, keySet.Len())
	for _, e := range keySet.Entries() {
		unique = append(unique, e.Key.(*MapKey))
	}
	return &MapTypeRestriction[T]{keyType, valueType, unique, typeArgumentsText, keySet}
}

func restrictionKeySet(keys []*MapKey) *KeyMap[struct{}] {
	set := NewKeyMap[struct{}]()
	for _, k := range keys {
		set.Put(k, struct{}{})
	}
	return set
}

// IsUnrestricted: a map pattern containing only a rest pattern covers the
// whole type.
func (r *MapTypeRestriction[T]) IsUnrestricted() bool { return len(r.Keys) == 0 }

func (r *MapTypeRestriction[T]) containsAll(other []*MapKey) bool {
	keys := r.keySet
	if keys == nil {
		keys = restrictionKeySet(r.Keys)
	}
	for _, o := range other {
		if !keys.Has(o) {
			return false
		}
	}
	return true
}

func (r *MapTypeRestriction[T]) EqualRestriction(other Restriction[T]) bool {
	o, ok := other.(*MapTypeRestriction[T])
	if !ok {
		return false
	}
	if r == o {
		return true
	}
	return r.KeyType == o.KeyType && r.ValueType == o.ValueType && len(r.Keys) == len(o.Keys) && r.containsAll(o.Keys)
}

func (r *MapTypeRestriction[T]) IsSubtypeOf(typeOperations TypeOperations[T], other Restriction[T]) bool {
	if other.IsUnrestricted() {
		return true
	}
	o, ok := other.(*MapTypeRestriction[T])
	if !ok {
		return false
	}
	if !typeOperations.IsSubtypeOf(r.KeyType, o.KeyType) {
		return false
	}
	if !typeOperations.IsSubtypeOf(r.ValueType, o.ValueType) {
		return false
	}
	return r.containsAll(o.Keys)
}

func (r *MapTypeRestriction[T]) String() string {
	var sb strings.Builder
	sb.WriteString(r.TypeArgumentsText)
	sb.WriteString("{")
	comma := ""
	for _, k := range r.Keys {
		sb.WriteString(comma + k.String() + ": ()")
		comma = ", "
	}
	sb.WriteString("}")
	return sb.String()
}
