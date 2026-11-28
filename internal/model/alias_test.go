package model

import "testing"

func TestCombineSignatureTypesReportsConflictsToCaller(t *testing.T) {
	x := NewIsAssignableToTest()
	x.SetUp()
	x.BuildTestLibrary(
		[]ClassSpec{
			NewClassSpec("class P", nil, []MethodSpec{NewMethodSpec("int m()")}),
			NewClassSpec("class Q", nil, []MethodSpec{NewMethodSpec("String m()")}),
		},
		nil, nil, nil, nil, []string{"dart:core", "dart:async"}, nil, nil)
	im := x.TestLibrary().Session().(AnalysisSessionImpl).InheritanceManager()
	name := NewName(nil, "m")
	var candidates []InternalExecutableElement
	for _, c := range []string{"P", "Q"} {
		candidates = append(candidates, im.GetInterface(x.ClassElement(c).(InterfaceElementImpl)).Map().Get(name))
	}
	conflicts := []Conflict{}
	if got := im.CombineSignatureTypes(candidates, &conflicts, name, x.TypeSystem().(TypeSystemImpl)); got != nil {
		t.Fatalf("incompatible signatures combined into %v", got)
	}
	if len(conflicts) != 1 {
		t.Fatalf("the caller sees %d conflicts, want 1", len(conflicts))
	}
}
