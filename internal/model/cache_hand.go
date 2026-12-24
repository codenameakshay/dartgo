package model

import "sync/atomic"

// atomicSlot publishes a value with the field's ordinary zero value until its
// first store. A pointer keeps interface values of different dynamic types safe.
type atomicSlot[T any] struct{ value atomic.Pointer[T] }

func (s *atomicSlot[T]) Load() T {
	if p := s.value.Load(); p != nil {
		return *p
	}
	var zero T
	return zero
}

func (s *atomicSlot[T]) Store(v T) { s.value.Store(&v) }

// substBox and typeBox publish values computed once per immutable interface type, so warm lookups take no lock and allocate nothing.
type substBox struct{ s MapSubstitution }

type typeBox struct{ t TypeImpl }

func (this *typeProviderImplObj) EnumElement() ClassElement {
	this.enumElementOnce.Do(func() {
		this.f__coreLibrary.RecordGetDeclaredClass("Enum")
		this.f__enumElement = this.self._getClassElement(this.f__coreLibrary, "Enum")
	})
	return this.f__enumElement
}

func (this *typeProviderImplObj) EnumType() InterfaceType {
	this.enumTypeOnce.Do(func() {
		if elem := rtAsNil[ClassElementImpl](this.self.EnumElement()); elem != nil {
			this.f__enumType = elem.InstantiateImpl(NullabilitySuffix_none, nil)
		}
	})
	return this.f__enumType
}

func (this *libraryFragmentScopeObj) AccessibleExtensions() []ExtensionElement {
	if cached := this.extensionsF.Load(); cached != nil {
		return *cached
	}
	extensions := rtNewOrderedSet[ExtensionElement]()
	extensions.AddAll(this.f_fragment.Library().LibraryDeclarations().Extensions())
	extensions.AddAll(this.f_noPrefixScope._extensions().Items())
	for _, prefix := range this.f__prefixElements.Values() {
		extensions.AddAll(prefix.Scope().(PrefixScope)._extensions().Items())
	}
	if this.f_parent != nil {
		extensions.AddAll(this.f_parent.AccessibleExtensions())
	}
	result := extensions.Items()
	this.extensionsF.CompareAndSwap(nil, &result)
	return *this.extensionsF.Load()
}

func (this *interfaceElementImplObj) ThisType() DartType {
	if b := this.thisTypeF.Load(); b != nil {
		return b.t
	}
	params := this.self.TypeParameters()
	args := make([]TypeImpl, len(params))
	for i, param := range params {
		args[i] = param.Instantiate(NullabilitySuffix_none).(TypeImpl)
	}
	t := this.self.InstantiateImpl(NullabilitySuffix_none, args)
	this.thisTypeF.CompareAndSwap(nil, &typeBox{t})
	return this.thisTypeF.Load().t
}

func (this *interfaceElementImplObj) InstantiateImpl(suffix NullabilitySuffix, args []TypeImpl) InterfaceTypeImpl {
	if len(args) != 0 || suffix == NullabilitySuffix_star {
		return NewInterfaceTypeImpl(nil, this.self, suffix, args)
	}
	slot := &this.instancesF[suffix]
	if b := slot.Load(); b != nil {
		return b.t.(InterfaceTypeImpl)
	}
	t := NewInterfaceTypeImpl(nil, this.self, suffix, args)
	slot.CompareAndSwap(nil, &typeBox{t})
	return slot.Load().t.(InterfaceTypeImpl)
}

type substCached interface {
	substCache() *atomic.Pointer[substBox]
}

func (this *interfaceTypeImplObj) substCache() *atomic.Pointer[substBox] { return &this.substCacheF }

func Substitution_fromInterfaceType(type_ InterfaceType) MapSubstitution {
	if len(type_.TypeArguments()) == 0 {
		return _NullSubstitution_instance
	}
	c, ok := type_.(substCached)
	if ok {
		if b := c.substCache().Load(); b != nil {
			return b.s
		}
	}
	s := Substitution_fromPairs2(type_.Element().(InterfaceElement).TypeParameters(), type_.TypeArguments())
	if ok {
		c.substCache().CompareAndSwap(nil, &substBox{s})
	}
	return s
}

func (this *interfaceTypeImplObj) WithNullability(nullabilitySuffix NullabilitySuffix) TypeImpl {
	if this.self.NullabilitySuffix() == nullabilitySuffix {
		return this.self
	}
	slot := &this.nullVariantsF[nullabilitySuffix]
	if b := slot.Load(); b != nil {
		return b.t
	}
	t := NewInterfaceTypeImpl(func() InstantiatedTypeAliasElementImpl {
		if a := this.f_alias; a != nil {
			return a.WithNullability(nullabilitySuffix)
		}
		return nil
	}(), this.f_element, nullabilitySuffix, this.f_typeArguments)
	slot.CompareAndSwap(nil, &typeBox{t})
	return slot.Load().t
}

type listBox struct{ l []InterfaceType }

type frozenFlagged interface {
	frozenFlag() *atomic.Bool
}

func (this *libraryElementImplObj) frozenFlag() *atomic.Bool { return &this.frozenF }

// IsLinked reports whether the linker made element. Analyzing a library makes more elements
// for its local declarations, after Freeze and so with higher ids.
func IsLinked(element ElementImpl) bool {
	lib, ok := element.Library().(*libraryElementImplObj)
	return ok && lib.frozenF.Load() && element.Id() < lib.frozenBelow
}

// KeepsLinked reports whether element must keep the value the linker gave it, because other
// libraries read it at the same time. If analysis has another value, which same tells, what
// the libraries see depends on their order: that marks the library for a second analysis.
func KeepsLinked(element ElementImpl, same func() bool) bool {
	if !IsLinked(element) {
		return false
	}
	if !same() {
		MarkOrderSensitive(element)
	}
	return true
}

// MarkOrderSensitive records that analyzing element's library changes what libraries that
// are analyzed after it see.
func MarkOrderSensitive(element ElementImpl) {
	element.Library().(*libraryElementImplObj).orderF.Store(true)
}

// IsOrderSensitive reports whether library was marked by MarkOrderSensitive.
func IsOrderSensitive(library LibraryElementImpl) bool {
	return library.(*libraryElementImplObj).orderF.Load()
}

// SameType reports whether a and b are equal, or both nil.
func SameType(a, b DartType) bool {
	a, b = rtAsNil[DartType](a), rtAsNil[DartType](b)
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(b)
}

// GoroutineID identifies the goroutine that analyzes a library.
func GoroutineID() uint64 { return goroutineID() }

// Results derived from an element are cached on the type only once the element's library is frozen: before that the element may still change.
func (this *interfaceTypeImplObj) elementFrozen() bool {
	lib, ok := this.f_element.Library().(frozenFlagged)
	return ok && lib.frozenFlag().Load()
}

func (this *interfaceTypeImplObj) Superclass() InterfaceType {
	if b := this.superclassF.Load(); b != nil {
		if b.t == nil {
			return nil
		}
		return b.t.(InterfaceType)
	}
	supertype := rtAsNil[InterfaceTypeImpl](this.f_element.Supertype())
	var result TypeImpl
	if supertype != nil {
		result = Substitution_fromInterfaceType(this.self).MapInterfaceType(supertype).WithNullability(this.f_nullabilitySuffix)
	}
	if this.elementFrozen() {
		this.superclassF.CompareAndSwap(nil, &typeBox{result})
	}
	if result == nil {
		return nil
	}
	return result.(InterfaceTypeImpl)
}

func (this *interfaceTypeImplObj) cachedSuperTypes(slot *atomic.Pointer[listBox], defined func() []InterfaceTypeImpl) []InterfaceType {
	if b := slot.Load(); b != nil {
		return b.l
	}
	l := rtClip(rtConvSlice[InterfaceType, InterfaceTypeImpl](this.self._instantiateSuperTypes(defined())))
	if this.elementFrozen() {
		slot.CompareAndSwap(nil, &listBox{l})
	}
	return l
}

func (this *interfaceTypeImplObj) Interfaces() []InterfaceType {
	return this.cachedSuperTypes(&this.interfacesF, func() []InterfaceTypeImpl {
		return rtConvSlice[InterfaceTypeImpl, InterfaceType](this.f_element.Interfaces())
	})
}

func (this *interfaceTypeImplObj) Mixins() []InterfaceType {
	return this.cachedSuperTypes(&this.mixinsF, func() []InterfaceTypeImpl {
		return rtConvSlice[InterfaceTypeImpl, InterfaceType](this.f_element.Mixins())
	})
}

// Each Dart isolate has its own recursion counter. Go callers share a type
// system, so concurrent operations must not consume each other's depth budget.
func (this *typeSystemImplObj) EnterTypeOperation() bool {
	id := goroutineID()
	this.operationMu.Lock()
	if this.operationDepth == nil {
		this.operationDepth = make(map[uint64]int)
	}
	depth := this.operationDepth[id] + 1
	this.operationDepth[id] = depth
	this.operationMu.Unlock()
	if depth > TypeSystemImpl__maxTypeOperationDepth {
		panic(NewTypeOperationDepthLimitExceeded())
	}
	return depth == 1
}

func (this *typeSystemImplObj) ExitTypeOperation() {
	id := goroutineID()
	this.operationMu.Lock()
	defer this.operationMu.Unlock()
	if depth := this.operationDepth[id] - 1; depth > 0 {
		this.operationDepth[id] = depth
	} else {
		delete(this.operationDepth, id)
	}
}
