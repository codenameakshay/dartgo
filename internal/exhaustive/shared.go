// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/shared.dart.
package exhaustive

// TypeOperations is implemented by the analyzer to support the type operations
// needed by the shared StaticTypes. T must be comparable with ==, and equal
// types must compare equal.
type TypeOperations[T comparable] interface {
	// NullableObjectType returns the type for Object?.
	NullableObjectType() T
	// NonNullableObjectType returns the type for the non-nullable Object.
	NonNullableObjectType() T
	IsSubtypeOf(s, t T) bool
	// Overapproximate returns a type that overapproximates the possible values
	// of typ by replacing all type variables with the default types.
	Overapproximate(typ T) T
	IsNullable(typ T) bool
	IsPotentiallyNullable(typ T) bool
	// GetNonNullable returns the non-nullable type corresponding to typ: Foo
	// for Foo?, and typ itself if it is already non-nullable.
	GetNonNullable(typ T) T
	IsNullType(typ T) bool
	IsNeverType(typ T) bool
	IsNullableObject(typ T) bool
	IsNonNullableObject(typ T) bool
	IsDynamic(typ T) bool
	IsBoolType(typ T) bool
	BoolType() T
	IsRecordType(typ T) bool
	// IsGeneric reports whether typ is a generic interface type.
	IsGeneric(typ T) bool
	// GetFutureOrTypeArgument returns the type X if typ is FutureOr<X>.
	GetFutureOrTypeArgument(typ T) (T, bool)
	// InstantiateFuture returns the non-nullable type Future<X> for typ X.
	InstantiateFuture(typ T) T
	// GetFieldTypes returns the fields and getters of an interface type, or
	// the record fields of a record type, in declaration order.
	GetFieldTypes(typ T) *KeyMap[T]
	// GetMapValueType returns V if typ implements Map<K, V>.
	GetMapValueType(typ T) (T, bool)
	// GetListElementType returns E if typ implements List<E>.
	GetListElementType(typ T) (T, bool)
	// GetListType returns List<E> if typ implements List<E>.
	GetListType(typ T) (T, bool)
	// GetExtensionTypeErasure replaces all occurrences of extension types in
	// typ with their representation type.
	GetExtensionTypeErasure(typ T) T
	TypeToString(typ T) string
	// HasSimpleName reports whether typ has a simple name that can be used as
	// the type of an object pattern.
	HasSimpleName(typ T) bool
	// GetTypeVariableBound returns the bound of typ if it is a (promoted) type
	// variable.
	GetTypeVariableBound(typ T) (T, bool)
	IsEnum(typ T) bool
	// LibraryUri returns the library URI for typ, or "".
	LibraryUri(typ T) string
}

// FieldLookup looks up the fields and their StaticTypes of a given type.
type FieldLookup[T comparable] interface {
	GetFieldTypes(typ T) *KeyMap[StaticType]
	// GetAdditionalFieldType returns the StaticType for a map entry, list
	// element or list range key of typ, or nil.
	GetAdditionalFieldType(typ T, key Key) StaticType
}

type uniqueObject struct{ _ byte }

// ExhaustivenessCache computes the StaticTypes used for exhaustiveness
// checking from the client's TypeOperations, EnumOperations and
// SealedClassOperations. It implements FieldLookup and ObjectPropertyLookup.
type ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue comparable] struct {
	typeOperations        TypeOperations[T]
	enumOperations        EnumOperations[T, EnumClass, EnumElement, EnumElementValue]
	sealedClassOperations SealedClassOperations[T, Class]

	enumInfo        map[EnumClass]*EnumInfo[T, EnumClass, EnumElement, EnumElementValue]
	sealedClassInfo map[Class]*SealedClassInfo[T, Class]
	uniqueTypeMap   map[any]StaticType
	boolStaticType  *BoolStaticType[T]
	fieldCache      map[T]*KeyMap[StaticType]
}

func NewExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue comparable](
	typeOperations TypeOperations[T],
	enumOperations EnumOperations[T, EnumClass, EnumElement, EnumElementValue],
	sealedClassOperations SealedClassOperations[T, Class],
) *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue] {
	return &ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]{
		typeOperations:        typeOperations,
		enumOperations:        enumOperations,
		sealedClassOperations: sealedClassOperations,
		enumInfo:              map[EnumClass]*EnumInfo[T, EnumClass, EnumElement, EnumElementValue]{},
		sealedClassInfo:       map[Class]*SealedClassInfo[T, Class]{},
		uniqueTypeMap:         map[any]StaticType{},
		fieldCache:            map[T]*KeyMap[StaticType]{},
	}
}

func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) TypeOperations() TypeOperations[T] {
	return c.typeOperations
}

func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) EnumOperations() EnumOperations[T, EnumClass, EnumElement, EnumElementValue] {
	return c.enumOperations
}

func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) boolType() *BoolStaticType[T] {
	if c.boolStaticType == nil {
		c.boolStaticType = NewBoolStaticType[T](c.typeOperations, c, c.typeOperations.BoolType())
	}
	return c.boolStaticType
}

func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) getEnumInfo(enumClass EnumClass) *EnumInfo[T, EnumClass, EnumElement, EnumElementValue] {
	info, ok := c.enumInfo[enumClass]
	if !ok {
		info = NewEnumInfo(c.typeOperations, FieldLookup[T](c), c.enumOperations, enumClass)
		c.enumInfo[enumClass] = info
	}
	return info
}

func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) getSealedClassInfo(sealedClass Class) *SealedClassInfo[T, Class] {
	info, ok := c.sealedClassInfo[sealedClass]
	if !ok {
		info = NewSealedClassInfo(c.sealedClassOperations, sealedClass)
		c.sealedClassInfo[sealedClass] = info
	}
	return info
}

// GetBoolValueStaticType returns the StaticType for the boolean value.
func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) GetBoolValueStaticType(value bool) StaticType {
	if value {
		return c.boolType().TrueType()
	}
	return c.boolType().FalseType()
}

// GetStaticType returns the StaticType for typ.
func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) GetStaticType(typ T) StaticType {
	ops := c.typeOperations
	typ = ops.GetExtensionTypeErasure(typ)
	if ops.IsNeverType(typ) {
		return StaticTypeNever
	} else if ops.IsNullType(typ) {
		return StaticTypeNull
	} else if ops.IsNonNullableObject(typ) {
		return StaticTypeNonNullableObject
	} else if ops.IsNullableObject(typ) || ops.IsDynamic(typ) {
		return StaticTypeNullableObject
	}

	var staticType StaticType
	extractNull := ops.IsNullable(typ)
	typeWithoutNull := typ
	if extractNull {
		typeWithoutNull = ops.GetNonNullable(typ)
	}
	if ops.IsBoolType(typeWithoutNull) {
		staticType = c.boolType()
	} else if ops.IsRecordType(typeWithoutNull) {
		staticType = NewRecordStaticType[T](ops, c, typeWithoutNull)
	} else if futureOrArg, ok := ops.GetFutureOrTypeArgument(typeWithoutNull); ok {
		typeArgument := c.GetStaticType(futureOrArg)
		futureType := c.GetStaticType(ops.InstantiateFuture(futureOrArg))
		staticType = NewFutureOrStaticType[T](ops, c, typeWithoutNull, typeArgument, futureType, ops.IsNullable(futureOrArg))
	} else if enumClass, ok := c.enumOperations.GetEnumClass(typeWithoutNull); ok {
		staticType = NewEnumStaticType[T](ops, c, typeWithoutNull, c.getEnumInfo(enumClass))
	} else if sealedClass, ok := c.sealedClassOperations.GetSealedClass(typeWithoutNull); ok {
		staticType = NewSealedClassStaticType(ops, FieldLookup[T](c), typeWithoutNull, staticTypeProvider[T](c), c.sealedClassOperations, c.getSealedClassInfo(sealedClass))
	} else if _, ok := ops.GetListType(typeWithoutNull); ok {
		staticType = NewListTypeStaticType[T](ops, c, typeWithoutNull)
	} else {
		staticType = NewTypeBasedStaticType[T](ops, c, typeWithoutNull, ops.IsNullable(typeWithoutNull))
		if bound, ok := ops.GetTypeVariableBound(typ); ok {
			staticType = NewWrappedStaticType(c.GetStaticType(bound), staticType)
		}
	}
	if extractNull {
		staticType = staticType.Nullable()
	}
	return staticType
}

// GetEnumElementStaticType returns the StaticType for enumElementValue
// declared by enumClass.
func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) GetEnumElementStaticType(enumClass EnumClass, enumElementValue EnumElementValue) StaticType {
	return c.getEnumInfo(enumClass).GetEnumElement(enumElementValue)
}

// GetUnknownStaticType creates a new unique StaticType. It is based on the
// non-nullable Object: it must cover only itself, and a nullable Object would
// include null.
func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) GetUnknownStaticType() StaticType {
	return c.GetUniqueStaticType(c.typeOperations.NonNullableObjectType(), new(uniqueObject), "?")
}

// GetUniqueStaticType returns a StaticType of typ with the given
// textualRepresentation that uniquely identifies uniqueValue. This is used for
// constants that are neither bool nor enum values. uniqueValue must be
// comparable with ==.
func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) GetUniqueStaticType(typ T, uniqueValue any, textualRepresentation string) StaticType {
	nonNullable := c.typeOperations.GetNonNullable(typ)
	staticType, ok := c.uniqueTypeMap[uniqueValue]
	if !ok {
		staticType = NewGeneralValueStaticType[T](c.typeOperations, c, nonNullable, &IdentityRestriction[T]{uniqueValue}, textualRepresentation, uniqueValue)
		c.uniqueTypeMap[uniqueValue] = staticType
	}
	if c.typeOperations.IsNullable(typ) {
		staticType = staticType.Nullable()
	}
	return staticType
}

// GetListStaticType returns a StaticType of the list typ with restriction.
func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) GetListStaticType(typ T, restriction *ListTypeRestriction[T]) StaticType {
	nonNullable := c.typeOperations.GetNonNullable(typ)
	var staticType StaticType = NewListPatternStaticType[T](c.typeOperations, c, nonNullable, restriction, restriction.String())
	if c.typeOperations.IsNullable(typ) {
		staticType = staticType.Nullable()
	}
	return staticType
}

// GetMapStaticType returns a StaticType of the map typ with restriction.
func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) GetMapStaticType(typ T, restriction *MapTypeRestriction[T]) StaticType {
	nonNullable := c.typeOperations.GetNonNullable(typ)
	var staticType StaticType = NewMapPatternStaticType[T](c.typeOperations, c, nonNullable, restriction, restriction.String())
	if c.typeOperations.IsNullable(typ) {
		staticType = staticType.Nullable()
	}
	return staticType
}

func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) GetFieldTypes(typ T) *KeyMap[StaticType] {
	fields, ok := c.fieldCache[typ]
	if !ok {
		fields = NewKeyMap[StaticType]()
		c.fieldCache[typ] = fields
		for _, e := range c.typeOperations.GetFieldTypes(typ).Entries() {
			fields.Put(e.Key, c.GetStaticType(e.Value))
		}
	}
	return fields
}

func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) GetAdditionalFieldType(typ T, key Key) StaticType {
	switch key.(type) {
	case *MapKey:
		if valueType, ok := c.typeOperations.GetMapValueType(typ); ok {
			return c.GetStaticType(valueType)
		}
	case *HeadKey, *TailKey:
		if elementType, ok := c.typeOperations.GetListElementType(typ); ok {
			return c.GetStaticType(elementType)
		}
	case *RestKey:
		if listType, ok := c.typeOperations.GetListType(typ); ok {
			return c.GetStaticType(listType)
		}
	default:
		return c.GetObjectFieldType(key)
	}
	return nil
}

func (c *ExhaustivenessCache[T, Class, EnumClass, EnumElement, EnumElementValue]) GetObjectFieldType(key Key) StaticType {
	t, _ := c.GetFieldTypes(c.typeOperations.NonNullableObjectType()).Get(key)
	return t
}

// SpaceCreatorClient is what the analyzer provides for SpaceCreator: the
// pattern dispatch and the creation of static types from client types.
type SpaceCreatorClient[Pattern any, T comparable] interface {
	TypeOperations() TypeOperations[T]
	ObjectFieldLookup() ObjectPropertyLookup
	// HasLanguageVersion reports whether the current library has version
	// greater than or equal to major.minor.
	HasLanguageVersion(major, minor int) bool
	// CreateUnknownStaticType creates a unique StaticType for a pattern whose
	// type is unknown or can't be represented: it matches nothing and is
	// matched by nothing.
	CreateUnknownStaticType() StaticType
	CreateStaticType(typ T) StaticType
	CreateListType(typ T, restriction *ListTypeRestriction[T]) StaticType
	CreateMapType(typ T, restriction *MapTypeRestriction[T]) StaticType
	// DispatchPattern creates the Space for pattern at path. contextType is
	// the StaticType in which the match is performed; it restricts the created
	// space. If nonNull, the space is implicitly non-nullable.
	DispatchPattern(path *Path, contextType StaticType, pattern Pattern, nonNull bool) *Space
}

// NamedPattern is a named field subpattern.
type NamedPattern[Pattern any] struct {
	Name    string
	Pattern Pattern
}

// MapKeyPattern is a map pattern entry.
type MapKeyPattern[Pattern any] struct {
	Key     *MapKey
	Pattern Pattern
}

// SpaceCreator creates Spaces from patterns through a SpaceCreatorClient.
type SpaceCreator[Pattern any, T comparable] struct {
	Client SpaceCreatorClient[Pattern, T]
}

func NewSpaceCreator[Pattern any, T comparable](client SpaceCreatorClient[Pattern, T]) *SpaceCreator[Pattern, T] {
	return &SpaceCreator[Pattern, T]{client}
}

func (s *SpaceCreator[Pattern, T]) createStaticTypeWithContext(contextType StaticType, typ T, nonNull bool) StaticType {
	staticType := s.Client.CreateStaticType(typ)
	if contextType.IsSubtypeOf(staticType) {
		staticType = contextType
	}
	if nonNull {
		staticType = staticType.NonNullable()
	}
	return staticType
}

func (s *SpaceCreator[Pattern, T]) dispatch(path *Path, contextType StaticType, pattern Pattern, nonNull bool) *Space {
	return s.Client.DispatchPattern(path, contextType, pattern, nonNull)
}

// CreateRootSpace creates the root space for pattern.
func (s *SpaceCreator[Pattern, T]) CreateRootSpace(contextType StaticType, pattern Pattern) *Space {
	return s.dispatch(RootPath(), contextType, pattern, false)
}

func (s *SpaceCreator[Pattern, T]) CreateVariableSpace(path *Path, contextType StaticType, typ T, nonNull bool) *Space {
	return NewSpace(path, s.createStaticTypeWithContext(contextType, typ, nonNull), nil, nil)
}

// CreateObjectSpace creates the Space for an object pattern of the required
// typ and fieldPatterns. extensionPropertyTypes maps the names of fields that
// resolve to extension members to their types.
func (s *SpaceCreator[Pattern, T]) CreateObjectSpace(
	path *Path,
	contextType StaticType,
	typ T,
	fieldPatterns []NamedPattern[Pattern],
	extensionPropertyTypes map[string]T,
	nonNull bool,
) *Space {
	staticType := s.createStaticTypeWithContext(contextType, typ, nonNull)
	properties := NewKeyMap[*Space]()
	for _, entry := range fieldPatterns {
		var propertyType StaticType
		var key Key
		if extType, ok := extensionPropertyTypes[entry.Name]; ok {
			propertyType = s.Client.CreateStaticType(extType)
			key = NewExtensionKey(s.Client.CreateStaticType(typ), entry.Name, propertyType)
		} else {
			key = NewNameKey(entry.Name)
			propertyType = staticType.GetPropertyType(s.Client.ObjectFieldLookup(), key)
			if propertyType == nil {
				propertyType = StaticTypeNullableObject
			}
		}
		properties.Put(key, s.dispatch(path.Add(key), propertyType, entry.Pattern, false))
	}
	return NewSpace(path, staticType, properties, nil)
}

func (s *SpaceCreator[Pattern, T]) CreateRecordSpace(
	path *Path,
	contextType StaticType,
	recordType T,
	positionalFields []Pattern,
	namedFields []NamedPattern[Pattern],
) *Space {
	staticType := s.createStaticTypeWithContext(contextType, recordType, true)
	properties := NewKeyMap[*Space]()
	lookup := s.Client.ObjectFieldLookup()
	for index, p := range positionalFields {
		key := NewRecordIndexKey(index)
		propertyType := staticType.GetPropertyType(lookup, key)
		if propertyType == nil {
			propertyType = StaticTypeNullableObject
		}
		properties.Put(key, s.dispatch(path.Add(key), propertyType, p, false))
	}
	for _, entry := range namedFields {
		key := NewRecordNameKey(entry.Name)
		propertyType := staticType.GetPropertyType(lookup, key)
		if propertyType == nil {
			propertyType = StaticTypeNullableObject
		}
		properties.Put(key, s.dispatch(path.Add(key), propertyType, entry.Pattern, false))
	}
	return NewSpace(path, staticType, properties, nil)
}

// CreateWildcardSpace creates the Space for a wildcard pattern. typ is nil for
// an untyped wildcard.
func (s *SpaceCreator[Pattern, T]) CreateWildcardSpace(path *Path, contextType StaticType, typ *T, nonNull bool) *Space {
	if typ == nil {
		staticType := contextType
		if nonNull {
			staticType = staticType.NonNullable()
		}
		return NewSpace(path, staticType, nil, nil)
	}
	return NewSpace(path, s.createStaticTypeWithContext(contextType, *typ, nonNull), nil, nil)
}

// CreateRelationalSpace creates the Space for a relational pattern, which does
// not add to the exhaustiveness coverage.
func (s *SpaceCreator[Pattern, T]) CreateRelationalSpace(path *Path) *Space {
	return s.CreateUnknownSpace(path)
}

// isUnrestricted reports whether singleSpace does not restrict the spaces of
// any of its properties: `Object(:int hashCode)` is unrestricted, but
// `Object(hashCode: 5)` is restricted.
func (s *SpaceCreator[Pattern, T]) isUnrestricted(singleSpace *SingleSpace) bool {
	if singleSpace.Properties.Len() > 0 {
		fieldTypes := singleSpace.Type.Fields()
		for _, e := range singleSpace.Properties.Entries() {
			fieldType, ok := fieldTypes.Get(e.Key)
			if !ok {
				fieldType = StaticTypeNever
			}
			if !s.isContainedIn(fieldType, e.Value) {
				return false
			}
		}
	}
	if singleSpace.AdditionalProperties.Len() > 0 {
		for _, e := range singleSpace.AdditionalProperties.Entries() {
			fieldType := singleSpace.Type.GetAdditionalPropertyType(e.Key)
			if fieldType == nil {
				fieldType = StaticTypeNever
			}
			if !s.isContainedIn(fieldType, e.Value) {
				return false
			}
		}
	}
	return true
}

// isContainedIn reports whether the space implied by typ, all values of typ
// regardless of properties, is contained in space.
func (s *SpaceCreator[Pattern, T]) isContainedIn(typ StaticType, space *Space) bool {
	var unrestrictedCache map[*SingleSpace]bool
	unrestricted := func(single *SingleSpace) bool {
		if result, ok := unrestrictedCache[single]; ok {
			return result
		}
		result := s.isUnrestricted(single)
		if unrestrictedCache == nil {
			unrestrictedCache = make(map[*SingleSpace]bool)
		}
		unrestrictedCache[single] = result
		return result
	}
	if len(space.SingleSpaces) == 1 {
		single := space.SingleSpaces[0]
		if unrestricted(single) && typ.IsSubtypeOf(single.Type) {
			return true
		}
	}
	// Expand typ into subtypes first, to handle `(A() || B()) as M` for a
	// sealed M with subclasses A and B.
	for _, subtype := range ExpandSealedSubtypes(typ, nil) {
		found := false
		for _, single := range space.SingleSpaces {
			if unrestricted(single) && subtype.IsSubtypeOf(single.Type) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// CreateCastSpace creates the Space for a cast pattern with subPattern.
func (s *SpaceCreator[Pattern, T]) CreateCastSpace(path *Path, contextType StaticType, typ T, subPattern Pattern, nonNull bool) *Space {
	space := s.dispatch(path, contextType, subPattern, nonNull)
	castType := s.Client.CreateStaticType(typ)
	if s.Client.HasLanguageVersion(3, 3) {
		if s.isContainedIn(castType, space) {
			// If all values in castType are also in space then the complete
			// contextType is matched.
			space = NewSpace(path, contextType, nil, nil)
		}
		if !s.Client.TypeOperations().IsPotentiallyNullable(typ) {
			space = space.Union(NewSpace(path, StaticTypeNull, nil, nil))
		}
	} else {
		// This assumes that the subpattern space is unrestrictive.
		if castType.IsSubtypeOf(contextType) && contextType.IsSealed() {
			for _, subtype := range ExpandSealedSubtypes(contextType, nil) {
				// A subtype of castType must be handled by subPattern. If
				// castType is a subtype of subtype it might not throw but
				// still not handle all values of subtype. Otherwise the cast
				// implicitly handles subtype.
				if !castType.IsSubtypeOf(subtype) && !subtype.IsSubtypeOf(castType) {
					space = space.Union(NewSpace(path, subtype, nil, nil))
				}
			}
		}
	}
	return space
}

func (s *SpaceCreator[Pattern, T]) CreateNullCheckSpace(path *Path, contextType StaticType, subPattern Pattern) *Space {
	return s.dispatch(path, contextType, subPattern, true)
}

func (s *SpaceCreator[Pattern, T]) CreateNullAssertSpace(path *Path, contextType StaticType, subPattern Pattern) *Space {
	space := s.dispatch(path, contextType, subPattern, true)
	return space.Union(NewSpace(path, StaticTypeNull, nil, nil))
}

func (s *SpaceCreator[Pattern, T]) CreateLogicalOrSpace(path *Path, contextType StaticType, left, right Pattern, nonNull bool) *Space {
	a := s.dispatch(path, contextType, left, nonNull)
	b := s.dispatch(path, contextType, right, nonNull)
	return a.Union(b)
}

func (s *SpaceCreator[Pattern, T]) CreateLogicalAndSpace(path *Path, contextType StaticType, left, right Pattern, nonNull bool) *Space {
	a := s.dispatch(path, contextType, left, nonNull)
	b := s.dispatch(path, contextType, right, nonNull)
	return s.createSpaceIntersection(path, a, b)
}

// CreateListSpace creates the Space for a list pattern. restElement is nil
// when the rest element has no subpattern.
func (s *SpaceCreator[Pattern, T]) CreateListSpace(
	path *Path,
	typ, elementType T,
	headElements []Pattern,
	restElement *Pattern,
	tailElements []Pattern,
	hasRest, hasExplicitTypeArgument bool,
) *Space {
	headSize := len(headElements)
	tailSize := len(tailElements)

	typeArgumentText := ""
	if hasExplicitTypeArgument {
		typeArgumentText = "<" + s.Client.TypeOperations().TypeToString(elementType) + ">"
	}

	identity := NewListTypeRestriction(elementType, typeArgumentText, headSize+tailSize, hasRest)
	staticType := s.Client.CreateListType(typ, identity)

	additionalProperties := NewKeyMap[*Space]()
	propertyType := func(key Key) StaticType {
		if t := staticType.GetAdditionalPropertyType(key); t != nil {
			return t
		}
		return StaticTypeNullableObject
	}
	for index := 0; index < headSize; index++ {
		key := NewHeadKey(index)
		additionalProperties.Put(key, s.dispatch(path.Add(key), propertyType(key), headElements[index], false))
	}
	if hasRest {
		key := NewRestKey(headSize, tailSize)
		pt := propertyType(key)
		if restElement != nil {
			additionalProperties.Put(key, s.dispatch(path.Add(key), pt, *restElement, false))
		} else {
			additionalProperties.Put(key, NewSpace(path.Add(key), pt, nil, nil))
		}
	}
	for index := 0; index < tailSize; index++ {
		key := NewTailKey(index)
		additionalProperties.Put(key, s.dispatch(path.Add(key), propertyType(key), tailElements[len(tailElements)-index-1], false))
	}
	return NewSpace(path, staticType, nil, additionalProperties)
}

// CreateMapSpace creates the Space for a map pattern.
func (s *SpaceCreator[Pattern, T]) CreateMapSpace(
	path *Path,
	typ, keyType, valueType T,
	entries []MapKeyPattern[Pattern],
	hasExplicitTypeArguments bool,
) *Space {
	typeArgumentsText := ""
	if hasExplicitTypeArguments {
		ops := s.Client.TypeOperations()
		typeArgumentsText = "<" + ops.TypeToString(keyType) + ", " + ops.TypeToString(valueType) + ">"
	}
	keys := make([]*MapKey, len(entries))
	for i, e := range entries {
		keys[i] = e.Key
	}
	identity := NewMapTypeRestriction(keyType, valueType, keys, typeArgumentsText)
	staticType := s.Client.CreateMapType(typ, identity)

	additionalProperties := NewKeyMap[*Space]()
	for _, e := range entries {
		propertyType := staticType.GetAdditionalPropertyType(e.Key)
		if propertyType == nil {
			propertyType = StaticTypeNullableObject
		}
		additionalProperties.Put(e.Key, s.dispatch(path.Add(e.Key), propertyType, e.Pattern, false))
	}
	return NewSpace(path, staticType, nil, additionalProperties)
}

// CreateUnknownSpace creates the Space for a pattern whose space is unknown or
// can't be represented as a union of SingleSpaces. It matches nothing and is
// matched by nothing.
func (s *SpaceCreator[Pattern, T]) CreateUnknownSpace(path *Path) *Space {
	return NewSpace(path, s.Client.CreateUnknownStaticType(), nil, nil)
}

// createSingleSpaceIntersection approximates the intersection of a and b, or
// returns nil when the types are unrelated.
func (s *SpaceCreator[Pattern, T]) createSingleSpaceIntersection(path *Path, a, b *SingleSpace) *SingleSpace {
	var typ StaticType
	if a.Type.IsSubtypeOf(b.Type) {
		typ = a.Type
	} else if b.Type.IsSubtypeOf(a.Type) {
		typ = b.Type
	}
	if typ == nil {
		return nil
	}
	properties := NewKeyMap[*Space]()
	for _, e := range a.Properties.Entries() {
		if bSpace, ok := b.Properties.Get(e.Key); ok {
			properties.Put(e.Key, s.createSpaceIntersection(path.Add(e.Key), e.Value, bSpace))
		} else {
			properties.Put(e.Key, e.Value)
		}
	}
	for _, e := range b.Properties.Entries() {
		if !properties.Has(e.Key) {
			properties.Put(e.Key, e.Value)
		}
	}
	return NewSingleSpace(typ, properties, nil)
}

// createSpaceIntersection approximates the intersection of spaces a and b.
func (s *SpaceCreator[Pattern, T]) createSpaceIntersection(path *Path, a, b *Space) *Space {
	var singleSpaces []*SingleSpace
	hasUnknownSpace := false
	for _, aSingle := range a.SingleSpaces {
		for _, bSingle := range b.SingleSpaces {
			if space := s.createSingleSpaceIntersection(path, aSingle, bSingle); space != nil {
				singleSpaces = append(singleSpaces, space)
			} else {
				hasUnknownSpace = true
			}
		}
	}
	if hasUnknownSpace {
		singleSpaces = append(singleSpaces, NewSingleSpace(s.Client.CreateUnknownStaticType(), nil, nil))
	}
	return SpaceFromSingleSpaces(path, singleSpaces)
}
