package main

import (
	"cmp"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/codenameakshay/dartgo/internal/libgraph"
)

// analyzeLibraries calls run for each library, on all cores. Libraries that import each
// other run at the same time: analysis does not write to what the linker made, except for
// constant values, which are the same whoever computes them (internal/resolve/shared_writes.go).
// The largest libraries start first, so that one of them does not run on alone at the end.
func analyzeLibraries(libs []*libgraph.File, run func(int)) {
	workers := min(runtime.GOMAXPROCS(0), len(libs))
	if workers <= 1 {
		for i := range libs {
			run(i)
		}
		return
	}
	size := make([]int, len(libs))
	order := make([]int, len(libs))
	for i, lib := range libs {
		order[i] = i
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
