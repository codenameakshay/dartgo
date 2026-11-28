package portproof

import "testing"

type covariant struct{}

func (covariant) IsCovariant() bool     { return true }
func (covariant) IsContravariant() bool { return false }
func (covariant) IsInvariant() bool     { return false }

type fakeLib struct{ LibraryElementImpl }

func (fakeLib) IsDartCore() bool  { return true }
func (fakeLib) IsDartAsync() bool { return false }
func (fakeLib) Uri() string       { return "dart:core" }

type fakeTP struct {
	TypeParameterElementImpl
	name string
}

func (t *fakeTP) Name() *string           { return &t.name }
func (t *fakeTP) Variance() Variance      { return covariant{} }
func (t *fakeTP) Bound() DartType         { return nil }
func (t *fakeTP) Library() LibraryElement { return fakeLib{} }

type fakeClass struct {
	ClassElementImpl
	name       string
	tps        []TypeParameterElement
	supertypes []InterfaceType
}

func (c *fakeClass) Name() *string                          { return &c.name }
func (c *fakeClass) Library() LibraryElement                { return fakeLib{} }
func (c *fakeClass) TypeParameters() []TypeParameterElement { return c.tps }
func (c *fakeClass) AllSupertypes() []InterfaceType         { return c.supertypes }

type fakeProvider struct{ TypeProviderImpl }

type fakeSystem struct {
	TypeSystemImpl
	null, object, objectQ InterfaceTypeImpl
}

func (s fakeSystem) TypeProvider() TypeProviderImpl    { return fakeProvider{} }
func (s fakeSystem) NullNone() InterfaceTypeImpl       { return s.null }
func (s fakeSystem) ObjectNone() InterfaceTypeImpl     { return s.object }
func (s fakeSystem) ObjectQuestion() InterfaceTypeImpl { return s.objectQ }

func inst(e *fakeClass, args ...TypeImpl) InterfaceTypeImpl {
	return NewInterfaceTypeImpl(nil, e, NullabilitySuffix_none, args)
}

type world struct {
	object, num, int_, null, iterable, list, mapC *fakeClass
	E, K, V                                       *fakeTP
	helper                                        SubtypeHelper
}

func newWorld() *world {
	w := &world{}
	w.object = &fakeClass{name: "Object"}
	w.num = &fakeClass{name: "num"}
	w.int_ = &fakeClass{name: "int"}
	w.null = &fakeClass{name: "Null"}
	w.E = &fakeTP{name: "E"}
	w.K = &fakeTP{name: "K"}
	w.V = &fakeTP{name: "V"}
	w.iterable = &fakeClass{name: "Iterable", tps: []TypeParameterElement{w.E}}
	w.list = &fakeClass{name: "List", tps: []TypeParameterElement{w.E}}
	w.mapC = &fakeClass{name: "Map", tps: []TypeParameterElement{w.K, w.V}}
	obj := inst(w.object)
	w.num.supertypes = []InterfaceType{obj}
	w.int_.supertypes = []InterfaceType{inst(w.num), obj}
	w.iterable.supertypes = []InterfaceType{obj}
	eT := NewTypeParameterTypeImpl(nil, w.E, NullabilitySuffix_none, nil)
	w.list.supertypes = []InterfaceType{inst(w.iterable, eT), obj}
	w.mapC.supertypes = []InterfaceType{obj}
	sys := fakeSystem{
		null:    inst(w.null),
		object:  obj,
		objectQ: obj.WithNullability(NullabilitySuffix_question).(InterfaceTypeImpl),
	}
	w.helper = NewSubtypeHelper(sys)
	return w
}

func TestSubtype(t *testing.T) {
	w := newWorld()
	listInt := inst(w.list, inst(w.int_))
	iterNum := inst(w.iterable, inst(w.num))
	iterInt := inst(w.iterable, inst(w.int_))
	intQ := inst(w.int_).WithNullability(NullabilitySuffix_question).(TypeImpl)
	null := inst(w.null)

	cases := []struct {
		name     string
		sub, sup TypeImpl
		want     bool
	}{
		{"List<int> <: Iterable<num>", listInt, iterNum, true},
		{"Iterable<num> <: List<int>", iterNum, listInt, false},
		{"List<int> <: Iterable<int>", listInt, iterInt, true},
		{"Iterable<int> <: Iterable<num>", iterInt, iterNum, true},
		{"Iterable<num> <: Iterable<int>", iterNum, iterInt, false},
		{"int <: num", inst(w.int_), inst(w.num), true},
		{"num <: int", inst(w.num), inst(w.int_), false},
		{"Null <: int?", null, intQ, true},
		{"Null <: int", null, inst(w.int_), false},
		{"int <: int?", inst(w.int_), intQ, true},
		{"int? <: int", intQ, inst(w.int_), false},
		{"List<int> <: Object", listInt, inst(w.object), true},
	}
	for _, c := range cases {
		if got := w.helper.IsSubtypeOf(c.sub, c.sup); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSubstitution(t *testing.T) {
	w := newWorld()
	tT := &fakeTP{name: "T"}
	tType := NewTypeParameterTypeImpl(nil, tT, NullabilitySuffix_none, nil)
	mapT := inst(w.mapC, tType, inst(w.list, tType))
	intT := inst(w.int_)

	sub := Substitution_fromPairs2([]TypeParameterElement{tT}, []DartType{intT})
	got := sub.SubstituteType(mapT, false).(InterfaceType)
	if got.Element() != Element(w.mapC) {
		t.Fatalf("element changed: %v", got.Element())
	}
	args := got.TypeArguments()
	if len(args) != 2 {
		t.Fatalf("got %d type arguments, want 2", len(args))
	}
	if k, ok := args[0].(InterfaceType); !ok || k.Element() != Element(w.int_) {
		t.Errorf("Map key is not int: %v", args[0])
	}
	v, ok := args[1].(InterfaceType)
	if !ok || v.Element() != Element(w.list) {
		t.Fatalf("Map value is not a List: %v", args[1])
	}
	if e, ok := v.TypeArguments()[0].(InterfaceType); !ok || e.Element() != Element(w.int_) {
		t.Errorf("List element is not int: %v", v.TypeArguments()[0])
	}

	same := Substitution_fromPairs2([]TypeParameterElement{w.K}, []DartType{intT}).SubstituteType(mapT, false)
	if same != TypeImpl(mapT) {
		t.Errorf("a type without the substituted parameter must come back as the same instance")
	}
}
