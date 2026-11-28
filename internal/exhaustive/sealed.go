// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/types/sealed.dart.
package exhaustive

// SealedClassOperations is implemented by the analyzer to support StaticTypes
// for sealed classes.
type SealedClassOperations[T, Class comparable] interface {
	// GetSealedClass returns the sealed class declaration for typ, if typ is a
	// sealed class type.
	GetSealedClass(typ T) (Class, bool)
	// GetDirectSubclasses returns the direct subclasses of sealedClass that
	// extend, implement or mix it in.
	GetDirectSubclasses(sealedClass Class) []Class
	// GetSubclassAsInstanceOf returns the instance of subClass that implements
	// sealedClassType, if subClass can implement it. For
	// `sealed class A<T> {}; class C extends A<int> {}`, C has no
	// implementation of `A<String>`.
	GetSubclassAsInstanceOf(subClass Class, sealedClassType T) (T, bool)
}

// SealedClassInfo stores information to compute the static type for a sealed
// class.
type SealedClassInfo[T, Class comparable] struct {
	sealedClassOperations SealedClassOperations[T, Class]
	sealedClass           Class
	subClasses            []Class
	hasSubClasses         bool
}

func NewSealedClassInfo[T, Class comparable](ops SealedClassOperations[T, Class], sealedClass Class) *SealedClassInfo[T, Class] {
	return &SealedClassInfo[T, Class]{sealedClassOperations: ops, sealedClass: sealedClass}
}

// SubClasses returns the classes that directly extend, implement or mix in the
// sealed class.
func (s *SealedClassInfo[T, Class]) SubClasses() []Class {
	if !s.hasSubClasses {
		s.subClasses = s.sealedClassOperations.GetDirectSubclasses(s.sealedClass)
		s.hasSubClasses = true
	}
	return s.subClasses
}

// staticTypeProvider is the part of ExhaustivenessCache that a
// SealedClassStaticType needs.
type staticTypeProvider[T comparable] interface {
	GetStaticType(typ T) StaticType
}

// SealedClassStaticType is the StaticType for a sealed class type.
type SealedClassStaticType[T, Class comparable] struct {
	*TypeBasedStaticType[T]
	cache                 staticTypeProvider[T]
	sealedClassOperations SealedClassOperations[T, Class]
	sealedInfo            *SealedClassInfo[T, Class]
	subtypes              []StaticType
	hasSubtypes           bool
}

func NewSealedClassStaticType[T, Class comparable](
	typeOperations TypeOperations[T],
	fieldLookup FieldLookup[T],
	typ T,
	cache staticTypeProvider[T],
	sealedClassOperations SealedClassOperations[T, Class],
	sealedInfo *SealedClassInfo[T, Class],
) *SealedClassStaticType[T, Class] {
	s := &SealedClassStaticType[T, Class]{
		TypeBasedStaticType:   newTypeBasedStaticType(typeOperations, fieldLookup, typ, false),
		cache:                 cache,
		sealedClassOperations: sealedClassOperations,
		sealedInfo:            sealedInfo,
	}
	s.setSelf(s)
	return s
}

func (s *SealedClassStaticType[T, Class]) IsSealed() bool { return true }

func (s *SealedClassStaticType[T, Class]) GetSubtypes([]Key) []StaticType {
	if !s.hasSubtypes {
		s.subtypes = s.createSubtypes()
		s.hasSubtypes = true
	}
	return s.subtypes
}

func (s *SealedClassStaticType[T, Class]) createSubtypes() []StaticType {
	var subtypes []StaticType
	for _, subClass := range s.sealedInfo.SubClasses() {
		subtype, ok := s.sealedClassOperations.GetSubclassAsInstanceOf(subClass, s.typ)
		if !ok {
			continue
		}
		if !s.typeOperations.IsGeneric(subtype) {
			// A non-generic subtype can inhabit the type only if it is a
			// subtype of the overapproximation of the type.
			if !s.typeOperations.IsSubtypeOf(subtype, s.typeOperations.Overapproximate(s.typ)) {
				continue
			}
		}
		staticType := s.cache.GetStaticType(subtype)
		// The subtype might not itself be a subtype of this type, so wrap it
		// to establish the relation.
		subtypes = append(subtypes, NewWrappedStaticType(staticType, s.self))
	}
	return subtypes
}
