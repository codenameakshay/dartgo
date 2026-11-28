// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/types/enum.dart.
package exhaustive

// EnumOperations is implemented by the analyzer to support StaticTypes for
// enums.
type EnumOperations[T, EnumClass, EnumElement, EnumElementValue comparable] interface {
	// GetEnumClass returns the enum class declaration for typ, if typ is an
	// enum type.
	GetEnumClass(typ T) (EnumClass, bool)
	GetEnumElements(enumClass EnumClass) []EnumElement
	// GetEnumElementValue returns the value defined by enumElement. The
	// encoding is implementation-specific but must ensure constant value
	// identity.
	GetEnumElementValue(enumElement EnumElement) (EnumElementValue, bool)
	GetEnumElementName(enumElement EnumElement) string
	GetEnumElementType(enumElement EnumElement) T
}

// enumInfoAccessor is the part of EnumInfo that EnumStaticType needs.
type enumInfoAccessor[T comparable] interface {
	enumElementTypes() []*EnumElementStaticType[T]
}

// EnumInfo stores the information to compute the static types of an enum class
// and its elements.
type EnumInfo[T, EnumClass, EnumElement, EnumElementValue comparable] struct {
	typeOperations TypeOperations[T]
	fieldLookup    FieldLookup[T]
	enumOperations EnumOperations[T, EnumClass, EnumElement, EnumElementValue]
	enumClass      EnumClass
	created        bool
	elements       []*EnumElementStaticType[T]
	elementIndices map[EnumElementValue]int
}

func NewEnumInfo[T, EnumClass, EnumElement, EnumElementValue comparable](
	typeOperations TypeOperations[T],
	fieldLookup FieldLookup[T],
	enumOperations EnumOperations[T, EnumClass, EnumElement, EnumElementValue],
	enumClass EnumClass,
) *EnumInfo[T, EnumClass, EnumElement, EnumElementValue] {
	return &EnumInfo[T, EnumClass, EnumElement, EnumElementValue]{
		typeOperations: typeOperations,
		fieldLookup:    fieldLookup,
		enumOperations: enumOperations,
		enumClass:      enumClass,
	}
}

func (e *EnumInfo[T, EnumClass, EnumElement, EnumElementValue]) enumElementTypes() []*EnumElementStaticType[T] {
	if !e.created {
		e.created = true
		elements := e.enumOperations.GetEnumElements(e.enumClass)
		e.elementIndices = make(map[EnumElementValue]int, len(elements))
		for _, element := range elements {
			value, ok := e.enumOperations.GetEnumElementValue(element)
			if !ok {
				continue
			}
			st := newEnumElementStaticType(
				e.typeOperations,
				e.fieldLookup,
				e.enumOperations.GetEnumElementType(element),
				&IdentityRestriction[T]{element},
				e.enumOperations.GetEnumElementName(element),
				element,
			)
			if i, ok := e.elementIndices[value]; ok {
				e.elements[i] = st
			} else {
				e.elementIndices[value] = len(e.elements)
				e.elements = append(e.elements, st)
			}
		}
	}
	return e.elements
}

// GetEnumElement returns the StaticType corresponding to enumElementValue.
func (e *EnumInfo[T, EnumClass, EnumElement, EnumElementValue]) GetEnumElement(enumElementValue EnumElementValue) *EnumElementStaticType[T] {
	e.enumElementTypes()
	if i, ok := e.elementIndices[enumElementValue]; ok {
		return e.elements[i]
	}
	panic("enum value is not declared by this enum")
}

// EnumStaticType is the StaticType for an instantiation of an enum. It gives
// access to the enum values that populate its type through GetSubtypes.
type EnumStaticType[T comparable] struct {
	*TypeBasedStaticType[T]
	enumInfo     enumInfoAccessor[T]
	enumElements []StaticType
	created      bool
}

func NewEnumStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, enumInfo enumInfoAccessor[T]) *EnumStaticType[T] {
	e := &EnumStaticType[T]{TypeBasedStaticType: newTypeBasedStaticType(typeOperations, fieldLookup, typ, false), enumInfo: enumInfo}
	e.setSelf(e)
	return e
}

func (e *EnumStaticType[T]) IsSealed() bool { return true }

func (e *EnumStaticType[T]) GetSubtypes([]Key) []StaticType { return e.EnumElements() }

func (e *EnumStaticType[T]) EnumElements() []StaticType {
	if !e.created {
		e.created = true
		for _, element := range e.enumInfo.enumElementTypes() {
			// For generic enums an element might not be a subtype of the
			// concrete enum type; it can still inhabit the type if it is a
			// subtype of the overapproximation of the type.
			if e.typeOperations.IsSubtypeOf(element.typ, e.typeOperations.Overapproximate(e.typ)) {
				e.enumElements = append(e.enumElements, NewWrappedStaticType(element, e.self))
			}
		}
	}
	return e.enumElements
}

// EnumElementStaticType is the StaticType for a single enum element.
type EnumElementStaticType[T comparable] struct {
	*ValueStaticType[T]
	value any
}

func newEnumElementStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, restriction Restriction[T], name string, value any) *EnumElementStaticType[T] {
	e := &EnumElementStaticType[T]{value: value}
	e.ValueStaticType = newValueStaticType(typeOperations, fieldLookup, typ, restriction, name, func(b DartTemplateBuffer) {
		b.WriteEnumValue(value, name)
	})
	e.setSelf(e)
	return e
}
