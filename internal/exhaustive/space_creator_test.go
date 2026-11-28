package exhaustive

import "testing"

type testPattern struct {
	kind string
	typ  StaticType
	subs []*testPattern
}

type testCreatorClient struct {
	env     *testEnv
	creator *SpaceCreator[*testPattern, *envType]
	version int
	unknown int
}

func (c *testCreatorClient) TypeOperations() TypeOperations[*envType] {
	return c.env.cache.TypeOperations()
}
func (c *testCreatorClient) ObjectFieldLookup() ObjectPropertyLookup { return c.env }
func (c *testCreatorClient) HasLanguageVersion(major, minor int) bool {
	return c.version >= major*100+minor
}
func (c *testCreatorClient) CreateUnknownStaticType() StaticType {
	return c.env.cache.GetUnknownStaticType()
}
func (c *testCreatorClient) CreateStaticType(t *envType) StaticType {
	return c.env.cache.GetStaticType(t)
}
func (c *testCreatorClient) CreateListType(t *envType, r *ListTypeRestriction[*envType]) StaticType {
	return c.env.cache.GetListStaticType(t, r)
}
func (c *testCreatorClient) CreateMapType(t *envType, r *MapTypeRestriction[*envType]) StaticType {
	return c.env.cache.GetMapStaticType(t, r)
}

func (c *testCreatorClient) DispatchPattern(path *Path, contextType StaticType, p *testPattern, nonNull bool) *Space {
	sc := c.creator
	var typ *envType
	if p.typ != nil {
		typ = c.env.typeFromStaticType(p.typ)
	}
	switch p.kind {
	case "object":
		return sc.CreateObjectSpace(path, contextType, typ, nil, nil, nonNull)
	case "or":
		return sc.CreateLogicalOrSpace(path, contextType, p.subs[0], p.subs[1], nonNull)
	case "and":
		return sc.CreateLogicalAndSpace(path, contextType, p.subs[0], p.subs[1], nonNull)
	case "cast":
		return sc.CreateCastSpace(path, contextType, typ, p.subs[0], nonNull)
	case "nullCheck":
		return sc.CreateNullCheckSpace(path, contextType, p.subs[0])
	case "nullAssert":
		return sc.CreateNullAssertSpace(path, contextType, p.subs[0])
	case "relational":
		return sc.CreateRelationalSpace(path)
	}
	panic(p.kind)
}

func TestSpaceCreator(t *testing.T) {
	env := newTestEnv()
	a := env.createClass("A", sealed())
	b := env.createClass("B", inherits(a))
	c := env.createClass("C", inherits(a))

	obj := func(typ StaticType) *testPattern { return &testPattern{kind: "object", typ: typ} }
	sub := func(kind string, typ StaticType, subs ...*testPattern) *testPattern {
		return &testPattern{kind: kind, typ: typ, subs: subs}
	}

	check := func(t *testing.T, version int, valueType StaticType, cases []*testPattern, want string) {
		t.Helper()
		client := &testCreatorClient{env: env, version: version}
		client.creator = NewSpaceCreator[*testPattern, *envType](client)
		spaces := make([]*Space, len(cases))
		for i, p := range cases {
			spaces[i] = client.creator.CreateRootSpace(valueType, p)
		}
		var got string
		if n := ComputeExhaustiveness(env, valueType, make([]bool, len(cases)), spaces, nil); n != nil {
			got = n.String()
		}
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}

	t.Run("logical or covers sealed family", func(t *testing.T) {
		check(t, 303, a, []*testPattern{sub("or", a, obj(b), obj(c))}, "")
		check(t, 303, a, []*testPattern{obj(b)}, "A is not exhaustively matched by B.")
	})
	t.Run("logical and intersects types", func(t *testing.T) {
		check(t, 303, a, []*testPattern{sub("and", a, obj(a), obj(b)), obj(c)}, "")
		check(t, 303, a, []*testPattern{sub("and", a, obj(b), obj(c))}, "A is not exhaustively matched by ?.")
	})
	t.Run("cast covers context type from 3.3", func(t *testing.T) {
		check(t, 303, a, []*testPattern{sub("cast", a, sub("or", a, obj(b), obj(c)))}, "")
	})
	t.Run("cast adds unhandled subtypes before 3.3", func(t *testing.T) {
		check(t, 302, a, []*testPattern{sub("cast", b, obj(b))}, "")
	})
	t.Run("null patterns", func(t *testing.T) {
		an := a.Nullable()
		check(t, 303, an, []*testPattern{sub("nullAssert", a, obj(a))}, "")
		check(t, 303, an, []*testPattern{sub("nullCheck", a, obj(a))}, "A? is not exhaustively matched by A.")
	})
	t.Run("relational patterns never cover", func(t *testing.T) {
		check(t, 303, a, []*testPattern{{kind: "relational"}}, "A is not exhaustively matched by ?.")
	})
}

type measuredFieldsType struct {
	StaticType
	fields *KeyMap[StaticType]
	reads  *int
}

func (m measuredFieldsType) Fields() *KeyMap[StaticType] {
	(*m.reads)++
	return m.fields
}

func TestCastContainmentReusesUnrestrictedResult(t *testing.T) {
	env := newTestEnv()
	boolType := env.cache.GetStaticType(env.boolT)
	var reads int
	field := NewNameKey("flag")
	fields := NewKeyMap[StaticType]()
	fields.Put(field, boolType)
	path := RootPath()
	props := NewKeyMap[*Space]()
	props.Put(field, NewSpace(path.Add(field), env.cache.GetBoolValueStaticType(true), nil, nil))
	restricted := NewSpace(path, measuredFieldsType{boolType, fields, &reads}, props, nil)
	space := restricted.Union(NewSpace(path, boolType, nil, nil))
	creator := NewSpaceCreator[*testPattern, *envType](&testCreatorClient{env: env})
	if !creator.isContainedIn(boolType, space) {
		t.Fatal("the fallback alternative covers both boolean values")
	}
	if reads != 1 {
		t.Fatalf("read the restricted alternative's fields %d times, want once", reads)
	}
}
