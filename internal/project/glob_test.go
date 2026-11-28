package project

import "testing"

func TestGlob(t *testing.T) {
	for _, tc := range []struct {
		pattern, path string
		want          bool
	}{
		{"build/**", "build/x/y.dart", true},
		{"build/**", "build", false},
		{"build", "build", true},
		{"**/*.g.dart", "lib/a/b.g.dart", true},
		{"**/*.g.dart", "b.g.dart", false},
		{"*.g.dart", "lib/b.g.dart", false},
		{"test/*_skip.dart", "test/y_skip.dart", true},
		{"test/*_skip.dart", "test/sub/y_skip.dart", false},
		{"lib/{a,b}/hidden/**", "lib/b/hidden/h.dart", true},
		{"lib/{a,b}/hidden/**", "lib/c/hidden/h.dart", false},
		{"bin/[ab]_*.dart", "bin/a_tool.dart", true},
		{"bin/[!ab]_*.dart", "bin/a_tool.dart", false},
		{"lib/q?.dart", "lib/q1.dart", true},
		{"lib/q?.dart", "lib/q12.dart", false},
		{"**", "../x", false},
		{"**", "x/y", true},
		{"tool/", "tool", false},
	} {
		g, err := ParseGlob(tc.pattern)
		if err != nil {
			t.Fatal(tc.pattern, err)
		}
		if got := g.Matches(tc.path); got != tc.want {
			t.Errorf("%q matches %q = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}
	for _, bad := range []string{"", "[", "a{b}", "a)", "[b-a]"} {
		if _, err := ParseGlob(bad); err == nil {
			t.Errorf("%q should not parse", bad)
		}
	}
}
