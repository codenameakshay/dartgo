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
// gives what reading them now would.
func MarkLinked(library LibraryElementImpl) {
	library.(*libraryElementImplObj).linked.Store(true)
}

type prefixScopeLazy struct {
	combinators [][]Combinator // per imported library
	mu          sync.Mutex
	byName      map[string]*prefixLookup
	extOnce     sync.Once
}

type prefixLookup struct {
	getter, setter                     Element
	getterDeprecated, setterDeprecated bool
}

// forceDeprecatedExportFlags reads the deprecated-export bit of every entry the
// analyzer's constructor would read while the imported library's cycle still links,
// so those metadata flags are cached at the same moment as before.
func (this *prefixScopeObj) forceDeprecatedExportFlags(importedLibrary LibraryElementImpl, combinators []Combinator) {
	lib := importedLibrary.(*libraryElementImplObj)
	if lib.linked.Load() {
		return
	}
	for _, entry := range lib.f_exportEntries {
		if entry.IsReExported() && CombinatorListExtension_allows(combinators, entry.Name()) {
			importedLibrary.IsFromDeprecatedExport(entry)
		}
	}
}

func (this *prefixScopeObj) lookupImported(id string) *prefixLookup {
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
			isFromDeprecatedExport := importedLibrary.IsFromDeprecatedExport(entry)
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
