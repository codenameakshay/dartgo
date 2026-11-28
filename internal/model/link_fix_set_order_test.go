package model

import (
	"slices"
	"testing"
)

func TestOrderedDistinctKeepsInsertionOrder(t *testing.T) {
	got := orderedDistinct([]string{"c", "a", "c", "b", "a", "d"})
	if want := []string{"c", "a", "b", "d"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
