package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/lint"
)

func TestAnalyzeBuildContextAcrossAsyncGap(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const code = `import 'package:flutter/src/widgets/framework.dart';
import 'mock.dart' as mock;
void use(BuildContext context) {}
Future<void> missing(BuildContext c) async {
  await Future<void>.value();
  use(c);
}
Future<void> guarded(BuildContext c) async {
  await Future<void>.value();
  if (!c.mounted) return;
  use(c);
}
Future<void> guardedInBranch(BuildContext c) async {
  await Future<void>.value();
  if (c.mounted) use(c);
}
Future<void> wrongGuard(BuildContext c, State state) async {
  await Future<void>.value();
  if (!state.mounted) return;
  use(c);
}
void callback(BuildContext c) {
  Future<void>(() => use(c));
  mock.Future(() => use(c));
}
bool check(BuildContext c) => true;
void repeat(BuildContext c) async {
  do { await 1; } while (check(c));
}
void syncRepeat(BuildContext c) {
  do {} while (check(c));
}
`
	dir := writeDiagsFixture(t, map[string]string{
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"flutter","rootUri":"../flutter","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"analysis_options.yaml":          "linter:\n  rules: [use_build_context_synchronously]\n",
		"flutter/lib/src/widgets/framework.dart": `abstract class BuildContext { bool get mounted; }
abstract class State { bool get mounted; BuildContext get context; }
`,
		"mock.dart": "library dart.async; class Future { Future(void Function() run); }",
		"test.dart": code,
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, "use_build_context_synchronously"); err != nil {
		t.Fatal(err)
	}
	out := got.String()
	if strings.Count(out, "\tuse_build_context_synchronously_async_use\t") != 4 ||
		strings.Count(out, "\tuse_build_context_synchronously_wrong_mounted\t") != 1 {
		t.Fatalf("want an unguarded use, wrong guard, deferred callbacks, and the do-while condition after await:\n%s", out)
	}
}

func TestAnalyzeAllU9aOptionsSupported(t *testing.T) {
	// The spec lists the exact SDK lint sources in the native batch.
	names := lintUnitRuleNames(t, "lint")
	if len(names) != 104 {
		t.Fatalf("got %d rules, want the 104-rule U9a batch", len(names))
	}
	for _, name := range names {
		if !lint.Ported(name) {
			t.Errorf("%s would still trigger handoff", name)
		}
	}
}

func lintUnitRuleNames(t *testing.T, unit string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../../tool/portgen/units", unit+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct{ Files []json.RawMessage }
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range spec.Files {
		var path string
		if json.Unmarshal(entry, &path) == nil && strings.HasPrefix(path, "rules/") {
			names = append(names, strings.TrimSuffix(filepath.Base(path), ".dart"))
		}
	}
	return names
}

func TestAnalyzeStrictTopLevelInference(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const code = `var missing;
var inferred = 1;
var x, y = 1;
f(a, int b) => b;
void g(int a) { var local; }
class Parent { int f(int a) => a; }
class Child extends Parent { f(a) => a; }
`
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [strict_top_level_inference]\n",
		"test.dart":             code,
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, "strict_top_level_inference"); err != nil {
		t.Fatal(err)
	}
	out := got.String()
	for name, count := range map[string]int{
		"strict_top_level_inference_replace_keyword": 1,
		"strict_top_level_inference_split_to_types":  1,
		"strict_top_level_inference_add_type":        2,
	} {
		if got := strings.Count(out, "\t"+name+"\t"); got != count {
			t.Fatalf("want %d %s diagnostics, got %d:\n%s", count, name, got, out)
		}
	}
}

func TestAnalyzeUnrelatedEquality(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [unrelated_type_equality_checks]\n",
		"test.dart": `bool f(int a, String b) => a == b;
bool g(int a, num b) => a != b;
bool h(String? a) => a == null;
bool i(int a) => switch (a) { == 'a' => true, _ => false };
`,
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, "unrelated_type_equality_checks"); err != nil {
		t.Fatal(err)
	}
	out := got.String()
	if strings.Count(out, "\tunrelated_type_equality_checks_in_expression\t") != 1 ||
		strings.Count(out, "\tunrelated_type_equality_checks_in_pattern\t") != 1 {
		t.Fatalf("want unrelated expression and pattern diagnostics only:\n%s", out)
	}
}

func TestSortChildPropertiesLastRecognizesWidgetCollections(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		".dart_tool/package_config.json":         `{"configVersion":2,"packages":[{"name":"flutter","rootUri":"../flutter","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"analysis_options.yaml":                  "linter:\n  rules: [sort_child_properties_last]\n",
		"flutter/lib/src/widgets/framework.dart": "class Widget {}",
		"test.dart": `import 'package:flutter/src/widgets/framework.dart';
class Panel extends Widget {
  Panel({required Set<List<Widget>> children, int selected = 0, void Function()? onChange});
}
void main() {
  Panel(children: { [Widget()] }, selected: 1);
  Panel(children: { [Widget()] }, onChange: () {});
  Panel(selected: 1, children: { [Widget()] });
}
`,
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, "sort_child_properties_last"); err != nil {
		t.Fatal(err)
	}
	out := got.String()
	if strings.Count(out, "\tsort_child_properties_last\t") != 1 {
		t.Fatalf("want the collection before the ordinary named argument only:\n%s", out)
	}
}

func TestNullableTypeParameterAssertionsUseExpectedType(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const source = `void assign<T>(T? p) {
  T t;
  t = p!; // lint
  p = p!;
  var result = p!..toString();
}
Future<T> awaited<T>(T? p) async => await p!; // lint
Future<List<T>> list<T>(T? p) async => await [p!]; // lint
Map<T, T> map<T>(T? p, T? q) => {p!: q!}; // lint
`
	const rule = "null_check_on_nullable_type_parameter"
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [" + rule + "]\n",
		"test.dart":             source,
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, rule); err != nil {
		t.Fatal(err)
	}
	var want []string
	offset := 0
	for _, line := range strings.SplitAfter(source, "\n") {
		if strings.Contains(line, "// lint") {
			for i, ch := range line {
				if ch == '!' {
					want = append(want, strconv.Itoa(offset+i))
				}
			}
		}
		offset += len(line)
	}
	var offsets []string
	for _, line := range strings.Split(got.String(), "\n") {
		if columns := strings.Split(line, "\t"); len(columns) >= 4 && columns[3] == rule {
			offsets = append(offsets, columns[1])
		}
	}
	if !slices.Equal(offsets, want) {
		t.Fatalf("want null assertions at %v, got %v:\n%s", want, offsets, got.String())
	}
}

func TestDuplicateCaseValuesPrintDartSource(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const rule = "no_duplicate_case_values"
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [" + rule + "]\n",
		"test.dart": `// @dart=2.19
enum E { one }
void f(E e) {
  switch (e) {
    case E.one:
    case E.one:
  }
}
`,
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, rule); err != nil {
		t.Fatal(err)
	}
	const message = "The value of the case clause ('E.one') is equal to the value of an earlier case clause ('E.one')."
	if !strings.Contains(got.String(), message) {
		t.Fatalf("want SDK-formatted case expressions:\n%s", got.String())
	}
}

func TestFirstRequestedUnitSelectsLibraryRules(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml":        "linter:\n  rules: [avoid_print]\n",
		"nested/analysis_options.yaml": "linter:\n  rules: [avoid_empty_else]\n",
		"a.dart":                       "part 'nested/b.dart';\nvoid a(bool x) { if (x) {} else ; print(0); }",
		"nested/b.dart":                "part of '../a.dart';\nvoid b(bool x) { if (x) {} else ; print(0); }",
		"nested/c.dart":                "part of '../z.dart';\nvoid c(bool x) { if (x) {} else ; print(0); }",
		"z.dart":                       "part 'nested/c.dart';\nvoid z(bool x) { if (x) {} else ; print(0); }",
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, ""); err != nil {
		t.Fatal(err)
	}
	var codes []string
	for line := range strings.SplitSeq(got.String(), "\n") {
		if columns := strings.Split(line, "\t"); len(columns) >= 4 {
			codes = append(codes, columns[0]+":"+columns[3])
		}
	}
	want := []string{"$ROOT/a.dart:avoid_print", "$ROOT/nested/b.dart:avoid_print", "$ROOT/nested/c.dart:avoid_empty_else", "$ROOT/z.dart:avoid_empty_else"}
	if !slices.Equal(codes, want) {
		t.Fatalf("got %v, want %v", codes, want)
	}
}

func TestOrphanPartResolvesLintTargets(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [avoid_print]\n",
		"orphan.dart":           "part of orphan;\nvoid f() { print('x'); }",
		"user.dart":             "import 'orphan.dart';",
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, ""); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"$ROOT/orphan.dart\t27\t5\tavoid_print", "$ROOT/user.dart\t7\t13\timport_of_non_library"} {
		if !strings.Contains(got.String(), want) {
			t.Fatalf("missing %s:\n%s", want, got.String())
		}
	}
}

func TestNamedPartBeforeDistantOwner(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml":        "linter:\n  rules: [avoid_print]\n",
		"nested/analysis_options.yaml": "linter:\n  rules: [avoid_empty_else]\n",
		"nested/a.dart":                "// @dart = 3.4\npart of old;\nvoid f(bool b) { if (b) {} else ; print(0); }",
		"z.dart":                       "// @dart = 3.4\nlibrary old;\npart 'nested/a.dart';\nvoid g() { print(0); }",
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, ""); err != nil {
		t.Fatal(err)
	}
	if strings.Count(got.String(), "\tavoid_empty_else\t") != 1 || strings.Count(got.String(), "\tavoid_print\t") != 1 || !strings.Contains(got.String(), "$ROOT/z.dart\t61\t5\tavoid_print") {
		t.Fatal(got.String())
	}
}

func checkLintOffsets(t *testing.T, rule, source string, want ...int) {
	t.Helper()
	dir := writeDiagsFixture(t, map[string]string{"analysis_options.yaml": "linter:\n  rules: [" + rule + "]\n", "test.dart": source})
	checkFixtureLintOffsets(t, rule, dir, want...)
}

func checkFixtureLintOffsets(t *testing.T, rule, dir string, want ...int) {
	t.Helper()
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, rule); err != nil {
		t.Fatal(err)
	}
	var offsets []int
	for line := range strings.SplitSeq(got.String(), "\n") {
		if cols := strings.Split(line, "\t"); len(cols) >= 4 {
			at, err := strconv.Atoi(cols[1])
			if err != nil {
				t.Fatal(err)
			}
			offsets = append(offsets, at)
		}
	}
	if !slices.Equal(want, offsets) {
		t.Fatalf("got offsets %v, want %v:\n%s", offsets, want, got.String())
	}
}

func TestForEachAfterNullAwareIndexTarget(t *testing.T) {
	const src = "class Holder { final rows = <List<int>>[]; }\nvoid visit(Holder? h) {\n  h?.rows[0].forEach((n) {});\n  h!.rows[0].forEach((n) {});\n}"
	checkLintOffsets(t, "avoid_function_literals_in_foreach_calls", src, strings.LastIndex(src, "forEach"))
}

func TestIterableRuleUsesExtensionRepresentation(t *testing.T) {
	const src = "extension type Values(List<Object> values) {\n  Iterable<Object> where(bool Function(Object) p) => values.where(p);\n}\nvoid f(Values v) { v.where((e) => e is String); }"
	checkLintOffsets(t, "prefer_iterable_wheretype", src, strings.LastIndex(src, "where"))
}

func TestRegexpUsesAnyTrueUnicodeArgument(t *testing.T) {
	const src = "final re = RegExp(r'\\q', unicode: true, unicode: false);"
	checkLintOffsets(t, "valid_regexps", src, strings.Index(src, "r'"))
}

func TestStrictInferenceRecognizesReflectiveTestGetter(t *testing.T) {
	const rule = "strict_top_level_inference"
	const source = `import 'package:test_reflective_loader/test_reflective_loader.dart';
@reflectiveTest
class A { test_a() {} solo_test_b() {} helper() {} }
@ReflectiveTest()
class B { test_c() {} }
`
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml":          `linter: {rules: [strict_top_level_inference]}`,
		"pubspec.yaml":                   `name: test_reflective_loader`,
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"test_reflective_loader","rootUri":"../","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"lib/test_reflective_loader.dart": `class ReflectiveTest { const ReflectiveTest(); }
const reflectiveTest = ReflectiveTest();`,
		"lib/example.dart": source,
	})
	checkFixtureLintOffsets(t, rule, dir, strings.Index(source, "helper"), strings.Index(source, "test_c"))
}

func TestNullClosuresMatchesSDKConstructors(t *testing.T) {
	const src = `import 'dart:async';
extension type Wrapped(Future<void> rep) {
  Wrapped.sync(void Function()? f) : rep = Future.value();
}
void f() {
  Future(null);
  Future.new(null);
  Timer(Duration.zero, null);
  Timer.new(Duration.zero, null);
  Wrapped.sync(null);
}
`
	checkLintOffsets(t, "null_closures", src, strings.Index(src, "null);"), strings.Index(src, "null);\n  Timer.new"), strings.LastIndex(src, "null);"))
}

func TestNullClosuresUsesDeclaredLibraryName(t *testing.T) {
	const source = "import 'mock.dart' as mock;\nvoid f(mock.Iterable it) => it.map(null);"
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter: {rules: [null_closures]}",
		"mock.dart":             "library dart.core; class Iterable { void map(Object? f) {} }",
		"test.dart":             source,
	})
	checkFixtureLintOffsets(t, "null_closures", dir, strings.Index(source, "null"))
}

func TestCollectionLiteralChecksDeclaredLibraryName(t *testing.T) {
	const src = "library dart.collection;\nclass LinkedHashMap {}\nObject f() => LinkedHashMap();\nLinkedHashMap g() => LinkedHashMap();"
	checkLintOffsets(t, "prefer_collection_literals", src, strings.Index(src, "LinkedHashMap();"))
}

func TestExhaustiveCasesNamesFirstDeprecatedAlias(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter: {rules: [exhaustive_cases]}",
		"test.dart": `class E {
  const E._();
  @deprecated static const first = E._();
  @deprecated static const second = first;
}
void f(E e) { switch (e) {} }
`,
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, "exhaustive_cases"); err != nil {
		t.Fatal(err)
	}
	if strings.Count(got.String(), "\texhaustive_cases\t") != 1 || !strings.Contains(got.String(), "Missing case clauses for some constants in 'first'.") {
		t.Fatal(got.String())
	}
}

func TestDocHTMLUsesDartASCIICaseFolding(t *testing.T) {
	const src = "/// <K> <aſide> <Custom> <ſunknown> <ASIDE> </STRONG>\nvoid f() {}"
	checkLintOffsets(t, "unintended_html_in_doc_comment", src, 8, 16)
}

func TestNullAssertionInsideAwaitedArgument(t *testing.T) {
	const src = "void accept<T>(T? value) {}\nFuture<void> f<T>(T? value) async { accept<T>(await value!); }\nvoid g<T>(T? value) { accept<T>(value!); }"
	checkLintOffsets(t, "null_check_on_nullable_type_parameter", src, strings.LastIndex(src, "!"))
}

func TestCollectionMethodUsesDeclaredQueueLibraryName(t *testing.T) {
	const src = "library dart.collection;\nclass Queue<T> { bool remove(Object? o) => false; }\nclass IntQueue extends Queue<int> {}\nvoid f(IntQueue q) { q.remove(1); q.remove('bad'); }"
	checkLintOffsets(t, "collection_methods_unrelated_type", src, strings.Index(src, "'bad'"))
}

func TestWebImportUsesEnclosingPubspec(t *testing.T) {
	const rule = "avoid_web_libraries_in_flutter"
	for _, flutter := range []bool{true, false} {
		outer, inner := "name: outer\n", "name: inner\n"
		const dependency = "dependencies: {flutter: any}\n"
		var want []int
		if flutter {
			inner += dependency
			want = []int{0, 0}
		} else {
			outer += dependency
		}
		dir := writeDiagsFixture(t, map[string]string{
			"analysis_options.yaml": "linter: {rules: [" + rule + "]}\n",
			"pubspec.yaml":          outer, "a/pubspec.yaml": inner,
			"a/lib.dart": "import 'dart:html';\n",
			"z/lib.dart": "import 'dart:html';\n",
		})
		checkFixtureLintOffsets(t, rule, dir, want...)
	}
}
