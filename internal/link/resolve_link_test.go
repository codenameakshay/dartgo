package link

import (
	"slices"
	"testing"
)

func TestInitializerChunks(t *testing.T) {
	for _, c := range []struct {
		name  string
		sizes []int
		want  []int
	}{
		{"none", nil, nil},
		{"few small ones stay together", []int{5, 5, 5}, []int{3}},
		{"a large one ends its chunk", []int{5, 100 << 10, 5, 5}, []int{2, 4}},
		{"large ones run apart", []int{50 << 10, 50 << 10, 50 << 10}, []int{1, 2, 3}},
		{"many small ones", make([]int, 300), []int{128, 256, 300}},
	} {
		if got := initializerChunks(len(c.sizes), func(i int) int { return c.sizes[i] }); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
