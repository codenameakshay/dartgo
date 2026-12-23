package link

import (
	"runtime"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// ParseFunc supplies the syntax tree of one file of a library cycle. Link mode
// returns a tree whose function bodies are skipped; the full parse returns all of it.
type ParseFunc func(f *libgraph.File) *ast.CompilationUnit

// ElementFactory is what the Linker needs of the element factory. One factory is shared
// by all cycles of a context: its reference tree and library map take concurrent
// access from cycles that link at once.
type ElementFactory interface {
	LinkedElementFactory
	AnalysisContext() AnalysisContext
	AnalysisSession() AnalysisSessionImpl
	RootReference() RootReference
	LibraryOfUri2(uri string) LibraryElementImpl
	DartCoreElement() LibraryElementImpl
	DartAsyncElement() LibraryElementImpl
	CreateTypeProviders(dartCore, dartAsync LibraryElementImpl)
	SetLibraryTypeSystem(library LibraryElementImpl)
}

// Result is a linked project: the library element of every library file, by URI.
type Result struct {
	Libraries map[string]LibraryElementImpl
	Factory   ElementFactory
}

// Freeze ends linking: from here on the libraries are read by several goroutines, and
// results derived from their elements can be kept. The libraries in except, whose analysis
// is to change them, stay as they are.
func (r *Result) Freeze(except ...*libgraph.File) {
	skip := make(map[string]bool, len(except))
	for _, f := range except {
		skip[f.URIString()] = true
	}
	libs := make(chan LibraryElementImpl, len(r.Libraries))
	for uri, lib := range r.Libraries {
		if !skip[uri] {
			libs <- lib
		}
	}
	close(libs)
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(r.Libraries)) {
		wg.Go(func() {
			for lib := range libs {
				Freeze(lib)
			}
		})
	}
	wg.Wait()
}

// LinkProject links every cycle of the graph, a cycle as soon as the cycles it depends on
// have linked, and returns the elements. Implemented in schedule.go.
//
//	func LinkProject(g *libgraph.Graph, parse ParseFunc) (*Result, error)
