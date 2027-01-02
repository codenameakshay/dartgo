package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// A linked constant whose initializer has an implicitly const creation in the branch that is
// not taken is still constant (dio's kIsWeb).
func TestLinkedConstantInUntakenBranch(t *testing.T) {
	got, want := dumpDiags(t, "const web = bool.hasEnvironment('x') ? bool.fromEnvironment('x') : identical(0, 0.0);\n"), ""
	if got != want {
		t.Errorf("got %s", got)
	}
}

// Before Dart 3.14, an undefined annotation had its own code, and undefined_method named the
// class of the receiver without its type arguments.
func TestUndefinedNamesInOlderSDKs(t *testing.T) {
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	text := "@foo\nvoid f(List<int> a) => a.bar();\n"
	for v, want := range map[string][]string{
		"3.13.7": {"undefined_annotation", "for the type 'List'."},
		"3.14.4": {"undefined_identifier", "for the type 'List<int>'."},
	} {
		sdkver.Set(v)
		got := dumpDiags(t, text)
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %q in %s", v, w, got)
			}
		}
	}
}

// dumpDiags returns the diagnostics of a package with one library.
func dumpDiags(t *testing.T, text string) string {
	t.Helper()
	version := sdkver.String()
	sdk := dartSDK("")
	sdkver.Set(version)
	if !project.IsFile(filepath.Join(sdk, "version")) {
		t.Skip("no Dart SDK")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"pubspec.yaml": "name: a\nenvironment:\n  sdk: ^3.11.0\n",
		"lib/a.dart":   text,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if err := runDiags(&out, "dump", dir, sdk, nil, ""); err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(out.String(), "// file: lib/a.dart\n")
}

// What Dart 3.14 changed: a property access on a nullable receiver names the expression around
// it, a type test on an undefined getter always succeeds, and a doc comment does not use the
// deprecated elements it names.
func TestDart314Messages(t *testing.T) {
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	text := `class S { int n = 0; }
class B { S? q; }
/// See [old].
void f(B b, List<int> l) {
  b.q.n + 1;
  -b.q.n;
  l[b.q.n];
  print(b.q.n);
  if (b.zork is int) { print(1); } else { print(2); }
}
@deprecated
int old = 0;
`
	for v, want := range map[string][4]int{"3.14.4": {1, 2, 1, 1}, "3.13.7": {0, 0, 4, 0}} {
		sdkver.Set(v)
		got := dumpDiags(t, text)
		counts := [4]int{strings.Count(got, "operator 'n'"), strings.Count(got, "method 'n'"), strings.Count(got, "property 'n'"), strings.Count(got, "dead_code")}
		if counts != want || strings.Contains(got, "deprecated") {
			t.Errorf("%s: counts %v, want %v in %s", v, counts, want, got)
		}
	}
}

// Names of an import that does not resolve, such as a package before `flutter pub get`.
func TestUnresolvedImportNames(t *testing.T) {
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	text := `import 'dart:math' as p;
import 'package:zork/zork.dart' show Foo, GenerateMocks, immutable;
@immutable
@GenerateMocks([Foo])
@p.nope
void f() { _a(); }
Foo _a() => throw 1;
`
	for v, want := range map[string][]string{
		"3.14.4": {"uri_does_not_exist", "const_with_non_type", "undefined_prefixed_name", "unused_element"},
		"3.13.7": {"uri_does_not_exist", "undefined_annotation", "undefined_annotation", "undefined_annotation", "non_constant_list_element"},
	} {
		sdkver.Set(v)
		got := dumpDiags(t, text)
		if n := strings.Count(got, "\n"); n != len(want) {
			t.Errorf("%s: %d diagnostics, want %d: %s", v, n, len(want), got)
		}
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %s in %s", v, w, got)
			}
		}
	}
}
