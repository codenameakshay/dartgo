package model

import (
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// Members of the element model that the translator cannot express: they depend
// on the lazy summary reader, the AST or the constant evaluator, which linking
// replaces. Each keeps the analyzer's name and result type.

func (this *elementImplObj) SinceSdkVersion() Version {
	this.sinceOnce.Do(func() { this.since = sinceSdkVersionCompute(this.self) })
	return this.since
}

var sinceAsLanguageVersion = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\d+\.\d+$`) })

func sinceSdkVersionCompute(element Element) Version {
	lib := element.Library()
	if lib == nil || !strings.HasPrefix(lib.Uri(), "dart:") {
		return nil
	}
	if p, ok := element.(FormalParameterElement); ok && p.IsRequired() {
		return nil
	}
	specified := sinceSpecifiedVersion(element)
	if enclosing := element.EnclosingElement(); enclosing != nil {
		return sinceMaxWith(specified, enclosing.(interface{ SinceSdkVersion() Version }).SinceSdkVersion())
	}
	return specified
}

func sinceParseVersion(text string) Version {
	if sinceAsLanguageVersion().MatchString(text) {
		text += ".0"
	}
	parts := strings.SplitN(strings.SplitN(text, "-", 2)[0], ".", 4)
	if len(parts) != 3 {
		return nil
	}
	var n [3]int
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 {
			return nil
		}
		n[i] = v
	}
	return NewVersion(n[0], n[1], n[2])
}

func sinceSpecifiedVersion(element Element) Version {
	var result Version
	for _, a := range element.Metadata().Annotations() {
		annotation, ok := a.(ElementAnnotationImpl)
		if !ok || !annotation.IsDartInternalSince() {
			continue
		}
		if text, ok := annotation.AnnotationAst().SingleStringArgument(); ok {
			if v := sinceParseVersion(text); v != nil {
				result = sinceMaxWith(result, v)
			}
		}
	}
	return result
}

func sinceMaxWith(a, b Version) Version {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	case a.OpGe(b):
		return a
	}
	return b
}

func (this *elementAnnotationImplObj) ConstantEvaluationErrors() []Diagnostic { return nil }

func (this *elementAnnotationImplObj) AdditionalErrors() []Diagnostic { return nil }

func InstanceScope__isStatic(element Element) bool {
	switch e := element.(type) {
	case PropertyAccessorElement:
		return e.IsStatic()
	case MethodElement:
		return e.IsStatic()
	}
	return false
}

// SyntheticSuperInvocationFactory builds the `super(...)` constructor
// initializer of a mixin application constructor; internal/ast sets it.
var SyntheticSuperInvocationFactory func(superConstructor InternalConstructorElement, parameters []FormalParameterElementImpl) ConstructorInitializer

func (this *classFragmentImplObj) _buildMixinAppConstructors() {}

func (this *classElementImplObj) _buildMixinAppConstructors() {
	if !this.self.IsMixinApplication() {
		return
	}
	if this.self.Library().(*libraryElementImplObj).linked.Load() {
		return // MarkLinked asked for them: there are none
	}
	superType := this.self.Supertype()
	if superType == nil {
		this.f__constructors = []ConstructorElementImpl{}
		return
	}
	this.f__constructors = []ConstructorElementImpl{}
	var superConstructors []InternalConstructorElement
	for _, c := range superType.Constructors() {
		if c.IsAccessibleIn(this.self.Library()) && c.IsGenerative() {
			superConstructors = append(superConstructors, c.(InternalConstructorElement))
		}
	}
	typeHasInstanceVariables := func(t InterfaceTypeImpl) bool {
		for _, f := range t.Element().(InterfaceElementImpl).Fields() {
			if !f.IsStatic() && f.IsOriginDeclaration() {
				return true
			}
		}
		return false
	}
	var result []ConstructorElementImpl
	for _, superConstructor := range superConstructors {
		name := "new"
		if n := superConstructor.Name(); n != nil {
			name = *n
		}
		fragment := NewConstructorFragmentImpl(name)
		fragment.SetIsOriginMixinApplication(true)
		fragment.SetTypeName(this.self.Name())
		isConst := superConstructor.IsConst()
		for _, m := range this.self.Mixins() {
			if typeHasInstanceVariables(m.(InterfaceTypeImpl)) {
				isConst = false
			}
		}
		fragment.SetIsConst(isConst)
		fragment.SetEnclosingFragment(this.self._firstFragment())
		element := NewConstructorElementImpl(fragment, &name, this.self.Reference().(MemberContainerReference).GetOrCreateConstructor(name))
		element.SetHasEnclosingTypeParameterReference(len(this.self.TypeParameters()) > 0)
		element.SetSuperConstructor(superConstructor)
		var fragments []FormalParameterFragmentImpl
		var elements []FormalParameterElementImpl
		for _, sp := range superConstructor.FormalParameters() {
			pf := NewFormalParameterFragmentImpl(nil, sp.Name(), nil, sp.(InternalFormalParameterElement).ParameterKind())
			pf.SetConstantInitializer(sp.BaseElement().(FormalParameterElementImpl)._firstFragment().(FormalParameterFragmentImpl).ConstantInitializer())
			pf.SetIsConst(sp.IsConst())
			pf.SetIsFinal(sp.IsFinal())
			pf.SetIsOriginMixinApplicationClassConstructor(true)
			fragments = append(fragments, pf)
			pe := NewFormalParameterElementImpl(pf, nil)
			pe.set_type(sp.Type().(TypeImpl))
			elements = append(elements, pe)
		}
		fragment.SetFormalParameters(fragments)
		if SyntheticSuperInvocationFactory != nil {
			fragment.SetConstantInitializers([]ConstructorInitializer{SyntheticSuperInvocationFactory(superConstructor, elements)})
		}
		result = append(result, element)
	}
	this.f__constructors = result
	var first []ConstructorFragmentImpl
	for _, e := range result {
		first = append(first, e._firstFragment().(ConstructorFragmentImpl))
	}
	this.self._firstFragment().(ClassFragmentImpl).SetConstructors(first)
}
func NewRecordingExportNamespace(base Namespace, owner LibraryElementImpl) Namespace { return base }

func FormalParameterFragmentImpl__linkFragments[T FragmentImpl](fragments []T, getFragments func(T) []FormalParameterFragmentImpl) {
	first := getFragments(fragments[0])
	length := len(first)
	previous := fragments[0]
	for _, current := range fragments[1:] {
		previousFragments := getFragments(previous)
		currentFragments := getFragments(current)
		index := 0
		for index < len(previousFragments) && previousFragments[index].IsPositional() {
			previousFragments[index].AddFragment(currentFragments[index])
			index++
		}
		named := map[string][]FormalParameterFragmentImpl{}
		for i := index; i < length; i++ {
			f := currentFragments[i]
			name := ""
			if n := f.Name(); n != nil {
				name = *n
			}
			named[name] = append(named[name], f)
		}
		for i := index; i < length; i++ {
			p := previousFragments[i]
			name := ""
			if n := p.Name(); n != nil {
				name = *n
			}
			c := named[name][0]
			named[name] = named[name][1:]
			p.AddFragment(c)
		}
		previous = current
	}
	for _, fp := range first {
		fp.InitElement()
	}
}

// Freeze computes the lazily derived state of a library so that readers on
// other goroutines only read it. The linker calls it once per library, after
// the library's elements are complete.
// Built with -tags dartgo_debug, a setter called on an element of a frozen library panics.
func Freeze(library LibraryElementImpl) {
	if library.(frozenFlagged).frozenFlag().Load() {
		return
	}
	defer library.(frozenFlagged).frozenFlag().Store(true)
	defer func() { library.(*libraryElementImplObj).frozenBelow = rtAddInt(&FragmentImpl__NEXT_ID, 0) }()
	defer rtMarkFrozen(library)
	_ = library.PublicNamespace()
	_ = library.ExportNamespace()
	if library.LoadLibraryProvider() != nil {
		_ = library.LoadLibraryFunction()
	}
	for _, c := range library.Children() {
		if i, ok := c.(InterfaceElementImpl); ok {
			_ = i.ThisType()
		}
	}
}

// _getHierarchy computes the interface hierarchy of an element once. The linker
// removes class hierarchy cycles, so no placeholder is needed; the first
// computed result is published and every caller uses that one.
func (this *classHierarchyObj) _getHierarchy(element InterfaceElementImpl) _Hierarchy {
	return this.getHierarchyIn(element, map[InterfaceElementImpl]bool{})
}

func (this *classHierarchyObj) getHierarchyIn(element InterfaceElementImpl, inProgress map[InterfaceElementImpl]bool) _Hierarchy {
	if inProgress[element] {
		return new_Hierarchy([]ClassHierarchyError{}, []InterfaceTypeImpl{})
	}
	this.mu.RLock()
	h := this.f__map.Get(element)
	this.mu.RUnlock()
	if h != nil {
		return h
	}
	inProgress[element] = true
	defer delete(inProgress, element)
	hierarchy := new_Hierarchy([]ClassHierarchyError{}, []InterfaceTypeImpl{})
	typeSystem := element.Library().(LibraryElementImpl).TypeSystem().(TypeSystemImpl)
	interfacesMerger := NewInterfacesMerger(typeSystem)
	appendType := func(type_ InterfaceTypeImpl) {
		if type_ == nil {
			return
		}
		interfacesMerger.Add(type_)
		substitution := Substitution_fromInterfaceType(type_)
		for _, rawInterface := range this.getHierarchyIn(type_.Element().(InterfaceElementImpl), inProgress).Interfaces() {
			interfacesMerger.Add(substitution.MapInterfaceType(rawInterface))
		}
	}
	appendType(rtAsNil[InterfaceTypeImpl](element.Supertype()))
	if m, ok := element.(MixinElementImpl); ok {
		for _, t := range m.SuperclassConstraints() {
			appendType(t.(InterfaceTypeImpl))
		}
	}
	for _, t := range element.Interfaces() {
		appendType(t.(InterfaceTypeImpl))
	}
	for _, t := range element.Mixins() {
		appendType(t.(InterfaceTypeImpl))
	}
	var errors []ClassHierarchyError
	var interfaces []InterfaceTypeImpl
	for _, collector := range interfacesMerger._map().Values() {
		if e := collector._error(); e != nil {
			errors = append(errors, e)
		}
		interfaces = append(interfaces, collector.Type())
	}
	hierarchy.SetErrors(errors)
	hierarchy.SetInterfaces(interfaces)
	this.mu.Lock()
	defer this.mu.Unlock()
	if existing := this.f__map.Get(element); existing != nil {
		return existing
	}
	this.f__map.Put(element, hierarchy)
	return hierarchy
}

func (this *classHierarchyObj) RemoveOfLibraries(uriSet *rtOrderedSet[string]) {
	var removed []InterfaceElementImpl
	this.mu.Lock()
	for _, element := range this.f__map.Keys() {
		if uriSet.Has(element.Library().(LibraryElementImpl).Uri()) {
			removed = append(removed, element)
			this.f__map.Remove(element)
		}
	}
	this.mu.Unlock()
	for _, element := range removed {
		element.ResetCachedAllSupertypes()
	}
}

func (this *inheritanceManager3Obj) RemoveOfLibraries(uriSet *rtOrderedSet[string]) {
	this.mu.Lock()
	defer this.mu.Unlock()
	for _, element := range this.f__interfaces.Keys() {
		if uriSet.Has(element.Library().(LibraryElementImpl).Uri()) {
			this.f__interfaces.Remove(element)
			element.(imCached).imCache().Store(nil)
		}
	}
}

func (this *inheritanceManager3Obj) GetInheritedMap(element InterfaceElement) *rtHashMap[Name, InternalExecutableElement] {
	el := element.(InterfaceElementImpl)
	iface := this.self.GetInterface(el).(*interfaceObj)
	iface.inheritedOnce.Do(func() {
		m := rtNewHashMap[Name, InternalExecutableElement]()
		candidates := iface.Overridden()
		if _, ok := el.(ExtensionTypeElementImpl); ok {
			candidates = iface.Redeclared()
		}
		this.self._findMostSpecificFromNamedCandidates(el, m, candidates)
		iface.SetInheritedMap(m)
	})
	return iface.InheritedMap()
}

func (this *inheritanceManager3Obj) _getInterface(element InterfaceElement) Interface {
	el := element.(InterfaceElementImpl)
	// A manager keeps returning the interface it already handed out, so its own
	// cache comes before the published one.
	cache := el.(imCached).imCache()
	if e := cache.Load(); e != nil && e.mgr == this.id {
		return e.r
	}
	this.mu.RLock()
	r := this.f__interfaces.Get(el)
	this.mu.RUnlock()
	if r != nil {
		return r
	}
	final := el.(imCached).finalInterface()
	if e := final.Load(); e != nil {
		return e.r
	}
	g := goroutineID()
	this.mu.Lock()
	if this.inflight == nil {
		this.inflight = map[uint64]map[InterfaceElementImpl]bool{}
	}
	if this.inflight[g] == nil {
		this.inflight[g] = map[InterfaceElementImpl]bool{}
	}
	if this.inflight[g][el] {
		this.mu.Unlock()
		return Interface__empty
	}
	this.inflight[g][el] = true
	this.mu.Unlock()
	defer func() {
		this.mu.Lock()
		delete(this.inflight[g], el)
		if len(this.inflight[g]) == 0 {
			delete(this.inflight, g)
		}
		this.mu.Unlock()
	}()
	switch e := el.(type) {
	case ExtensionTypeElementImpl:
		r = this.self._getInterfaceExtensionType(e)
	case MixinElementImpl:
		r = this.self._getInterfaceMixin(e)
	default:
		r = this.self._getInterfaceClass(el)
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	if existing := this.f__interfaces.Get(el); existing != nil {
		return existing
	}
	if el.Library().(*libraryElementImplObj).linked.Load() {
		// The element's cycle has linked, so every manager computes the same
		// interface: later cycles and the analysis share this one. A manager
		// that loses the race to publish takes the winner's.
		if !final.CompareAndSwap(nil, &imEntry{r: r}) {
			r = final.Load().r
		}
	}
	this.f__interfaces.Put(el, r)
	cache.Store(&imEntry{mgr: this.id, r: r})
	return r
}

// AllSupertypes publishes the converted slice once: callers share it and must not modify it.
func (this *interfaceElementImplObj) AllSupertypes() []InterfaceType {
	if c := this.allSupertypesIface.Load(); c != nil {
		return *c
	}
	impl := this.self.Library().(LibraryElementImpl).Internal().ClassHierarchy().ImplementedInterfaces(this.self)
	conv := rtClip(rtConvSlice[InterfaceType, InterfaceTypeImpl](impl))
	if conv == nil {
		conv = []InterfaceType{}
	}
	if this.allSupertypesIface.CompareAndSwap(nil, &conv) {
		return conv
	}
	return *this.allSupertypesIface.Load()
}

func (this *interfaceElementImplObj) ResetCachedAllSupertypes() {
	this.allSupertypesIface.Store(nil)
}

// imEntry is the interface an inheritance manager computed for one element, published on the element so warm lookups take no lock and hash nothing.
// mgr is the manager's id, not a pointer: elements in a shared link store outlive
// the request whose manager cached on them, and a pointer would keep that manager
// and everything it reaches alive. 0 is no manager (a published final interface).
type imEntry struct {
	mgr uint64
	r   Interface
}

// inheritanceManager3IDs numbers the managers from 1, so imEntry.mgr never matches
// a manager that did not cache it, even after the old one is collected.
var inheritanceManager3IDs atomic.Uint64

type imCached interface {
	imCache() *atomic.Pointer[imEntry]
	finalInterface() *atomic.Pointer[imEntry]
}

func (this *interfaceElementImplObj) imCache() *atomic.Pointer[imEntry] { return &this.imCacheF }
func (this *interfaceElementImplObj) finalInterface() *atomic.Pointer[imEntry] {
	return &this.finalInterfaceF
}
