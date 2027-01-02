package verify

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
)

// The verifiers' steps in LibraryAnalyzer._computeDiagnostics (see doc.go).

// libraryState is what the steps of one library share (lib.Data["verify"]).
type libraryState struct {
	context     LibraryVerificationContext
	inheritance InheritanceOverrideVerifier
	used        UsedLocalElements
	options     AnalysisOptions
	operations  TypeSystemOperations
}

func state(lib *libanalyzer.Library) *libraryState {
	if s, ok := lib.Data["verify"].(*libraryState); ok {
		return s
	}
	typeSystem := lib.Element.TypeSystem().(TypeSystemImpl)
	reporters := NewOrderedMap[LibraryFragmentImpl, DiagnosticReporter]()
	for _, f := range lib.Files {
		if f.Fragment != nil {
			reporters.Put(f.Fragment, f.Reporter)
		}
	}
	opts := options{lib.Options}
	s := &libraryState{
		context:     NewLibraryVerificationContext(NewConstructorFieldsVerifier(typeSystem), libraryKind{lib}),
		inheritance: NewInheritanceOverrideVerifier(typeSystem, inheritanceOf(lib), reporters),
		options:     opts,
		operations:  NewTypeSystemOperations(typeSystem, opts.StrictCasts()),
	}
	lib.Data["verify"] = s
	return s
}

func inheritanceOf(lib *libanalyzer.Library) InheritanceManager3 {
	return lib.Element.Internal().InheritanceManager()
}

// options adds what the verifiers read and libanalyzer.Options does not have.
type options struct{ libanalyzer.Options }

// SourceLanguageConstraint is AnalysisOptionsImpl.sourceLanguageConstraint: always >= 2.12.0.
func (options) SourceLanguageConstraint() VersionConstraint { return atLeast{NewVersion(2, 12, 0)} }

// atLeast is pub_semver's VersionConstraint.parse('>= x.y.z').
type atLeast struct{ min Version }

func (c atLeast) Allows(v Version) bool { return v.CompareTo(c.min) >= 0 }
func (c atLeast) String() string {
	return ">=" + strconv.Itoa(c.min.Major()) + "." + strconv.Itoa(c.min.Minor()) + "." + strconv.Itoa(c.min.Patch())
}

// libraryKind is the library's cycle: the library alone.
// ponytail: a library in an import cycle with others sees only itself; add the
// cycle's URIs when libanalyzer knows them.
type libraryKind struct{ lib *libanalyzer.Library }

func (k libraryKind) LibraryCycle() LibraryCycle { return k }
func (k libraryKind) LibraryUris() interface{ Has(uri string) bool } {
	return uriSet{k.lib.Element.Uri()}
}

type uriSet struct{ uri string }

func (s uriSet) Has(uri string) bool { return uri == s.uri }

// fileAnalysis is a libanalyzer.File as the verifiers' FileAnalysis.
type fileAnalysis struct{ f *libanalyzer.File }

func (a fileAnalysis) Unit() CompilationUnitImpl              { return a.f.Unit }
func (a fileAnalysis) Fragment() LibraryFragmentImpl          { return a.f.Fragment }
func (a fileAnalysis) DiagnosticReporter() DiagnosticReporter { return a.f.Reporter }
func (a fileAnalysis) ImportsTracking() ImportsTracking {
	if t, ok := any(a.f).(interface{ ImportsTracking() ImportsTracking }); ok {
		return t.ImportsTracking()
	}
	return nil
}

func fileStep(name string, order libanalyzer.Order, warning bool, run func(lib *libanalyzer.Library, f *libanalyzer.File)) {
	libanalyzer.Register(libanalyzer.Step{Name: name, Order: order, Warning: warning, File: func(lib *libanalyzer.Library, f *libanalyzer.File) {
		if f.Fragment != nil && lib.Element != nil {
			run(lib, f)
		}
	}})
}

func libraryStep(name string, order libanalyzer.Order, warning bool, run func(lib *libanalyzer.Library)) {
	libanalyzer.Register(libanalyzer.Step{Name: name, Order: order, Warning: warning, Library: func(lib *libanalyzer.Library) {
		if lib.Element != nil {
			run(lib)
		}
	}})
}

// importWarningBlockers are the codes of _hasDiagnosticReportedThatPreventsImportWarnings.
var importWarningBlockers = []diagnostic.DiagnosticCode{
	diagnostic.AmbiguousImport, diagnostic.ConstWithNonType, diagnostic.ExtendsNonClass, diagnostic.ImplementsNonClass,
	diagnostic.MixinOfNonClass, diagnostic.NewWithNonType, diagnostic.NotAType, diagnostic.PrefixIdentifierNotFollowedByDot,
	diagnostic.UndefinedClass, diagnostic.UndefinedFunction, diagnostic.UndefinedIdentifier,
	diagnostic.UndefinedPrefixedName, diagnostic.DeprecatedExportUse,
	diagnostic.UndefinedAnnotationCode, // before Dart 3.14
}

func init() { libanalyzer.RegisterProvider(registerSteps) }

func registerSteps() {
	fileStep("InheritanceOverrideVerifier", libanalyzer.OrderInheritanceOverrideVerifier, false, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		state(lib).inheritance.VerifyUnit(f.Unit, f.Reporter)
	})
	fileStep("ErrorVerifier", libanalyzer.OrderErrorVerifier, false, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		s := state(lib)
		v := NewErrorVerifier(f.Reporter, lib.Element, f.Fragment, lib.Element.TypeProvider().(TypeProviderImpl), inheritanceOf(lib), s.context, s.options, s.operations)
		f.Unit.Accept(v)
		if !before314() {
			VerifyJsInterop(f.Unit, f.Reporter)
		}
	})
	fileStep("FfiVerifier", libanalyzer.OrderFfiVerifier, false, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		f.Unit.Accept(NewFfiVerifier(lib.Element.TypeSystem().(TypeSystemImpl), f.Reporter, state(lib).options.StrictCasts()))
	})
	libraryStep("MemberDuplicateDefinitionVerifier", libanalyzer.OrderMemberDuplicateDefinitionVerifier, false, func(lib *libanalyzer.Library) {
		files := NewOrderedMap[FileState, FileAnalysis]()
		for _, f := range lib.Files {
			if f.Fragment != nil {
				files.Put(f, fileAnalysis{f})
			}
		}
		MemberDuplicateDefinitionVerifier_checkLibrary(files, inheritanceOf(lib), lib.Element, state(lib).context)
	})
	libraryStep("ConstructorFieldsVerifier", libanalyzer.OrderConstructorFieldsVerifier, false, func(lib *libanalyzer.Library) {
		state(lib).context.ConstructorFieldsVerifier().Report()
	})
	libraryStep("GatherUsedLocalElements", libanalyzer.OrderGatherUsedLocalElements, true, func(lib *libanalyzer.Library) {
		var parts []UsedLocalElements
		for _, f := range lib.Files {
			if f.Fragment == nil {
				continue
			}
			v := NewGatherUsedLocalElementsVisitor(lib.Element)
			f.Unit.Accept(v)
			parts = append(parts, v.UsedElements())
		}
		state(lib).used = NewUsedLocalElements_merge(parts)
	})
	fileStep("UnicodeTextVerifier", libanalyzer.OrderUnicodeTextVerifier, true, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		NewUnicodeTextVerifier(f.Reporter).Verify(f.Unit, f.Content)
	})
	fileStep("DeadCodeVerifier", libanalyzer.OrderDeadCodeVerifier, true, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		f.Unit.Accept(NewDeadCodeVerifier(f.Reporter, lib.Element))
	})
	fileStep("BestPracticesVerifier", libanalyzer.OrderBestPracticesVerifier, true, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		s := state(lib)
		packages, _ := lib.Data[pubPackagesKey].(*PubPackages)
		if packages == nil {
			packages = &PubPackages{}
			packages.Attach(lib)
		}
		pkg, inTest := packages.workspacePackage(f.Path)
		f.Unit.Accept(NewBestPracticesVerifier(f.Reporter, lib.Element.TypeProvider().(TypeProviderImpl), lib.Element, s.options, inTest, lib.Element.TypeSystem().(TypeSystemImpl), pkg))
	})
	fileStep("OverrideVerifier", libanalyzer.OrderOverrideVerifier, true, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		f.Unit.Accept(NewOverrideVerifier(f.Reporter))
	})
	fileStep("RedeclareVerifier", libanalyzer.OrderRedeclareVerifier, true, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		f.Unit.Accept(NewRedeclareVerifier(f.Reporter))
	})
	fileStep("TodoFinder", libanalyzer.OrderTodoFinder, true, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		NewTodoFinder(f.Reporter).FindIn(f.Unit)
	})
	fileStep("LanguageVersionOverrideVerifier", libanalyzer.OrderLanguageVersionOverrideVerify, true, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		NewLanguageVersionOverrideVerifier(f.Reporter).Verify(f.Unit)
	})
	fileStep("ImportsVerifier", libanalyzer.OrderImportsVerifier, true, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		a := fileAnalysis{f}
		if lib.HasDiagnostic(importWarningBlockers...) || a.ImportsTracking() == nil {
			return
		}
		v := NewImportsVerifier(a)
		v.AddImports(f.Unit)
		v.GenerateDuplicateExportWarnings(f.Reporter)
		v.GenerateDuplicateImportWarnings(f.Reporter)
		v.GenerateDuplicateShownHiddenNameWarnings(f.Reporter)
		v.GenerateUnusedImportWarnings(f.Reporter)
		v.GenerateUnusedShownNameHints(f.Reporter)
		v.GenerateUnnecessaryImportHints(f.Reporter)
	})
	fileStep("UnusedLocalElementsVerifier", libanalyzer.OrderUnusedLocalElementsVerifier, true, func(lib *libanalyzer.Library, f *libanalyzer.File) {
		f.Unit.Accept(NewUnusedLocalElementsVerifier(f.Reporter, state(lib).used, lib.Element))
	})
}

// pubPackage is the analyzer's PubPackage of a file: the nearest directory above
// it with a pubspec.yaml, named by the pubspec's name.
type pubPackage struct {
	root, name string
	packages   *PubPackages
}

const pubPackagesKey = "verify.pubPackages"

// PubPackages caches package lookups for one analysis run, including misses.
type PubPackages struct {
	dirs sync.Map // directory -> func() *pubPackage
}

// Attach shares the run's package lookups with the library's verifiers.
func (c *PubPackages) Attach(lib *libanalyzer.Library) {
	if lib.Data == nil {
		lib.Data = make(map[string]any)
	}
	lib.Data[pubPackagesKey] = c
}

func (c *PubPackages) find(dir string) *pubPackage {
	if p, ok := c.dirs.Load(dir); ok {
		return p.(func() *pubPackage)()
	}
	read := sync.OnceValue(func() *pubPackage {
		if data, err := os.ReadFile(filepath.Join(dir, "pubspec.yaml")); err == nil {
			p := &pubPackage{root: dir, packages: c}
			for _, line := range strings.Split(string(data), "\n") {
				if v, ok := strings.CutPrefix(line, "name:"); ok {
					p.name = strings.Trim(strings.TrimSpace(v), `"'`)
					break
				}
			}
			return p
		}
		if parent := filepath.Dir(dir); parent != dir {
			return c.find(parent)
		}
		return nil
	})
	p, _ := c.dirs.LoadOrStore(dir, read)
	return p.(func() *pubPackage)()
}

func under(dir, path string) bool { return strings.HasPrefix(path, dir+string(filepath.Separator)) }

func (p *pubPackage) Contains(source Source) bool {
	if rest, ok := strings.CutPrefix(source.Uri(), "package:"); ok {
		name, _, _ := strings.Cut(rest, "/")
		return name == p.name
	}
	if strings.HasPrefix(source.Uri(), "file:") {
		return p.packages.find(filepath.Dir(source.FullName())) != nil
	}
	return false
}

func (p *pubPackage) SourceIsInPublicApi(source Source) bool {
	lib := filepath.Join(p.root, "lib")
	return under(lib, source.FullName()) && !under(filepath.Join(lib, "src"), source.FullName())
}

func (p *pubPackage) isInTestDirectory(path string) bool {
	return project.InTestDirectory(p.root, p.name, path)
}

// workspacePackage is the file's package, nil (an untyped nil interface) without one.
func (c *PubPackages) workspacePackage(path string) (WorkspacePackage, bool) {
	p := c.find(filepath.Dir(path))
	if p == nil {
		return nil, false
	}
	return p, p.isInTestDirectory(path)
}
