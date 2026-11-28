package model

import (
	"maps"
	"slices"
	"testing"
)

func TestOrderedDistinctKeepsInsertionOrder(t *testing.T) {
	got := orderedDistinct([]string{"c", "a", "c", "b", "a", "d"})
	if want := []string{"c", "a", "b", "d"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFieldNonPromotabilityOrderSurvivesCopy(t *testing.T) {
	entry := NewFieldNameNonPromotabilityInfo(nil, nil, nil)
	info := map[string]FieldNameNonPromotabilityInfo{"_z": entry, "_a": entry, "_m": entry}
	SetFieldNameNonPromotabilityOrder(info, []string{"_z", "_m", "_a"})
	copy := maps.Clone(info)
	delete(copy, "_m")
	if got, want := FieldNameNonPromotabilityOrder(copy), []string{"_z", "_a"}; !slices.Equal(got, want) {
		t.Fatalf("copied field order = %v, want %v", got, want)
	}
}
