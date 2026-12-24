package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The resident worker runs one full analysis after another in one process, so
// nothing a finished analysis built may stay reachable from process globals or
// from the elements the shared link store keeps. These tests run the same
// package through collectAnalyzeLocal four times and measure the live heap
// after each run.
//
// The package has one annotation that calls a const constructor, which used to
// be kept in a process-global map with its whole library graph, and many
// classes that extend an SDK class, whose cached interface kept the request's
// inheritance manager (and through it every class it saw) on the shared SDK
// element. It also has a class with missing overrides, which a process-global map
// for an editor's fixes used to keep.

const memoryTestRuns = 4

// writeMemoryTestPackage writes a package with one @Deprecated('x') and 2000
// classes that extend ListBase<int>.
func writeMemoryTestPackage(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, text string) {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pubspec.yaml", "name: leak\nenvironment:\n  sdk: ^3.0.0\n")
	write(".dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"leak","rootUri":"..","packageUri":"lib/","languageVersion":"3.0"}]}`)
	var b strings.Builder
	b.WriteString("import 'dart:collection';\n\n@Deprecated('x')\nclass Old {}\n\n")
	for i := range 2000 {
		fmt.Fprintf(&b, "abstract class C%d extends ListBase<int> {}\n", i)
	}
	b.WriteString("\nclass Missing implements List<int> {}\n")
	write("lib/leak.dart", b.String())
	return root
}

// liveHeap returns the live heap in bytes after two full collections.
func liveHeap() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

// analyzeForMemory runs the package through collectAnalyzeLocal with no cache
// store, the way the worker does, and returns the live heap above base after
// each run. next returns the worker state for each run.
func analyzeForMemory(t *testing.T, next func() *workerState) []int64 {
	t.Helper()
	if testing.Short() {
		t.Skip("runs four full analyses")
	}
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeMemoryTestPackage(t)
	base := liveHeap()
	grown := make([]int64, memoryTestRuns)
	for i := range grown {
		shared := next()
		if _, err := collectAnalyzeLocal([]string{root}, sdk, false, nil, shared); err != nil {
			t.Fatalf("run %d: %v", i+1, err)
		}
		// The store is dead here unless next keeps it.
		grown[i] = int64(liveHeap()) - int64(base)
	}
	t.Logf("live heap above the start after each run (MiB): %v", mib(grown))
	return grown
}

func mib(bs []int64) []int64 {
	out := make([]int64, len(bs))
	for i, b := range bs {
		out[i] = b >> 20
	}
	return out
}

// TestAnalyzeRepeatedFreesEachRun drops the link store after each run, as a
// worker reset does. Nothing from a finished run may stay live: before the fix
// the live heap grew by about 129 MiB per run (over 500 MiB after four runs).
func TestAnalyzeRepeatedFreesEachRun(t *testing.T) {
	grown := analyzeForMemory(t, newWorkerState)
	const limit = 16 << 20
	for i, g := range grown {
		if g > limit {
			t.Errorf("run %d left %d MiB live, want under %d MiB (all runs: %v MiB)", i+1, g>>20, limit>>20, mib(grown))
		}
	}
}

// TestAnalyzeRepeatedSharedStoreStaysSmall keeps one link store across runs,
// as the worker does between resets. The store keeps the SDK's linked
// elements, but not what each request computed on them: before the fix the
// SDK's ListBase kept a request's inheritance manager and every class it saw
// (about 129 MiB here, flat from run to run, so only a limit catches it).
func TestAnalyzeRepeatedSharedStoreStaysSmall(t *testing.T) {
	shared := newWorkerState()
	grown := analyzeForMemory(t, func() *workerState { return shared })
	const limit = 100 << 20
	for i, g := range grown {
		if g > limit {
			t.Errorf("run %d left %d MiB live with the store kept, want under %d MiB (all runs: %v MiB)", i+1, g>>20, limit>>20, mib(grown))
		}
	}
	if shared.links.Reused() == 0 {
		t.Error("later runs reused no linked cycle from the shared store")
	}
}
