package model

import (
	"strings"
	"sync"
	"unsafe"
)

// A PrefixScope looks names up in its imported libraries on demand instead of
// building maps of every imported name, which the analyzer's PrefixScope does in its
// constructor. Each name is merged from the imports in import order with the same
// rules as PrefixScope._addTo, so lookups, conflicts and deprecated-export bits are
// the same; results are cached per name so a MultiplyDefinedElement keeps its identity.

// exportIndex maps the export names of a library to their entries. It is built once
// per library and shared by every scope that imports it.
type exportIndex struct {
	entries    []ExportEntry
	byName     map[string]int32
	extensions []int32 // entries whose element is an extension, in entry order
}

func (this *libraryElementImplObj) exportIndexOf(factory LinkedElementFactory) *exportIndex {
	entries := this.f_exportEntries
	if idx := this.exportIdx.Load(); idx != nil && len(idx.entries) == len(entries) && unsafe.SliceData(idx.entries) == unsafe.SliceData(entries) {
		return idx
	}
	idx := &exportIndex{entries: entries, byName: make(map[string]int32, len(entries))}
	for i, entry := range entries {
		idx.byName[entry.Name()] = int32(i)
		if strings.HasSuffix(entry.Name(), "=") {
			continue
		}
		if rtIs[ExtensionElement](factory.ElementOfReference3(entry.Reference())) {
			idx.extensions = append(idx.extensions, int32(i))
		}
	}
	this.exportIdx.Store(idx)
	return idx
}

// MarkLinked records that the library's cycle has linked: its elements no longer
// change, and the metadata flags of its exports are cached, so reading them later
// gives what reading them now would. It computes what the first reader would store in the
// elements, because the cycles and libraries that read them run at the same time.
func MarkLinked(library LibraryElementImpl) {
	for _, c := range library.Children() {
		if i, ok := c.(InterfaceElementImpl); ok {
			_ = i.Constructors()
		}
		// A variable that got no type stores the invalid type when asked for it.
		if i, ok := c.(InstanceElementImpl); ok {
			for _, f := range i.Fields() {
				_ = f.Type()
			}
		}
	}
	for _, v := range library.TopLevelVariables() {
		_ = v.Type()
	}
	library.(*libraryElementImplObj).linked.Store(true)
}

type prefixScopeLazy struct {
	combinators [][]Combinator // per imported library
	// deprecated holds, per imported library whose cycle still linked when the scope
	// was made, the names that came from a deprecated export at that moment. The
	// analyzer's constructor copies the bits then, and resolving the export's
	// metadata later changes them. nil: the library had linked, read the bits live.
	deprecated []map[string]bool
	mu         sync.Mutex
	byName     map[string]*prefixLookup
	extOnce    sync.Once
}

type prefixLookup struct {
	getter, setter                     Element
	getterDeprecated, setterDeprecated bool
}

// deprecatedExportFlags reads the deprecated-export bit of every entry the analyzer's
// constructor would read while the imported library's cycle still links, so those
// metadata flags are cached, and the bits are kept, as at that moment. It returns
// nil for a library that has linked.
func (this *prefixScopeObj) deprecatedExportFlags(importedLibrary LibraryElementImpl, combinators []Combinator) map[string]bool {
	lib := importedLibrary.(*libraryElementImplObj)
	if lib.linked.Load() {
		return nil
	}
	flags := map[string]bool{}
	for _, entry := range lib.f_exportEntries {
		if entry.IsReExported() && CombinatorListExtension_allows(combinators, entry.Name()) && importedLibrary.IsFromDeprecatedExport(entry) {
			flags[entry.Name()] = true
		}
	}
	return flags
}

// noImported is the lookup of a name no import has. Callers only read it.
var noImported = &prefixLookup{}

func (this *prefixScopeObj) lookupImported(id string) *prefixLookup {
	if strings.HasSuffix(id, "=") {
		// The analyzer keys names by display name, which has no "=".
		return noImported
	}
	this.lazy.mu.Lock()
	defer this.lazy.mu.Unlock()
	if r, ok := this.lazy.byName[id]; ok {
		return r
	}
	r := &prefixLookup{}
	factory := this.self.LibraryElement().Session().(AnalysisSessionImpl).ElementFactory()
	for i, importedLibrary := range this.f__importedLibraries {
		idx := importedLibrary.(*libraryElementImplObj).exportIndexOf(factory)
		for _, name := range [2]string{id, id + "="} {
			at, ok := idx.byName[name]
			if !ok {
				continue
			}
			entry := idx.entries[at]
			if !CombinatorListExtension_allows(this.lazy.combinators[i], entry.Name()) {
				continue
			}
			var element Element = factory.ElementOfReference3(entry.Reference())
			if !this.self._shouldAdd(importedLibrary, element) {
				continue
			}
			isFromDeprecatedExport := this.lazy.deprecated[i][entry.Name()]
			if this.lazy.deprecated[i] == nil {
				isFromDeprecatedExport = importedLibrary.IsFromDeprecatedExport(entry)
			}
			if rtIs[SetterElement](element) {
				this.mergeInto(&r.setter, &r.setterDeprecated, element, isFromDeprecatedExport)
			} else {
				this.mergeInto(&r.getter, &r.getterDeprecated, element, isFromDeprecatedExport)
			}
		}
	}
	if this.lazy.byName == nil {
		this.lazy.byName = map[string]*prefixLookup{}
	}
	this.lazy.byName[id] = r
	return r
}

// mergeInto is PrefixScope._addTo for one name.
func (this *prefixScopeObj) mergeInto(slot *Element, deprecated *bool, element Element, isFromDeprecatedExport bool) {
	existing := *slot
	if existing == nil {
		*slot = element
		*deprecated = isFromDeprecatedExport
		return
	}
	if existing == element {
		if *deprecated && !isFromDeprecatedExport {
			*deprecated = false
		}
		return
	}
	*slot = this.self._merge(existing, element)
	*deprecated = false
}

func (this *prefixScopeObj) lazyExtensions() *rtOrderedSet[ExtensionElement] {
	this.lazy.extOnce.Do(func() {
		factory := this.self.LibraryElement().Session().(AnalysisSessionImpl).ElementFactory()
		for i, importedLibrary := range this.f__importedLibraries {
			idx := importedLibrary.(*libraryElementImplObj).exportIndexOf(factory)
			for _, at := range idx.extensions {
				entry := idx.entries[at]
				if !CombinatorListExtension_allows(this.lazy.combinators[i], entry.Name()) {
					continue
				}
				element := factory.ElementOfReference3(entry.Reference())
				if this.self._shouldAdd(importedLibrary, element) {
					this.f__extensions.Add(element.(ExtensionElement))
				}
			}
		}
	})
	return this.f__extensions
}
