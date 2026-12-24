// Package libanalyzer computes the diagnostics of one library, as the analyzer's
// LibraryAnalyzer.analyze does (dart/analysis/library_analyzer.dart): parse
// diagnostics, directive and resolution diagnostics, then the verifiers in the
// analyzer's order, then the ignore comments.
//
// The verifiers live in other packages and register themselves with Register,
// giving the Order constant of their place in LibraryAnalyzer._computeDiagnostics.
package libanalyzer

import (
	"cmp"
	"fmt"
	"os"
	"runtime/debug"
	"slices"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/model"
)

// Options is what the driver reads of a file's analysis options.
type Options interface {
	StrictCasts() bool
	StrictInference() bool
	StrictRawTypes() bool
	// Warning is AnalysisOptions.warning: whether warnings are computed (true by default).
	Warning() bool
	// UnignorableNames is analyzer: cannot-ignore:, lower case.
	UnignorableNames() map[string]bool
}

// DefaultOptions is an analysis_options.yaml that sets nothing.
type DefaultOptions struct{}

func (DefaultOptions) StrictCasts() bool                 { return false }
func (DefaultOptions) StrictInference() bool             { return false }
func (DefaultOptions) StrictRawTypes() bool              { return false }
func (DefaultOptions) Warning() bool                     { return true }
func (DefaultOptions) UnignorableNames() map[string]bool { return nil }

// File is one file of the library (FileAnalysis).
type File struct {
	Path    string
	URI     string
	Content string
	Unit    *ast.CompilationUnit
	// State is the file in the library graph: its directives' URIs.
	State    *libgraph.File
	Fragment model.LibraryFragmentImpl
	// Reporter reports against this file; its Listener holds the file's diagnostics.
	Reporter *diagnostic.Reporter
	Ignore   *IgnoreInfo
	// Generated is isGeneratedSource: no ignore validation.
	Generated bool

	importsTracking model.ImportsTracking
}

func (f *File) FullName() string { return f.Path }
func (f *File) Uri() string      { return f.URI }

// Hash makes a File a model.Source.
func (f *File) Hash() int {
	h := 0
	for i := 0; i < len(f.Path); i++ {
		h = 31*h + int(f.Path[i])
	}
	return h
}

// ImportsTracking is the file's imports usage, recorded while resolving
// (FileAnalysis.importsTracking); nil for a file without a fragment.
func (f *File) ImportsTracking() model.ImportsTracking { return f.importsTracking }

// NewFile records the parse diagnostics as the file's first diagnostics.
func NewFile(state *libgraph.File, content string, unit *ast.CompilationUnit, parseDiagnostics []*diagnostic.Diagnostic) *File {
	f := &File{Path: state.Path, URI: state.URIString(), Content: content, Unit: unit, State: state, Generated: isGenerated(state.Path)}
	f.Reporter = diagnostic.NewListenerReporter(&diagnostic.Listener{}, f)
	for _, d := range parseDiagnostics {
		f.Reporter.OnDiagnostic(d)
	}
	return f
}

// Library is the library being analyzed: the library file first, then its parts
// in the order of the library's fragments.
type Library struct {
	Element model.LibraryElementImpl
	Files   []*File
	Options Options
	// Data is state the steps share across files, by key.
	Data map[string]any
}

// Order places a step in LibraryAnalyzer._computeDiagnostics.
type Order int

const (
	// OrderComputeConstants is _computeConstants, after every file is resolved.
	OrderComputeConstants Order = 100
	// _computeVerifyErrors, for each file:
	OrderConstantVerifier            Order = 200
	OrderInheritanceOverrideVerifier Order = 300
	OrderErrorVerifier               Order = 400
	OrderFfiVerifier                 Order = 500
	// once per library:
	OrderMemberDuplicateDefinitionVerifier Order = 600
	OrderConstructorFieldsVerifier         Order = 700
	// when Options.Warning(): once per library, then _computeWarnings for each file:
	OrderGatherUsedLocalElements       Order = 800
	OrderUnicodeTextVerifier           Order = 900
	OrderDeadCodeVerifier              Order = 1000
	OrderBestPracticesVerifier         Order = 1100
	OrderOverrideVerifier              Order = 1200
	OrderRedeclareVerifier             Order = 1300
	OrderTodoFinder                    Order = 1400
	OrderLanguageVersionOverrideVerify Order = 1500
	OrderImportsVerifier               Order = 1600
	OrderUnusedLocalElementsVerifier   Order = 1700
	OrderSdkConstraintVerifier         Order = 1800
	// once per library:
	OrderComputeLints                        Order = 1850
	OrderInconsistentLanguageVersionOverride Order = 1900
	// IgnoreValidator, for each file that is not generated:
	OrderIgnoreValidator Order = 2000
)

// Step is one verifier. File steps with consecutive orders run file by file as a
// block (each file through the whole block before the next file), as the
// analyzer's loops over the library's files do; a Library step runs once.
type Step struct {
	Name  string
	Order Order
	// Warning steps run only when Options.Warning().
	Warning bool
	File    func(lib *Library, f *File)
	Library func(lib *Library)
}

var (
	stepsMu sync.Mutex
	steps   []Step
)

// Register adds a step. Packages with verifiers call it from a provider, not from init.
func Register(s Step) {
	stepsMu.Lock()
	defer stepsMu.Unlock()
	steps = append(steps, s)
	slices.SortStableFunc(steps, func(a, b Step) int { return cmp.Compare(a.Order, b.Order) })
}

// providers are the functions that register a package's steps. They are queued from init and
// run once, on the first analysis. Building the steps in init cost about 100 allocations that
// every dartgo command paid at startup, even the ones that never analyze a library.
var providers []func()

// RegisterProvider queues load, which calls Register for a package's steps. Call it from init.
func RegisterProvider(load func()) { providers = append(providers, load) }

var loadProviders = sync.OnceFunc(func() {
	for _, load := range providers {
		load()
	}
})

func init() {
	Register(Step{Name: "inconsistentLanguageVersionOverride", Order: OrderInconsistentLanguageVersionOverride, Library: checkInconsistentLanguageVersionOverride})
	Register(Step{Name: "IgnoreValidator", Order: OrderIgnoreValidator, File: func(lib *Library, f *File) {
		if !f.Generated {
			validateIgnores(f.Reporter, f.Ignore, lib.Options.UnignorableNames())
		}
	}})
}

// Resolve resolves the library's units, recording each file's resolution
// diagnostics into the listener at its index.
type Resolve func(listeners []*diagnostic.Listener) error

// Analyze computes the diagnostics of every file of lib, with the ignored ones
// removed, in report order (UnitAnalysisResult.diagnostics).
func Analyze(lib *Library, resolve Resolve) (map[*File][]*diagnostic.Diagnostic, error) {
	if lib.Options == nil {
		lib.Options = DefaultOptions{}
	}
	if lib.Data == nil {
		lib.Data = map[string]any{}
	}
	if lib.Element != nil {
		byPath := make(map[string]model.LibraryFragmentImpl, len(lib.Files))
		for _, fr := range lib.Element.Internal().Fragments() {
			path := fr.Source().FullName()
			if byPath[path] == nil {
				byPath[path] = fr
			}
		}
		for _, f := range lib.Files {
			f.Fragment = byPath[f.Path]
		}
	}
	reportLibraryDirectives(lib)
	listeners := make([]*diagnostic.Listener, len(lib.Files))
	for i, f := range lib.Files {
		listeners[i] = f.Reporter.Listener
	}
	for _, f := range lib.Files {
		if f.Fragment != nil {
			f.importsTracking = f.Fragment.Scope().(model.LibraryFragmentScope).ImportsTrackingInit()
		}
	}
	if resolve != nil {
		if err := resolve(listeners); err != nil {
			return nil, err
		}
	}
	for _, f := range lib.Files {
		if f.Fragment != nil {
			f.Fragment.Scope().(model.LibraryFragmentScope).ImportsTrackingDestroy()
		}
	}
	for _, f := range lib.Files {
		f.Ignore = NewIgnoreInfo(f.Unit, f.Content)
	}
	if err := runSteps(lib); err != nil {
		return nil, err
	}
	out := map[*File][]*diagnostic.Diagnostic{}
	for _, f := range lib.Files {
		out[f] = filterIgnored(lib, f)
	}
	return out, nil
}

func runSteps(lib *Library) error {
	loadProviders()
	stepsMu.Lock()
	all := slices.Clone(steps)
	stepsMu.Unlock()
	warning := lib.Options.Warning()
	var active []Step
	for _, s := range all {
		if !s.Warning || warning {
			active = append(active, s)
		}
	}
	for i := 0; i < len(active); {
		if active[i].Library != nil {
			if err := runStep(active[i], lib, nil); err != nil {
				return err
			}
			i++
			continue
		}
		j := i
		for j < len(active) && active[j].Library == nil {
			j++
		}
		for _, f := range lib.Files {
			for _, s := range active[i:j] {
				if err := runStep(s, lib, f); err != nil {
					return err
				}
			}
		}
		i = j
	}
	return nil
}

func runStep(s Step, lib *Library, f *File) (err error) {
	defer func() {
		if failure := recover(); failure != nil {
			file := f
			if file == nil && len(lib.Files) != 0 {
				file = lib.Files[0]
			}
			path := "<empty library>"
			if file != nil {
				path = file.Path
			}
			err = fmt.Errorf("%s: %s: %v", path, s.Name, failure)
			if os.Getenv("DARTGO_DEBUG") != "" {
				fmt.Fprintf(os.Stderr, "%v\n%s", err, debug.Stack())
			}
		}
	}()
	if s.Library != nil {
		s.Library(lib)
	} else {
		s.File(lib, f)
	}
	return nil
}

// filterIgnored is _filterIgnoredDiagnostics.
func filterIgnored(lib *Library, f *File) []*diagnostic.Diagnostic {
	all := f.Reporter.Diagnostics
	if len(all) == 0 || !f.Ignore.HasIgnores() {
		return all
	}
	unignorable := lib.Options.UnignorableNames()
	var out []*diagnostic.Diagnostic
	for _, d := range all {
		if unignorable[toLower(d.Code.Name)] || !f.Ignore.Ignored(d) {
			out = append(out, d)
		}
	}
	return out
}

// HasDiagnostic reports whether any file of the library has a diagnostic with one
// of the codes (_hasDiagnosticReportedThatPreventsImportWarnings asks this).
func (lib *Library) HasDiagnostic(codes ...diagnostic.DiagnosticCode) bool {
	want := map[*diagnostic.Code]bool{}
	for _, c := range codes {
		want[c.DiagnosticCode()] = true
	}
	for _, f := range lib.Files {
		for _, d := range f.Reporter.Diagnostics {
			if want[d.Code] {
				return true
			}
		}
	}
	return false
}
