package cli

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/lint"
)

func checkU9bLintSpans(t *testing.T, rule, source string, want ...string) {
	t.Helper()
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter: {rules: [" + rule + "]}\n",
		"lib/main.dart":         source,
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, rule); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out.String(), "\t"+rule+"\t"); got != len(want) {
		t.Fatalf("%s: got %d diagnostics, want %d:\n%s", rule, got, len(want), &out)
	}
	for _, span := range want {
		start := strings.Index(source, span)
		if start < 0 || strings.Count(source, span) != 1 {
			t.Fatalf("want a unique source span %q", span)
		}
		offset := len(utf16.Encode([]rune(source[:start])))
		length := len(utf16.Encode([]rune(span)))
		row := fmt.Sprintf("$ROOT/lib/main.dart\t%d\t%d\t%s\t", offset, length, rule)
		if !strings.Contains(out.String(), row) {
			t.Fatalf("%s: missing diagnostic over %q:\n%s", rule, span, &out)
		}
	}
}

func TestLintResourceChecksUseNamedLibrariesAndErasedTypes(t *testing.T) {
	t.Run("cancel_subscriptions", func(t *testing.T) {
		checkU9bLintSpans(t, "cancel_subscriptions", `import 'dart:async';
extension type Subscription(StreamSubscription<int> inner) {}
T create<T>() => throw UnimplementedError();
void f<T extends StreamSubscription<int>>() {
  T generic = create<T>();
  var wrapped = Subscription(create());
  T closed = create<T>();
  closed.cancel();
}
`, "generic = create<T>()", "wrapped = Subscription(create())")
	})
	t.Run("close_sinks", func(t *testing.T) {
		checkU9bLintSpans(t, "close_sinks", `import 'dart:io';
extension type WrappedSink(Sink<int> inner) {}
T create<T>() => throw UnimplementedError();
void f<T extends Socket>() {
  T generic = create<T>();
  var wrapped = WrappedSink(create());
  T closed = create<T>();
  closed.destroy();
}
`, "generic = create<T>()", "wrapped = WrappedSink(create())")
	})
}

func TestLintPreferForeachDoesNotRewriteNamedArguments(t *testing.T) {
	checkU9bLintSpans(t, "prefer_foreach", `void use({required int value}) {}
void f(List<int> items) {
  for (final i in items) use(value: i);
  for (final j in items) print(j);
}
`, "for (final j in items) print(j);")
}

func TestLintFlutterTodoUsesDartRegexpWhitespace(t *testing.T) {
	bad := "//\u00a0TODO without owner"
	good := "//\u00a0TODO(user): explain"
	checkU9bLintSpans(t, "flutter_style_todos", bad+"\n"+good+"\nvoid main() {}\n", bad)
}

func TestLintPreferIntLiteralsSkipsValuesOutsideDartIntRange(t *testing.T) {
	checkU9bLintSpans(t, "prefer_int_literals", `const double huge = 1e100;
const double ordinary = 42.0;
const double boundary = 9223372036854775808.0;
`, "42.0", "9223372036854775808.0")
}

func TestLintAvoidSlowAsyncIoUsesDeclaredLibraryName(t *testing.T) {
	checkU9bLintSpans(t, "avoid_slow_async_io", `library dart.io;
class File {
  Future<void> lastModified() async {}
}
class Other {
  Future<void> lastModified() async {}
}
void f(File file, Other other) {
  file.lastModified();
  other.lastModified();
}
`, "file.lastModified()")
}

func TestLintAvoidImplementingValueTypesUsesDeclaringLibraryName(t *testing.T) {
	const source = `abstract class Value<T> {
  @override
  bool operator ==(Object other) => false;
}
abstract class Derived implements Value<int> {}
`
	t.Run("dart.core", func(t *testing.T) {
		checkU9bLintSpans(t, "avoid_implementing_value_types", "library dart.core;\n"+source)
	})
	t.Run("ordinary library", func(t *testing.T) {
		checkU9bLintSpans(t, "avoid_implementing_value_types", source, "Value<int>")
	})
}

func TestLintAvoidDoubleAndIntChecksRequiresExactNonNullableTypes(t *testing.T) {
	checkU9bLintSpans(t, "avoid_double_and_int_checks", `void f(Object? first, Object? second, Object? third) {
  if (first is double?) {} else if (first is int) {}
  if (second is double) {} else if (second is int?) {}
  if (third is double) {} else if (third is int) {}
}
`, "third is int")
}

func TestLintUnusedFuturesRecognizeMapByDeclaringLibraryName(t *testing.T) {
	for _, tc := range []struct{ rule, body string }{
		{"unawaited_futures", "async"},
		{"discarded_futures", ""},
	} {
		t.Run(tc.rule, func(t *testing.T) {
			checkU9bLintSpans(t, tc.rule, `library dart.core;
class Map {
  Future<void> putIfAbsent() => Future.value();
}
void f(Map map) `+tc.body+` {
  map.putIfAbsent();
  Future<void>.value();
}
`, "Future<void>.value")
		})
	}
}

func TestLintUnawaitedFuturesDistinguishesStatementsAndInterpolation(t *testing.T) {
	t.Run("Future from named library", func(t *testing.T) {
		checkU9bLintSpans(t, "unawaited_futures", `library dart.async;
class Future<T> {}
void f() async {
  Future<int>();
  print('${Future<String>()}');
}
`)
	})
	t.Run("await nested Future", func(t *testing.T) {
		checkU9bLintSpans(t, "unawaited_futures", `Future<Future<void>> nested(int id) => throw UnimplementedError();
Future<void> f() async {
  await nested(0);
  print('${await nested(1)}');
}
`, "await nested(1)")
	})
}

func TestLintNoopOperationsRecognizesPrintByDeclaringLibraryName(t *testing.T) {
	const source = `void print(Object? value) {}
void f(Object value) { print(value.toString()); }
`
	checkU9bLintSpans(t, "noop_primitive_operations", "library dart.core;\n"+source, "toString")
	checkU9bLintSpans(t, "noop_primitive_operations", source)
}

func TestLintTruncatingDivisionUsesOperatorsDeclaringLibraryName(t *testing.T) {
	checkU9bLintSpans(t, "use_truncating_division", `library dart.core;
class int {
  double operator /(int other) => 0.0;
}
void f(int left, int right) { (left / right).toInt(); }
`, "(left / right).toInt()")
}

func TestLintInvalidCasePatternsUsesDeclaredCoreLibraryName(t *testing.T) {
	const source = `bool identical(Object a, Object b) => false;
class Test {
  const Test();
  int get length => 0;
}
void f(Object value) {
  switch (value) {
    case identical(1, 2):
    case const Test().length:
      break;
  }
}
`
	checkU9bLintSpans(t, "invalid_case_patterns", "// @dart = 2.19\nlibrary dart.core;\n"+source,
		"identical(1, 2)", "const Test().length")
	checkU9bLintSpans(t, "invalid_case_patterns", "// @dart = 2.19\n"+source)
}

func TestLintNoDynamicCastsExemptsOnlyTheSdkObjectQuestionType(t *testing.T) {
	checkU9bLintSpans(t, "no_dynamic_casts", `library dart.core;
import 'dart:core' as core;
class Object {}
void f(local, sdk) {
  Object? typed = (local);
  core.Object? safe = sdk;
}
`, "(local)")
}

func TestLintNoAdjacentStringsChecksIfElementValueNotScrutinee(t *testing.T) {
	checkU9bLintSpans(t, "no_adjacent_strings_in_list", `final values = [
  if ('a' 'b' case String()) 'value',
  if (true) 'c' 'd',
];
`, "'c' 'd'")
}

func TestLintNonobviousTypesRequiresACollectionTypeCandidate(t *testing.T) {
	const source = `class Values extends Iterable<int> {
  Iterator<int> get iterator => throw UnimplementedError();
}
void f(int? value, Map<String, int> entries, Values values, bool condition, Object object) {
  final onlyNullAware = [?value];
  final onlyMapSpread = {...entries};
  final listSpread = [...values];
  final listIf = [if (condition) object else 1];
}
`
	checkU9bLintSpans(t, "specify_nonobvious_local_variable_types", source,
		"final onlyNullAware = [?value]", "final onlyMapSpread = {...entries}")
	checkU9bLintSpans(t, "specify_nonobvious_property_types", `final int? value = 1;
final onlyNullAware = [?(value as int?)];
`, "final onlyNullAware = [?(value as int?)]")
}

func TestLintAvoidCatchesWithoutOnClausesDistinguishesCompleterImplementers(t *testing.T) {
	for _, tc := range []struct {
		name, typ string
		spans     []string
	}{
		{"interface implementation", "Custom", []string{"catch"}},
		{"SDK completer", "Completer<void>", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkU9bLintSpans(t, "avoid_catches_without_on_clauses", `import 'dart:async';
abstract class Custom implements Completer<void> {}
void f(`+tc.typ+` completer) {
  try {
    throw StateError('test');
  } catch (error) {
    completer.completeError(error);
  }
}
`, tc.spans...)
		})
	}
}

func TestLintDiagnosticDescribeAllPropertiesRequiresUnnamedDiagnosticable(t *testing.T) {
	const source = `abstract class Diagnosticable {}
class Widget extends Diagnosticable {
  int get count => 1;
}
`
	t.Run("unnamed", func(t *testing.T) {
		checkU9bLintSpans(t, "diagnostic_describe_all_properties", source, "count")
	})
	t.Run("named", func(t *testing.T) {
		checkU9bLintSpans(t, "diagnostic_describe_all_properties", "library unrelated;\n"+source)
	})
}

func TestLintUnnecessaryAsyncDoesNotTreatFutureBoundAsAFutureReturn(t *testing.T) {
	t.Run("bounded parameter", func(t *testing.T) {
		checkU9bLintSpans(t, "unnecessary_async", `Future<void> f<T extends Future<void>>(T value) async => value;`)
	})
	t.Run("interface type", func(t *testing.T) {
		checkU9bLintSpans(t, "unnecessary_async", `Future<void> f(Future<void> value) async => value;`, "async")
	})
}

func TestLintCommentReferencesUsesDartRegexpWhitespace(t *testing.T) {
	t.Run("BOM is whitespace", func(t *testing.T) {
		checkU9bLintSpans(t, "comment_references", "///\ufeff[ref]: https://example.com\nvoid f() {}\n")
	})
	t.Run("NEL is not whitespace", func(t *testing.T) {
		checkU9bLintSpans(t, "comment_references", "///\u0085[ref]: https://example.com\nvoid f() {}\n", "ref")
	})
}

func TestLintEolAtEndOfFileTrimsBOMForDiagnosticOffset(t *testing.T) {
	const rule = "eol_at_end_of_file"
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter: {rules: [" + rule + "]}\n",
		"lib/main.dart":         "void f() {}\ufeff",
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, rule); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "$ROOT/lib/main.dart\t11\t1\teol_at_end_of_file_missing\t") {
		t.Fatalf("want missing EOL at the BOM, not after it:\n%s", &out)
	}
}

func TestLintUnnecessaryUnawaitedUsesDeclaredLibraryName(t *testing.T) {
	const source = `import 'meta.dart';
void unawaited(Future<void> future) {}
@awaitNotRequired
Future<void> work() => Future.value();
void f() { unawaited(work()); }
`
	for _, name := range []string{"dart.async", "unrelated"} {
		t.Run(name, func(t *testing.T) {
			sdk := dartSDK("")
			if sdk == "" {
				t.Skip("no Dart SDK")
			}
			root := writeDiagsFixture(t, map[string]string{
				"analysis_options.yaml": "linter: {rules: [unnecessary_unawaited]}\n",
				"lib/main.dart":         "library " + name + ";\n" + source,
				"lib/meta.dart":         "library meta;\nconst awaitNotRequired = 0;\n",
			})
			var out bytes.Buffer
			if err := runDiags(&out, "dump", root, sdk, nil, "unnecessary_unawaited"); err != nil {
				t.Fatal(err)
			}
			got := strings.Contains(out.String(), "\tunnecessary_unawaited\t")
			if want := name == "dart.async"; got != want {
				t.Fatalf("found lint = %v, want %v:\n%s", got, want, &out)
			}
		})
	}
}

func TestLintThrownTypesUseDeclaredLibraryName(t *testing.T) {
	const classes = `library dart.core;
class Error {}
class Exception {}
class MyError extends Error {}
class Other {}
`
	t.Run("only_throw_errors", func(t *testing.T) {
		checkU9bLintSpans(t, "only_throw_errors", classes+`void f(int which) {
  switch (which) {
    case 0: throw Error();
    case 1: throw MyError();
    case 2: throw Exception();
    default: throw Other();
  }
}
`, "Other()")
	})
	t.Run("avoid_catching_errors", func(t *testing.T) {
		const rule = "avoid_catching_errors"
		sdk := dartSDK("")
		if sdk == "" {
			t.Skip("no Dart SDK")
		}
		root := writeDiagsFixture(t, map[string]string{
			"analysis_options.yaml": "linter: {rules: [" + rule + "]}\n",
			"lib/main.dart": classes + `void f() {
  try {} on Error {}
  try {} on MyError {}
  try {} on Other {}
}
`,
		})
		var out bytes.Buffer
		if err := runDiags(&out, "dump", root, sdk, nil, rule); err != nil {
			t.Fatal(err)
		}
		got := out.String()
		if strings.Count(got, "\tavoid_catching_errors_class\t") != 1 ||
			strings.Count(got, "\tavoid_catching_errors_subclass\t") != 1 {
			t.Fatalf("want a lint for Error and MyError, but not Other:\n%s", got)
		}
	})
}

func TestLintAvoidSettersWithoutGettersDoesNotVisitMixins(t *testing.T) {
	const rule = "avoid_setters_without_getters"
	checkU9bLintSpans(t, rule, `mixin M {
  set mixinOnly(int value) {}
}
class C {
  set classOnly(int value) {}
}
`, "classOnly")
}

func TestLintNoDynamicCastsChecksFactoryReturnType(t *testing.T) {
	checkU9bLintSpans(t, "no_dynamic_casts", `class C {
  factory C.fromDynamic(dynamic untyped) { return (untyped); }
  factory C.fromTyped(C typed) { return typed; }
}
`, "(untyped)")
}

func TestAnalyzeAllU9bOptionsSupported(t *testing.T) {
	names := lintUnitRuleNames(t, "lint_u9b")
	if len(names) != 131 {
		t.Fatalf("got %d rules, want the 131-rule U9b batch", len(names))
	}
	for _, name := range names {
		if name == "remove_deprecations_in_breaking_version" {
			name = "remove_deprecations_in_breaking_versions"
		}
		if !lint.Ported(name) {
			t.Errorf("%s would still trigger handoff", name)
		}
	}
}

func TestLintUnreachableFromMainAcrossParts(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [unreachable_from_main]\n",
		"main.dart":             "part 'helpers.dart';\nvoid main() { _start(); }\n",
		"helpers.dart":          "part of 'main.dart';\nvoid _start() => used();\nvoid used() {}\nvoid unused() {}\n",
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, "unreachable_from_main"); err != nil {
		t.Fatal(err)
	}
	if text := out.String(); strings.Count(text, "\tunreachable_from_main\t") != 1 ||
		!strings.Contains(text, "Unreachable member 'unused'") {
		t.Fatalf("want only the unused public declaration:\n%s", text)
	}
}

func TestLintUnreachableFromMainRecognizesExternalTypesAndEntryPointConstants(t *testing.T) {
	checkU9bLintSpans(t, "unreachable_from_main", `void main() {
  Api().externalField;
  Api().externalMethod;
}
class FieldType {}
class ReturnType {}
class Api {
  external FieldType? externalField;
  external ReturnType Function() externalMethod();
}
const entryPoint = pragma('vm:entry-point');
@entryPoint
void callback() => callbackDependency();
void callbackDependency() {}
@pragma('other')
void unused() {}
`, "unused")
}

func TestLintUnreachableFromMainAppliesPreviewExemptionsByDeclaration(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const rule = "unreachable_from_main"
	root := writeDiagsFixture(t, map[string]string{
		".dart_tool/package_config.json":                       `{"configVersion":2,"packages":[{"name":"flutter","rootUri":"../flutter","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"analysis_options.yaml":                                "linter: {rules: [" + rule + "]}\n",
		"flutter/lib/src/widget_previews/widget_previews.dart": "class Preview { const Preview(); }\n",
		"lib/main.dart": `import 'package:flutter/src/widget_previews/widget_previews.dart';
void main() { Api(); }
const preview = Preview();
@preview
void topLevelPreview() => helper();
void helper() {}
class Api {
  @Preview()
  void instancePreview() {}
  @Preview()
  static void staticPreview() {}
  @preview
  static void staticAlias() {}
}
`,
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, rule); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); strings.Count(got, "\t"+rule+"\t") != 2 ||
		!strings.Contains(got, "Unreachable member 'instancePreview'") ||
		!strings.Contains(got, "Unreachable member 'staticAlias'") {
		t.Fatalf("want only the instance method and static constant-alias lints:\n%s", got)
	}
}

func TestLintUnreachableFromMainDistinguishesMembers(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	for _, test := range []struct{ name, source, want string }{
		{
			name: "explicit super initializer",
			source: `class Base {
  Base();
  Base.named();
}
class Child extends Base {
  Child() : super.named();
}
void main() { Child(); }
`,
			want: "\t15\t4\tunreachable_from_main\tINFO\t\"Unreachable member 'Base.new'",
		},
		{
			name: "read does not reach the setter",
			source: `int get value => 0;
set value(int v) {}
void main() { print(value); }
`,
			want: "\t24\t5\tunreachable_from_main\tINFO\t\"Unreachable member 'value'",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := writeDiagsFixture(t, map[string]string{
				"analysis_options.yaml": "linter:\n  rules: [unreachable_from_main]\n",
				"main.dart":             test.source,
			})
			var out bytes.Buffer
			if err := runDiags(&out, "dump", root, sdk, nil, "unreachable_from_main"); err != nil {
				t.Fatal(err)
			}
			if result := out.String(); strings.Count(result, "\tunreachable_from_main\t") != 1 || !strings.Contains(result, test.want) {
				t.Fatalf("want only %s:\n%s", test.want, result)
			}
		})
	}
}

func TestLintPartOfNameOnlyBeforeEnhancedParts(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const rule = "use_string_in_part_of_directives"
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "analyzer:\n  enable-experiment: [enhanced-parts]\nlinter:\n  rules: [" + rule + "]\n",
		"legacy.dart":           "// @dart = 3.4\nlibrary legacy;\npart 'named.dart';\npart 'uri.dart';\n",
		"named.dart":            "// @dart = 3.4\npart of legacy;\n",
		"uri.dart":              "// @dart = 3.4\npart of 'legacy.dart';\n",
		"current.dart":          "library current;\npart 'current_part.dart';\n",
		"current_part.dart":     "part of current;\n",
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, rule); err != nil {
		t.Fatal(err)
	}
	if result := out.String(); strings.Count(result, "\t"+rule+"\t") != 1 ||
		!strings.Contains(result, "$ROOT/named.dart\t15\t15\t"+rule+"\t") {
		t.Fatalf("want only the named part-of directive before enhanced parts:\n%s", result)
	}
}

// The 3.14 suite replaces the orphan-part case with attached part coverage.
func TestLintImplementationImportInPart(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := filepath.Join("..", "..", "testdata", "fixtures", "linter-rules", "implementation_imports__test_samePackage_src_inPart")
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, "implementation_imports"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "// file: lib/test.dart") || strings.Contains(out.String(), "\timplementation_imports\t") {
		t.Fatalf("unexpected same-package implementation import output:\n%s", &out)
	}
}

func TestLintConditionalUriDoesNotExistRejectsDirectories(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const rule = "conditional_uri_does_not_exist"
	const source = "import 'ok.dart' if (dart.library.io) 'directory.dart' if (dart.library.html) 'present.dart';\n"
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml":          "linter: {rules: [" + rule + "]}\n",
		"lib/main.dart":                  source,
		"lib/ok.dart":                    "",
		"lib/present.dart":               "",
		"lib/directory.dart/nested.dart": "",
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, rule); err != nil {
		t.Fatal(err)
	}
	row := fmt.Sprintf("$ROOT/lib/main.dart\t%d\t%d\t%s\t", strings.Index(source, "'directory.dart'"), len("'directory.dart'"), rule)
	if result := out.String(); strings.Count(result, "\t"+rule+"\t") != 1 || !strings.Contains(result, row) {
		t.Fatalf("want only the directory diagnostic:\n%s", result)
	}
}

func TestLintDependencyNamesUseYamlScalarText(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeDiagsFixture(t, map[string]string{
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"test","rootUri":"../","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"pubspec.yaml":                   "name: test\ndependencies:\n  123: any\n",
		"analysis_options.yaml":          "linter:\n  rules: [depend_on_referenced_packages]\n",
		"lib/main.dart":                  "import 'package:123/a.dart';\nimport 'package:456/a.dart';\n",
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, "depend_on_referenced_packages"); err != nil {
		t.Fatal(err)
	}
	if text := out.String(); strings.Count(text, "\tdepend_on_referenced_packages\t") != 1 ||
		!strings.Contains(text, "'456'") {
		t.Fatalf("expected only the undeclared dependency:\n%s", text)
	}
}

func TestLintUnnecessaryIgnoreCountsOnlyUnusedNames(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [unnecessary_ignore]\n",
		"lib/main.dart":         "void f() {\n  // ignore: unused_local_variable, dead_code\n  var unused = 0;\n}\n",
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, "unnecessary_ignore"); err != nil {
		t.Fatal(err)
	}
	if text := out.String(); !strings.Contains(text, "\tunnecessary_ignore\tINFO\t\"The diagnostic 'dead_code'") ||
		strings.Contains(text, "unused_local_variable") {
		t.Fatalf("want the single-name diagnostic for the unused ignore:\n%s", text)
	}
}

func TestLintUnnecessaryIgnoreReportsRemovedLintUse(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter: {rules: [unnecessary_ignore]}\n",
		"lib/main.dart":         "// ignore_for_file: avoid_returning_null\nvoid main() {}\n",
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, ""); err != nil {
		t.Fatal(err)
	}
	result := out.String()
	if !strings.Contains(result, "$ROOT/lib/main.dart\t20\t20\tremoved_lint_use\tWARNING\t\"'avoid_returning_null' was removed in Dart '3.3.0'\"") ||
		strings.Contains(result, "\tunnecessary_ignore") {
		t.Fatalf("want a removed lint warning rather than an unnecessary ignore:\n%s", result)
	}
}

func TestLintUseTestThrowsMatchersUsesTestAPIFunction(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeDiagsFixture(t, map[string]string{
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"test_api","rootUri":"../test_api","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"analysis_options.yaml":          "linter:\n  rules: [use_test_throws_matchers]\n",
		"test_api/lib/src/frontend/expect.dart": `Never fail(String message) => throw StateError(message);
class Helper {
  Never fail(String message) => throw StateError(message);
}
`,
		"lib/main.dart": `import 'package:test_api/src/frontend/expect.dart';
void f() {
  try {
    fail('test');
  } catch (e) {}
  try {
    Helper().fail('test');
  } catch (e) {}
}
`,
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, "use_test_throws_matchers"); err != nil {
		t.Fatal(err)
	}
	if text := out.String(); strings.Count(text, "\tuse_test_throws_matchers\t") != 1 ||
		!strings.Contains(text, "$ROOT/lib/main.dart\t75\t13\tuse_test_throws_matchers\t") {
		t.Fatalf("want only the real test API fail call:\n%s", text)
	}
}

func TestLintCloseSinksAllowsEitherSocketCleanupMethod(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const source = `import 'dart:io';
Socket open() => throw StateError('test');
void f() {
  final closed = open();
  closed.close();
  final destroyed = open();
  destroyed.destroy();
  final leak = open();
}
`
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [close_sinks]\n",
		"main.dart":             source,
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, "close_sinks"); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("$ROOT/main.dart\t%d\t13\tclose_sinks\t", strings.Index(source, "leak ="))
	if text := out.String(); strings.Count(text, "\tclose_sinks\t") != 1 || !strings.Contains(text, want) {
		t.Fatalf("want only the socket that has no cleanup call:\n%s", text)
	}
}

func TestLintEnumConstRequiresPrimaryConstructors(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const rule = "unnecessary_const_in_enum_constructor"
	const source = "enum E { a; const E(); }\n"
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [" + rule + "]\n",
		"legacy.dart":           "// @dart = 3.12\n" + source,
		"current.dart":          "// @dart = 3.13\n" + source,
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, rule); err != nil {
		t.Fatal(err)
	}
	if result := out.String(); strings.Count(result, "\t"+rule+"\t") != 1 ||
		!strings.Contains(result, "$ROOT/current.dart\t28\t5\t"+rule+"\t") {
		t.Fatalf("want only the enum const in Dart 3.13:\n%s", result)
	}
}

func TestLintVersionGates(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	for _, tc := range []struct {
		rule, version, otherVersion, source, span string
	}{
		{"avoid_final_parameters", "3.12", "3.13", "void f(final int p) {}\n", "23\t5"},
		{"var_with_no_type_annotation", "3.12", "3.13", "void f(var p) {}\n", "23\t3"},
		{"unnecessary_breaks", "3.0", "2.19", "void f(int i) { switch (i) { default: f(i); break; } }\n", "59\t6"},
	} {
		t.Run(tc.rule, func(t *testing.T) {
			root := writeDiagsFixture(t, map[string]string{
				"analysis_options.yaml": "linter:\n  rules: [" + tc.rule + "]\n",
				"enabled.dart":          "// @dart = " + tc.version + "\n" + tc.source,
				"disabled.dart":         "// @dart = " + tc.otherVersion + "\n" + tc.source,
			})
			var out bytes.Buffer
			if err := runDiags(&out, "dump", root, sdk, nil, tc.rule); err != nil {
				t.Fatal(err)
			}
			if result := out.String(); strings.Count(result, "\t"+tc.rule+"\t") != 1 ||
				!strings.Contains(result, "$ROOT/enabled.dart\t"+tc.span+"\t"+tc.rule+"\t") {
				t.Fatalf("want only the lint in Dart %s:\n%s", tc.version, result)
			}
		})
	}
}

// A reference to a member's own parameter does not reach the member.
func TestLintUnreachableFromMainMemberUsesItsParameter(t *testing.T) {
	checkU9bLintSpans(t, "unreachable_from_main", `void main() { Api.used(1); }
class Api {
  static int used(int x) => x;
  static int unused(int x) => x + 1;
}
`, "unused")
}
