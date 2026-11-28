//go:build wip

package link

import (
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
	AnalysisContext() AnalysisContextImpl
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

// LinkProject links every cycle of the graph, a cycle as soon as the cycles it depends on
// have linked, and returns the elements. Implemented in schedule.go.
//
//	func LinkProject(g *libgraph.Graph, parse ParseFunc) (*Result, error)
