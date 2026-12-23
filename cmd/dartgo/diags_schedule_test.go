package main

import (
	"bytes"
	"fmt"
	"runtime"
	"strings"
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
