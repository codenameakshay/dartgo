package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	feat "github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/resolve"
	_ "github.com/codenameakshay/dartgo/internal/verify"
)

// diagsParse parses a file in full as the analyzer's FileState.parse does,
// keeping the parse diagnostics and the parsed text.
func diagsParse(f *libgraph.File) astbuilder.Result {
	var source string
	if f.Exists {
		if data, err := os.ReadFile(f.Path); err == nil {
			source = astbuilder.Decode(data)
		}
	}
	fs := f.Features
	if fs == nil {
		fs = feat.Latest()
	}
	lang := feat.Version{Major: f.Lang.Major, Minor: f.Lang.Minor}
	res := astbuilder.ParseFile(source, fs, fs.RestrictToVersion(lang), lang)
	if res.Unit == nil {
		res = astbuilder.ParseFile("", fs, fs.RestrictToVersion(lang), lang)
	}
	return res
}

// diagsOptions adapts the analysis options of a file to libanalyzer.Options.
type diagsOptions struct{ o *project.Options }

func (d diagsOptions) StrictCasts() bool                 { return d.o.StrictCasts }
func (d diagsOptions) StrictInference() bool             { return d.o.StrictInference }
func (d diagsOptions) StrictRawTypes() bool              { return d.o.StrictRawTypes }
func (d diagsOptions) Warning() bool                     { return true }
func (d diagsOptions) UnignorableNames() map[string]bool { return d.o.UnignorableNames }

func init() {
	diagsGraph = func(shared *link.Shared, g *libgraph.Graph, analyzed []string, timing io.Writer) (map[string]*diagsFile, error) {
		root := g.Ctx.Root.Root
		loaded := diagsPhase(timing, "load", root)
		g.Discover(analyzed)
		var libs []*libgraph.File
		seen := map[*libgraph.File]bool{}
		for _, path := range analyzed {
			lib := g.AnalysisLibraryOf(g.Add(path))
			if !seen[lib] {
				seen[lib] = true
				libs = append(libs, lib)
			}
		}
		var roots []*libgraph.File
		for _, lib := range libs {
			if !lib.IsPart() {
				roots = append(roots, lib)
			}
		}
		slices.SortFunc(roots, func(a, b *libgraph.File) int { return project.CompareDartStrings(a.Path, b.Path) })
		g.ComputeCycles(roots)
		loaded()
		linked := diagsPhase(timing, "link", root)
		res, err := linkContext(shared, g, link.ParseFunc(elementsParse(true)))
		linked()
		if err != nil {
			return nil, err
		}
		defer diagsPhase(timing, "analysis", root)()
		out := map[string]*diagsFile{}
		var failures []error
		for _, lib := range libs {
			files := libgraph.FileKinds(lib)
			options := g.Ctx.OptionsFor(lib.Path)
			analysis := &libanalyzer.Library{Options: diagsOptions{options}}
			for _, f := range files {
				p := diagsParse(f)
				analysis.Files = append(analysis.Files, libanalyzer.NewFile(f, p.Source, p.Unit, p.Diagnostics))
			}
			element, linked := res.Libraries[files[0].URI.String()]
			var resolveFn libanalyzer.Resolve
			if linked {
				analysis.Element = element
				resolveFn = func(listeners []*diagnostic.Listener) error {
					return diagsResolve(res, files, analysis, listeners)
				}
			}
			byFile, err := libanalyzer.Analyze(analysis, resolveFn)
			if err != nil {
				failures = append(failures, fmt.Errorf("library %s: %w", lib.Path, err))
				continue
			}
			for _, f := range analysis.Files {
				out[f.Path] = &diagsFile{path: f.Path, diagnostics: byFile[f], lineStarts: f.Unit.LineInfo().LineStarts, options: g.Ctx.OptionsFor(f.Path)}
			}
		}
		return out, errors.Join(failures...)
	}
}

// diagsResolve is resolved_resolve.go's resolveLibrary with each unit's
// diagnostics recorded.
func diagsResolve(res *link.Result, files []*libgraph.File, lib *libanalyzer.Library, listeners []*diagnostic.Listener) error {
	var docImports []model.LibraryElement
	for _, d := range files[0].DocImports {
		if f := d.SelectedURI().File; f != nil {
			if l, ok := res.Libraries[f.URI.String()]; ok {
				docImports = append(docImports, l)
			}
		}
	}
	uris := make([]resolve.UnitURIs, len(files))
	for i, f := range files {
		for _, d := range f.Imports {
			uris[i].Imports = append(uris[i].Imports, configurationURIs(d))
		}
		for _, d := range f.Exports {
			uris[i].Exports = append(uris[i].Exports, configurationURIs(d))
		}
	}
	units := make([]*ast.CompilationUnit, len(lib.Files))
	for i, f := range lib.Files {
		units[i] = f.Unit
	}
	o := lib.Options
	return resolve.ResolveLibraryDiagnostics(lib.Element, units, uris, docImports, lib.Element.Internal().InheritanceManager(),
		resolve.NewAnalysisOptions(o.StrictCasts(), o.StrictInference(), o.StrictRawTypes()), listeners)
}
