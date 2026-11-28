// Port of pkg/_fe_analyzer_shared/test/exhaustiveness/is_exhaustive_type_test.dart.
package exhaustive

import "testing"

// makeTestFunction returns a function that takes a list of types and a string
// containing a list of type letters that map to the types in allTypes. The
// function checks that the list of types exhaustively covers every type whose
// name appears in the string, and no other type in allTypes.
func makeTestFunction(t *testing.T, fieldLookup ObjectPropertyLookup, allTypes []StaticType) func([]StaticType, string) {
	if len(allTypes) > 6 {
		panic("Only supports up to six types.")
	}
	letters := "ABCDEF"

	return func(types []StaticType, covered string) {
		spaces := make([]*Space, len(types))
		for i, typ := range types {
			spaces[i] = NewSpace(RootPath(), typ, nil, nil)
		}
		for i := range allTypes {
			value := NewSpace(RootPath(), allTypes[i], nil, nil)
			isCovered := false
			for _, c := range covered {
				if byte(c) == letters[i] {
					isCovered = true
				}
			}
			if isCovered {
				expectExhaustive(t, fieldLookup, value, spaces)
			} else {
				expectNotExhaustive(t, fieldLookup, value, spaces)
			}
		}
	}
}

func ts(types ...StaticType) []StaticType { return types }

func TestIsExhaustiveType(t *testing.T) {
	t.Run("sealed family |", func(t *testing.T) {
		//     (A)
		//     / \
		//   (B) (C)
		//   / \   \
		//  D   E   F
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", sealed(), inherits(a))
		c := env.createClass("C", sealed(), inherits(a))
		d := env.createClass("D", inherits(b))
		e := env.createClass("E", inherits(b))
		f := env.createClass("F", inherits(c))

		checkExhaustive := makeTestFunction(t, env, ts(a, b, c, d, e, f))
		checkExhaustive(ts(a), "ABCDEF")
		checkExhaustive(ts(b), "BDE")
		checkExhaustive(ts(c), "CF")
		checkExhaustive(ts(d), "D")
		checkExhaustive(ts(f), "CF")

		checkExhaustive(ts(a, b), "ABCDEF")
		checkExhaustive(ts(a, c), "ABCDEF")
		checkExhaustive(ts(a, d), "ABCDEF")
		checkExhaustive(ts(a, f), "ABCDEF")

		checkExhaustive(ts(b, c), "ABCDEF")
		checkExhaustive(ts(b, d), "BDE")
		checkExhaustive(ts(b, f), "ABCDEF")

		checkExhaustive(ts(c, d), "CDF")
		checkExhaustive(ts(c, e), "CEF")
		checkExhaustive(ts(c, f), "CF")

		checkExhaustive(ts(d, e), "BDE") // Covers B because both cases covered.
		checkExhaustive(ts(d, f), "CDF")
		checkExhaustive(ts(e, f), "CEF")

		checkExhaustive(ts(d, e, f), "ABCDEF") // All cases covered.
	})

	t.Run("sealed with many subtypes |", func(t *testing.T) {
		//     (A)
		//    //|\\
		//   / /|\ \
		//  B C D E F
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		d := env.createClass("D", inherits(a))
		e := env.createClass("E", inherits(a))
		f := env.createClass("F", inherits(a))

		checkExhaustive := makeTestFunction(t, env, ts(a, b, c, d, e, f))
		checkExhaustive(ts(a), "ABCDEF")
		checkExhaustive(ts(b), "B")
		checkExhaustive(ts(c, e), "CE")
		checkExhaustive(ts(b, d, f), "BDF")
		checkExhaustive(ts(b, c, e, f), "BCEF")
		checkExhaustive(ts(b, c, d, e, f), "ABCDEF") // Covers A.
	})

	t.Run("sealed with multiple paths |", func(t *testing.T) {
		//     (A)
		//     / \
		//   (B)  C
		//   / \ /
		//  D   E
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", sealed(), inherits(a))
		c := env.createClass("C", inherits(a))
		d := env.createClass("D", inherits(b))
		e := env.createClass("E", inherits(b, c))

		checkExhaustive := makeTestFunction(t, env, ts(a, b, c, d, e))
		checkExhaustive(ts(a), "ABCDE")
		checkExhaustive(ts(b), "BDE")
		checkExhaustive(ts(c), "CE")
		checkExhaustive(ts(d), "D")
		checkExhaustive(ts(e), "E")

		checkExhaustive(ts(b, c), "ABCDE")
		checkExhaustive(ts(b, d), "BDE")
		checkExhaustive(ts(b, e), "BDE")
		checkExhaustive(ts(c, d), "ABCDE")
		checkExhaustive(ts(d, e), "BDE")
	})

	t.Run("sealed with unsealed supertype |", func(t *testing.T) {
		//    A
		//    |
		//   (B)
		//   / \
		//  C   D
		env := newTestEnv()
		a := env.createClass("A")
		b := env.createClass("B", sealed(), inherits(a))
		c := env.createClass("C", inherits(b))
		d := env.createClass("D", inherits(b))

		checkExhaustive := makeTestFunction(t, env, ts(a, b, c, d))
		checkExhaustive(ts(a), "ABCD")
		checkExhaustive(ts(b), "BCD")
		checkExhaustive(ts(c), "C")
		checkExhaustive(ts(d), "D")
		checkExhaustive(ts(c, d), "BCD")
	})

	t.Run("sealed with single subclass |", func(t *testing.T) {
		// (A)
		//  |
		// (B)
		//  |
		//  C
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", sealed(), inherits(a))
		c := env.createClass("C", inherits(b))

		checkExhaustive := makeTestFunction(t, env, ts(a, b, c))
		checkExhaustive(ts(a), "ABC")
		checkExhaustive(ts(b), "ABC") // Every A must be a B, so A is covered.
		checkExhaustive(ts(c), "ABC") // Every C must be a B, which must be an A.
		checkExhaustive(ts(a, b), "ABC")
		checkExhaustive(ts(a, c), "ABC")
		checkExhaustive(ts(b, c), "ABC")
		checkExhaustive(ts(a, b, c), "ABC")
	})

	t.Run("unsealed |", func(t *testing.T) {
		//      A
		//     / \
		//    B   C
		//   / \ / \
		//  D   E   F
		env := newTestEnv()
		a := env.createClass("A")
		b := env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		d := env.createClass("D", inherits(b))
		e := env.createClass("E", inherits(b, c))
		f := env.createClass("F", inherits(c))

		checkExhaustive := makeTestFunction(t, env, ts(a, b, c, d, e, f))
		checkExhaustive(ts(a), "ABCDEF")
		checkExhaustive(ts(b), "BDE")
		checkExhaustive(ts(d), "D")
		checkExhaustive(ts(a, b), "ABCDEF") // Same as A.
		checkExhaustive(ts(a, d), "ABCDEF") // Same as A.
		checkExhaustive(ts(d, e), "DE")     // Doesn't cover B because unsealed.
		checkExhaustive(ts(d, f), "DF")
		checkExhaustive(ts(e, f), "EF") // Doesn't cover C because unsealed.
		checkExhaustive(ts(b, f), "BDEF")
		checkExhaustive(ts(c, d), "CDEF")
		checkExhaustive(ts(d, e, f), "DEF")
	})
}
