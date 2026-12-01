package link

import (
	"hash/fnv"
	"maps"

	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// Factory is the analyzer's LinkedElementFactory for libraries linked from source.
// The library references of every library are declared before cycles link at once
// (DeclareLibraries), so the root map is only read while cycles run; a cycle reads the
// elements of other cycles only after they have finished.
type Factory struct {
	context *analysisContext
	session *analysisSession
	root    RootReference
}

type analysisContext struct {
	declared     map[string]string
	typeProvider TypeProviderImpl
	typeSystem   TypeSystemImpl
}

func (c *analysisContext) DeclaredVariables() DeclaredVariables { return c.declared }
func (c *analysisContext) SourceFactory() SourceFactory         { return nil }

type analysisSession struct {
	classHierarchy ClassHierarchy
	inheritance    InheritanceManager3
	factory        *Factory
}

func (s *analysisSession) ClassHierarchy() ClassHierarchy          { return s.classHierarchy }
func (s *analysisSession) InheritanceManager() InheritanceManager3 { return s.inheritance }
func (s *analysisSession) ElementFactory() LinkedElementFactory    { return s.factory }

// NewFactory makes an empty factory for a context with the declared variables.
func NewFactory(declared map[string]string) *Factory {
	return newFactory(&analysisContext{declared: maps.Clone(declared)}, NewRootReference())
}

func newFactory(context *analysisContext, root RootReference) *Factory {
	f := &Factory{context: context, root: root}
	f.session = &analysisSession{classHierarchy: NewLinkClassHierarchy(), inheritance: NewInheritanceManager3(), factory: f}
	return f
}

// DeclareLibraries creates the library references up front, before cycles link
// concurrently.
func (f *Factory) DeclareLibraries(libs []*libgraph.File) {
	for _, lib := range libs {
		f.root.GetOrCreateLibrary(lib.URIString())
	}
}

func (f *Factory) removeFailedLibraries(failed map[string]struct{}) {
	if len(failed) == 0 {
		return
	}
	for uri := range failed {
		f.root.RemoveLibrary(uri)
	}
	set := OrderedSetFromGo(failed)
	f.session.ClassHierarchy().RemoveOfLibraries(set)
	f.session.InheritanceManager().RemoveOfLibraries(set)
}

func (f *Factory) AnalysisContext() AnalysisContext     { return f.context }
func (f *Factory) AnalysisSession() AnalysisSessionImpl { return f.session }
func (f *Factory) RootReference() RootReference         { return f.root }

func (f *Factory) ElementOfReference3(reference Reference) ElementImpl {
	if e := reference.Element(); e != nil {
		return e
	}
	panic("link: no element for reference " + reference.String())
}

func (f *Factory) LibraryOfUri2(uri string) LibraryElementImpl {
	if ref := f.root.LibraryIfExists(uri); ref != nil {
		if e, ok := ref.Element().(LibraryElementImpl); ok && e != nil {
			return e
		}
	}
	panic("link: missing library " + uri)
}

func (f *Factory) DartCoreElement() LibraryElementImpl  { return f.LibraryOfUri2("dart:core") }
func (f *Factory) DartAsyncElement() LibraryElementImpl { return f.LibraryOfUri2("dart:async") }

func (f *Factory) CreateTypeProviders(dartCore, dartAsync LibraryElementImpl) {
	if f.context.typeProvider != nil {
		return
	}
	f.context.typeProvider = NewTypeProviderImpl(dartAsync, dartCore)
	f.context.typeSystem = NewTypeSystemImpl(f.context.typeProvider)
	for _, ref := range f.root.Children() {
		if lib, ok := ref.Element().(LibraryElementImpl); ok && lib != nil && !lib.HasTypeProviderSystemSet() {
			f.SetLibraryTypeSystem(lib)
		}
	}
}

func (f *Factory) SetLibraryTypeSystem(library LibraryElementImpl) {
	if f.context.typeProvider == nil {
		return
	}
	library.SetTypeProvider(f.context.typeProvider)
	library.SetTypeSystem(f.context.typeSystem)
	library.SetHasTypeProviderSystemSet(true)
}

// fileSource is the Source of a file: its canonical URI and its path.
type fileSource struct{ uri, path string }

func sourceOf(f *libgraph.File) Source { return fileSource{f.URIString(), f.Path} }

func (s fileSource) Uri() string      { return s.uri }
func (s fileSource) FullName() string { return s.path }
func (s fileSource) Hash() int {
	h := fnv.New64a()
	h.Write([]byte(s.uri))
	return int(h.Sum64() >> 1)
}

func languageVersion(v features.LibraryLanguageVersion) LibraryLanguageVersion {
	var override Version
	if o := v.Override; o != nil {
		override = NewVersion(o.Major, o.Minor, 0)
	}
	return NewLibraryLanguageVersion(override, NewVersion(v.Package.Major, v.Package.Minor, 0))
}
