package model

// Members of the element model that the translator cannot express: they depend
// on the lazy summary reader, the AST or the constant evaluator, which linking
// replaces. Each keeps the analyzer's name and result type.

func (this *elementImplObj) SinceSdkVersion() Version { return nil }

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
var SyntheticSuperInvocationFactory func(superConstructor ConstructorElementImpl, parameters []FormalParameterElementImpl) ConstructorInitializer

func (this *classFragmentImplObj) _buildMixinAppConstructors() {}

func (this *classElementImplObj) _buildMixinAppConstructors() {
	if !this.self.IsMixinApplication() {
		return
	}
	superType := this.self.Supertype()
	if superType == nil {
		this.f__constructors = []ConstructorElementImpl{}
		return
	}
	this.f__constructors = []ConstructorElementImpl{}
	var superConstructors []ConstructorElementImpl
	for _, c := range superType.Constructors() {
		if c.IsAccessibleIn(this.self.Library()) && c.IsGenerative() {
			superConstructors = append(superConstructors, c.(ConstructorElementImpl))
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
			pf := NewFormalParameterFragmentImpl(nil, sp.Name(), nil, sp.(FormalParameterElementImpl).ParameterKind())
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
