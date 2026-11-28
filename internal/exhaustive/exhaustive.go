// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/exhaustive.dart.
package exhaustive

import (
	"sort"
	"strconv"
	"strings"
)

// IsExhaustive reports whether caseSpaces exhaustively covers all values of
// valueSpace.
func IsExhaustive(fieldLookup ObjectPropertyLookup, valueSpace *Space, caseSpaces []*Space) bool {
	return CheckExhaustiveness(fieldLookup, valueSpace, caseSpaces) == nil
}

// ComputeExhaustiveness checks caseSpaces, a series of switch cases, to see if
// they exhaustively cover all values of valueType, and whether any case is
// covered by previous cases.
//
// caseIsGuarded says whether each case has a when clause. If
// caseUnreachabilities is non-nil, information about unreachable cases is
// appended to it. A non-nil result does not by itself mean an error: the
// caller must still check for a default clause and for "always exhaustive"
// scrutinee types.
func ComputeExhaustiveness(
	fieldLookup ObjectPropertyLookup,
	valueType StaticType,
	caseIsGuarded []bool,
	caseSpaces []*Space,
	caseUnreachabilities *[]*CaseUnreachability,
) *NonExhaustiveness {
	checker := &checker{fieldLookup}

	valuePattern := NewSpace(RootPath(), valueType, nil, nil)
	var caseRows [][]*Space

	for i := range caseSpaces {
		caseRow := []*Space{caseSpaces[i]}
		if caseUnreachabilities != nil && i > 0 {
			if checker.unmatched(caseRows, caseRow, nil, false) == nil {
				*caseUnreachabilities = append(*caseUnreachabilities, NewCaseUnreachability(valueType, caseSpaces, i))
			}
		}
		if !caseIsGuarded[i] {
			caseRows = append(caseRows, caseRow)
		}
	}

	witnesses := checker.unmatched(caseRows, []*Space{valuePattern}, nil, true)
	if witnesses != nil {
		return NewNonExhaustiveness(valueType, caseSpaces, witnesses)
	}
	return nil
}

// CheckExhaustiveness determines if cases is exhaustive over all values
// contained by valueSpace. If so, it returns nil; otherwise the witnesses of
// values that aren't matched.
func CheckExhaustiveness(fieldLookup ObjectPropertyLookup, valueSpace *Space, cases []*Space) []*Witness {
	checker := &checker{fieldLookup}
	caseRows := make([][]*Space, len(cases))
	for i, c := range cases {
		caseRows[i] = []*Space{c}
	}
	return checker.unmatched(caseRows, []*Space{valueSpace}, nil, true)
}

type checker struct {
	propertyLookup ObjectPropertyLookup
}

// unmatched tries to find a pattern containing at least one value matched by
// valuePatterns that is not matched by any of caseRows. It returns nil when
// caseRows exhaustively cover valuePatterns.
func (c *checker) unmatched(caseRows [][]*Space, valuePatterns []*Space, witnessPredicates []*Predicate, returnMultipleWitnesses bool) []*Witness {
	ProfileCount("_unmatched")
	if len(valuePatterns) == 0 {
		if len(caseRows) > 0 {
			return nil
		}
		return []*Witness{NewWitness(witnessPredicates)}
	} else if len(caseRows) == 0 && !returnMultipleWitnesses {
		return []*Witness{NewWitness(witnessPredicates)}
	}

	firstValuePatterns := valuePatterns[0]

	var keysOfInterest []Key
	for _, caseRow := range caseRows {
		for _, ss := range caseRow[0].SingleSpaces {
			for _, k := range ss.AdditionalProperties.Keys() {
				keysOfInterest = addKeyUnique(keysOfInterest, k)
			}
		}
	}
	for _, firstValuePattern := range firstValuePatterns.SingleSpaces {
		contextType := firstValuePattern.Type
		stack := []StaticType{firstValuePattern.Type}
		var witnesses []*Witness
		for len(stack) > 0 {
			typ := stack[0]
			stack = stack[1:]
			if typ.IsSubtypeOf(StaticTypeNever) {
				continue
			}
			if typ.IsSealed() {
				result := c.filterByType(contextType, typ, caseRows, firstValuePattern, valuePatterns, witnessPredicates, firstValuePatterns.Path, false)
				if result != nil {
					stack = append(stack, typ.GetSubtypes(keysOfInterest)...)
				}
			} else {
				result := c.filterByType(contextType, typ, caseRows, firstValuePattern, valuePatterns, witnessPredicates, firstValuePatterns.Path, false)
				if result != nil {
					witnesses = append(witnesses, result...)
					if !returnMultipleWitnesses {
						return witnesses
					}
				}
			}
		}
		if witnesses != nil {
			return witnesses
		}
	}
	return nil
}

func (c *checker) filterByType(
	contextType, typ StaticType,
	caseRows [][]*Space,
	firstSingleSpaceValue *SingleSpace,
	valueSpaces []*Space,
	witnessPredicates []*Predicate,
	path *Path,
	returnMultipleWitnesses bool,
) []*Witness {
	ProfileCount("_filterByType")
	extendedWitness := append(append([]*Predicate{}, witnessPredicates...), NewPredicate(path, contextType, typ))

	var remainingRowFirstSingleSpaces []*SingleSpace
	var remainingRows [][]*Space
	for _, row := range caseRows {
		for _, firstSingleSpace := range row[0].SingleSpaces {
			if typ.IsSubtypeOf(firstSingleSpace.Type) {
				remainingRowFirstSingleSpaces = append(remainingRowFirstSingleSpaces, firstSingleSpace)
				remainingRows = append(remainingRows, row)
			}
		}
	}

	var propertyKeys, additionalPropertyKeys []Key
	for _, k := range firstSingleSpaceValue.Properties.Keys() {
		propertyKeys = addKeyUnique(propertyKeys, k)
	}
	for _, p := range remainingRowFirstSingleSpaces {
		for _, k := range p.Properties.Keys() {
			propertyKeys = addKeyUnique(propertyKeys, k)
		}
	}
	for _, k := range firstSingleSpaceValue.AdditionalProperties.Keys() {
		additionalPropertyKeys = addKeyUnique(additionalPropertyKeys, k)
	}
	for _, p := range remainingRowFirstSingleSpaces {
		for _, k := range p.AdditionalProperties.Keys() {
			additionalPropertyKeys = addKeyUnique(additionalPropertyKeys, k)
		}
	}

	sortKeys(propertyKeys)
	sortKeys(additionalPropertyKeys)

	valueSpaces = append(c.expandProperties(propertyKeys, additionalPropertyKeys, firstSingleSpaceValue, typ, path), valueSpaces[1:]...)

	for i := range remainingRows {
		rest := remainingRows[i][1:]
		remainingRows[i] = append(c.expandProperties(propertyKeys, additionalPropertyKeys, remainingRowFirstSingleSpaces[i], remainingRowFirstSingleSpaces[i].Type, path), rest...)
	}

	return c.unmatched(remainingRows, valueSpaces, extendedWitness, returnMultipleWitnesses)
}

func sortKeys(keys []Key) {
	sort.SliceStable(keys, func(i, j int) bool { return keys[i].CompareTo(keys[j]) < 0 })
}

// expandProperties generates a space for each of propertyKeys and
// additionalPropertyKeys from singleSpace. Properties singleSpace does not
// test get a space matching all values of the property.
func (c *checker) expandProperties(propertyKeys, additionalPropertyKeys []Key, singleSpace *SingleSpace, typ StaticType, path *Path) []*Space {
	ProfileCount("_expandProperties")
	result := []*Space{}
	for _, key := range propertyKeys {
		if property, ok := singleSpace.Properties.Get(key); ok {
			result = append(result, property)
		} else {
			propertyType := typ.GetPropertyType(c.propertyLookup, key)
			if ek, isExt := key.(*ExtensionKey); propertyType == nil && isExt {
				propertyType = ek.Type
			}
			if propertyType == nil {
				propertyType = StaticTypeNullableObject
			}
			result = append(result, NewSpace(path.Add(key), propertyType, nil, nil))
		}
	}
	for _, key := range additionalPropertyKeys {
		if property, ok := singleSpace.AdditionalProperties.Get(key); ok {
			result = append(result, property)
		} else {
			propertyType := typ.GetAdditionalPropertyType(key)
			if propertyType == nil {
				propertyType = StaticTypeNullableObject
			}
			result = append(result, NewSpace(path.Add(key), propertyType, nil, nil))
		}
	}
	return result
}

// ExpandSealedSubtypes recursively expands typ with its subtypes if it's
// sealed. Otherwise it returns typ.
func ExpandSealedSubtypes(typ StaticType, keysOfInterest []Key) []StaticType {
	ProfileCount("expandSealedSubtypes")
	if !typ.IsSealed() {
		return []StaticType{typ}
	}
	subtypes := typ.GetSubtypes(keysOfInterest)
	seen := make(map[uint64][]StaticType, len(subtypes))
	result := make([]StaticType, 0, len(subtypes))
	var visit func(StaticType)
	visit = func(t StaticType) {
		ProfileCount("expandSealedSubtypes")
		if t.IsSealed() {
			for _, sub := range t.GetSubtypes(keysOfInterest) {
				visit(sub)
			}
			return
		}
		h := staticTypeHash(t)
		for _, have := range seen[h] {
			if have.Equal(t) {
				return
			}
		}
		seen[h] = append(seen[h], t)
		result = append(result, t)
	}
	for _, sub := range subtypes {
		visit(sub)
	}
	return result
}

func CheckingOrder(typ StaticType, keysOfInterest []Key) []StaticType {
	var result []StaticType
	pending := []StaticType{typ}
	for len(pending) > 0 {
		t := pending[0]
		pending = pending[1:]
		result = append(result, t)
		if t.IsSealed() {
			pending = append(pending, t.GetSubtypes(keysOfInterest)...)
		}
	}
	return result
}

func joinSpaces(spaces []*Space) string {
	parts := make([]string, len(spaces))
	for i, s := range spaces {
		parts[i] = s.String()
	}
	return strings.Join(parts, "|")
}

type NonExhaustiveness struct {
	ValueType StaticType
	Cases     []*Space
	Witnesses []*Witness
}

func NewNonExhaustiveness(valueType StaticType, cases []*Space, witnesses []*Witness) *NonExhaustiveness {
	return &NonExhaustiveness{valueType, cases, witnesses}
}

func (n *NonExhaustiveness) String() string {
	return n.ValueType.String() + " is not exhaustively matched by " + joinSpaces(n.Cases) + "."
}

type CaseUnreachability struct {
	ValueType StaticType
	Cases     []*Space
	Index     int
}

func NewCaseUnreachability(valueType StaticType, cases []*Space, index int) *CaseUnreachability {
	return &CaseUnreachability{valueType, cases, index}
}

func (c *CaseUnreachability) String() string {
	return "Case #" + strconv.Itoa(c.Index+1) + " " + c.Cases[c.Index].String() + " is unreachable."
}
