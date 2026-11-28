// Port of pkg/_fe_analyzer_shared/test/exhaustiveness/is_exhaustive_field_test.dart.
package exhaustive

import "testing"

func TestIsExhaustiveField(t *testing.T) {
	x, y, z, w := "x", "y", "z", "w"

	t.Run("sealed subtypes |", func(t *testing.T) {
		//   (A)
		//   / \
		//  B   C
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		tt := env.createRecordType(F(x, a), F(y, a))

		expectExhaustiveOnlyAll(t, env, tt, []any{
			ty(tt, F(x, b), F(y, b)),
			ty(tt, F(x, b), F(y, c)),
			ty(tt, F(x, c), F(y, b)),
			ty(tt, F(x, c), F(y, c)),
		})
	})

	t.Run("sealed subtypes medium |", func(t *testing.T) {
		//   (A)
		//   /|\
		//  B C D
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		d := env.createClass("D", inherits(a))
		tt := env.createRecordType(F(y, a), F(z, a))

		expectExhaustiveOnlyAll(t, env, tt, []any{
			ty(tt, F(y, b), F(z, b)),
			ty(tt, F(y, b), F(z, c)),
			ty(tt, F(y, b), F(z, d)),
			ty(tt, F(y, c), F(z, b)),
			ty(tt, F(y, c), F(z, c)),
			ty(tt, F(y, c), F(z, d)),
			ty(tt, F(y, d), F(z, b)),
			ty(tt, F(y, d), F(z, c)),
			ty(tt, F(y, d), F(z, d)),
		})
	})

	t.Run("sealed subtypes large |", func(t *testing.T) {
		//   (A)
		//   /|\
		//  B C D
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		d := env.createClass("D", inherits(a))
		tt := env.createRecordType(F(w, a), F(x, a), F(y, a), F(z, a))

		expectExhaustiveOnlyAll(t, env, tt, []any{
			ty(tt, F(w, b), F(x, b), F(y, b), F(z, b)),
			ty(tt, F(w, b), F(x, b), F(y, b), F(z, c)),
			ty(tt, F(w, b), F(x, b), F(y, b), F(z, d)),
			ty(tt, F(w, b), F(x, b), F(y, c), F(z, b)),
			ty(tt, F(w, b), F(x, b), F(y, c), F(z, c)),
			ty(tt, F(w, b), F(x, b), F(y, c), F(z, d)),
			ty(tt, F(w, b), F(x, b), F(y, d), F(z, b)),
			ty(tt, F(w, b), F(x, b), F(y, d), F(z, c)),
			ty(tt, F(w, b), F(x, b), F(y, d), F(z, d)),
			ty(tt, F(w, b), F(x, c), F(y, b), F(z, b)),
			ty(tt, F(w, b), F(x, c), F(y, b), F(z, c)),
			ty(tt, F(w, b), F(x, c), F(y, b), F(z, d)),
			ty(tt, F(w, b), F(x, c), F(y, c), F(z, b)),
			ty(tt, F(w, b), F(x, c), F(y, c), F(z, c)),
			ty(tt, F(w, b), F(x, c), F(y, c), F(z, d)),
			ty(tt, F(w, b), F(x, c), F(y, d), F(z, b)),
			ty(tt, F(w, b), F(x, c), F(y, d), F(z, c)),
			ty(tt, F(w, b), F(x, c), F(y, d), F(z, d)),
			ty(tt, F(w, b), F(x, d), F(y, b), F(z, b)),
			ty(tt, F(w, b), F(x, d), F(y, b), F(z, c)),
			ty(tt, F(w, b), F(x, d), F(y, b), F(z, d)),
			ty(tt, F(w, b), F(x, d), F(y, c), F(z, b)),
			ty(tt, F(w, b), F(x, d), F(y, c), F(z, c)),
			ty(tt, F(w, b), F(x, d), F(y, c), F(z, d)),
			ty(tt, F(w, b), F(x, d), F(y, d), F(z, b)),
			ty(tt, F(w, b), F(x, d), F(y, d), F(z, c)),
			ty(tt, F(w, b), F(x, d), F(y, d), F(z, d)),
			ty(tt, F(w, c), F(x, b), F(y, b), F(z, b)),
			ty(tt, F(w, c), F(x, b), F(y, b), F(z, c)),
			ty(tt, F(w, c), F(x, b), F(y, b), F(z, d)),
			ty(tt, F(w, c), F(x, b), F(y, c), F(z, b)),
			ty(tt, F(w, c), F(x, b), F(y, c), F(z, c)),
			ty(tt, F(w, c), F(x, b), F(y, c), F(z, d)),
			ty(tt, F(w, c), F(x, b), F(y, d), F(z, b)),
			ty(tt, F(w, c), F(x, b), F(y, d), F(z, c)),
			ty(tt, F(w, c), F(x, b), F(y, d), F(z, d)),
			ty(tt, F(w, c), F(x, c), F(y, b), F(z, b)),
			ty(tt, F(w, c), F(x, c), F(y, b), F(z, c)),
			ty(tt, F(w, c), F(x, c), F(y, b), F(z, d)),
			ty(tt, F(w, c), F(x, c), F(y, c), F(z, b)),
			ty(tt, F(w, c), F(x, c), F(y, c), F(z, c)),
			ty(tt, F(w, c), F(x, c), F(y, c), F(z, d)),
			ty(tt, F(w, c), F(x, c), F(y, d), F(z, b)),
			ty(tt, F(w, c), F(x, c), F(y, d), F(z, c)),
			ty(tt, F(w, c), F(x, c), F(y, d), F(z, d)),
			ty(tt, F(w, c), F(x, d), F(y, b), F(z, b)),
			ty(tt, F(w, c), F(x, d), F(y, b), F(z, c)),
			ty(tt, F(w, c), F(x, d), F(y, b), F(z, d)),
			ty(tt, F(w, c), F(x, d), F(y, c), F(z, b)),
			ty(tt, F(w, c), F(x, d), F(y, c), F(z, c)),
			ty(tt, F(w, c), F(x, d), F(y, c), F(z, d)),
			ty(tt, F(w, c), F(x, d), F(y, d), F(z, b)),
			ty(tt, F(w, c), F(x, d), F(y, d), F(z, c)),
			ty(tt, F(w, c), F(x, d), F(y, d), F(z, d)),
			ty(tt, F(w, d), F(x, b), F(y, b), F(z, b)),
			ty(tt, F(w, d), F(x, b), F(y, b), F(z, c)),
			ty(tt, F(w, d), F(x, b), F(y, b), F(z, d)),
			ty(tt, F(w, d), F(x, b), F(y, c), F(z, b)),
			ty(tt, F(w, d), F(x, b), F(y, c), F(z, c)),
			ty(tt, F(w, d), F(x, b), F(y, c), F(z, d)),
			ty(tt, F(w, d), F(x, b), F(y, d), F(z, b)),
			ty(tt, F(w, d), F(x, b), F(y, d), F(z, c)),
			ty(tt, F(w, d), F(x, b), F(y, d), F(z, d)),
			ty(tt, F(w, d), F(x, c), F(y, b), F(z, b)),
			ty(tt, F(w, d), F(x, c), F(y, b), F(z, c)),
			ty(tt, F(w, d), F(x, c), F(y, b), F(z, d)),
			ty(tt, F(w, d), F(x, c), F(y, c), F(z, b)),
			ty(tt, F(w, d), F(x, c), F(y, c), F(z, c)),
			ty(tt, F(w, d), F(x, c), F(y, c), F(z, d)),
			ty(tt, F(w, d), F(x, c), F(y, d), F(z, b)),
			ty(tt, F(w, d), F(x, c), F(y, d), F(z, c)),
			ty(tt, F(w, d), F(x, c), F(y, d), F(z, d)),
			ty(tt, F(w, d), F(x, d), F(y, b), F(z, b)),
			ty(tt, F(w, d), F(x, d), F(y, b), F(z, c)),
			ty(tt, F(w, d), F(x, d), F(y, b), F(z, d)),
			ty(tt, F(w, d), F(x, d), F(y, c), F(z, b)),
			ty(tt, F(w, d), F(x, d), F(y, c), F(z, c)),
			ty(tt, F(w, d), F(x, d), F(y, c), F(z, d)),
			ty(tt, F(w, d), F(x, d), F(y, d), F(z, b)),
			ty(tt, F(w, d), F(x, d), F(y, d), F(z, c)),
			ty(tt, F(w, d), F(x, d), F(y, d), F(z, d)),
		})
	})

	t.Run("sealed transitive subtypes |", func(t *testing.T) {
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

		r := env.createRecordType(F(x, a), F(y, a))
		expectExhaustiveOnlyAll(t, env, r, []any{
			ty(r, F(x, a), F(y, a)),
		})

		expectExhaustiveOnlyAll(t, env, r, []any{
			ty(r, F(x, b), F(y, b)),
			ty(r, F(x, b), F(y, c)),
			ty(r, F(x, c), F(y, b)),
			ty(r, F(x, c), F(y, c)),
		})

		expectExhaustiveOnlyAll(t, env, r, []any{
			ty(r, F(x, b), F(y, d)),
			ty(r, F(x, b), F(y, e)),
			ty(r, F(x, b), F(y, f)),
			ty(r, F(x, c), F(y, d)),
			ty(r, F(x, c), F(y, e)),
			ty(r, F(x, c), F(y, f)),
		})
	})

	t.Run("unsealed subtypes |", func(t *testing.T) {
		//    A
		//   / \
		//  B   C
		env := newTestEnv()
		a := env.createClass("A")
		b := env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))

		// Not exhaustive even when known subtypes covered.
		tt := env.createRecordType(F(x, a), F(y, a))
		expectNeverExhaustive(t, env, tt, []any{
			ty(tt, F(x, b), F(y, b)),
			ty(tt, F(x, b), F(y, c)),
			ty(tt, F(x, c), F(y, b)),
			ty(tt, F(x, c), F(y, c)),
		})

		// Exhaustive if field static type is a covered subtype.
		u := env.createRecordType(F(x, b), F(y, c))
		expectExhaustiveOnlyAll(t, env, u, []any{
			ty(u, F(x, b), F(y, c)),
		})
	})

	t.Run("different fields |", func(t *testing.T) {
		//   (A)
		//   / \
		//  B   C
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		r := env.createRecordType(F(x, a), F(y, a), F(z, a))

		expectNeverExhaustive(t, env, r, []any{
			ty(r, F(x, b)),
			ty(r, F(y, b)),
			ty(r, F(z, b)),
		})

		expectExhaustiveOnlyAll(t, env, r, []any{
			ty(r, F(x, b), F(y, a)),
			ty(r, F(x, c), F(z, a)),
		})

		expectExhaustiveOnlyAll(t, env, r, []any{
			ty(r, F(x, b), F(y, b)),
			ty(r, F(x, b), F(y, c)),
			ty(r, F(x, c), F(y, b)),
			ty(r, F(x, c), F(y, c)),
		})
	})

	t.Run("field types |", func(t *testing.T) {
		//   (A)
		//   / \
		//  B   C
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		r := env.createRecordType(F(x, a), F(y, b), F(z, c))

		expectExhaustiveOnlyAll(t, env, r, []any{
			ty(r, F(x, a), F(y, b), F(z, c)),
		})

		expectExhaustiveOnlyAll(t, env, r, []any{
			ty(r, F(x, b)),
			ty(r, F(x, c)),
		})

		expectExhaustiveOnlyAll(t, env, r, []any{
			ty(r, F(y, b)),
		})

		expectExhaustiveOnlyAll(t, env, r, []any{
			ty(r, F(z, c)),
		})
	})
}
