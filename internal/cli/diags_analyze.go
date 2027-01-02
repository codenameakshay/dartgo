package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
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
	links           *link.Shared
	shareResolvable bool
	sources         libgraph.SourceCache
	packages        verify.PubPackages
	webImports      lint.WebImportPolicy
	pubspecs        *analyzecache.Pubspecs // nil without a cache
	cache           *analyzecache.Store
	loadedFiles     []*libgraph.File
	discovery       *discovery // of this request, when the worker may keep it
}

func newDiagsSession() *diagsSession { return &diagsSession{links: link.NewShared()} }

// buildGraph discovers the libraries of dr and their cycles.
func (s *diagsSession) buildGraph(dr diagsRoot) *contextGraph {
	c := &contextGraph{analyzed: dr.analyzed, options: map[*libgraph.File]*project.Options{}, requested: make(map[string]*libgraph.File, len(dr.analyzed))}
	g := libgraph.NewWithSources(dr.ctx, &s.sources)
	c.g = g
	analyzed := dr.analyzed
	g.Discover(analyzed)
	// The SDK analyzes a whole library with the first requested file's options.
	var prefix *libgraph.Graph
	next := 0
	for i, path := range analyzed {
		file := g.Add(path)
		lib := g.AnalysisLibraryOf(file)
		// A named part can only discover its siblings and previously loaded
		// libraries. Bulk discovery also knows about later, unrelated folders.
		if file.Kind == libgraph.PartOfName && c.options[lib] == nil && filepath.Dir(lib.Path) != filepath.Dir(path) {
			if prefix == nil {
				prefix = libgraph.NewWithSources(dr.ctx, &s.sources)
				c.fixed = true
			}
			prefix.Discover(analyzed[next : i+1])
			next = i + 1
			owner := prefix.AnalysisLibraryOf(prefix.Add(path)).Path
			if owner != path && owner != lib.Path {
				g.Discover([]string{owner})
			}
			lib = g.Add(owner)
		}
		c.requested[path] = lib
		if _, seen := c.options[lib]; !seen {
			c.options[lib] = g.Ctx.OptionsFor(path)
			c.libs = append(c.libs, lib)
		}
	}
	// An orphan part is a link root for its own analysis, but remains a part to importers.
	c.roots = slices.Clone(c.libs)
	slices.SortFunc(c.roots, func(a, b *libgraph.File) int { return project.CompareDartStrings(a.Path, b.Path) })
	g.ComputeCycles(c.roots)
	g.ComputeDocumentationCycles()
	if s.cache != nil {
		c.files = g.Files(func(f *libgraph.File) string { return f.Path })
	}
	return c
}

func (s *diagsSession) analyze(dr diagsRoot, timing io.Writer) (map[string]*diagsFile, error) {
	root := dr.ctx.Root.Root
	loaded := diagsPhase(timing, "load", root)
	c := s.graph(dr)
	g, libs, roots, options, requested := c.g, c.libs, c.roots, c.options, c.requested
	s.loadedFiles = append(s.loadedFiles, c.files...)
	loaded()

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

	var (
		libKeys [][32]byte
		libOpts []analyzecache.LibOptions
		// exactKeys is ComputeLibKeys.
		exactKeys func() [][32]byte
		missIdx   []int
		missLibs  []*libgraph.File
	)
	if s.cache != nil {
		libOpts = make([]analyzecache.LibOptions, len(libs))
		for i, st := range settings {
			libOpts[i] = analyzecache.LibOptions{
				StrictCasts:      st.StrictCasts(),
				StrictInference:  st.StrictInference(),
				StrictRawTypes:   st.StrictRawTypes(),
				Warning:          st.Warning(),
				AvoidWeb:         st.AvoidWebImports(),
				UnignorableNames: st.UnignorableNames(),
				EnabledLints:     st.EnabledLints(),
			}
		}
		libKeys = s.cache.ComputeAPILibKeys(g, libs, libOpts, s.pubspecs)
		// Few libraries have a result that needs the full key.
		exactKeys = sync.OnceValue(func() [][32]byte { return s.cache.ComputeLibKeys(g, libs, libOpts) })
		lookup := func(i int) ([]*diagsFile, bool) {
			if files, ok := c.results[libKeys[i]]; ok {
				s.cache.Stats.LibHits.Add(1)
				return files, true
			}
			cached, evaluated, ok := s.cache.LookupAPILib(libKeys[i], func() [32]byte { return exactKeys()[i] })
			return unpackCachedLibFiles(g, cached, evaluated), ok
		}
		hits := make([]bool, len(libs))
		workers := min(runtime.GOMAXPROCS(0), len(libs))
		if workers <= 1 {
			for i := range libs {
				results[i].files, hits[i] = lookup(i)
			}
		} else {
			var next atomic.Int64
			var wg sync.WaitGroup
			wg.Add(workers)
			for range workers {
				go func() {
					defer wg.Done()
					for {
						i := int(next.Add(1) - 1)
						if i >= len(libs) {
							return
						}
						results[i].files, hits[i] = lookup(i)
					}
				}()
			}
			wg.Wait()
		}
		for i, lib := range libs {
			if !hits[i] {
				missIdx = append(missIdx, i)
				missLibs = append(missLibs, lib)
			}
		}
	}

	// Only link and analyze libraries that missed the per-library cache.
	if s.cache == nil || len(missLibs) > 0 {
		linkRoots := roots
		if s.cache != nil && len(missLibs) < len(libs) {
			linkRoots = slices.Clone(missLibs)
			// Keep any non-library (orphan part) root from `roots` so
			// loadedDocImports on missed libraries sees the exact same linked
			// elements as a cold run (ComputeDocumentationCycles only walks
			// IsLibrary targets).
			inMiss := make(map[*libgraph.File]bool, len(missLibs))
			for _, ml := range missLibs {
				inMiss[ml] = true
			}
			for _, r := range roots {
				if !inMiss[r] && !r.IsLibrary() {
					linkRoots = append(linkRoots, r)
				}
			}
			slices.SortFunc(linkRoots, func(a, b *libgraph.File) int { return project.CompareDartStrings(a.Path, b.Path) })
			defer g.LimitCycles(linkRoots)()
		}
		todo, todoLibs := missIdx, missLibs
		if s.cache == nil {
			todoLibs = libs
			todo = make([]int, len(libs))
			for i := range todo {
				todo[i] = i
			}
		}
		var res *link.Result
		run := func(exact, ordered bool) error {
			linked := diagsPhase(timing, "link", root)
			var err error
			switch {
			case !s.shareResolvable || !shareLinks:
				res, err = linkContext(s.links, g, link.ParseFunc(elementsParse(true)))
			case exact:
				res, err = s.links.LinkForResolutionExact(g, link.ParseFunc(elementsParse(true)), linkRoots)
			default:
				res, err = s.links.LinkForResolution(g, link.ParseFunc(elementsParse(true)), linkRoots)
			}
			schedule := analyzeLibraries
			switch {
			case err != nil:
			case ordered:
				res.Freeze(todoLibs...)
				schedule = analyzeInOrder
			default:
				res.Freeze()
			}
			linked()
			if err != nil {
				return err
			}
			defer diagsPhase(timing, "analysis", root)()
			schedule(todoLibs, func(k int) {
				i := todo[k]
				results[i].files, results[i].err = s.analyzeLibrary(g, res, libs[i], settings[i])
			})
			return nil
		}
		if err := run(false, false); err != nil {
			return nil, err
		}
		evaluated := func(i int) bool {
			return slices.ContainsFunc(results[i].files, func(f *diagsFile) bool { return f.evaluated })
		}
		if s.cache != nil {
			// A position from an evaluated constant can be an offset in a library the
			// store linked before its last edit.
			if s.links.Stale() && slices.ContainsFunc(missIdx, evaluated) {
				if err := run(true, false); err != nil {
					return nil, err
				}
			}
		}
		// Some errors make the analysis of a library change what later ones see. Analyze it
		// and the libraries that see it again, one after the other as Dart does. The elements
		// must be new: these hold the constant values of the run that just ended. The worker
		// always links what it analyzes anew.
		if again := orderSensitive(todoLibs, func(lib *libgraph.File) bool {
			element, ok := res.Libraries[lib.URIString()]
			return ok && model.IsOrderSensitive(element)
		}); len(again) > 0 {
			if !s.shareResolvable {
				s.links = link.NewShared()
			}
			// The collector runs rarely during analysis (setAnalysisMemoryLimit). Without
			// this, the elements of both runs are in memory at the end.
			res = nil
			runtime.GC()
			for k, t := range again {
				again[k] = todo[t]
			}
			todo, todoLibs = again, make([]*libgraph.File, len(again))
			for k, i := range todo {
				todoLibs[k] = libs[i]
			}
			if err := run(false, true); err != nil {
				return nil, err
			}
		}
		if s.cache != nil {
			for _, i := range missIdx {
				if results[i].err != nil {
					continue
				}
				// Do not cache a library that triggers an older-SDK hand-off:
				// CachedLibFile stores only post-ignore diagnostics, so a silenced
				// differing error would be lost on the next run.
				if slices.ContainsFunc(results[i].files, func(f *diagsFile) bool { return recoveryDiffers(f) != "" }) {
					continue
				}
				var exact *[32]byte
				if evaluated(i) {
					exact = &exactKeys()[i]
				}
				s.cache.SaveAPILib(libKeys[i], exact, packLibFiles(results[i].files))
			}
		}
	}
	if s.cache != nil {
		c.results = make(map[[32]byte][]*diagsFile, len(libs))
		for i, r := range results {
			// An API key does not tell results with an evaluated position apart.
			if r.err == nil && len(r.files) > 0 && !r.files[0].evaluated {
				c.results[libKeys[i]] = r.files
			}
		}
	}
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
	evaluated := slices.ContainsFunc(analysis.Files, func(f *libanalyzer.File) bool { return f.Reporter.Evaluated })
	out := make([]*diagsFile, 0, len(files))
	for _, f := range analysis.Files {
		out = append(out, &diagsFile{
			path:          f.Path,
			diagnostics:   byFile[f],
			lineStarts:    f.Unit.LineInfo().LineStarts,
			options:       g.Ctx.OptionsFor(f.Path),
			evaluated:     evaluated,
			recoveryError: recoveryDiffersIn(f.Reporter.Diagnostics),
		})
	}
	return out, nil
}

// diagsResolve is resolved_resolve.go's resolveLibrary with each unit's
// diagnostics recorded.
func diagsResolve(res *link.Result, files []*libgraph.File, lib *libanalyzer.Library, listeners []*diagnostic.Listener) error {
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
	units := make([]*ast.CompilationUnit, len(lib.Files))
	for i, f := range lib.Files {
		units[i] = f.Unit
	}
	o := lib.Options
	return resolve.ResolveLibraryDiagnostics(lib.Element, units, uris, nil, lib.Element.Internal().InheritanceManager(),
		resolve.NewAnalysisOptions(o.StrictCasts(), o.StrictInference(), o.StrictRawTypes()), listeners)
}

func unpackCachedLibFiles(g *libgraph.Graph, cached []analyzecache.CachedLibFile, evaluated bool) []*diagsFile {
	out := make([]*diagsFile, len(cached))
	for i, cf := range cached {
		out[i] = &diagsFile{
			path:        cf.Path,
			diagnostics: analyzecache.UnpackDiagnostics(cf.Diagnostics),
			lineStarts:  cf.LineStarts,
			options:     g.Ctx.OptionsFor(cf.Path),
			evaluated:   evaluated,
		}
	}
	return out
}

func packLibFiles(files []*diagsFile) []analyzecache.CachedLibFile {
	cached := make([]analyzecache.CachedLibFile, len(files))
	for i, f := range files {
		cached[i] = analyzecache.CachedLibFile{
			Path:        f.path,
			LineStarts:  f.lineStarts,
			Diagnostics: analyzecache.PackDiagnostics(f.diagnostics),
		}
	}
	return cached
}
