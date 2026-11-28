// Port of pkg/_fe_analyzer_shared/test/exhaustiveness/expand_subtypes_test.dart.
package exhaustive

import (
	"fmt"
	"strings"
	"testing"
)

type expansionBranch struct {
	StaticType
	children []StaticType
}

func (b expansionBranch) IsSealed() bool                { return true }
func (b expansionBranch) GetSubtypes([]Key) []StaticType { return b.children }

func TestExpandKeepsSiblingsAfterDuplicate(t *testing.T) {
	env := newTestEnv()
	a := env.createClass("A")
	b := env.createClass("B")
	root := expansionBranch{children: []StaticType{a, expansionBranch{children: []StaticType{a, b}}}}
	expectExpand(t, root, "A|B")
}

type countedExpansionLeaf struct {
	StaticType
	name string
	hits *int
}

func (l countedExpansionLeaf) Equal(other StaticType) bool {
	(*l.hits)++
	o, ok := other.(countedExpansionLeaf)
	return ok && l.name == o.name
}

func (l countedExpansionLeaf) staticTypeHash() uint64 { return hashValue(l.name) }

func TestExpandDoesNotCompareEveryPairOfSubtypes(t *testing.T) {
	const n = 500
	var hits int
	children := make([]StaticType, 0, n*2)
	for range 2 {
		for i := range n {
			children = append(children, countedExpansionLeaf{StaticTypeNever, fmt.Sprint(i), &hits})
		}
	}
	if got := ExpandSealedSubtypes(expansionBranch{children: children}, nil); len(got) != n || hits > 4*n {
		t.Fatalf("expanded %d subtypes using %d equality checks, want %d subtypes with at most %d checks", len(got), hits, n, 4*n)
	}
}

func TestSpaceUnionDoesNotCompareEveryPairOfAlternatives(t *testing.T) {
	const n = 500
	var hits int
	path := RootPath()
	alternatives := make([]*SingleSpace, 0, n*2)
	for range 2 {
		for i := range n {
			leaf := countedExpansionLeaf{StaticTypeNever, fmt.Sprint(i), &hits}
			alternatives = append(alternatives, NewSingleSpace(leaf, nil, nil))
		}
	}
	if got := len(SpaceFromSingleSpaces(path, alternatives).SingleSpaces); got != n || hits > 6*n {
		t.Fatalf("retained %d alternatives using %d equality checks, want %d with at most %d checks", got, hits, n, 6*n)
	}
}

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
