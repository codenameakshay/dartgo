// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/types.dart.
package exhaustive

import "strings"

// TypeBasedStaticType is the StaticType based on a non-nullable client type T.
// All StaticTypes of this package except Object, Null, Never and nullable
// types are based on it.
type TypeBasedStaticType[T comparable] struct {
	nonNullableBase
	typeOperations       TypeOperations[T]
	fieldLookup          FieldLookup[T]
	typ                  T
	isImplicitlyNullable bool
	restriction          Restriction[T]
	name                 string
	hasName              bool
}

type typeBasedAccessor[T comparable] interface {
	tbase() *TypeBasedStaticType[T]
}

func newTypeBasedStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, isImplicitlyNullable bool) *TypeBasedStaticType[T] {
	t := &TypeBasedStaticType[T]{
		typeOperations:       typeOperations,
		fieldLookup:          fieldLookup,
		typ:                  typ,
		isImplicitlyNullable: isImplicitlyNullable,
		restriction:          Unrestricted[T]{},
	}
	t.self = t
	return t
}

// NewTypeBasedStaticType creates the plain StaticType for typ.
func NewTypeBasedStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, isImplicitlyNullable bool) *TypeBasedStaticType[T] {
	return newTypeBasedStaticType(typeOperations, fieldLookup, typ, isImplicitlyNullable)
}

func (t *TypeBasedStaticType[T]) tbase() *TypeBasedStaticType[T] { return t }

func (t *TypeBasedStaticType[T]) Fields() *KeyMap[StaticType] {
	return t.fieldLookup.GetFieldTypes(t.typ)
}
func (t *TypeBasedStaticType[T]) GetAdditionalPropertyType(key Key) StaticType {
	return t.fieldLookup.GetAdditionalFieldType(t.typ, key)
}

// Restriction determines subtypes of the type, for instance individual
// elements of an enum.
func (t *TypeBasedStaticType[T]) Restriction() Restriction[T] { return t.restriction }

func (t *TypeBasedStaticType[T]) IsSubtypeOf(other StaticType) bool {
	if t.baseStaticType.IsSubtypeOf(other) {
		return true
	}
	if StaticTypeNonNullableObject.Equal(other) {
		return true
	}
	if u, ok := nullableUnderlying(other); ok {
		return t.self.IsSubtypeOf(u)
	}
	o, ok := other.(typeBasedAccessor[T])
	if !ok {
		return false
	}
	ob := o.tbase()
	return t.typeOperations.IsSubtypeOf(t.typ, ob.typ) && t.restriction.IsSubtypeOf(t.typeOperations, ob.restriction)
}

func (t *TypeBasedStaticType[T]) IsSealed() bool { return false }

func (t *TypeBasedStaticType[T]) Name() string {
	if !t.hasName {
		t.name = t.typeOperations.TypeToString(t.typ)
		t.hasName = true
	}
	return t.name
}

func (t *TypeBasedStaticType[T]) Equal(other StaticType) bool {
	if StaticType(t) == other {
		return true
	}
	o, ok := other.(typeBasedAccessor[T])
	if !ok {
		return false
	}
	ob := o.tbase()
	return t.typ == ob.typ && t.restriction.EqualRestriction(ob.restriction)
}

func (t *TypeBasedStaticType[T]) TypeForTesting() T { return t.typ }

func (t *TypeBasedStaticType[T]) IsImplicitlyNullable() bool { return t.isImplicitlyNullable }

func (t *TypeBasedStaticType[T]) WitnessToDart(buffer DartTemplateBuffer, witness *PropertyWitness, witnessFields *KeyMap[*PropertyWitness], forCorrection bool) {
	if !t.typeOperations.HasSimpleName(t.typ) {
		buffer.Write(t.self.Name())
		buffer.Write(" _")
		writeObjectFields(buffer, witnessFields, forCorrection, func(k Key) bool {
			_, isList := k.(ListKey)
			return !isList
		})
	} else {
		t.baseStaticType.WitnessToDart(buffer, witness, witnessFields, forCorrection)
	}
}

// writeObjectFields writes the " && Object(...)" tail for the witnessFields
// accepted by include.
func writeObjectFields(buffer DartTemplateBuffer, witnessFields *KeyMap[*PropertyWitness], forCorrection bool, include func(Key) bool) {
	additionalStart := " && Object("
	additionalEnd := ""
	comma := ""
	for _, e := range witnessFields.Entries() {
		if include(e.Key) {
			buffer.Write(additionalStart)
			additionalStart = ""
			additionalEnd = ")"
			buffer.Write(comma)
			comma = ", "
			buffer.Write(e.Key.Name())
			buffer.Write(": ")
			e.Value.WitnessToDart(buffer, forCorrection)
		}
	}
	buffer.Write(additionalEnd)
}

func (t *TypeBasedStaticType[T]) TypeToDart(buffer DartTemplateBuffer) {
	buffer.WriteGeneralType(t.typ, t.self.Name())
}

func (t *TypeBasedStaticType[T]) IsEnumSubtype() bool { return t.typeOperations.IsEnum(t.typ) }
func (t *TypeBasedStaticType[T]) LibraryUri() string  { return t.typeOperations.LibraryUri(t.typ) }
func (t *TypeBasedStaticType[T]) IsPrivate() bool     { return strings.HasPrefix(t.self.Name(), "_") }

// RestrictedStaticType is a StaticType for an object restricted by its
// restriction.
type RestrictedStaticType[T comparable] struct {
	*TypeBasedStaticType[T]
}

func newRestrictedStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, restriction Restriction[T], name string) *RestrictedStaticType[T] {
	tb := newTypeBasedStaticType(typeOperations, fieldLookup, typ, false)
	tb.restriction = restriction
	tb.name = name
	tb.hasName = true
	r := &RestrictedStaticType[T]{tb}
	tb.self = r
	return r
}

// ValueStaticType is a StaticType for an object restricted to a single value.
type ValueStaticType[T comparable] struct {
	*RestrictedStaticType[T]
	valueToDart func(DartTemplateBuffer)
}

func newValueStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, restriction Restriction[T], name string, valueToDart func(DartTemplateBuffer)) *ValueStaticType[T] {
	v := &ValueStaticType[T]{newRestrictedStaticType(typeOperations, fieldLookup, typ, restriction, name), valueToDart}
	v.setSelf(v)
	return v
}

func (v *ValueStaticType[T]) WitnessToDart(buffer DartTemplateBuffer, witness *PropertyWitness, witnessFields *KeyMap[*PropertyWitness], forCorrection bool) {
	v.valueToDart(buffer)
	writeObjectFields(buffer, witnessFields, forCorrection, func(k Key) bool {
		_, isRecord := k.(RecordKey)
		return !isRecord
	})
}

// GeneralValueStaticType is a ValueStaticType for a general-purpose value (not
// a boolean or an enum).
type GeneralValueStaticType[T comparable] struct {
	*ValueStaticType[T]
}

func NewGeneralValueStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, restriction Restriction[T], name string, value any) *GeneralValueStaticType[T] {
	g := &GeneralValueStaticType[T]{newValueStaticType(typeOperations, fieldLookup, typ, restriction, name, func(b DartTemplateBuffer) {
		b.WriteGeneralConstantValue(value, name)
	})}
	g.setSelf(g)
	return g
}

// Restriction is a restriction within a subtype relation, used for instance to
// model enum values within an enum type and map patterns within a map type.
type Restriction[T comparable] interface {
	// IsUnrestricted reports whether the restriction covers the whole type.
	IsUnrestricted() bool
	IsSubtypeOf(typeOperations TypeOperations[T], other Restriction[T]) bool
	EqualRestriction(other Restriction[T]) bool
}

// Unrestricted is the Restriction that covers all values of a type.
type Unrestricted[T comparable] struct{}

func (Unrestricted[T]) IsUnrestricted() bool { return true }
func (Unrestricted[T]) IsSubtypeOf(_ TypeOperations[T], other Restriction[T]) bool {
	return other.IsUnrestricted()
}
func (Unrestricted[T]) EqualRestriction(other Restriction[T]) bool {
	_, ok := other.(Unrestricted[T])
	return ok
}

// IdentityRestriction is a Restriction based on a unique Identity value, which
// must be comparable with ==.
type IdentityRestriction[T comparable] struct{ Identity any }

func (IdentityRestriction[T]) IsUnrestricted() bool { return false }
func (r IdentityRestriction[T]) IsSubtypeOf(_ TypeOperations[T], other Restriction[T]) bool {
	return other.IsUnrestricted() || r.EqualRestriction(other)
}
func (r IdentityRestriction[T]) EqualRestriction(other Restriction[T]) bool {
	o, ok := other.(IdentityRestriction[T])
	return ok && r.Identity == o.Identity
}
