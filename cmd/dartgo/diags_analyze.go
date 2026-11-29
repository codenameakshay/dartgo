package main

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	feat "github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/lint"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/resolve"
	"github.com/codenameakshay/dartgo/internal/verify"
)

// diagsParse parses a file in full as the analyzer's FileState.parse does,
// keeping the parse diagnostics and the parsed text.
func diagsParse(f *libgraph.File) astbuilder.Result {
	source, _ := f.SourceText()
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
type diagsOptions struct {
	o        *project.Options
	avoidWeb bool
}

func (d diagsOptions) AvoidWebImports() bool { return d.avoidWeb }

func (d diagsOptions) StrictCasts() bool                 { return d.o.StrictCasts }
func (d diagsOptions) StrictInference() bool             { return d.o.StrictInference }
func (d diagsOptions) StrictRawTypes() bool              { return d.o.StrictRawTypes }
func (d diagsOptions) Warning() bool                     { return true }
func (d diagsOptions) UnignorableNames() map[string]bool { return d.o.UnignorableNames }
func (d diagsOptions) EnabledLints() []string            { return d.o.LintRules }

// A session links and analyzes one context at a time. Sharing linked cycles
// avoids duplicating the SDK and requires exclusive use of the factory.
type diagsSession struct {
	links      *link.Shared
	sources    libgraph.SourceCache
	packages   verify.PubPackages
	webImports lint.WebImportPolicy
}

func newDiagsSession() *diagsSession { return &diagsSession{links: link.NewShared()} }

func (s *diagsSession) analyze(dr diagsRoot, timing io.Writer) (map[string]*diagsFile, error) {
	g := libgraph.NewWithSources(dr.ctx, &s.sources)
	analyzed := dr.analyzed
	root := g.Ctx.Root.Root
	loaded := diagsPhase(timing, "load", root)
	g.Discover(analyzed)
	var libs []*libgraph.File
	// The SDK analyzes a whole library with the first requested file's options.
	options := map[*libgraph.File]*project.Options{}
	requested := make(map[string]*libgraph.File, len(analyzed))
	var prefix *libgraph.Graph
	next := 0
	for i, path := range analyzed {
		file := g.Add(path)
		lib := g.AnalysisLibraryOf(file)
		// A named part can only discover its siblings and previously loaded
		// libraries. Bulk discovery also knows about later, unrelated folders.
		if file.Kind == libgraph.PartOfName && options[lib] == nil && filepath.Dir(lib.Path) != filepath.Dir(path) {
			if prefix == nil {
				prefix = libgraph.NewWithSources(dr.ctx, &s.sources)
			}
			prefix.Discover(analyzed[next : i+1])
			next = i + 1
			owner := prefix.AnalysisLibraryOf(prefix.Add(path)).Path
			if owner != path && owner != lib.Path {
				g.Discover([]string{owner})
			}
			lib = g.Add(owner)
		}
		requested[path] = lib
		if _, seen := options[lib]; !seen {
			options[lib] = g.Ctx.OptionsFor(path)
			libs = append(libs, lib)
		}
	}
	// An orphan part is a link root for its own analysis, but remains a part to importers.
	roots := slices.Clone(libs)
	slices.SortFunc(roots, func(a, b *libgraph.File) int { return project.CompareDartStrings(a.Path, b.Path) })
	g.ComputeCycles(roots)
	loaded()
	linked := diagsPhase(timing, "link", root)
	res, err := linkContext(s.links, g, link.ParseFunc(elementsParse(true)))
	linked()
	if err != nil {
		return nil, err
	}
	defer diagsPhase(timing, "analysis", root)()
	type result struct {
		files []*diagsFile
		err   error
	}
	results := make([]result, len(libs))
	settings := make([]diagsOptions, len(libs))
	for i, lib := range libs {
		o := options[lib]
		settings[i] = diagsOptions{o, s.webImports.ForLibrary(lib, o.LintRules)}
	}
	analyzeIndependentLibraries(libs, func(i int) {
		results[i].files, results[i].err = s.analyzeLibrary(g, res, libs[i], settings[i])
	})
	out := map[string]*diagsFile{}
	var failures []error
	for i, r := range results {
		if r.err != nil {
			failures = append(failures, fmt.Errorf("library %s: %w", libs[i].Path, r.err))
			continue
		}
		for _, f := range r.files {
			if requested[f.path] == libs[i] {
				out[f.path] = f
			}
		}
	}
	return out, errors.Join(failures...)
}

func (s *diagsSession) analyzeLibrary(g *libgraph.Graph, res *link.Result, lib *libgraph.File, options diagsOptions) ([]*diagsFile, error) {
	files := libgraph.FileKinds(lib)
	analysis := &libanalyzer.Library{Options: options}
	s.packages.Attach(analysis)
	for _, f := range files {
		p := diagsParse(f)
		analysis.Files = append(analysis.Files, libanalyzer.NewFile(f, p.Source, p.Unit, p.Diagnostics))
	}
	var resolveFn libanalyzer.Resolve
	if element, linked := res.Libraries[files[0].URIString()]; linked {
		analysis.Element = element
		resolveFn = func(listeners []*diagnostic.Listener) error {
			return diagsResolve(res, files, analysis, listeners)
		}
	}
	byFile, err := libanalyzer.Analyze(analysis, resolveFn)
	if err != nil {
		return nil, err
	}
	out := make([]*diagsFile, 0, len(files))
	for _, f := range analysis.Files {
		out = append(out, &diagsFile{path: f.Path, diagnostics: byFile[f], lineStarts: f.Unit.LineInfo().LineStarts, options: g.Ctx.OptionsFor(f.Path)})
	}
	return out, nil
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
