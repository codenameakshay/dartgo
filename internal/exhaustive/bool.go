// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/types/bool.dart.
package exhaustive

// BoolStaticType is the StaticType for the bool type.
type BoolStaticType[T comparable] struct {
	*TypeBasedStaticType[T]
	trueType, falseType StaticType
}

func NewBoolStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T) *BoolStaticType[T] {
	b := &BoolStaticType[T]{TypeBasedStaticType: newTypeBasedStaticType(typeOperations, fieldLookup, typ, false)}
	b.setSelf(b)
	return b
}

func (b *BoolStaticType[T]) IsSealed() bool { return true }

func (b *BoolStaticType[T]) TrueType() StaticType {
	if b.trueType == nil {
		b.trueType = newBoolValueStaticType(b.typeOperations, b.fieldLookup, b.typ, true)
	}
	return b.trueType
}

func (b *BoolStaticType[T]) FalseType() StaticType {
	if b.falseType == nil {
		b.falseType = newBoolValueStaticType(b.typeOperations, b.fieldLookup, b.typ, false)
	}
	return b.falseType
}

func (b *BoolStaticType[T]) GetSubtypes([]Key) []StaticType {
	return []StaticType{b.TrueType(), b.FalseType()}
}

func newBoolValueStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, value bool) StaticType {
	name := "false"
	if value {
		name = "true"
	}
	return newValueStaticType(typeOperations, fieldLookup, typ, &IdentityRestriction[T]{value}, name, func(b DartTemplateBuffer) { b.WriteBoolValue(value) })
}
