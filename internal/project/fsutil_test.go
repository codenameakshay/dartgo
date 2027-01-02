package project

import (
	"path/filepath"
	"testing"
)

func TestWithin(t *testing.T) {
	root := "/"
	if filepath.Separator == '\\' {
		root = `C:\`
	}
	a := filepath.Join(root, "a")
	b := filepath.Join(a, "b")
	for _, c := range []struct {
		parent, path string
		want         bool
	}{
		{root, a, true}, {root, b, true}, {a, b, true},
		{root, root, false}, {a, a, false}, {b, a, false}, {a, a + "b", false},
	} {
		if got := Within(c.parent, c.path); got != c.want {
			t.Errorf("Within(%q, %q) = %t", c.parent, c.path, got)
		}
	}
}
