// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/space.dart.
package exhaustive

import "strings"

// SingleSpace is the main pattern for matching types and destructuring. Its
// Type determines the type of values it contains; Properties and
// AdditionalProperties are the property subpatterns it matches.
type SingleSpace struct {
	Type                 StaticType
	Properties           *KeyMap[*Space]
	AdditionalProperties *KeyMap[*Space]
}

var SingleSpaceEmpty = NewSingleSpace(StaticTypeNever, nil, nil)

func NewSingleSpace(typ StaticType, properties, additionalProperties *KeyMap[*Space]) *SingleSpace {
	return &SingleSpace{typ, properties, additionalProperties}
}

// Equal compares types and property spaces; property spaces compare by
// identity, as Space has no value equality.
func (s *SingleSpace) Equal(other *SingleSpace) bool {
	if s == other {
		return true
	}
	if other == nil || !s.Type.Equal(other.Type) {
		return false
	}
	if s.Properties.Len() != other.Properties.Len() {
		return false
	}
	for _, e := range s.Properties.Entries() {
		v, ok := other.Properties.Get(e.Key)
		if !ok || e.Value != v {
			return false
		}
	}
	return true
}

func (s *SingleSpace) String() string {
	return s.Type.SpaceToText(s.Properties, s.AdditionalProperties)
}

// Space is a set of runtime values encoded as a union of SingleSpaces.
type Space struct {
	// Path is the path of getters from the original matched value to the value
	// matched by this space. Used to generate a human-readable witness.
	Path         *Path
	SingleSpaces []*SingleSpace
}

// NewEmptySpace creates an empty space.
func NewEmptySpace(path *Path) *Space {
	return &Space{path, []*SingleSpace{SingleSpaceEmpty}}
}

func NewSpace(path *Path, typ StaticType, properties, additionalProperties *KeyMap[*Space]) *Space {
	return &Space{path, []*SingleSpace{NewSingleSpace(typ, properties, additionalProperties)}}
}

func SpaceFromSingleSpaces(path *Path, singleSpaces []*SingleSpace) *Space {
	list := make([]*SingleSpace, 0, len(singleSpaces))
	seen := make(map[uint64][]*SingleSpace, len(singleSpaces))
next:
	for _, s := range singleSpaces {
		if s.Equal(SingleSpaceEmpty) {
			continue
		}
		h := singleSpaceHash(s)
		for _, have := range seen[h] {
			if have.Equal(s) {
				continue next
			}
		}
		seen[h] = append(seen[h], s)
		list = append(list, s)
	}
	if len(list) == 0 {
		list = append(list, SingleSpaceEmpty)
	} else if len(list) == 2 {
		if list[0].Type.Equal(StaticTypeNull) && list[0].Properties.Len() == 0 && list[1].Properties.Len() == 0 {
			list = []*SingleSpace{NewSingleSpace(list[1].Type.Nullable(), nil, nil)}
		} else if list[1].Type.Equal(StaticTypeNull) && list[1].Properties.Len() == 0 && list[0].Properties.Len() == 0 {
			list = []*SingleSpace{NewSingleSpace(list[0].Type.Nullable(), nil, nil)}
		}
	}
	return &Space{path, list}
}

func (s *Space) Union(other *Space) *Space {
	all := append(append([]*SingleSpace{}, s.SingleSpaces...), other.SingleSpaces...)
	return SpaceFromSingleSpaces(s.Path, all)
}

func (s *Space) String() string {
	parts := make([]string, len(s.SingleSpaces))
	for i, ss := range s.SingleSpaces {
		parts[i] = ss.String()
	}
	return strings.Join(parts, "|")
}
