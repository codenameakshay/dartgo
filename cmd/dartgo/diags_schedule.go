package main

import (
	"cmp"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/codenameakshay/dartgo/internal/libgraph"
)

// reorderAnalysis changes the order in which one core analyzes the libraries; only tests set it.
var reorderAnalysis func(order []int)

// analyzeLibraries calls run for each library, on all cores. Libraries that import each
// other run at the same time: analysis does not write to what the linker made, except for
// constant values (internal/resolve/shared_writes.go). Libraries of which that is not true
// are marked, and orderSensitive finds them.
// The largest libraries start first, so that one of them does not run on alone at the end.
func analyzeLibraries(libs []*libgraph.File, run func(int)) {
	workers := min(runtime.GOMAXPROCS(0), len(libs))
	order := make([]int, len(libs))
	for i := range order {
		order[i] = i
	}
	if workers <= 1 {
		if reorderAnalysis != nil {
			reorderAnalysis(order)
		}
		for _, i := range order {
			run(i)
		}
		return
	}
	size := make([]int, len(libs))
	for i, lib := range libs {
		for _, f := range libgraph.FileKinds(lib) {
			size[i] += f.Size
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(size[b], size[a]) })
	panics := make([]any, len(libs))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for {
				n := int(next.Add(1) - 1)
				if n >= len(order) {
					return
				}
				func() {
					defer func() { panics[order[n]] = recover() }()
					run(order[n])
				}()
			}
		})
	}
	wg.Wait()
	for _, p := range panics {
		if p != nil {
			panic(p)
		}
	}
}

// orderSensitive are the libraries, as indices into libs, whose diagnostics depend on the
// order of analysis: those that the analysis marked, and those that reach one of them.
func orderSensitive(libs []*libgraph.File, marked func(*libgraph.File) bool) []int {
	found := make([]bool, len(libs))
	any := false
	for i, lib := range libs {
		found[i] = marked(lib)
		any = any || found[i]
	}
	if !any {
		return nil
	}
	again := slices.Clone(found)
	for i, next := range analysisEdges(libs) {
		for _, j := range next {
			again[i] = again[i] || found[j]
			again[j] = again[j] || found[i]
		}
	}
	var out []int
	for i := range libs {
		if again[i] {
			out = append(out, i)
		}
	}
	return out
}

// analysisEdges preserves the original order between libraries that can observe
// each other's declarations. Body resolution updates those declarations, when they are
// not frozen. Link order is different, and does not include documentation imports.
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

// analyzeInOrder calls run for each library, one after the other for any two of which one
// reaches the other. It dispatches ready jobs to a fixed pool. Only the caller updates the
// queue; each worker writes to its own result slot.
func analyzeInOrder(libs []*libgraph.File, run func(int)) {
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
