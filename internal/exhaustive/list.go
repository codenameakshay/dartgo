// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/types/list.dart.
package exhaustive

import (
	"strings"
)

// ListTypeStaticType is the StaticType for a list type which can be divided
// into subtypes of ListPatternStaticType.
//
// There is no fixed set of list shapes that works for every set of cases
// ([...]; [], [_, ...]; [], [_], [_, _, ...]), so the shapes are created from
// the cases: with n the maximal number of fixed (non-rest) elements in the
// cases, the lists of sizes 0 to n-1 and the list of n or more elements.
type ListTypeStaticType[T comparable] struct {
	*TypeBasedStaticType[T]
}

func NewListTypeStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T) *ListTypeStaticType[T] {
	l := &ListTypeStaticType[T]{newTypeBasedStaticType(typeOperations, fieldLookup, typ, false)}
	l.setSelf(l)
	return l
}

func (l *ListTypeStaticType[T]) IsSealed() bool { return true }

func (l *ListTypeStaticType[T]) GetSubtypes(keysOfInterest []Key) []StaticType {
	maxHeadSize, maxTailSize := 0, 0
	for _, key := range keysOfInterest {
		switch k := key.(type) {
		case *HeadKey:
			if k.Index >= maxHeadSize {
				maxHeadSize = k.Index + 1
			}
		case *TailKey:
			if k.Index >= maxTailSize {
				maxTailSize = k.Index + 1
			}
		}
	}
	maxSize := maxHeadSize + maxTailSize
	var subtypes []StaticType
	elementType, _ := l.typeOperations.GetListElementType(l.typ)
	typeArgumentText := ""
	if !l.typeOperations.IsDynamic(elementType) {
		typeArgumentText = "<" + l.typeOperations.TypeToString(elementType) + ">"
	}
	for size := 0; size < maxSize; size++ {
		subtypes = append(subtypes, l.patternType(NewListTypeRestriction(elementType, typeArgumentText, size, false)))
	}
	return append(subtypes, l.patternType(NewListTypeRestriction(elementType, typeArgumentText, maxSize, true)))
}

func (l *ListTypeStaticType[T]) patternType(r *ListTypeRestriction[T]) StaticType {
	return NewListPatternStaticType(l.typeOperations, l.fieldLookup, l.typ, r, r.String())
}

// ListPatternStaticType is the StaticType for a list pattern type using a
// ListTypeRestriction for its uniqueness.
type ListPatternStaticType[T comparable] struct {
	*RestrictedStaticType[T]
	listRestriction *ListTypeRestriction[T]
}

func NewListPatternStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T, restriction *ListTypeRestriction[T], name string) *ListPatternStaticType[T] {
	l := &ListPatternStaticType[T]{newRestrictedStaticType[T](typeOperations, fieldLookup, typ, restriction, name), restriction}
	l.setSelf(l)
	return l
}

func (l *ListPatternStaticType[T]) SpaceToText(spaceProperties, additionalSpaceProperties *KeyMap[*Space]) string {
	var sb strings.Builder
	sb.WriteString(l.listRestriction.TypeArgumentText)
	sb.WriteString("[")
	for i, e := range additionalSpaceProperties.Entries() {
		if i > 0 {
			sb.WriteString(", ")
		}
		if _, isRest := e.Key.(*RestKey); isRest {
			sb.WriteString("...")
		}
		sb.WriteString(e.Value.String())
	}
	sb.WriteString("]")
	return sb.String()
}

func (l *ListPatternStaticType[T]) WitnessToDart(buffer DartTemplateBuffer, witness *PropertyWitness, witnessFields *KeyMap[*PropertyWitness], forCorrection bool) {
	maxHeadSize, maxTailSize := 0, 0
	var restWitness *PropertyWitness
	for _, e := range witnessFields.Entries() {
		switch k := e.Key.(type) {
		case *HeadKey:
			if k.Index >= maxHeadSize {
				maxHeadSize = k.Index + 1
			}
		case *TailKey:
			if k.Index >= maxHeadSize {
				maxTailSize = k.Index + 1
			}
		case *RestKey:
			restWitness = e.Value
		}
	}
	r := l.listRestriction
	if maxHeadSize+maxTailSize < r.Size {
		maxHeadSize = r.Size - maxTailSize
	}
	buffer.Write("[")
	comma := ""
	for index := 0; index < maxHeadSize; index++ {
		buffer.Write(comma)
		if w, ok := witnessFields.Get(NewHeadKey(index)); ok {
			w.WitnessToDart(buffer, forCorrection)
		} else {
			buffer.Write("_")
		}
		comma = ", "
	}
	if r.HasRest {
		buffer.Write(comma)
		buffer.Write("...")
		if restWitness != nil {
			restWitness.WitnessToDart(buffer, forCorrection)
		}
		comma = ", "
	}
	for index := maxTailSize - 1; index >= 0; index-- {
		buffer.Write(comma)
		if w, ok := witnessFields.Get(NewTailKey(index)); ok {
			w.WitnessToDart(buffer, forCorrection)
		} else {
			buffer.Write("_")
		}
		comma = ", "
	}
	buffer.Write("]")
	writeObjectFields(buffer, witnessFields, forCorrection, func(k Key) bool {
		_, isList := k.(ListKey)
		return !isList
	})
}

// ListTypeRestriction is the Restriction used for creating a unique
// ListPatternStaticType for a list pattern. Uniqueness is defined by the
// element type, the number of elements at the start of the list and whether
// the list pattern has a rest element.
type ListTypeRestriction[T comparable] struct {
	ElementType      T
	Size             int
	HasRest          bool
	TypeArgumentText string
}

func NewListTypeRestriction[T comparable](elementType T, typeArgumentText string, size int, hasRest bool) *ListTypeRestriction[T] {
	return &ListTypeRestriction[T]{elementType, size, hasRest, typeArgumentText}
}

// IsUnrestricted: a list pattern containing only a rest pattern covers the
// whole type.
func (r *ListTypeRestriction[T]) IsUnrestricted() bool { return r.HasRest && r.Size == 0 }

func (r *ListTypeRestriction[T]) EqualRestriction(other Restriction[T]) bool {
	o, ok := other.(*ListTypeRestriction[T])
	return ok && (r == o || (r.ElementType == o.ElementType && r.Size == o.Size && r.HasRest == o.HasRest))
}

func (r *ListTypeRestriction[T]) IsSubtypeOf(typeOperations TypeOperations[T], other Restriction[T]) bool {
	if other.IsUnrestricted() {
		return true
	}
	o, ok := other.(*ListTypeRestriction[T])
	if !ok {
		return false
	}
	if !typeOperations.IsSubtypeOf(r.ElementType, o.ElementType) {
		return false
	}
	if o.HasRest {
		return r.Size >= o.Size
	} else if r.HasRest {
		return false
	}
	return r.Size == o.Size
}

func (r *ListTypeRestriction[T]) String() string {
	var sb strings.Builder
	sb.WriteString(r.TypeArgumentText)
	sb.WriteString("[")
	comma := ""
	for i := 0; i < r.Size; i++ {
		sb.WriteString(comma + "()")
		comma = ", "
	}
	if r.HasRest {
		sb.WriteString(comma + "...")
	}
	sb.WriteString("]")
	return sb.String()
}
