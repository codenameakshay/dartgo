// Port of pkg/_fe_analyzer_shared/test/exhaustiveness/is_exhaustive_nested_test.dart.
package exhaustive

import "testing"

func TestIsExhaustiveNested(t *testing.T) {
	x, y, z, w := "x", "y", "z", "w"

	t.Run("nested records |", func(t *testing.T) {
		//   (A)
		//   / \
		//  B   C
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		tt := env.createRecordType(F("x", a), F("y", b))
		u := env.createRecordType(F("w", tt), F("z", tt))

		expectExhaustiveOnlyAll(t, env, u, []any{
			ty(u, F(w, ty(tt, F(x, a))), F(z, tt)),
		})

		expectExhaustiveOnlyAll(t, env, u, []any{
			ty(u, F(w, ty(tt, F(x, a), F(y, a))), F(z, ty(tt, F(x, a), F(y, a)))),
		})

		expectExhaustiveOnlyAll(t, env, u, []any{
			ty(u, F(w, ty(tt, F(x, a), F(y, b))), F(z, ty(tt, F(x, a), F(y, b)))),
		})

		expectExhaustiveOnlyAll(t, env, u, []any{
			ty(u, F(w, ty(tt, F(x, b))), F(z, tt)),
			ty(u, F(w, ty(tt, F(x, c))), F(z, tt)),
		})

		expectExhaustiveOnlyAll(t, env, u, []any{
			ty(u, F(w, ty(tt, F(x, b), F(y, b))), F(z, ty(tt, F(x, b), F(y, b)))),
			ty(u, F(w, ty(tt, F(x, b), F(y, b))), F(z, ty(tt, F(x, c), F(y, b)))),
			ty(u, F(w, ty(tt, F(x, c), F(y, b))), F(z, ty(tt, F(x, b), F(y, b)))),
			ty(u, F(w, ty(tt, F(x, c), F(y, b))), F(z, ty(tt, F(x, c), F(y, b)))),
		})
	})

	t.Run("nested with different fields of same name |", func(t *testing.T) {
		// A B C D
		env := newTestEnv()
		a := env.createClass("A")
		b := env.createRecordType(F("x", a))
		c := env.createRecordType(F("x", b))
		d := env.createRecordType(F("x", c))

		expectExhaustiveOnlyAll(t, env, d, []any{
			ty(d, F(x, ty(c, F(x, ty(b, F(x, a)))))),
		})
	})
	_, _ = y, z
}
