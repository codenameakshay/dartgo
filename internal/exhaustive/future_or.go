// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/types/future_or.dart.
package exhaustive

// FutureOrStaticType is the StaticType for FutureOr<T>: a sealed type whose
// subtypes are T and Future<T>.
type FutureOrStaticType[T comparable] struct {
	*TypeBasedStaticType[T]
	typeArgument, futureType StaticType
}

func NewFutureOrStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, typeArgument, futureType StaticType, isImplicitlyNullable bool) *FutureOrStaticType[T] {
	f := &FutureOrStaticType[T]{newTypeBasedStaticType(typeOperations, fieldLookup, typ, isImplicitlyNullable), typeArgument, futureType}
	f.setSelf(f)
	return f
}

func (f *FutureOrStaticType[T]) IsSealed() bool { return true }
func (f *FutureOrStaticType[T]) GetSubtypes([]Key) []StaticType {
	return []StaticType{f.typeArgument, f.futureType}
}
