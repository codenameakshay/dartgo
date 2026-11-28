package main

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/resolve"
)

func init() {
	inheritance := model.NewInheritanceManager3()
	resolveLibrary = func(res *link.Result, files []*libgraph.File, units []*ast.CompilationUnit) error {
		lib, ok := res.Libraries[files[0].URI.String()]
		if !ok {
			// ponytail: an orphan part is not linked as a library; it prints unresolved.
			return nil
		}
		// ponytail: analysis_options strict modes are not read yet.
		var docImports []model.LibraryElement
		for _, d := range files[0].DocImports {
			if f := d.SelectedURI().File; f != nil {
				if l, ok := res.Libraries[f.URI.String()]; ok {
					docImports = append(docImports, l)
				}
			}
		}
		return resolve.ResolveLibrary(lib, units, docImports, inheritance, resolve.NewAnalysisOptions(false, false, false))
	}
}
