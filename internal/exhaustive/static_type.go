// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/static_type.dart.
package exhaustive

import "strings"

// StaticType is a static type in the exhaustiveness type system. Compare with
// Equal, not ==.
type StaticType interface {
	// Fields returns the static types of the fields exposed for record
	// destructuring, including inherited fields.
	Fields() *KeyMap[StaticType]
	// GetPropertyType returns the static type for key, or nil.
	GetPropertyType(lookup ObjectPropertyLookup, key Key) StaticType
	// GetAdditionalPropertyType returns the static type of a map entry, list
	// element or list range, or nil.
	GetAdditionalPropertyType(key Key) StaticType
	IsSubtypeOf(other StaticType) bool
	IsSealed() bool
	IsPrivate() bool
	IsEnumSubtype() bool
	// LibraryUri returns the library URI of the type, or "".
	LibraryUri() string
	IsRecord() bool
	IsImplicitlyNullable() bool
	Name() string
	TypeToDart(buffer DartTemplateBuffer)
	Nullable() StaticType
	NonNullable() StaticType
	GetSubtypes(keysOfInterest []Key) []StaticType
	SpaceToText(spaceProperties, additionalSpaceProperties *KeyMap[*Space]) string
	WitnessToDart(buffer DartTemplateBuffer, witness *PropertyWitness, witnessFields *KeyMap[*PropertyWitness], forCorrection bool)
	Equal(other StaticType) bool
	String() string
}

// ObjectPropertyLookup gives access to the members defined on Object.
type ObjectPropertyLookup interface {
	// GetObjectFieldType returns the static type of the Object member for key,
	// or nil.
	GetObjectFieldType(key Key) StaticType
}

var (
	StaticTypeNonNullableObject StaticType = newNonNullableObject()
	StaticTypeNever             StaticType = newNeverType()
	StaticTypeNull              StaticType = newNullType()
	StaticTypeNullableObject    StaticType = NewNullableStaticType(StaticTypeNonNullableObject)
)

type baseStaticType struct{ self StaticType }

func (b *baseStaticType) setSelf(self StaticType) { b.self = self }

func (b *baseStaticType) IsRecord() bool                           { return false }
func (b *baseStaticType) Fields() *KeyMap[StaticType]              { return nil }
func (b *baseStaticType) GetAdditionalPropertyType(Key) StaticType { return nil }
func (b *baseStaticType) GetSubtypes([]Key) []StaticType           { return nil }
func (b *baseStaticType) String() string                           { return b.self.Name() }

func (b *baseStaticType) GetPropertyType(lookup ObjectPropertyLookup, key Key) StaticType {
	t, _ := b.self.Fields().Get(key)
	return t
}

func (b *baseStaticType) IsSubtypeOf(other StaticType) bool {
	if b.self.Equal(other) {
		return true
	}
	if StaticTypeNullableObject.Equal(other) {
		return true
	}
	if w, ok := other.(*WrappedStaticType); ok {
		return b.self.IsSubtypeOf(w.wrappedType) && b.self.IsSubtypeOf(w.impliedType)
	}
	return false
}

func (b *baseStaticType) SpaceToText(spaceProperties, additionalSpaceProperties *KeyMap[*Space]) string {
	self := b.self
	if StaticTypeNullableObject.Equal(self) && spaceProperties.Len() == 0 {
		return "()"
	}
	if StaticTypeNever.Equal(self) && spaceProperties.Len() == 0 {
		return "∅"
	}
	if spaceProperties.Len() == 0 {
		return self.Name()
	}
	var sb strings.Builder
	sb.WriteString(self.Name())
	sb.WriteString("(")
	for i, e := range spaceProperties.Entries() {
		if i > 0 {
			sb.WriteString(", ")
		}
		if ek, ok := e.Key.(*ExtensionKey); ok {
			sb.WriteString(ek.ReceiverType.String() + "." + ek.name + ": " + e.Value.String() + " (" + ek.Type.String() + ")")
		} else {
			sb.WriteString(e.Key.Name() + ": " + e.Value.String())
		}
	}
	sb.WriteString(")")
	return sb.String()
}

func (b *baseStaticType) WitnessToDart(buffer DartTemplateBuffer, witness *PropertyWitness, witnessFields *KeyMap[*PropertyWitness], forCorrection bool) {
	self := b.self
	if StaticTypeNullableObject.Equal(self) && witnessFields.Len() == 0 {
		buffer.Write("_")
	} else if StaticTypeNull.Equal(self) && witnessFields.Len() == 0 {
		buffer.Write("null")
	} else {
		self.TypeToDart(buffer)
		buffer.Write("(")
		comma := ""
		for _, e := range witnessFields.Entries() {
			buffer.Write(comma)
			comma = ", "
			buffer.Write(e.Key.Name())
			buffer.Write(": ")
			e.Value.WitnessToDart(buffer, forCorrection)
		}
		buffer.Write(")")
	}
}

func objectFieldPropertyType(t StaticType, lookup ObjectPropertyLookup, key Key) StaticType {
	if f, ok := t.Fields().Get(key); ok {
		return f
	}
	return lookup.GetObjectFieldType(key)
}

type nonNullableObjectType struct {
	baseStaticType
	label string
}

func newNonNullableObject() StaticType {
	t := &nonNullableObjectType{label: "Object"}
	t.self = t
	return t
}

func (t *nonNullableObjectType) GetPropertyType(l ObjectPropertyLookup, k Key) StaticType {
	return objectFieldPropertyType(t, l, k)
}
func (t *nonNullableObjectType) IsSealed() bool { return false }
func (t *nonNullableObjectType) IsSubtypeOf(other StaticType) bool {
	return t.baseStaticType.IsSubtypeOf(other) || StaticTypeNullableObject.Equal(other)
}
func (t *nonNullableObjectType) Name() string                    { return "Object" }
func (t *nonNullableObjectType) Nullable() StaticType            { return StaticTypeNullableObject }
func (t *nonNullableObjectType) NonNullable() StaticType         { return t }
func (t *nonNullableObjectType) IsImplicitlyNullable() bool      { return false }
func (t *nonNullableObjectType) TypeToDart(b DartTemplateBuffer) { b.WriteCoreType(t.Name()) }
func (t *nonNullableObjectType) IsEnumSubtype() bool             { return false }
func (t *nonNullableObjectType) LibraryUri() string              { return "" }
func (t *nonNullableObjectType) IsPrivate() bool                 { return false }
func (t *nonNullableObjectType) Equal(other StaticType) bool     { return StaticType(t) == other }

type neverType struct {
	baseStaticType
	label string
}

func newNeverType() StaticType {
	t := &neverType{label: "Never"}
	t.self = t
	return t
}

func (t *neverType) GetPropertyType(l ObjectPropertyLookup, k Key) StaticType {
	return objectFieldPropertyType(t, l, k)
}
func (t *neverType) IsSealed() bool                  { return false }
func (t *neverType) IsSubtypeOf(StaticType) bool     { return true }
func (t *neverType) Name() string                    { return "Never" }
func (t *neverType) Nullable() StaticType            { return StaticTypeNull }
func (t *neverType) NonNullable() StaticType         { return t }
func (t *neverType) IsImplicitlyNullable() bool      { return false }
func (t *neverType) TypeToDart(b DartTemplateBuffer) { b.WriteCoreType(t.Name()) }
func (t *neverType) IsEnumSubtype() bool             { return false }
func (t *neverType) LibraryUri() string              { return "" }
func (t *neverType) IsPrivate() bool                 { return false }
func (t *neverType) Equal(other StaticType) bool     { return StaticType(t) == other }

// NullableStaticType is the nullable form of Underlying.
type NullableStaticType struct {
	baseStaticType
	Underlying StaticType
}

func NewNullableStaticType(underlying StaticType) *NullableStaticType {
	t := &NullableStaticType{Underlying: underlying}
	t.self = t
	return t
}

// nullableUnderlying returns the underlying type of t when t is a
// NullableStaticType or the Null type.
func nullableUnderlying(t StaticType) (StaticType, bool) {
	switch n := t.(type) {
	case *NullableStaticType:
		return n.Underlying, true
	case *nullType:
		return n.Underlying, true
	}
	return nil, false
}

func (t *NullableStaticType) GetPropertyType(l ObjectPropertyLookup, k Key) StaticType {
	return objectFieldPropertyType(t.self, l, k)
}
func (t *NullableStaticType) IsSealed() bool { return true }
func (t *NullableStaticType) GetSubtypes([]Key) []StaticType {
	return []StaticType{t.Underlying, StaticTypeNull}
}
func (t *NullableStaticType) IsSubtypeOf(other StaticType) bool {
	if t.baseStaticType.IsSubtypeOf(other) {
		return true
	}
	if t.self.Equal(other) {
		return true
	}
	u, ok := nullableUnderlying(other)
	return ok && t.Underlying.IsSubtypeOf(u)
}
func (t *NullableStaticType) Name() string {
	if t.Underlying.IsImplicitlyNullable() {
		return t.Underlying.Name()
	}
	return t.Underlying.Name() + "?"
}
func (t *NullableStaticType) IsImplicitlyNullable() bool { return true }
func (t *NullableStaticType) Nullable() StaticType       { return t.self }
func (t *NullableStaticType) NonNullable() StaticType    { return t.Underlying }
func (t *NullableStaticType) Equal(other StaticType) bool {
	if StaticType(t) == other {
		return true
	}
	u, ok := nullableUnderlying(other)
	return ok && t.Underlying.Equal(u)
}
func (t *NullableStaticType) TypeToDart(b DartTemplateBuffer) {
	t.Underlying.TypeToDart(b)
	if !t.Underlying.IsImplicitlyNullable() {
		b.Write("?")
	}
}
func (t *NullableStaticType) IsEnumSubtype() bool { return t.Underlying.IsEnumSubtype() }
func (t *NullableStaticType) LibraryUri() string  { return t.Underlying.LibraryUri() }
func (t *NullableStaticType) IsPrivate() bool     { return strings.HasPrefix(t.self.Name(), "_") }

// nullType is the built-in Null type: a NullableStaticType of Never.
type nullType struct{ NullableStaticType }

func newNullType() StaticType {
	t := &nullType{NullableStaticType{Underlying: StaticTypeNever}}
	t.self = t
	return t
}

func (t *nullType) IsSealed() bool                  { return false }
func (t *nullType) GetSubtypes([]Key) []StaticType  { return nil }
func (t *nullType) IsImplicitlyNullable() bool      { return true }
func (t *nullType) Name() string                    { return "Null" }
func (t *nullType) TypeToDart(b DartTemplateBuffer) { b.WriteCoreType("Null") }
func (t *nullType) Equal(other StaticType) bool     { return t.NullableStaticType.Equal(other) }

// nonNullableBase is the embedded part of NonNullableStaticType: it caches the
// nullable form.
type nonNullableBase struct {
	baseStaticType
	nullable StaticType
}

func (b *nonNullableBase) Nullable() StaticType {
	if b.nullable == nil {
		b.nullable = NewNullableStaticType(b.self)
	}
	return b.nullable
}
func (b *nonNullableBase) NonNullable() StaticType { return b.self }

// WrappedStaticType behaves like its wrapped type but is also a subtype of
// the implied type.
type WrappedStaticType struct {
	baseStaticType
	wrappedType, impliedType StaticType
	nonNullable, nullable    StaticType
}

func NewWrappedStaticType(wrappedType, impliedType StaticType) *WrappedStaticType {
	t := &WrappedStaticType{wrappedType: wrappedType, impliedType: impliedType}
	t.self = t
	return t
}

func (t *WrappedStaticType) WrappedType() StaticType { return t.wrappedType }
func (t *WrappedStaticType) ImpliedType() StaticType { return t.impliedType }

func (t *WrappedStaticType) Fields() *KeyMap[StaticType] { return t.wrappedType.Fields() }
func (t *WrappedStaticType) GetPropertyType(l ObjectPropertyLookup, k Key) StaticType {
	return t.wrappedType.GetPropertyType(l, k)
}
func (t *WrappedStaticType) IsRecord() bool                  { return t.wrappedType.IsRecord() }
func (t *WrappedStaticType) IsSealed() bool                  { return t.wrappedType.IsSealed() }
func (t *WrappedStaticType) Name() string                    { return t.wrappedType.Name() }
func (t *WrappedStaticType) IsImplicitlyNullable() bool      { return t.wrappedType.IsImplicitlyNullable() }
func (t *WrappedStaticType) IsEnumSubtype() bool             { return t.wrappedType.IsEnumSubtype() }
func (t *WrappedStaticType) LibraryUri() string              { return t.wrappedType.LibraryUri() }
func (t *WrappedStaticType) IsPrivate() bool                 { return t.wrappedType.IsPrivate() }
func (t *WrappedStaticType) TypeToDart(b DartTemplateBuffer) { t.wrappedType.TypeToDart(b) }

func (t *WrappedStaticType) GetSubtypes(keysOfInterest []Key) []StaticType {
	wu, wok := nullableUnderlying(t.wrappedType)
	iu, iok := nullableUnderlying(t.impliedType)
	if wok && iok {
		return []StaticType{NewWrappedStaticType(wu, iu), StaticTypeNull}
	}
	var result []StaticType
	for _, e := range t.wrappedType.GetSubtypes(keysOfInterest) {
		result = append(result, NewWrappedStaticType(e, t.impliedType))
	}
	return result
}

func (t *WrappedStaticType) IsSubtypeOf(other StaticType) bool {
	if t.baseStaticType.IsSubtypeOf(other) {
		return true
	}
	return t.wrappedType.IsSubtypeOf(other) || t.impliedType.IsSubtypeOf(other)
}

func (t *WrappedStaticType) Equal(other StaticType) bool {
	if StaticType(t) == other {
		return true
	}
	o, ok := other.(*WrappedStaticType)
	return ok && t.wrappedType.Equal(o.wrappedType) && t.impliedType.Equal(o.impliedType)
}

func (t *WrappedStaticType) WitnessToDart(buffer DartTemplateBuffer, witness *PropertyWitness, witnessFields *KeyMap[*PropertyWitness], forCorrection bool) {
	t.wrappedType.WitnessToDart(buffer, witness, witnessFields, forCorrection)
}

func (t *WrappedStaticType) NonNullable() StaticType {
	if t.nonNullable == nil {
		w, i := t.wrappedType.NonNullable(), t.impliedType.NonNullable()
		if w.Equal(t.wrappedType) && i.Equal(t.impliedType) {
			t.nonNullable = t
		} else {
			t.nonNullable = NewWrappedStaticType(w, i)
		}
	}
	return t.nonNullable
}

func (t *WrappedStaticType) Nullable() StaticType {
	if t.nullable == nil {
		w, i := t.wrappedType.Nullable(), t.impliedType.Nullable()
		if w.Equal(t.wrappedType) && i.Equal(t.impliedType) {
			t.nullable = t
		} else {
			t.nullable = NewWrappedStaticType(w, i)
		}
	}
	return t.nullable
}
