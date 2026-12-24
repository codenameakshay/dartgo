package astbuilder

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/features"
)

func TestAPISignature(t *testing.T) {
	sign := func(s string) [32]byte {
		sum, ok := APISignature(s, features.Latest(), features.Latest(), features.CurrentVersion)
		if !ok {
			t.Fatalf("no signature for %q", s)
		}
		return sum
	}
	for _, c := range []struct {
		name, a, b string
		same       bool
	}{
		{"comment", "int a() { return 1; }", "// c\nint a() { return 1; } // d", true},
		{"body", "int a() { return 1; }", "int a() { /// d\n return 1 + 1; }", true},
		{"empty body", "void a() {}", "void a() { a(); }", true},
		{"expression body", "int a() => 1;", "int a() => a() + 1;", true},
		{"getter body", "class C { int get x { return 1; } }", "class C { int get x { return 2; } }", true},
		{"constructor body", "class C { C() { } }", "class C { C() { x(); } }", true},
		{"kind of body", "int a() => 1;", "int a() { return 1; }", false},
		{"async", "f() { }", "f() async { }", false},
		{"generator", "f() async { }", "f() async* { }", false},
		{"doc comment", "/// a\nint a() => 1;", "/// b\nint a() => 1;", false},
		{"new doc comment", "int a() => 1;", "/// b\nint a() => 1;", false},
		{"name", "int a() => 1;", "int b() => 1;", false},
		{"private", "int _a() => 1;", "int _b() => 1;", false},
		{"return type", "int a() => 1;", "num a() => 1;", false},
		{"const value", "const a = 1;", "const a = 2;", false},
		{"string value", "const a = 'x';", "const a = 'y';", false},
		{"inferred type", "var a = 1;", "var a = '';", false},
		{"closure in an initializer", "var a = () { return 1; };", "var a = () { return ''; };", false},
		{"closure in a constructor initializer", "class C { var x; C() : x = (() { return 1; }); }", "class C { var x; C() : x = (() { return 2; }); }", false},
		{"default value", "a([int x = 1]) {}", "a([int x = 2]) {}", false},
		{"annotation", "@A(1) a() {}", "@A(2) a() {}", false},
		{"import", "import 'a.dart';", "import 'b.dart';", false},
		{"show", "import 'a.dart' show a;", "import 'a.dart' show b;", false},
		{"order", "a() {} b() {}", "b() {} a() {}", false},
		{"mixin body", "mixin M { a() { super.a(); } }", "mixin M { a() { super.b(); } }", false},
		{"mixin body without super", "mixin M { a() { b(); } }", "mixin M { a() { c(); } }", false},
		{"super body", "class C { a() { super.a(); } }", "class C { a() { super.a(); b(); } }", true},
		{"super call of itself", "class C { a() { super.a(); } }", "class C { a() { super.b(); } }", false},
		{"super expression body", "class C { a() => super.a(); }", "class C { a() => super.a() + 1; }", true},
		{"super call of itself in an expression", "class C { a() => super.a(); }", "class C { a() => super.b(); }", false},
		{"super in a setter", "class C { set a(v) { super.a = v; } }", "class C { set a(v) { super.b = v; } }", false},

		{"touching operators", "const a = 1 > > 2;", "const a = 1 >> 2;", false},
		{"nested function", "a() { b() { } }", "a() { b() { c(); } }", true},
		{"enum body", "enum E { a; int get x => 1; }", "enum E { a; int get x => 2; }", true},
		{"extension body", "extension E on int { x() { } }", "extension E on int { x() { y(); } }", true},
	} {
		if same := sign(c.a) == sign(c.b); same != c.same {
			t.Errorf("%s: same signature %v, want %v", c.name, same, c.same)
		}
	}
	for _, s := range []string{"a() { 'open }", "a() { x", "class C { a() { super.a( } }"} {
		if _, ok := APISignature(s, features.Latest(), features.Latest(), features.CurrentVersion); ok {
			t.Errorf("%q does not scan but has a signature", s)
		}
	}
}
