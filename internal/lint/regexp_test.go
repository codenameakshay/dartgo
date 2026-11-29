package lint

import "testing"

func TestECMARegexp(t *testing.T) {
	for _, test := range []struct {
		pattern string
		unicode bool
		valid   bool
	}{
		{`(?<=prefix)(?<word>\p{Letter}+)\k<word>`, true, true},
		{`(a)\1`, true, true},
		{`\1(a)`, true, true},
		{`\2(a)`, true, false},
		{`(?<x>a)\k<missing>`, false, false},
		{`(?<x>a)\k`, false, false},
		{`(?:(?<x>a)|(?<x>b))\k<x>`, false, true},
		{`(?<x>a)(?<x>b)`, false, false},
		{`(?<\u2e2f>a)`, true, false},
		{`(?<a\u2e2f>a)`, false, false},
		{`(?<\u{1e6c0}>a)`, false, false},
		{`(?<\u1c89>a)`, true, true},
		{`(?<a\u30fb>a)`, true, true},
		{`(?<\u30fb>a)`, true, false},
		{`(?<𐐀>a)\k<𐐀>`, false, true},
		{`(?<\u{10400}>a)\k<\u{10400}>`, false, true},
		{`(?im-s:foo)`, false, true},
		{`(?-i:foo)`, false, true},
		{`(?i-i:foo)`, false, false},
		{`\k`, false, true},
		{`\k`, true, false},
		{`x{2,}`, true, true},
		{`x{2,0}`, true, false},
		{`a{2147483648,2147483647}`, true, true},
		{`a{2147483648,2147483646}`, true, false},
		{`[z-a]`, false, false},
		{`[\w-a]`, false, true},
		{`[\w-a]`, true, false},
		{`(?=a)?`, false, true},
		{`(?=a)?`, true, false},
		{`[(]`, false, true},
		{`(`, false, false},
		{`\u{1f600}`, true, true},
		{`\u{110000}`, true, false},
		{`\p{Script=Grek}`, true, true},
		{`\p{Script=Unknown}`, true, true},
		{`\p{sc=Todr}`, true, true},
		{`\p{Script=Tai_Yo}`, true, false},
		{`\p{sc=Hrkt}`, true, false},
		{`\p{Letterz}`, true, false},
	} {
		if got := validECMARegexp(test.pattern, test.unicode); got != test.valid {
			t.Errorf("%q (unicode=%t): got %t, want %t", test.pattern, test.unicode, got, test.valid)
		}
	}
}
