package main

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/resolve"
)

func init() {
	resolveLibrary = func(res *link.Result, files []*libgraph.File, units []*ast.CompilationUnit) error {
		lib, ok := res.Libraries[files[0].URI.String()]
		if !ok {
			// ponytail: an orphan part is not linked as a library; it prints unresolved.
			return nil
		}
		uris := make([]resolve.UnitURIs, len(files))
		for i, f := range files {
			uris[i].DocImports = loadedDocImports(res, f)
			for _, d := range f.Imports {
				uris[i].Imports = append(uris[i].Imports, configurationURIs(d))
			}
			for _, d := range f.Exports {
				uris[i].Exports = append(uris[i].Exports, configurationURIs(d))
			}
		}
		return resolve.ResolveLibrary(lib, units, uris, nil, lib.Internal().InheritanceManager(), link.AnalysisOptions(files[0].Options))
	}
}

// configurationURIs is LibraryAnalyzer._resolveUriConfigurations' asDirectiveUri
// of each configuration of a directive.
func configurationURIs(d *libgraph.DirectiveState) []model.DirectiveUri {
	out := make([]model.DirectiveUri, len(d.Configs))
	for i, u := range d.Configs {
		switch u.Kind {
		case libgraph.WithFile:
			out[i] = model.NewDirectiveUriWithSourceImpl(u.Relative.String(), *u.Rel, configSource{u.File.URIString(), u.File.Path})
		case libgraph.WithURI:
			out[i] = model.NewDirectiveUriWithRelativeUriImpl(u.Relative.String(), *u.Rel)
		case libgraph.WithString:
			out[i] = model.NewDirectiveUriWithRelativeUriStringImpl(*u.Rel)
		default:
			out[i] = model.NewDirectiveUriImpl()
		}
	}
	return out
}

type configSource struct{ uri, path string }

func (s configSource) Uri() string      { return s.uri }
func (s configSource) FullName() string { return s.path }
func (s configSource) Hash() int        { return len(s.uri) }

func loadedDocImports(res *link.Result, file *libgraph.File) []model.LibraryElement {
	libraries := []model.LibraryElement{}
	for _, d := range file.DocImports {
		if f := d.SelectedURI().File; f != nil {
			if library := res.Libraries[f.URIString()]; library != nil {
				libraries = append(libraries, library)
			}
		}
	}
	return libraries
}
