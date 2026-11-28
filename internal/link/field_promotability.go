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
	interfaceSets map[InterfaceElementImpl]map[string]struct{}
	implSets      map[InterfaceElementImpl]map[string]struct{}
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

func names(m map[InterfaceElementImpl]map[string]struct{}, c InterfaceElementImpl) map[string]struct{} {
	if s, ok := m[c]; ok {
		return s
	}
	s := map[string]struct{}{}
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
	names(p.interfaceSets, c)[name] = struct{}{}
	if !isAbstract {
		names(p.implSets, c)[name] = struct{}{}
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
	names(p.interfaceSets, c)[name] = struct{}{}
	if isAbstract {
		return true
	}
	names(p.implSets, c)[name] = struct{}{}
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

// transitiveNames is the union of the direct names of every class reachable from c,
// which is what the SCC walk of _ClassHierarchyWalker computes.
// ponytail: one traversal per concrete class, quadratic in deep hierarchies; memoize by SCC if it shows up.
func (p *fieldPromotability) transitiveNames(c InterfaceElementImpl, sets map[InterfaceElementImpl]map[string]struct{}, ignoreImplements bool) map[string]struct{} {
	out := map[string]struct{}{}
	seen := map[InterfaceElementImpl]bool{c: true}
	stack := []InterfaceElementImpl{c}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for name := range sets[n] {
			out[name] = struct{}{}
		}
		for _, s := range superclasses(n, ignoreImplements) {
			if !seen[s] {
				seen[s] = true
				stack = append(stack, s)
			}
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
	for _, c := range p.concrete {
		implemented := p.transitiveNames(c, p.implSets, true)
		for name := range p.transitiveNames(c, p.interfaceSets, false) {
			if _, ok := implemented[name]; !ok {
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
	element.SetFieldNameNonPromotabilityInfo(result)
}
