package libgraph

import (
	"crypto/md5"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/project"
)

// DirKind says how far a URI written in a directive could be resolved.
type DirKind int

const (
	// WithoutString: the directive has no constant URI string.
	WithoutString DirKind = iota
	// WithString: the string is not a URI.
	WithString
	// WithURI: a URI that names no file.
	WithURI
	// WithFile: a URI that names a file.
	WithFile
)

// DirURI is a URI written in a directive and what it resolves to.
type DirURI struct {
	Kind     DirKind
	Rel      *string
	Relative project.URI
	Abs      project.URI
	File     *File
}

// DirectiveState is a directive with its resolved URIs: the primary one, one per
// configuration and the one the declared variables select.
type DirectiveState struct {
	Directive
	Primary  DirURI
	Configs  []DirURI
	Selected int // index into Configs, or -1 for the primary URI
}

// SelectedURI is the URI the declared variables select.
func (d *DirectiveState) SelectedURI() DirURI {
	if d.Selected >= 0 {
		return d.Configs[d.Selected]
	}
	return d.Primary
}

// SDKAccess reports access to a resolved internal SDK library from a library.
// The restriction is a diagnostic; the linker still needs the dependency.
func (d *DirectiveState) SDKAccess(from *File, export bool) string {
	u := d.SelectedURI()
	if u.Kind != WithFile || !u.File.IsLibrary() || !strings.HasPrefix(u.File.URIString(), "dart:_") {
		return "-"
	}
	if from.URI.Scheme == "dart" {
		return "allowed"
	}
	target, source := u.File.URIString(), from.URIString()
	if !export && (target == "dart:_wasm" || target == "dart:_js_interop_wasm") &&
		(source == "package:js/js.dart" || strings.HasPrefix(source, "package:ui/")) {
		return "allowed"
	}
	return "internal"
}

// KindType is what a file is.
type KindType int

const (
	Library KindType = iota
	PartOfName
	PartOfURIKnown
	PartOfURIUnknown
)

// File is a file the analyzer knows: the analyzer's FileState with its FileKind.
type File struct {
	Path     string
	URI      project.URI
	Exists   bool
	Package  *project.WSPackage
	Lang     project.Version
	Override *features.Version
	Features *features.FeatureSet
	// Options are the analysis options that apply to the file.
	Options *project.Options
	Hash    [16]byte
	// API is the file's API signature, for files ComputeAPI was called on. Keys use it in
	// place of Hash for what a library depends on.
	API *[32]byte
	// Digests and LinkKey are kept by the packages that make keys from the file.
	Digests  [2]Digest
	LinkKey  *[32]byte
	Size     int // source bytes
	Unlinked *Unlinked
	source   *sourceSnapshot

	Kind       KindType
	PartTarget *File
	PartOf     *DirURI

	Imports    []*DirectiveState
	CoreImport *DirectiveState // implicit import when linked as a library, including recovery
	Exports    []*DirectiveState
	Parts      []*DirectiveState
	DocImports []*DirectiveState

	cycle *Cycle
}

// URIString is the canonical URI as a string.
func (f *File) URIString() string { return f.URI.String() }

// SourceText returns the graph's source snapshot when the caller enabled it.
func (f *File) SourceText() (string, bool) {
	if f.source == nil {
		return "", false
	}
	return strings.TrimPrefix(f.source.text, "\ufeff"), true
}

// IsLibrary says whether the file is a library, not a part.
func (f *File) IsLibrary() bool { return f.Kind == Library }

// LibraryName is the name of a library file.
func (f *File) LibraryName() *string {
	if f.Kind == Library && f.Unlinked.HasLibrary {
		return f.Unlinked.LibraryName
	}
	return nil
}

// Stats is the time spent in each phase: Read and Parse add up the time of every
// worker, Graph is wall time.
type Stats struct {
	Read, Parse, Resolve, Graph time.Duration
	Files, Bytes                int64
	Lean                        int64
	Fallback                    map[string]int64 // files parsed in full, by reason
}

// Context is the analysis context a graph is built for.
type Context struct {
	Root     *project.ContextRoot
	SF       *project.SourceFactory
	SDK      *project.SDK
	Declared map[string]string

	optionFolders []string
	optionsByDir  map[string]*project.Options
	defaultOpts   *project.Options
	OptionsByFile map[string]*project.Options
}

// NewContext is ContextBuilder.createContext for a located root.
func NewContext(root *project.ContextRoot, sdkDir string, declared map[string]string) *Context {
	sdk := project.LoadSDK(sdkDir, root.WS)
	sf := project.NewSourceFactory(root.WS, sdk)
	c := &Context{Root: root, SF: sf, SDK: sdk, Declared: declared, optionsByDir: map[string]*project.Options{}, OptionsByFile: map[string]*project.Options{}}
	session := project.NewOptionsSession()
	for _, file := range root.OptionsOrder {
		opts := session.Parse(sf, file)
		c.OptionsByFile[file] = opts
		for _, folder := range root.OptionsFileMap[file] {
			c.optionsByDir[folder] = opts
		}
	}
	c.defaultOpts = &project.Options{Features: features.Latest()}
	for folder := range c.optionsByDir {
		c.optionFolders = append(c.optionFolders, folder)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(c.optionFolders)))
	return c
}

// NewContexts creates the contexts of roots in the given (locator) order, as one
// ContextBuilderImpl does. Its folder-to-options map is shared by every context it builds,
// so each context sees the options folders of all of them: a nested package without an
// analysis_options.yaml uses its parent's. Only while the map is still empty does a
// context with no options of its own get the defaults.
func NewContexts(roots []*project.ContextRoot, sdkDir string, declared map[string]string) map[*project.ContextRoot]*Context {
	out := make(map[*project.ContextRoot]*Context, len(roots))
	shared := map[string]*project.Options{}
	var sharing []*Context
	for _, r := range roots {
		c := NewContext(r, sdkDir, declared)
		out[r] = c
		if len(c.optionsByDir) == 0 && len(shared) == 0 {
			continue
		}
		for dir, o := range c.optionsByDir {
			shared[dir] = o
		}
		sharing = append(sharing, c)
	}
	folders := make([]string, 0, len(shared))
	for dir := range shared {
		folders = append(folders, dir)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(folders)))
	for _, c := range sharing {
		c.optionsByDir, c.optionFolders = shared, folders
	}
	return out
}

// OptionsFor is the analysis options that apply to the file at path.
func (c *Context) OptionsFor(path string) *project.Options {
	for _, folder := range c.optionFolders {
		if project.Within(folder, path) {
			return c.optionsByDir[folder]
		}
	}
	return c.defaultOpts
}

// Graph is the set of files known to a context.
type Graph struct {
	Ctx     *Context
	sources *SourceCache

	mu       sync.Mutex
	byPath   map[string]*File
	resolved sync.Map // URI string -> func() resolvedURI, evaluated once
	wg       sync.WaitGroup
	sem      chan struct{}
	reads    chan struct{}

	statMu sync.Mutex
	Stats  Stats

	listed     bool // discoverSiblings read a directory
	libsByName map[string][]*File
	Cycles     []*Cycle
}

// New creates an empty graph for the context.
func New(ctx *Context) *Graph {
	return &Graph{Ctx: ctx, byPath: map[string]*File{}, sem: make(chan struct{}, runtime.GOMAXPROCS(0)), reads: make(chan struct{}, min(runtime.GOMAXPROCS(0), maxReaders))}
}

// NewWithSources reuses one read per path across graphs in the same analysis.
func NewWithSources(ctx *Context, sources *SourceCache) *Graph {
	g := New(ctx)
	g.sources = sources
	return g
}

// Files lists every known file, sorted by canonical URI.
func (g *Graph) Files(label func(*File) string) []*File {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]*File, 0, len(g.byPath))
	for _, f := range g.byPath {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool {
		if cmp := project.CompareDartStrings(label(out[i]), label(out[j])); cmp != 0 {
			return cmp < 0
		}
		return project.CompareDartStrings(out[i].Path, out[j].Path) < 0
	})
	return out
}

func (g *Graph) all() []*File {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]*File, 0, len(g.byPath))
	for _, f := range g.byPath {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return project.CompareDartStrings(out[i].Path, out[j].Path) < 0 })
	return out
}

// Add makes the file at path known, like FileSystemState.getFileForPath.
func (g *Graph) Add(path string) *File {
	g.mu.Lock()
	if f, ok := g.byPath[path]; ok {
		g.mu.Unlock()
		return f
	}
	f := &File{Path: path, URI: g.Ctx.SF.PathToURI(path)}
	g.byPath[path] = f
	g.mu.Unlock()
	g.spawn(f)
	return f
}

func (g *Graph) spawn(f *File) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		g.sem <- struct{}{}
		defer func() { <-g.sem }()
		g.load(f)
	}()
}

type resolvedURI struct {
	path string
	ok   bool
}

// fileForURI resolves a URI once: most directives name the same few thousand files,
// and each resolution stats the disk.
func (g *Graph) fileForURI(abs project.URI) *File {
	res := g.resolveURI(abs.String(), func() resolvedURI {
		path, ok := g.Ctx.SF.ForURI(abs)
		return resolvedURI{path, ok}
	})
	if res.ok {
		return g.Add(res.path)
	}
	return nil
}

func (g *Graph) resolveURI(key string, resolve func() resolvedURI) resolvedURI {
	r, loaded := g.resolved.Load(key)
	if !loaded {
		r, _ = g.resolved.LoadOrStore(key, sync.OnceValue(resolve))
	}
	return r.(func() resolvedURI)()
}

func (g *Graph) findPackage(f *File) *project.Package {
	pkgs := g.Ctx.Root.WS.Packages
	switch f.URI.Scheme {
	case "package", "asset":
		if segs := f.URI.PathSegments(); len(segs) > 0 {
			if p := pkgs.Get(segs[0]); p != nil {
				return p
			}
		}
	case "file":
		if p := pkgs.PackageForPath(filepath.Clean(f.URI.FilePath())); p != nil {
			return p
		}
	}
	return pkgs.PackageForPath(f.Path)
}

func (g *Graph) fileFeatures(f *File) (*features.FeatureSet, project.Version) {
	ctx := g.Ctx
	sdk := features.Version{Major: ctx.SDK.LangVersion.Major, Minor: ctx.SDK.LangVersion.Minor}
	opts := ctx.OptionsFor(f.Path)
	if f.URI.Scheme == "dart" {
		var exps []string
		if segs := f.URI.PathSegments(); len(segs) > 0 {
			exps = ctx.SDK.Allowed.ForSDKLibrary(segs[0])
		}
		return features.NewFeatureSet(sdk, exps), ctx.SDK.LangVersion
	}
	if pkg := g.findPackage(f); pkg != nil {
		fs := opts.Features
		if exps, ok := ctx.SDK.Allowed.Packages[pkg.Name]; ok {
			fs = features.NewFeatureSet(sdk, exps)
		}
		if pkg.Version != nil {
			return fs, *pkg.Version
		}
		return fs, ctx.SDK.LangVersion
	}
	return opts.Features, project.Version{Major: features.CurrentVersion.Major, Minor: features.CurrentVersion.Minor}
}

// maxReaders bounds the files read at once: the kernel's path lookups contend, and
// more than a few readers cost CPU without finishing sooner.
const maxReaders = 6

var readBuffers = sync.Pool{New: func() any { return new([]byte) }}

// maxPooledBuffer keeps one very large file from pinning memory in the pool.
const maxPooledBuffer = 4 << 20

// fullOnly makes load always parse fully; tests use it to compare both paths.
var fullOnly bool

func (g *Graph) withSource(path string, use func([]byte, bool)) {
	buf := readBuffers.Get().(*[]byte)
	g.reads <- struct{}{}
	data, err := readSource(path, buf)
	<-g.reads
	defer func() {
		if cap(*buf) <= maxPooledBuffer {
			readBuffers.Put(buf)
		}
	}()
	use(data, err == nil && utf8.Valid(data))
}

func (g *Graph) load(f *File) {
	t0 := time.Now()
	if g.sources == nil {
		g.withSource(f.Path, func(data []byte, exists bool) {
			if !exists {
				data = nil
			}
			g.loadData(f, data, exists, md5.Sum(data), t0)
		})
		return
	}
	f.source = g.sources.load(g, f.Path)
	g.loadData(f, f.source.bytes(), f.source.exists, f.source.hash, t0)
}

func (g *Graph) loadData(f *File, data []byte, exists bool, hash [16]byte, t0 time.Time) {
	f.Exists, f.Hash = exists, hash
	if f.Exists {
		f.Size = len(data)
	}
	t1 := time.Now()
	f.Package = g.Ctx.Root.WS.FindPackageFor(f.Path)
	fs, lang := g.fileFeatures(f)
	f.Features, f.Lang = fs, lang
	f.Options = g.Ctx.OptionsFor(f.Path)
	f.Unlinked = &Unlinked{}
	if f.Exists {
		var why string
		if f.source == nil {
			f.Unlinked, f.Override, why = readDirectives(data, fs, lang)
		} else {
			v := f.source.directives(fs, lang)
			f.Unlinked, f.Override, why = v.unlinked, v.override, v.why
		}
		g.statMu.Lock()
		if why == leanOK {
			g.Stats.Lean++
		} else {
			if g.Stats.Fallback == nil {
				g.Stats.Fallback = map[string]int64{}
			}
			g.Stats.Fallback[why]++
		}
		g.statMu.Unlock()
	}
	t2 := time.Now()
	g.resolve(f)
	t3 := time.Now()
	g.statMu.Lock()
	g.Stats.Read += t1.Sub(t0)
	g.Stats.Parse += t2.Sub(t1)
	g.Stats.Resolve += t3.Sub(t2)
	g.Stats.Files++
	g.Stats.Bytes += int64(len(data))
	g.statMu.Unlock()
}

func readDirectives(data []byte, fs *features.FeatureSet, lang project.Version) (*Unlinked, *features.Version, string) {
	restricted := fs.RestrictToVersion(features.Version{Major: lang.Major, Minor: lang.Minor})
	u, override, why := leanRead(data, fs, restricted, features.Version{Major: lang.Major, Minor: lang.Minor})
	if why != leanOK || fullOnly {
		u, override = fullDirectives(data, fs, restricted, lang)
	}
	return u, override, why
}

func fullDirectives(data []byte, fs, restricted *features.FeatureSet, lang project.Version) (*Unlinked, *features.Version) {
	res := astbuilder.ParseFile(astbuilder.Decode(data), fs, restricted, features.Version{Major: lang.Major, Minor: lang.Minor})
	u := &Unlinked{}
	if res.Unit != nil && !res.Threw {
		u = extract(res.Unit)
	}
	return u, res.Version.Override
}

func (g *Graph) dirURI(f *File, s *string) DirURI {
	if s == nil {
		return DirURI{Kind: WithoutString}
	}
	rel, err := project.ParseURI(*s)
	if err != nil {
		return DirURI{Kind: WithString, Rel: s}
	}
	abs := f.URI.Resolve(rel)
	if file := g.fileForURI(abs); file != nil {
		return DirURI{Kind: WithFile, Rel: s, Relative: rel, Abs: abs, File: file}
	}
	return DirURI{Kind: WithURI, Rel: s, Relative: rel, Abs: abs}
}

func (g *Graph) state(f *File, d Directive) *DirectiveState {
	st := &DirectiveState{Directive: d, Primary: g.dirURI(f, d.URI), Selected: -1}
	for i, c := range d.Configs {
		st.Configs = append(st.Configs, g.dirURI(f, c.URI))
		if v, ok := g.Ctx.Declared[c.Name]; ok && v == c.ValueOrTrue() && st.Selected < 0 {
			st.Selected = i
		}
	}
	return st
}

func (g *Graph) resolve(f *File) {
	u := f.Unlinked
	switch {
	case u.HasLibrary:
		f.Kind = Library
	case u.HasPartOfName:
		f.Kind = PartOfName
	case u.HasPartOfURI:
		partOf := g.dirURI(f, u.PartOfURI)
		f.PartOf = &partOf
		if partOf.File != nil {
			f.Kind, f.PartTarget = PartOfURIKnown, partOf.File
		} else {
			f.Kind = PartOfURIUnknown
		}
	default:
		f.Kind = Library
	}
	for _, d := range u.Imports {
		f.Imports = append(f.Imports, g.state(f, d))
	}
	if f.URIString() != "dart:core" && !u.HasDartCoreImport {
		core := "dart:core"
		f.CoreImport = g.state(f, Directive{Offset: -1, URI: &core})
	}
	for _, d := range u.Exports {
		f.Exports = append(f.Exports, g.state(f, d))
	}
	for _, d := range u.Parts {
		f.Parts = append(f.Parts, g.state(f, d))
	}
	for _, d := range f.docDirectives() {
		f.DocImports = append(f.DocImports, g.state(f, d))
	}
}

// docDirectives are the doc imports of the directive that makes f what it is.
func (f *File) docDirectives() []Directive {
	u := f.Unlinked
	switch f.Kind {
	case Library:
		if u.HasLibrary {
			return u.LibraryDocs
		}
		return nil
	case PartOfName:
		return u.PartOfNameDocs
	}
	return u.PartOfURIDocs
}

func (g *Graph) indexLibraries() {
	g.libsByName = map[string][]*File{}
	for _, f := range g.all() {
		if n := f.LibraryName(); n != nil {
			g.libsByName[*n] = append(g.libsByName[*n], f)
		}
	}
}

// Discover loads every file reachable from the given paths and from dart:core. A
// part with `part of name;` and no library of that name known makes the Dart files
// next to it known, as the analyzer does while it looks for the library.
func (g *Graph) Discover(paths []string) {
	for _, p := range paths {
		g.Add(p)
	}
	if core, ok := g.Ctx.SF.ForURI(project.URI{Scheme: "dart", Path: "core"}); ok {
		g.Add(core)
	}
	for {
		g.wg.Wait()
		g.indexLibraries()
		grew := false
		for _, f := range g.all() {
			if f.Kind != PartOfName || len(g.libsByName[f.Unlinked.PartOfName]) > 0 {
				continue
			}
			before := g.count()
			g.discoverSiblings(f)
			if g.count() != before {
				grew = true
				break
			}
		}
		if !grew {
			return
		}
	}
}

func (g *Graph) discoverSiblings(f *File) {
	g.listed = true
	folders, files, err := project.Children(filepath.Dir(f.Path))
	if err != nil {
		return
	}
	children := append(folders, files...)
	sort.Strings(children)
	for _, s := range children {
		if strings.HasSuffix(s, ".dart") && filepath.Base(s) != ".dart" {
			g.Add(s)
		}
	}
}
