package model

import "testing"

func TestMatchSupertypeConstraints(t *testing.T) {
	x := NewIsAssignableToTest()
	x.SetUp()
	x.WithTypeParameterScope("T", func(scope TypeParsingScope) any {
		T := scope.TypeParameter("T")
		ops := x.TypeSystemOperations()
		got := x.TypeSystem().MatchSupertypeConstraints([]TypeParameterElementImpl{T}, []TypeImpl{scope.ParseType("List<T>").(TypeImpl)}, []TypeImpl{x.ParseType("List<int>", nil)}, true, false, false, false, ops)
		if len(got) != 1 || got[0].GetDisplayString(false, false, true) != "int" {
			t.Errorf("List<T> vs List<int>: got %v", got)
		}
		none := x.TypeSystem().MatchSupertypeConstraints([]TypeParameterElementImpl{T}, []TypeImpl{scope.ParseType("List<T>").(TypeImpl)}, []TypeImpl{x.ParseType("Set<int>", nil)}, true, false, false, false, ops)
		if none != nil {
			t.Errorf("List<T> vs Set<int>: got %v, want nil", none)
		}
		return nil
	}, nil, nil)
}
