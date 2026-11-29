package main

import (
	"runtime"
	"slices"
	"sync"

	"github.com/codenameakshay/dartgo/internal/libgraph"
)

// analysisEdges preserves the original order between libraries that can observe
// each other's declarations. Body resolution updates those declarations. Link
// order is different, and does not include documentation imports.
func analysisEdges(libs []*libgraph.File) [][]int {
	index := make(map[*libgraph.File]int, len(libs))
	for i, lib := range libs {
		index[lib] = i
	}
	edges := make([][]int, len(libs))
	deps := make(map[*libgraph.File][]*libgraph.File)
	dependencies := func(f *libgraph.File) []*libgraph.File {
		if next, ok := deps[f]; ok {
			return next
		}
		var next []*libgraph.File
		add := func(d *libgraph.DirectiveState) {
			if u := d.SelectedURI(); u.Kind == libgraph.WithFile && u.File.IsLibrary() {
				next = append(next, u.File)
			}
		}
		for _, unit := range libgraph.FileKinds(f) {
			for _, d := range unit.Imports {
				add(d)
			}
			for _, d := range unit.Exports {
				add(d)
			}
			for _, d := range unit.DocImports {
				add(d)
			}
		}
		if f.CoreImport != nil {
			add(f.CoreImport)
		}
		deps[f] = next
		return next
	}
	seen := make(map[*libgraph.File]int)
	for i, lib := range libs {
		var visit func(*libgraph.File)
		visit = func(f *libgraph.File) {
			if seen[f] == i+1 {
				return
			}
			seen[f] = i + 1
			if j, ok := index[f]; ok && j != i {
				from, to := min(i, j), max(i, j)
				edges[from] = append(edges[from], to)
			}
			for _, dep := range dependencies(f) {
				visit(dep)
			}
		}
		visit(lib)
	}
	for i, next := range edges {
		slices.Sort(next)
		edges[i] = slices.Compact(next)
	}
	return edges
}

// analyzeIndependentLibraries dispatches ready jobs to a fixed pool. Only the
// caller updates the queue; each worker writes to its own result slot.
func analyzeIndependentLibraries(libs []*libgraph.File, run func(int)) {
	workers := min(runtime.GOMAXPROCS(0), len(libs))
	if workers <= 1 {
		for i := range libs {
			run(i)
		}
		return
	}
	edges := analysisEdges(libs)
	waiting := make([]int, len(libs))
	for _, next := range edges {
		for _, j := range next {
			waiting[j]++
		}
	}
	type completion struct {
		index int
		panic any
	}
	jobs := make(chan int, len(libs))
	done := make(chan completion, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for i := range jobs {
				func() {
					defer func() { done <- completion{i, recover()} }()
					run(i)
				}()
			}
		}()
	}
	for i, n := range waiting {
		if n == 0 {
			jobs <- i
		}
	}
	panics := make([]any, len(libs))
	for range libs {
		c := <-done
		panics[c.index] = c.panic
		for _, j := range edges[c.index] {
			waiting[j]--
			if waiting[j] == 0 {
				jobs <- j
			}
		}
	}
	close(jobs)
	wg.Wait()
	for _, p := range panics {
		if p != nil {
			panic(p)
		}
	}
}
