package model

import "testing"

func TestMixinApplicationConstructorsOverGenericSuperclass(t *testing.T) {
	x := NewIsAssignableToTest()
	x.SetUp()
	x.BuildTestLibrary(
		[]ClassSpec{
			NewClassSpec("class A<T>", []ConstructorSpec{NewConstructorSpec("new(T a, {int? b})"), NewConstructorSpec("named(T a)")}, nil),
			NewClassSpec("class M", nil, nil),
		},
		nil, nil, nil, nil, []string{"dart:core"}, nil, nil)
	m := x.ClassElement("M")
	m.FirstFragment().(ClassFragmentImpl).SetIsMixinApplication(true)
	m.SetSupertype(x.ParseType("A<int>", nil).(InterfaceTypeImpl))
	cs := m.Constructors()
	if len(cs) != 2 {
		t.Fatalf("got %d constructors, want 2", len(cs))
	}
	for _, c := range cs {
		sc := c.SuperConstructor()
		if sc == nil {
			t.Fatalf("constructor %v has no super constructor", c.Name())
		}
		if got := c.FormalParameters()[0].Type().GetDisplayString(false, false, true); got != "int" {
			t.Errorf("parameter type %s, want int", got)
		}
	}
}
