package main

import (
	"bytes"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/libgraph"
)

func TestIndependentLibrariesUseMultipleWorkers(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	libs := []*libgraph.File{new(libgraph.File), new(libgraph.File), new(libgraph.File), new(libgraph.File)}
	var started atomic.Int32
	allStarted := make(chan struct{})
	analyzeIndependentLibraries(libs, func(i int) {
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
	want := [][]int{{1, 3}, {3}, nil, nil}
	if got := analysisEdges([]*libgraph.File{a, b, c, z}); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v; c must remain independent", got, want)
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
