// Port of pkg/_fe_analyzer_shared/test/exhaustiveness/static_type_test.dart.
package exhaustive

import "testing"

func TestIdentityRestrictionsSeparateSpaceEqualityFromSubtyping(t *testing.T) {
	env := newTestEnv()
	typ := env.typeFromStaticType(env.createClass("Value"))
	ops := env.cache.TypeOperations()
	first := NewGeneralValueStaticType(ops, env.cache, typ, &IdentityRestriction[*envType]{"constant"}, "one", "constant")
	second := NewGeneralValueStaticType(ops, env.cache, typ, &IdentityRestriction[*envType]{"constant"}, "two", "constant")
	if first.Equal(second) || !first.IsSubtypeOf(second) || !second.IsSubtypeOf(first) {
		t.Fatal("separate restrictions for the same value must be mutual subtypes but not equal")
	}
	path := RootPath()
	union := NewSpace(path, first, nil, nil).Union(NewSpace(path, second, nil, nil))
	if got := union.String(); got != "one|two" {
		t.Fatalf("union = %q, want one|two", got)
	}
}

func TestStaticType(t *testing.T) {
	check := func(t *testing.T, got, want bool, what string) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %v, want %v", what, got, want)
		}
	}
	sub := func(t *testing.T, a StaticType, an string, b StaticType, bn string, want bool) {
		t.Helper()
		check(t, a.IsSubtypeOf(b), want, an+".isSubtypeOf("+bn+")")
	}

	t.Run("isSubtypeOf() |", func(t *testing.T) {
		env := newTestEnv()
		a := env.createClass("A")
		b := env.createClass("B", inherits(a))
		b2 := env.createClass("B2", inherits(a))
		c := env.createClass("C", inherits(b))
		d := env.createClass("D", inherits(c))

		t.Run("subtype includes self", func(t *testing.T) {
			sub(t, a, "a", a, "a", true)
			sub(t, b, "b", b, "b", true)
			sub(t, c, "c", c, "c", true)
			sub(t, d, "d", d, "d", true)
		})

		t.Run("immediate", func(t *testing.T) {
			sub(t, a, "a", b, "b", false)
			sub(t, b, "b", a, "a", true)

			sub(t, b, "b", c, "c", false)
			sub(t, c, "c", b, "b", true)

			sub(t, c, "c", d, "d", false)
			sub(t, d, "d", c, "c", true)
		})

		t.Run("transitive", func(t *testing.T) {
			sub(t, a, "a", c, "c", false)
			sub(t, c, "c", a, "a", true)

			sub(t, b, "b", d, "d", false)
			sub(t, d, "d", b, "b", true)

			sub(t, a, "a", d, "d", false)
			sub(t, d, "d", a, "a", true)
		})

		t.Run("unrelated", func(t *testing.T) {
			sub(t, b, "b", b2, "b2", false)
			sub(t, b2, "b2", b, "b", false)

			sub(t, c, "c", b2, "b2", false)
			sub(t, b2, "b2", c, "c", false)

			sub(t, d, "d", b2, "b2", false)
			sub(t, b2, "b2", d, "d", false)
		})

		t.Run("multiple supertypes", func(t *testing.T) {
			//      I1   I2   I3
			//        \ /  \ /
			//        I12  I23
			//           \/
			//          I123
			i1 := env.createClass("I1")
			i2 := env.createClass("I2")
			i3 := env.createClass("I3")
			i12 := env.createClass("I12", inherits(i1, i2))
			i23 := env.createClass("I23", inherits(i2, i3))
			i123 := env.createClass("I123", inherits(i12, i23))

			sub(t, i1, "i1", i2, "i2", false)
			sub(t, i2, "i2", i1, "i1", false)
			sub(t, i2, "i2", i3, "i3", false)
			sub(t, i3, "i3", i2, "i2", false)
			sub(t, i1, "i1", i3, "i3", false)
			sub(t, i3, "i3", i1, "i1", false)

			sub(t, i1, "i1", i12, "i12", false)
			sub(t, i12, "i12", i1, "i1", true)
			sub(t, i2, "i2", i12, "i12", false)
			sub(t, i12, "i12", i2, "i2", true)
			sub(t, i3, "i3", i12, "i12", false)
			sub(t, i12, "i12", i3, "i3", false)

			sub(t, i1, "i1", i23, "i23", false)
			sub(t, i23, "i23", i1, "i1", false)
			sub(t, i2, "i2", i23, "i23", false)
			sub(t, i23, "i23", i2, "i2", true)
			sub(t, i3, "i3", i23, "i23", false)
			sub(t, i23, "i23", i3, "i3", true)

			sub(t, i1, "i1", i123, "i123", false)
			sub(t, i123, "i123", i1, "i1", true)
			sub(t, i2, "i2", i123, "i123", false)
			sub(t, i123, "i123", i2, "i2", true)
			sub(t, i3, "i3", i123, "i123", false)
			sub(t, i123, "i123", i3, "i3", true)
			sub(t, i12, "i12", i123, "i123", false)
			sub(t, i123, "i123", i12, "i12", true)
			sub(t, i23, "i23", i123, "i123", false)
			sub(t, i123, "i123", i23, "i23", true)
		})
	})

	t.Run("nullable", func(t *testing.T) {
		env := newTestEnv()
		a := env.createClass("A")
		b := env.createClass("B", inherits(a))
		null := StaticTypeNull

		sub(t, null, "null", a, "a", false)
		sub(t, null, "null", b, "b", false)
		sub(t, null, "null", a.Nullable(), "a?", true)
		sub(t, null, "null", b.Nullable(), "b?", true)

		sub(t, a, "a", null, "null", false)
		sub(t, b, "b", null, "null", false)
		sub(t, a.Nullable(), "a?", null, "null", false)
		sub(t, b.Nullable(), "b?", null, "null", false)

		sub(t, a, "a", a.Nullable(), "a?", true)
		sub(t, a.Nullable(), "a?", a, "a", false)
		sub(t, a.Nullable(), "a?", a.Nullable(), "a?", true)

		sub(t, a, "a", b.Nullable(), "b?", false)
		sub(t, a.Nullable(), "a?", b, "b", false)
		sub(t, a.Nullable(), "a?", b.Nullable(), "b?", false)

		sub(t, b, "b", a.Nullable(), "a?", true)
		sub(t, b.Nullable(), "b?", a, "a", false)
		sub(t, b.Nullable(), "b?", a.Nullable(), "a?", true)
	})

	t.Run("fields", func(t *testing.T) {
		env := newTestEnv()
		a := env.createClass("A")
		b := env.createClass("B")
		c := env.createClass("C", withFields(F("x", a), F("y", b)))
		d := env.createClass("D", withFields(F("w", a)))
		e := env.createClass("E", inherits(c, d), withFields(F("z", b)))

		field := func(t *testing.T, typ StaticType, name string, want StaticType) {
			t.Helper()
			got, ok := typ.Fields().Get(NewNameKey(name))
			if !ok || !got.Equal(want) {
				t.Errorf("%s.fields[%s] = %v, want %v", typ, name, got, want)
			}
		}

		if a.Fields().Len() != 0 || b.Fields().Len() != 0 {
			t.Errorf("a.fields and b.fields should be empty")
		}

		if c.Fields().Len() != 2 {
			t.Errorf("c.fields length = %d, want 2", c.Fields().Len())
		}
		field(t, c, "x", a)
		field(t, c, "y", b)

		// Fields are inherited.
		if e.Fields().Len() != 4 {
			t.Errorf("e.fields length = %d, want 4", e.Fields().Len())
		}
		field(t, e, "x", a)
		field(t, e, "y", b)
		field(t, e, "w", a)
		field(t, e, "z", b)

		// Overridden field types win.
		f := env.createClass("F", withFields(F("x", a)))
		g := env.createClass("G", inherits(f), withFields(F("x", b)))
		if g.Fields().Len() != 1 {
			t.Errorf("g.fields length = %d, want 1", g.Fields().Len())
		}
		field(t, g, "x", b)
	})

	t.Run("subtypes", func(t *testing.T) {
		env := newTestEnv()
		a := env.createClass("A", sealed())
		b := env.createClass("B", inherits(a))
		c := env.createClass("C", inherits(a))
		env.createClass("D", inherits(c))
		e := env.createClass("E", sealed(), inherits(a))
		f := env.createClass("F", inherits(e))

		unordered := func(t *testing.T, got, want []StaticType) {
			t.Helper()
			if len(got) != len(want) {
				t.Fatalf("got %v, want %v", got, want)
			}
			used := make([]bool, len(got))
		next:
			for _, w := range want {
				for i, g := range got {
					if !used[i] && g.Equal(w) {
						used[i] = true
						continue next
					}
				}
				t.Fatalf("got %v, want %v", got, want)
			}
		}

		// Gets subtypes for sealed type.
		unordered(t, a.GetSubtypes(nil), []StaticType{NewWrappedStaticType(b, a), NewWrappedStaticType(c, a), NewWrappedStaticType(e, a)})

		// Unsealed subtype.
		unordered(t, c.GetSubtypes(nil), nil)

		// Sealed subtype.
		unordered(t, e.GetSubtypes(nil), []StaticType{NewWrappedStaticType(f, e)})
	})
}
