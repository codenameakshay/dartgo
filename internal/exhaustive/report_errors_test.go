// Port of pkg/_fe_analyzer_shared/test/exhaustiveness/report_errors_test.dart.
package exhaustive

import (
	"strings"
	"testing"
)

func expectExhaustiveness(t *testing.T, objectFieldLookup ObjectPropertyLookup, valueType StaticType, cases []any, caseIsGuarded []bool, errors string) {
	t.Helper()
	if caseIsGuarded == nil {
		caseIsGuarded = make([]bool, len(cases))
	}
	var caseUnreachabilities []*CaseUnreachability
	nonExhaustiveness := ComputeExhaustiveness(objectFieldLookup, valueType, caseIsGuarded, parseSpaces(cases), &caseUnreachabilities)
	var lines []string
	for _, u := range caseUnreachabilities {
		lines = append(lines, u.String())
	}
	if nonExhaustiveness != nil {
		lines = append(lines, nonExhaustiveness.String())
	}
	if got := strings.Join(lines, "\n"); got != errors {
		t.Errorf("errors = %q, want %q", got, errors)
	}
}

func TestReportErrors(t *testing.T) {
	x, y, z := "x", "y", "z"

	t.Run("sealed | ", func(t *testing.T) {
		// Here, "(_)" means "sealed". A bare name is unsealed.
		//
		//     (A)
		//     / \
		//   (B) (C)
		//   / \   \
		//  D   E   F
		//         / \
		//        G   H
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", sealed(), inherits(a))
		c := env.createClass("C", sealed(), inherits(a))
		d := env.createClass("D", inherits(b))
		e := env.createClass("E", inherits(b))
		f := env.createClass("F", inherits(c))
		g := env.createClass("G", inherits(f))
		h := env.createClass("H", inherits(f))

		ex := func(t *testing.T, valueType StaticType, cases []any, errors string) {
			t.Helper()
			expectExhaustiveness(t, env, valueType, cases, nil, errors)
		}

		t.Run("exhaustiveness", func(t *testing.T) {
			// Case matching top type covers all subtypes.
			ex(t, a, []any{a}, "")
			ex(t, b, []any{a}, "")
			ex(t, d, []any{a}, "")

			// Case matching subtype doesn't cover supertype.
			ex(t, a, []any{b}, "A is not exhaustively matched by B.")
			ex(t, b, []any{b}, "")
			ex(t, d, []any{b}, "")
			ex(t, e, []any{b}, "")

			// Matching subtypes of sealed type is exhaustive.
			ex(t, a, []any{b, c}, "")
			ex(t, a, []any{d, e, f}, "")
			ex(t, a, []any{b, f}, "")
			ex(t, a, []any{c, d}, "A is not exhaustively matched by C|D.")
			ex(t, f, []any{g, h}, "F is not exhaustively matched by G|H.")
		})

		t.Run("unreachable case", func(t *testing.T) {
			// Same type.
			ex(t, b, []any{b, b}, "Case #2 B is unreachable.")

			// Previous case is supertype.
			ex(t, b, []any{a, b}, "Case #2 B is unreachable.")

			// Previous subtype cases cover sealed supertype.
			ex(t, a, []any{b, c, a}, "Case #3 A is unreachable.")
			ex(t, a, []any{d, e, f, a}, "Case #4 A is unreachable.")
			ex(t, a, []any{b, f, a}, "Case #3 A is unreachable.")
			ex(t, a, []any{c, d, a}, "")

			// Previous subtype cases do not cover unsealed supertype.
			ex(t, f, []any{g, h, f}, "")

			// Guarded case is reachable
			expectExhaustiveness(t, env, b, []any{d, e, d}, []bool{true, false, false}, "")

			// Guarded case is unreachable
			expectExhaustiveness(t, env, b, []any{d, e, d}, []bool{false, false, true}, "Case #3 D is unreachable.")
		})

		t.Run("covered record destructuring |", func(t *testing.T) {
			r := env.createRecordType(F(x, a), F(y, a), F(z, a))

			// Wider field is not covered.
			ex(t, r, []any{ty(r, F(x, b)), ty(r, F(x, a))}, "")

			// Narrower field is covered.
			ex(t, r, []any{ty(r, F(x, a)), ty(r, F(x, b))}, "Case #2 (x: B, y: A, z: A) is unreachable.")
		})

		t.Run("nullable sealed |", func(t *testing.T) {
			//     (A)
			//     / \
			//    B  (C)
			//       / \
			//      D   E
			env := newTestEnv()
			a := env.createClass("A", sealed())
			b := env.createClass("B", inherits(a))
			c := env.createClass("C", sealed(), inherits(a))
			d := env.createClass("D", inherits(c))
			e := env.createClass("E", inherits(c))

			ex := func(t *testing.T, valueType StaticType, cases []any, errors string) {
				t.Helper()
				expectExhaustiveness(t, env, valueType, cases, nil, errors)
			}

			// Must cover null.
			ex(t, a.Nullable(), []any{b, d, e}, "A? is not exhaustively matched by B|D|E.")

			// Can cover null with any nullable subtype.
			ex(t, a.Nullable(), []any{b.Nullable(), c}, "")
			ex(t, a.Nullable(), []any{b, c.Nullable()}, "")
			ex(t, a.Nullable(), []any{b, d.Nullable(), e}, "")
			ex(t, a.Nullable(), []any{b, d, e.Nullable()}, "")

			// Can cover null with a null space.
			ex(t, a.Nullable(), []any{b, c, StaticTypeNull}, "")
			ex(t, a.Nullable(), []any{b, d, e, StaticTypeNull}, "")

			// Nullable covers the non-null.
			ex(t, a.Nullable(), []any{a.Nullable(), a}, "Case #2 A is unreachable.")
			ex(t, b.Nullable(), []any{a.Nullable(), b}, "Case #2 B is unreachable.")

			// Nullable covers null.
			ex(t, a.Nullable(), []any{a.Nullable(), StaticTypeNull}, "Case #2 Null is unreachable.")
			ex(t, b.Nullable(), []any{a.Nullable(), StaticTypeNull}, "Case #2 Null is unreachable.")
		})
	})
}
