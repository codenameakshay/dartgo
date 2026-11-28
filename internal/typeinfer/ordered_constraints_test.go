package typeinfer

import "testing"

func TestNilConstraintMapDoesNotContainAKey(t *testing.T) {
	var constraints *ConstraintMap[int]
	if constraints.Has(nil) || constraints.Len() != 0 || constraints.Get(nil) != 0 {
		t.Fatal("an absent constraint map must read like an empty map")
	}
}
