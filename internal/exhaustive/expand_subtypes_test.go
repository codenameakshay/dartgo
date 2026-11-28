// Port of pkg/_fe_analyzer_shared/test/exhaustiveness/expand_subtypes_test.dart.
package exhaustive

import (
	"strings"
	"testing"
)

func expectExpand(t *testing.T, typ StaticType, expected string) {
	t.Helper()
	var names []string
	for _, s := range ExpandSealedSubtypes(typ, nil) {
		names = append(names, s.String())
	}
	if got := strings.Join(names, "|"); got != expected {
		t.Errorf("expand = %q, want %q", got, expected)
	}
}

func TestExpandSubtypes(t *testing.T) {
	t.Run("sealed", func(t *testing.T) {
		//   (A)
		//   /|\
		//  B C(D)
		//     / \
		//    E   F
		env := newTestEnv()
		a := env.createClass("A", sealed())
		env.createClass("B", inherits(a))
		env.createClass("C", inherits(a))
		d := env.createClass("D", sealed(), inherits(a))
		env.createClass("E", inherits(d))
		env.createClass("F", inherits(d))

		expectExpand(t, a, "B|C|E|F")
		expectExpand(t, d, "E|F")
	})

	t.Run("unsealed", func(t *testing.T) {
		//    A
		//   /|\
		//  B C D
		//     / \
		//    E   F
		env := newTestEnv()
		a := env.createClass("A")
		env.createClass("B", inherits(a))
		env.createClass("C", inherits(a))
		d := env.createClass("D", inherits(a))
		env.createClass("E", inherits(d))
		env.createClass("F", inherits(d))

		expectExpand(t, a, "A")
		expectExpand(t, d, "D")
	})

	t.Run("unsealed in middle", func(t *testing.T) {
		//    (A)
		//    / \
		//   B   C
		//      / \
		//     D  (E)
		//        / \
		//       F   G
		env := newTestEnv()
		a := env.createClass("A", sealed())
		env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		env.createClass("D", inherits(c))
		e := env.createClass("E", sealed(), inherits(c))
		env.createClass("F", inherits(e))
		env.createClass("G", inherits(e))

		expectExpand(t, a, "B|C")
		expectExpand(t, c, "C")
		expectExpand(t, e, "F|G")
	})

	t.Run("transitive sealed family", func(t *testing.T) {
		//     (A)
		//     / \
		//   (B) (C)
		//   / | | \
		//  D  E F  G
		//     \ /
		//      H
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", sealed(), inherits(a))
		c := env.createClass("C", sealed(), inherits(a))
		d := env.createClass("D", inherits(b))
		e := env.createClass("E", inherits(b))
		f := env.createClass("F", inherits(c))
		env.createClass("G", inherits(c))
		h := env.createClass("H", inherits(e, f))

		expectExpand(t, a, "D|E|F|G")
		expectExpand(t, b, "D|E")
		expectExpand(t, d, "D")
		expectExpand(t, e, "E")
		expectExpand(t, h, "H")
	})

	t.Run("sealed with multiple paths", func(t *testing.T) {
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

		expectExpand(t, a, "D|E|C")
		expectExpand(t, b, "D|E")
		expectExpand(t, c, "C")
		expectExpand(t, d, "D")
		expectExpand(t, e, "E")
	})

	t.Run("nullable", func(t *testing.T) {
		//   (A)
		//   / \
		//  B   C
		//     / \
		//    D   E
		env := newTestEnv()
		a := env.createClass("A", sealed())
		env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		env.createClass("D", inherits(c))

		// Sealed subtype.
		expectExpand(t, a.Nullable(), "B|C|Null")

		// Unsealed subtype.
		expectExpand(t, c.Nullable(), "C|Null")
	})
}
