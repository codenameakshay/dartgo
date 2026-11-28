package model

import "testing"

func TestSinceVersionParseAndMax(t *testing.T) {
	for text, want := range map[string]string{"2.15": "2.15.0", "2.19.3": "2.19.3", "3.0.0-dev.4": "3.0.0", "x": "", "1.2.3.4": ""} {
		got := sinceParseVersion(text)
		if want == "" && got != nil || want != "" && (got == nil || got.String() != want) {
			t.Errorf("parse %q = %v, want %q", text, got, want)
		}
	}
	a, b := NewVersion(2, 1, 0), NewVersion(3, 0, 0)
	if sinceMaxWith(a, b) != b || sinceMaxWith(b, a) != b || sinceMaxWith(nil, a) != a || sinceMaxWith(a, nil) != a {
		t.Error("sinceMaxWith")
	}
}

func TestSinceVersionNilOutsideDartLibraries(t *testing.T) {
	x, _ := concurrencyWorld(t)
	if v := x.ClassElement("A").(ElementImpl).SinceSdkVersion(); v != nil {
		t.Errorf("got %v for a class of a non-dart: library", v)
	}
	if v := x.TestLibrary().SinceSdkVersion(); v != nil {
		t.Errorf("got %v", v)
	}
}
