package main

import (
	"bytes"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/libgraph"
)

func TestLibrariesUseMultipleWorkers(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	libs := []*libgraph.File{new(libgraph.File), new(libgraph.File), new(libgraph.File), new(libgraph.File)}
	var started atomic.Int32
	allStarted := make(chan struct{})
	analyzeLibraries(libs, func(i int) {
		if started.Add(1) == int32(len(libs)) {
			close(allStarted)
		}
		select {
		case <-allStarted:
		case <-time.After(2 * time.Second):
			t.Errorf("library %d did not run alongside the other libraries", i)
		}
	})
}

func TestAnalysisEdgesKeepSerialOrderThroughImports(t *testing.T) {
	a, b, c, z, excluded := new(libgraph.File), new(libgraph.File), new(libgraph.File), new(libgraph.File), new(libgraph.File)
	directives := func(f *libgraph.File) []*libgraph.DirectiveState {
		return []*libgraph.DirectiveState{{Selected: -1, Primary: libgraph.DirURI{Kind: libgraph.WithFile, File: f}}}
	}
	a.DocImports = directives(z)
	z.Imports = directives(excluded)
	excluded.Exports = directives(b)
	b.Imports = directives(a)
	libs := []*libgraph.File{a, b, c, z}
	want := [][]int{{1, 3}, {3}, nil, nil}
	if got := analysisEdges(libs); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v; c must remain independent", got, want)
	}

	marked := func(files ...*libgraph.File) func(*libgraph.File) bool {
		return func(f *libgraph.File) bool { return slices.Contains(files, f) }
	}
	if got := orderSensitive(libs, marked()); got != nil {
		t.Errorf("nothing is marked, got %v", got)
	}
	if got := orderSensitive(libs, marked(b)); !slices.Equal(got, []int{0, 1, 3}) {
		t.Errorf("b is marked: got %v, want b and what reaches it", got)
	}
	if got := orderSensitive(libs, marked(c)); !slices.Equal(got, []int{2}) {
		t.Errorf("c is marked: got %v, want c alone", got)
	}

	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	var mu sync.Mutex
	var order []int
	analyzeInOrder(libs, func(i int) {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, i)
	})
	if dependent := slices.DeleteFunc(slices.Clone(order), func(i int) bool { return i == 2 }); len(order) != 4 || !slices.Equal(dependent, []int{0, 1, 3}) {
		t.Errorf("ran in the order %v, want a, b and z in that order", order)
	}
}

func TestParallelDiagsMatchSerial(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "analyzer:\n  exclude: [dep.dart]\nlinter:\n  rules: [valid_regexps, unrelated_type_equality_checks]\n",
		// These independent libraries both read cold types, metadata and
		// constants from a library with no analysis job of its own.
		"dep.dart": "enum E { first }\nconst value = E.first;\n" +
			"@Deprecated('old') class Base<T> { const Base([this.value]); final T? value; }\n",
		"a.dart": "import 'dep.dart';\nconst a = Base<E>(value);\nbool check(String s) => a == s && RegExp('[').hasMatch(s);\n",
		"b.dart": "import 'dep.dart';\nconst b = Base<E>(value);\nbool check(String s) => b == s && RegExp('[').hasMatch(s);\n",
		"c.dart": "import 'a.dart';\nvoid f() { print(a); print(missing); }\n",
		"z.dart": "import 'b.dart';\nvoid f() { print(b); print(missing); }\n",
	})
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	dump := func() string {
		t.Helper()
		var out bytes.Buffer
		if err := runDiags(&out, "dump", dir, sdk, nil, ""); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	want := dump()
	if strings.Count(want, "\tdeprecated_member_use_with_message\t") != 2 || strings.Count(want, "\tundefined_identifier\t") != 2 {
		t.Fatalf("fixture did not exercise imports and body analysis:\n%s", want)
	}
	for _, code := range []string{"valid_regexps", "unrelated_type_equality_checks_in_expression"} {
		if strings.Count(want, "\t"+code+"\t") != 2 {
			t.Fatalf("expected both independent libraries to report %s:\n%s", code, want)
		}
	}
	runtime.GOMAXPROCS(4)
	if got := dump(); got != want {
		t.Fatalf("parallel diagnostics differ:\n%s\nwant:\n%s", got, want)
	}
}

// Libraries that import each other are analyzed at the same time. Each declares what
// resolution visits a second time after linking: parameter types, bounds, default values and
// redirections. Run with -race, this finds a write to a declaration that others read; with
// -tags dartgo_debug it finds every such write.
func TestParallelDiagsInAnImportCycle(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	files := map[string]string{}
	const n = 12
	for i := range n {
		var b strings.Builder
		for j := range n {
			if j != i {
				fmt.Fprintf(&b, "import 'l%d.dart';\n", j)
			}
		}
		fmt.Fprintf(&b, `typedef F%[1]d<T extends num> = T Function(T value, {int by});
abstract class A%[1]d<T extends Comparable<T>> {
  const factory A%[1]d(T value, {List<int> more}) = B%[1]d<T>;
  const A%[1]d.named({this.size = 1 + %[1]d}) ;
  final int size;
  T pick<S extends T>(S a, void callback(S s, [int count]), {F%[1]d<int>? f, int step = %[1]d * 2});
}
T g%[1]d<T extends num, L extends List<T>>(T value, [L? list]) => value;
class B%[1]d<T extends Comparable<T>> extends A%[1]d<T> {
  const B%[1]d(this.value, {this.more = const [%[1]d]}) : super.named();
  B%[1]d.other(T value) : this(value);
  final T value;
  final List<int> more;
  @override
  T pick<S extends T>(S a, void callback(S s, [int count]), {F%[1]d<int>? f, int step = 0}) => a;
}
`, i)
		for j := range n {
			if j != i {
				fmt.Fprintf(&b, "const a%d_%d = A%d<String>('x', more: [%d]);\nint u%d_%d = B%d<String>('x').pick<String>('y', (s, [count = 0]) {}, step: 'no');\nvar g%d_%d = g%d(1);\n", i, j, j, i, i, j, j, i, j, j)
			}
		}
		files[fmt.Sprintf("l%d.dart", i)] = b.String()
	}
	dir := writeDiagsFixture(t, files)
	dump := func() string {
		t.Helper()
		var out bytes.Buffer
		if err := runDiags(&out, "dump", dir, sdk, nil, ""); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	procs := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(procs)
	want := dump()
	if got := strings.Count(want, "\targument_type_not_assignable\t"); got != n*(n-1) {
		t.Fatalf("the fixture reports %d wrong arguments, want %d:\n%s", got, n*(n-1), want)
	}
	for range 5 {
		runtime.GOMAXPROCS(max(4, procs))
		if got := dump(); got != want {
			t.Fatalf("parallel diagnostics differ:\n%s\nwant:\n%s", got, want)
		}
	}
}

// In code with errors, what a library sees can depend on which libraries were analyzed
// before it. The diagnostics are always those of the serial order: a.dart before b.dart.
func TestParallelDiagsWhenTheOrderMatters(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	for _, tc := range []struct {
		name, a, b string
		want       []string // v0.5.3 reports these
		unwanted   string   // and not this
	}{
		{
			"default value without a type", // verifying it removes the result a.dart reads
			"import 'b.dart';\nconst x = A();\n",
			"class A {\n  final int p;\n  const A({this.p = undefinedThing}) : assert(p > 0);\n}\n",
			[]string{"a.dart\t27\t3\tinvalid_constant", "a.dart\t27\t3\tconst_initialized_with_non_constant_value"},
			"",
		},
		{
			"enum constant", // only b.dart knows where it is declared
			"import 'b.dart';\nconst x = E.bad;\n",
			"enum E {\n  ok(1),\n  bad(-1);\n  final int v;\n  const E(this.v) : assert(v > 0);\n}\n",
			[]string{"b.dart\t-1\t28\tconst_eval_throws_exception"},
			"",
		},
		{
			"field that needs type arguments", // b.dart evaluates it without them
			"import 'b.dart';\nconst x = A<int>();\n",
			"class A<T> {\n  final Type t = T;\n  const A();\n}\n",
			[]string{"b.dart\t30\t1\tconst_type_parameter"},
			"",
		},
		{
			"parameter that inherits an unresolved type", // it is dynamic after b.dart
			"import 'b.dart';\nvoid Function(int) f = Q().f;\n",
			"class P { void f(Undefined x) {} }\nclass Q extends P { void f(x) { x.foo; } int g(int Function(String) y) => y; }\n",
			[]string{"b.dart\t17\t9\tundefined_class", "\tavoid_dynamic_calls\t"},
			"",
		},
		{
			"bound that is the type parameter", // the linker makes it dynamic
			"import 'b.dart';\nvar x = f;\n",
			"class A<T extends T> {}\nvoid f<S extends S>() {}\n",
			[]string{"a subclass of 'T'.", "a subclass of 'S'."},
			"",
		},
		{
			"default value of an augmented parameter", // linking loses it
			"import 'b.dart';\nvar x = f;\n",
			"void f({int n1 = 0});\naugment void f(int p1) {}\n",
			[]string{"augmentation_named_formal_parameter_missing"},
			"missing_default_value_for_parameter",
		},
		{
			"mixin application without constructors", // building them again writes to b.dart
			"import 'b.dart';\nvar x = C();\n",
			"import 'dart:async';\nmixin M {}\nclass C = FutureOr with M;\n",
			[]string{"b.dart\t42\t8\textends_disallowed_class"},
			"",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeDiagsFixture(t, map[string]string{
				"a.dart": tc.a, "b.dart": tc.b,
				"analysis_options.yaml": "analyzer:\n  enable-experiment:\n    - augmentations\n  language:\n    strict-casts: true\nlinter:\n  rules:\n    - avoid_dynamic_calls\n",
			})
			dump := func() string {
				t.Helper()
				var out bytes.Buffer
				if err := runDiags(&out, "dump", dir, sdk, nil, ""); err != nil {
					t.Fatal(err)
				}
				return out.String()
			}
			defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
			serial := dump()
			for _, want := range tc.want {
				if !strings.Contains(serial, want) {
					t.Errorf("no %q in\n%s", want, serial)
				}
			}
			if tc.unwanted != "" && strings.Contains(serial, tc.unwanted) {
				t.Errorf("%q in\n%s", tc.unwanted, serial)
			}
			reorderAnalysis = slices.Reverse[[]int]
			reversed := dump()
			reorderAnalysis = nil
			if reversed != serial {
				t.Errorf("b.dart first gives\n%s\nwant\n%s", reversed, serial)
			}
			runtime.GOMAXPROCS(4)
			for range 3 {
				if got := dump(); got != serial {
					t.Fatalf("in parallel\n%s\nwant\n%s", got, serial)
				}
			}
		})
	}
}
