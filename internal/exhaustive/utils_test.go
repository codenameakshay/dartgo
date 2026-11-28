// Port of pkg/_fe_analyzer_shared/test/exhaustiveness/utils.dart.
package exhaustive

import (
	"fmt"
	"strings"
	"testing"
)

// expectExhaustive tests that spaces is exhaustive over value.
func expectExhaustive(t *testing.T, fieldLookup ObjectPropertyLookup, value *Space, spaces []*Space) {
	t.Helper()
	expectExhaustiveSpaces(t, fieldLookup, value, spaces, true)
}

// expectExhaustiveOnlyAll tests that cases are exhaustive over typ if and only
// if all cases are included and that all subsets of the cases are not
// exhaustive.
func expectExhaustiveOnlyAll(t *testing.T, fieldLookup ObjectPropertyLookup, typ StaticType, cases []any) {
	t.Helper()
	testCases(t, fieldLookup, typ, cases, true)
}

// expectNeverExhaustive tests that cases are not exhaustive over typ, and that
// omitting each case is still not exhaustive.
func expectNeverExhaustive(t *testing.T, fieldLookup ObjectPropertyLookup, typ StaticType, cases []any) {
	t.Helper()
	testCases(t, fieldLookup, typ, cases, false)
}

// expectNotExhaustive tests that spaces is not exhaustive over value.
func expectNotExhaustive(t *testing.T, fieldLookup ObjectPropertyLookup, value *Space, spaces []*Space) {
	t.Helper()
	expectExhaustiveSpaces(t, fieldLookup, value, spaces, false)
}

func fieldsToSpace(fields []Field, path *Path, asRecordNames bool) *KeyMap[*Space] {
	m := NewKeyMap[*Space]()
	for _, f := range fields {
		var key Key
		if asRecordNames {
			key = NewRecordNameKey(f.Name)
		} else {
			key = NewNameKey(f.Name)
		}
		m.Put(key, parseSpace(f.Value, path.Add(key)))
	}
	return m
}

func parseSpace(object any, path *Path) *Space {
	switch o := object.(type) {
	case *Space:
		return o
	case string:
		if o == "∅" {
			return NewSpace(path, StaticTypeNever, nil, nil)
		}
	case StaticType:
		return NewSpace(path, o, nil, nil)
	case []any:
		var spaces *Space
		for _, element := range o {
			if spaces == nil {
				spaces = parseSpace(element, path)
			} else {
				spaces = spaces.Union(parseSpace(element, path))
			}
		}
		if spaces == nil {
			return NewEmptySpace(path)
		}
		return spaces
	}
	panic(fmt.Sprintf("Invalid space %v", object))
}

// parseSpaces parses a list of spaces using parseSpace.
func parseSpaces(objects []any) []*Space {
	spaces := make([]*Space, len(objects))
	for i, o := range objects {
		spaces[i] = parseSpace(o, RootPath())
	}
	return spaces
}

// ty makes a Space with typ and fields.
func ty(typ StaticType, fields ...Field) *Space {
	path := RootPath()
	return NewSpace(path, typ, fieldsToSpace(fields, path, typ.IsRecord()), nil)
}

func spacesToString(spaces []*Space) string {
	parts := make([]string, len(spaces))
	for i, s := range spaces {
		parts[i] = s.String()
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func checkExhaustive(t *testing.T, fieldLookup ObjectPropertyLookup, value *Space, spaces []*Space, expectation bool) {
	t.Helper()
	actual := IsExhaustive(fieldLookup, value, spaces)
	if expectation != actual {
		if expectation {
			t.Fatalf("Expected %s to cover %s but did not.", spacesToString(spaces), value)
		} else {
			t.Fatalf("Expected %s to not cover %s but did.", spacesToString(spaces), value)
		}
	}
}

func expectExhaustiveSpaces(t *testing.T, fieldLookup ObjectPropertyLookup, value *Space, spaces []*Space, expectation bool) {
	t.Helper()
	is := "is not"
	if expectation {
		is = "is"
	}
	joined := make([]string, len(spaces))
	for i, s := range spaces {
		joined[i] = s.String()
	}
	t.Run(fmt.Sprintf("%s - %s %s exhaustive", value, strings.Join(joined, " - "), is), func(t *testing.T) {
		checkExhaustive(t, fieldLookup, value, spaces, expectation)
	})
}

func testCases(t *testing.T, fieldLookup ObjectPropertyLookup, typ StaticType, cases []any, expectation bool) {
	t.Helper()
	valueSpace := NewSpace(RootPath(), typ, nil, nil)
	spaces := parseSpaces(cases)

	t.Run(fmt.Sprintf("%s with all cases", typ), func(t *testing.T) {
		checkExhaustive(t, fieldLookup, valueSpace, spaces, expectation)
	})

	for i := range spaces {
		filtered := append(append([]*Space{}, spaces[:i]...), spaces[i+1:]...)
		t.Run(fmt.Sprintf("%s without case %s", typ, spaces[i]), func(t *testing.T) {
			checkExhaustive(t, fieldLookup, valueSpace, filtered, false)
		})
	}
}
