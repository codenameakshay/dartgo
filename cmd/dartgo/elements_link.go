package main

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/oracleprint"
)

func init() {
	linkGraph = func(shared *link.Shared, g *libgraph.Graph, parse func(*libgraph.File) *ast.CompilationUnit, want map[string]bool) (map[string]string, error) {
		t0 := time.Now()
		res, err := linkContext(shared, g, link.ParseFunc(parse))
		if err != nil {
			return nil, err
		}
		t1 := time.Now()
		texts := make(map[string]string, len(res.Libraries))
		for uri, lib := range res.Libraries {
			if want != nil && !want[uri] {
				continue
			}
			texts[uri] = oracleprint.LibraryText(lib, oracleprint.OracleConfig())
		}
		if os.Getenv("DARTGO_ELEMENTS_STATS") != "" {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			fmt.Fprintf(os.Stderr, "elements: %d libraries in %d cycles; link %v, print %v; heap in use %d MB, total allocated %d MB\n",
				len(res.Libraries), len(g.Cycles), t1.Sub(t0).Round(time.Millisecond), time.Since(t1).Round(time.Millisecond), m.HeapInuse>>20, m.TotalAlloc>>20)
		}
		return texts, nil
	}
}
