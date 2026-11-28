//go:build wip

package link

import (
	"strings"

	. "github.com/codenameakshay/dartgo/internal/model"
)

// fieldPromotability is _FieldPromotability (library_builder.dart) over the
// shared FieldPromotability algorithm (_fe_analyzer_shared field_promotability.dart),
// specialized to the element model.
type fieldPromotability struct {
	builder *libraryBuilderObj
	enabled bool

	infoNames     []string
	info          map[string]*nonPromotabilityInfo
	interfaceSets map[InterfaceElementImpl]*nameSet
	implSets      map[InterfaceElementImpl]*nameSet
	concrete      []InterfaceElementImpl

	potentiallyPromotable []FieldElementImpl
}

type nonPromotabilityInfo struct {
	fields     []FieldElement
	getters    []PropertyAccessorElement
	nsmClasses []InterfaceElement
}

func (p *fieldPromotability) fieldInfo(name string) *nonPromotabilityInfo {
	if i, ok := p.info[name]; ok {
		return i
	}
	i := &nonPromotabilityInfo{}
	p.info[name] = i
	p.infoNames = append(p.infoNames, name)
	return i
}

// nameSet is an insertion-ordered set of names, like a Dart Set.
type nameSet struct {
	order []string
	has   map[string]bool
}

func (n *nameSet) add(name string) {
	if !n.has[name] {
		n.has[name] = true
		n.order = append(n.order, name)
	}
}

func names(m map[InterfaceElementImpl]*nameSet, c InterfaceElementImpl) *nameSet {
	if s, ok := m[c]; ok {
		return s
	}
	s := &nameSet{has: map[string]bool{}}
	m[c] = s
	return s
}

func (p *fieldPromotability) addClass(c InterfaceElementImpl, isAbstract bool) {
	names(p.interfaceSets, c)
	names(p.implSets, c)
	if !isAbstract {
		p.concrete = append(p.concrete, c)
	}
}

// addField and addGetter report whether the property may be promotable (no
// PropertyNonPromotabilityReason).
func (p *fieldPromotability) addField(c InterfaceElementImpl, field FieldElementImpl, name string, isAbstract, isExternal, isFinal bool) bool {
	if !strings.HasPrefix(name, "_") {
		return false
	}
	names(p.interfaceSets, c).add(name)
	if !isAbstract {
		names(p.implSets, c).add(name)
	}
	if isExternal || !isFinal {
		i := p.fieldInfo(name)
		i.fields = append(i.fields, field)
		return false
	}
	return true
}

func (p *fieldPromotability) addGetter(c InterfaceElementImpl, getter GetterElementImpl, name string, isAbstract bool) bool {
	if !strings.HasPrefix(name, "_") {
		return false
	}
	names(p.interfaceSets, c).add(name)
	if isAbstract {
		return true
	}
	names(p.implSets, c).add(name)
	i := p.fieldInfo(name)
	i.getters = append(i.getters, getter)
	return false
}

func superclasses(c InterfaceElementImpl, ignoreImplements bool) []InterfaceElementImpl {
	var result []InterfaceElementImpl
	if s := rtAsNil[InterfaceTypeImpl](c.Supertype()); s != nil {
		result = append(result, s.Element().(InterfaceElementImpl))
	}
	for _, m := range c.Mixins() {
		result = append(result, m.Element().(InterfaceElementImpl))
	}
	if !ignoreImplements {
		for _, i := range c.Interfaces() {
			result = append(result, i.Element().(InterfaceElementImpl))
		}
		if mixin, ok := c.(MixinElementImpl); ok {
			for _, s := range mixin.SuperclassConstraints() {
				result = append(result, s.Element().(InterfaceElementImpl))
			}
		}
	}
	return result
}

// transitiveNames is _Node._transitiveNames as _ClassHierarchyWalker computes it:
// a class's direct names, then the transitive names of its superclasses in order.
// Inside a cycle of classes the order can differ from the SCC walk; such
// hierarchies are compile errors.
func transitiveNames(c InterfaceElementImpl, sets map[InterfaceElementImpl]*nameSet, memo map[InterfaceElementImpl]*nameSet, ignoreImplements bool) *nameSet {
	if s, ok := memo[c]; ok {
		return s
	}
	out := &nameSet{has: map[string]bool{}}
	memo[c] = out
	for _, name := range names(sets, c).order {
		out.add(name)
	}
	for _, s := range superclasses(c, ignoreImplements) {
		for _, name := range transitiveNames(s, sets, memo, ignoreImplements).order {
			out.add(name)
		}
	}
	return out
}

func (p *fieldPromotability) handleMembers(c InterfaceElementImpl) {
	for _, f := range c.Fields() {
		field := f.(FieldElementImpl)
		if field.IsStatic() || field.IsOriginGetterSetter() || field.Name() == nil {
			continue
		}
		if p.addField(c, field, *field.Name(), field.IsAbstract(), field.IsExternal(), field.IsFinal()) && p.enabled {
			p.potentiallyPromotable = append(p.potentiallyPromotable, field)
		}
	}
	for _, g := range c.Getters() {
		getter := g.(GetterElementImpl)
		if getter.IsStatic() || getter.IsOriginVariable() || getter.Name() == nil {
			continue
		}
		if p.addGetter(c, getter, *getter.Name(), getter.IsAbstract()) && p.enabled {
			p.potentiallyPromotable = append(p.potentiallyPromotable, getter.Variable().(FieldElementImpl))
		}
	}
}

func (p *fieldPromotability) perform() {
	element := p.builder.f_element
	for _, c := range element.Classes() {
		class := c.(ClassElementImpl)
		p.addClass(class, class.IsAbstract())
		p.handleMembers(class)
	}
	for _, e := range element.Enums() {
		p.addClass(e.(EnumElementImpl), false)
		p.handleMembers(e.(EnumElementImpl))
	}
	for _, m := range element.Mixins() {
		p.addClass(m.(MixinElementImpl), true)
		p.handleMembers(m.(MixinElementImpl))
	}
	for _, et := range element.ExtensionTypes() {
		representation := et.(ExtensionTypeElementImpl).Representation().(FieldElementImpl)
		if name := representation.Name(); name != nil && strings.HasPrefix(*name, "_") {
			representation.FirstFragment().(FieldFragmentImpl).SetIsPromotable(true)
		}
	}
	interfaceMemo := map[InterfaceElementImpl]*nameSet{}
	implMemo := map[InterfaceElementImpl]*nameSet{}
	for _, c := range p.concrete {
		implemented := transitiveNames(c, p.implSets, implMemo, true)
		for _, name := range transitiveNames(c, p.interfaceSets, interfaceMemo, false).order {
			if !implemented.has[name] {
				i := p.fieldInfo(name)
				i.nsmClasses = append(i.nsmClasses, c)
			}
		}
	}
	for _, field := range p.potentiallyPromotable {
		if _, ok := p.info[*field.Name()]; !ok {
			field.FirstFragment().(FieldFragmentImpl).SetIsPromotable(true)
		}
	}
	result := map[string]FieldNameNonPromotabilityInfo{}
	for _, name := range p.infoNames {
		i := p.info[name]
		result[name] = NewFieldNameNonPromotabilityInfo(i.fields, i.getters, i.nsmClasses)
	}
	SetFieldNameNonPromotabilityOrder(result, p.infoNames)
	element.SetFieldNameNonPromotabilityInfo(result)
}
