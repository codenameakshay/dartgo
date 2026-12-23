package link

import (
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/resolve"
)

// analysisOptionsOf is LibraryBuilder.kind.file.analysisOptions.
func analysisOptionsOf(b LibBuilder) resolve.AnalysisOptions {
	return AnalysisOptions(b.File().Options)
}

// AnalysisOptions is the part of a file's analysis options the resolver reads: the
// strict modes of analysis_options.yaml (all off without one).
func AnalysisOptions(o *project.Options) resolve.AnalysisOptions {
	if o == nil {
		return resolve.NewAnalysisOptions(false, false, false)
	}
	return resolve.NewAnalysisOptions(o.StrictCasts, o.StrictInference, o.StrictRawTypes)
}

func instanceElementsOf(library LibraryElementImpl) []InstanceElementImpl {
	var out []InstanceElementImpl
	for _, e := range library.Classes() {
		out = append(out, e.(InstanceElementImpl))
	}
	for _, e := range library.Enums() {
		out = append(out, e.(InstanceElementImpl))
	}
	for _, e := range library.Extensions() {
		out = append(out, e.(InstanceElementImpl))
	}
	for _, e := range library.ExtensionTypes() {
		out = append(out, e.(InstanceElementImpl))
	}
	for _, e := range library.Mixins() {
		out = append(out, e.(InstanceElementImpl))
	}
	return out
}

// primaryConstructorParametersInScope is the formal parameters of the primary
// constructor an instance field's initializer sees.
func primaryConstructorParametersInScope(element PropertyInducingElementImpl) []FormalParameterElementImpl {
	field, ok := element.(FieldElementImpl)
	if !ok || !field.IsInstanceField() || field.IsLate() {
		return nil
	}
	enclosing, ok := field.EnclosingElement().(InterfaceElementImpl)
	if !ok {
		return nil
	}
	primary, ok := enclosing.PrimaryConstructor().(ConstructorElementImpl)
	if !ok || primary == nil {
		return nil
	}
	return rtConvSlice[FormalParameterElementImpl, FormalParameterElement](primary.FormalParameters())
}

// resolveConstantInitializers is ConstantInitializersResolver.perform.
func resolveConstantInitializers(linker *linkerObj) {
	resolveBuilder := func(builder LibBuilder) {
		library := builder.Element()
		var vars []PropertyInducingElementImpl
		for _, instance := range instanceElementsOf(library) {
			for _, field := range instance.Fields() {
				f := field.(PropertyInducingElementImpl)
				if fe, ok := f.(FieldElementImpl); ok && fe.IsEnumConstant() {
					continue
				}
				if f.ConstantInitializerData() != nil {
					vars = append(vars, f)
				}
			}
		}
		for _, variable := range library.TopLevelVariables() {
			v := variable.(PropertyInducingElementImpl)
			if v.ConstantInitializerData() != nil {
				vars = append(vars, v)
			}
		}
		if len(vars) == 0 {
			return
		}
		opts := analysisOptionsOf(builder)
		ends := initializerChunks(len(vars), func(i int) int {
			fragment := vars[i].ConstantInitializerData().Fragment().(FragmentImpl)
			return linker.GetLinkingNode(fragment).(*ast.VariableDeclaration).Initializer().Length()
		})
		if len(ends) > 1 && linker.parallel != nil {
			linker.parallelIndex(len(ends), func(ci int) {
				start := 0
				if ci > 0 {
					start = ends[ci-1]
				}
				resolvers := astResolvers{linker: linker.self, options: opts}
				for _, v := range vars[start:ends[ci]] {
					resolveConstantVariable(linker, &resolvers, v)
				}
			})
			return
		}
		resolvers := astResolvers{linker: linker.self, options: opts}
		for _, v := range vars {
			resolveConstantVariable(linker, &resolvers, v)
		}
	}
	linker.forEachLibrary(resolveBuilder)
}

// initializerChunks splits n initializers for parallel resolution, by source size: most
// are a few tokens, but a table can be one constant of 100 KB. It returns the end of each
// chunk.
func initializerChunks(n int, size func(i int) int) []int {
	const maxVars, maxBytes = 128, 8 << 10
	var ends []int
	start, bytes := 0, 0
	for i := range n {
		bytes += size(i)
		if i+1-start >= maxVars || bytes >= maxBytes {
			ends = append(ends, i+1)
			start, bytes = i+1, 0
		}
	}
	if start < n {
		ends = append(ends, n)
	}
	return ends
}

// astResolvers reuses one AstResolver per unit and scope for expressions with no
// enclosing class or executable, as the analyzer's resolver serves a whole library.
// Building one per annotation or initializer was a large share of link allocations.
type astResolvers struct {
	linker  Linker
	options resolve.AnalysisOptions
	byScope map[astResolverKey]resolve.AstResolver
}

type astResolverKey struct {
	fragment LibraryFragmentImpl
	scope    Scope
}

func (r *astResolvers) get(fragment LibraryFragmentImpl, scope Scope) resolve.AstResolver {
	key := astResolverKey{fragment, scope}
	if a, ok := r.byScope[key]; ok {
		return a
	}
	if r.byScope == nil {
		r.byScope = map[astResolverKey]resolve.AstResolver{}
	}
	a := resolve.NewAstResolver(r.linker, fragment, scope, r.options, nil, nil)
	r.byScope[key] = a
	return a
}

func resolveConstantVariable(linker *linkerObj, resolvers *astResolvers, element PropertyInducingElementImpl) {
	if field, ok := element.(FieldElementImpl); ok && field.IsEnumConstant() {
		return
	}
	constantInitializer := element.ConstantInitializerData()
	if constantInitializer == nil {
		return
	}
	fragment := constantInitializer.Fragment()
	node := linker.GetLinkingNode(fragment.(FragmentImpl)).(*ast.VariableDeclaration)
	if !element.IsTypeInferredFromInitializer() {
		astResolver := resolvers.get(fragment.LibraryFragment().(LibraryFragmentImpl), node.InitializerScope())
		astResolver.ResolveExpression(func() ast.Expression { return node.Initializer() }, element.Type().(TypeImpl), primaryConstructorParametersInScope(element))
	}
	fragment.SetConstantInitializer(node.Initializer())
	element.ResetConstantInitializer()
}

func (p *propertyTypeInference) Perform() Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl {
	var initializerLibraryFragment LibraryFragmentImpl
	var scope Scope
	var getInitializer func() ast.Expression
	var inScopePrimaryConstructorParameters []FormalParameterElementImpl
	fragment := p.element.FirstFragment()
	switch node := p.linker.GetLinkingNode(fragment.(FragmentImpl)).(type) {
	case *ast.VariableDeclaration:
		if node.Initializer() != nil {
			initializerLibraryFragment = fragment.LibraryFragment().(LibraryFragmentImpl)
			scope = node.InitializerScope()
			getInitializer = func() ast.Expression { return node.Initializer() }
			inScopePrimaryConstructorParameters = primaryConstructorParametersInScope(p.element)
		}
	case ast.FormalParameter:
		if clause := node.DefaultClause(); clause != nil {
			initializerLibraryFragment = fragment.LibraryFragment().(LibraryFragmentImpl)
			scope = node.Scope()
			getInitializer = func() ast.Expression { return clause.Value() }
		} else if _, regular := node.(*ast.RegularFormalParameter); regular && node.FunctionTypedSuffix() == nil {
			p.status = inferred
			return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: p.element.Library().(LibraryElementImpl).TypeSystem().(TypeSystemImpl).ObjectQuestion()}
		}
	}
	if initializerLibraryFragment == nil || scope == nil || getInitializer == nil {
		p.status = inferred
		return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: DynamicTypeImpl_instance}
	}
	if p.status == inferred {
		return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: DynamicTypeImpl_instance}
	}
	if p.status == beingInferred {
		stack := *p.inferring
		start := 0
		for i, e := range stack {
			if e == p {
				start = i
				break
			}
		}
		cycle := stack[start:]
		names := make([]string, len(cycle))
		for i, e := range cycle {
			if n := e.element.Name(); n != nil {
				names[i] = *n
			}
		}
		slices.SortFunc(names, rtCompareStrings)
		inferenceError := NewTopLevelInferenceErrorDependencyCycle(names)
		for _, inference := range cycle {
			if inference.status == beingInferred {
				inference.element.SetTypeInferenceError(inferenceError)
				inference.element.SetType(DynamicTypeImpl_instance)
				inference.status = inferred
			}
		}
		return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: DynamicTypeImpl_instance}
	}

	*p.inferring = append(*p.inferring, p)
	p.status = beingInferred

	enclosingInterfaceElement, _ := p.element.EnclosingElement().(InterfaceElementImpl)
	astResolver := resolve.NewAstResolver(p.linker.self, initializerLibraryFragment, scope, analysisOptionsOf(p.builder), enclosingInterfaceElement, nil)
	astResolver.ResolveExpression(getInitializer, UnknownInferredType_instance, inScopePrimaryConstructorParameters)

	*p.inferring = (*p.inferring)[:len(*p.inferring)-1]

	if p.status == inferred {
		return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: p.element.Type().(TypeImpl)}
	}
	p.status = inferred

	initializerType := getInitializer().StaticType()
	if initializerType == nil {
		panic("ast: expression has no static type")
	}
	return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{IsTypeInferredFromInitializer: true, Type: p.refineType(initializerType)}
}

func (p *propertyTypeInference) refineType(t TypeImpl) TypeImpl {
	if t.IsDartCoreNull() {
		if field, ok := p.element.(FieldElementImpl); ok && field.DeclaringFormalParameter() != nil {
			return p.element.Library().(LibraryElementImpl).TypeSystem().(TypeSystemImpl).ObjectQuestion()
		}
		return DynamicTypeImpl_instance
	}
	return t
}

// ResolveConstructors is ConstructorInitializerResolver.resolve.
func (this *libraryBuilderObj) ResolveConstructors() {
	library := this.f_element
	var interfaces []InterfaceElementImpl
	for _, e := range library.Classes() {
		interfaces = append(interfaces, e.(InterfaceElementImpl))
	}
	for _, e := range library.Enums() {
		interfaces = append(interfaces, e.(InterfaceElementImpl))
	}
	for _, e := range library.ExtensionTypes() {
		interfaces = append(interfaces, e.(InterfaceElementImpl))
	}
	for _, e := range library.Mixins() {
		interfaces = append(interfaces, e.(InterfaceElementImpl))
	}
	for _, interfaceElement := range interfaces {
		for _, c := range interfaceElement.Constructors() {
			this.resolveConstructor(interfaceElement, c.(ConstructorElementImpl))
		}
	}
}

func (this *libraryBuilderObj) resolveConstructor(interfaceElement InterfaceElementImpl, element ConstructorElementImpl) {
	if !element.IsOriginDeclaration() {
		return
	}
	for _, f := range element.Fragments() {
		fragment := f.(FragmentImpl)
		libraryFragment := fragment.LibraryFragment().(LibraryFragmentImpl)
		switch node := this.f_linker.GetLinkingNode(fragment).(type) {
		case *ast.ConstructorDeclaration:
			if !keepsResolvedInitializers(fragment.(ConstructorFragmentImpl), node) {
				continue
			}
			localElementsVisitor := resolve.NewElementBindingVisitor_forPartialResolution(libraryFragment)
			for _, initializer := range node.Initializers().Slice() {
				localElementsVisitor.BindSubtree(fragment, initializer)
			}
			if redirected := node.RedirectedConstructor(); redirected != nil {
				localElementsVisitor.BindSubtree(fragment, redirected)
			}
			astResolver := resolve.NewAstResolver(this.f_linker, libraryFragment, node.FormalParameterInitializerScope(), analysisOptionsOf(this.self), interfaceElement, element)
			node.Body().SetLocalVariableInfo(&ast.LocalVariableInfo{})
			astResolver.ResolveConstructorDeclaration(node)
			if node.FactoryKeyword() != nil {
				var target InternalConstructorElement
				if redirected := node.RedirectedConstructor(); redirected != nil {
					target = redirected.Element()
				}
				element.SetRedirectedConstructor(target)
			} else {
				for _, initializer := range node.Initializers().Slice() {
					if invocation, ok := initializer.(*ast.RedirectingConstructorInvocation); ok {
						var target InternalConstructorElement
						if e := invocation.Element(); e != nil {
							target = e
						}
						element.SetRedirectedConstructor(target)
					}
				}
			}
		case *ast.PrimaryConstructorDeclaration:
			if body := node.Body(); body != nil {
				astResolver := resolve.NewAstResolver(this.f_linker, libraryFragment, body.FormalParameterInitializerScope(), analysisOptionsOf(this.self), interfaceElement, element)
				astResolver.ResolvePrimaryConstructor(node, body)
			}
		}
	}
}

// ResolveDefaultValues is DefaultValueResolver.resolve.
func (this *libraryBuilderObj) ResolveDefaultValues() {
	library := this.f_element
	opts := analysisOptionsOf(this.self)
	type defaultResolverKey struct {
		fragment LibraryFragmentImpl
		scope    Scope
		cls      InterfaceElementImpl
		exec     ExecutableElementImpl
	}
	var byKey map[defaultResolverKey]resolve.AstResolver
	getResolver := func(fragment LibraryFragmentImpl, scope Scope, cls InterfaceElementImpl, exec ExecutableElementImpl) resolve.AstResolver {
		k := defaultResolverKey{fragment, scope, cls, exec}
		if a, ok := byKey[k]; ok {
			return a
		}
		if byKey == nil {
			byKey = make(map[defaultResolverKey]resolve.AstResolver, 8)
		}
		a := resolve.NewAstResolver(this.f_linker, fragment, scope, opts, cls, exec)
		byKey[k] = a
		return a
	}
	for _, instance := range instanceElementsOf(library) {
		interfaceElement, _ := instance.(InterfaceElementImpl)
		for _, method := range instance.Methods() {
			this.resolveDefaultValuesOf(method.(ExecutableElementImpl), interfaceElement, getResolver)
		}
		if interfaceElement != nil {
			for _, constructor := range interfaceElement.Constructors() {
				this.resolveDefaultValuesOf(constructor.(ExecutableElementImpl), interfaceElement, getResolver)
			}
		}
	}
	for _, function := range library.TopLevelFunctions() {
		this.resolveDefaultValuesOf(function.(ExecutableElementImpl), nil, getResolver)
	}
}

func (this *libraryBuilderObj) resolveDefaultValuesOf(element ExecutableElementImpl, enclosingInterfaceElement InterfaceElementImpl, getResolver func(LibraryFragmentImpl, Scope, InterfaceElementImpl, ExecutableElementImpl) resolve.AstResolver) {
	typeSystem := this.f_element.TypeSystem().(TypeSystemImpl)
	for _, p := range element.FormalParameters() {
		formalParameter := p.(FormalParameterElementImpl)
		firstFragment := formalParameter.FirstFragment().(FormalParameterFragmentImpl)
		firstNode, ok := this.f_linker.GetLinkingNode(firstFragment).(ast.FormalParameter)
		if !ok || isNilNode(firstNode) || firstNode.DefaultClause() == nil {
			continue
		}
		contextType := typeSystem.EliminateTypeVariables(formalParameter.Type())
		astResolver := getResolver(firstFragment.LibraryFragment().(LibraryFragmentImpl), firstNode.Scope(), enclosingInterfaceElement, element)
		astResolver.ResolveExpression(func() ast.Expression { return firstNode.DefaultClause().Value() }, contextType, nil)
		firstFragment.SetConstantInitializer(firstNode.DefaultClause().Value())
	}
}

// ResolveMetadata is LibraryBuilder.resolveMetadata.
func (this *libraryBuilderObj) ResolveMetadata() {
	for _, unit := range this.f_units {
		fragment := unit.Fragment()
		resolver := &metadataResolver{linker: this.f_linker, builder: this.self, libraryFragment: fragment, containerScope: fragment.Scope(),
			resolvers: astResolvers{linker: this.f_linker, options: analysisOptionsOf(this.self)}}
		resolver.scope = resolver.containerScope
		acceptNode(resolver, unit.Node())
	}
}

// metadataResolver is MetadataResolver, a ThrowingAstVisitor.
type metadataResolver struct {
	linker          Linker
	builder         LibBuilder
	libraryFragment LibraryFragmentImpl
	containerScope  Scope
	scope           Scope
	resolvers       astResolvers
}

func (r *metadataResolver) accept(x any) { acceptNode(r, x) }

func (r *metadataResolver) withBodyScope(scope Scope, f func()) {
	r.scope = scope
	defer func() { r.scope = r.containerScope }()
	f()
}

func (r *metadataResolver) primaryConstructorParameters(namePart ast.ClassNamePart) {
	if p, ok := namePart.(*ast.PrimaryConstructorDeclaration); ok {
		r.accept(p.FormalParameters())
	}
}

func (r *metadataResolver) VisitAnnotation(node *ast.Annotation) {
	if _, ok := node.ElementAnnotation().(ElementAnnotationImpl); ok {
		if node.Arguments() == nil && node.ConstructorName() == nil && node.TypeArguments() == nil {
			if name1, ok := node.Name().(*ast.SimpleIdentifier); ok {
				lookup := r.scope.Lookup(name1.Name())
				if accessor, ok := lookup.Getter().(PropertyAccessorElement); ok {
					name1.SetScopeLookupResult(lookup)
					name1.SetElement(accessor)
					node.SetElement(accessor)
					return
				}
			}
		}
		r.resolvers.get(r.libraryFragment, r.scope).ResolveAnnotation(node)
	}
}

func (r *metadataResolver) VisitBlockClassBody(node *ast.BlockClassBody) { node.VisitChildren(r) }
func (r *metadataResolver) VisitBlockEnumBody(node *ast.BlockEnumBody)   { node.VisitChildren(r) }

func (r *metadataResolver) VisitClassDeclaration(node *ast.ClassDeclaration) {
	r.accept(node.Metadata())
	r.accept(node.NamePart().TypeParameters())
	r.withBodyScope(node.BodyScope(), func() {
		r.primaryConstructorParameters(node.NamePart())
		r.accept(node.Body())
	})
}

func (r *metadataResolver) VisitClassTypeAlias(node *ast.ClassTypeAlias) {
	r.accept(node.Metadata())
	r.accept(node.TypeParameters())
}

func (r *metadataResolver) VisitCompilationUnit(node *ast.CompilationUnit) {
	r.accept(node.Directives())
	r.accept(node.Declarations())
}

func (r *metadataResolver) VisitConstructorDeclaration(node *ast.ConstructorDeclaration) {
	r.accept(node.Metadata())
	r.accept(node.Parameters())
}

func (r *metadataResolver) VisitEmptyClassBody(*ast.EmptyClassBody) {}
func (r *metadataResolver) VisitEmptyEnumBody(*ast.EmptyEnumBody)   {}

func (r *metadataResolver) VisitEnumConstantDeclaration(node *ast.EnumConstantDeclaration) {
	r.accept(node.Metadata())
}

func (r *metadataResolver) VisitEnumDeclaration(node *ast.EnumDeclaration) {
	r.accept(node.Metadata())
	r.accept(node.NamePart().TypeParameters())
	r.withBodyScope(node.BodyScope(), func() {
		r.primaryConstructorParameters(node.NamePart())
		r.accept(node.Body())
	})
}

func (r *metadataResolver) VisitExportDirective(node *ast.ExportDirective) {
	r.accept(node.Metadata())
	node.LibraryExport().Metadata().(MetadataImpl).ResetCache()
}

func (r *metadataResolver) VisitExtensionDeclaration(node *ast.ExtensionDeclaration) {
	r.accept(node.Metadata())
	r.accept(node.TypeParameters())
	r.withBodyScope(node.BodyScope(), func() { r.accept(node.Body()) })
}

func (r *metadataResolver) VisitExtensionTypeDeclaration(node *ast.ExtensionTypeDeclaration) {
	r.accept(node.Metadata())
	r.accept(node.NamePart().TypeParameters())
	r.withBodyScope(node.BodyScope(), func() {
		r.primaryConstructorParameters(node.NamePart())
		r.accept(node.Body())
	})
}

func (r *metadataResolver) VisitFieldDeclaration(node *ast.FieldDeclaration) {
	r.accept(node.Metadata())
}

func (r *metadataResolver) VisitFieldFormalParameter(node *ast.FieldFormalParameter) {
	r.accept(node.Metadata())
	if suffix := node.FunctionTypedSuffix(); suffix != nil {
		r.accept(suffix.FormalParameters())
	}
}

func (r *metadataResolver) VisitFormalParameterList(node *ast.FormalParameterList) {
	r.accept(node.Parameters())
}

func (r *metadataResolver) VisitFunctionDeclaration(node *ast.FunctionDeclaration) {
	r.accept(node.Metadata())
	r.accept(node.FunctionExpression())
}

func (r *metadataResolver) VisitFunctionExpression(node *ast.FunctionExpression) {
	r.accept(node.TypeParameters())
	r.accept(node.Parameters())
}

func (r *metadataResolver) VisitFunctionTypeAlias(node *ast.FunctionTypeAlias) {
	r.accept(node.Metadata())
	r.accept(node.TypeParameters())
	r.accept(node.Parameters())
}

func (r *metadataResolver) VisitGenericFunctionType(node *ast.GenericFunctionType) {
	r.accept(node.TypeParameters())
	r.accept(node.Parameters())
}

func (r *metadataResolver) VisitGenericTypeAlias(node *ast.GenericTypeAlias) {
	r.accept(node.Metadata())
	r.accept(node.TypeParameters())
	if t, ok := node.Type().(*ast.GenericFunctionType); ok {
		r.accept(t)
	}
}

func (r *metadataResolver) VisitImportDirective(node *ast.ImportDirective) {
	r.accept(node.Metadata())
}

func (r *metadataResolver) VisitLibraryDirective(node *ast.LibraryDirective) {
	r.accept(node.Metadata())
}

func (r *metadataResolver) VisitMethodDeclaration(node *ast.MethodDeclaration) {
	r.accept(node.Metadata())
	r.accept(node.TypeParameters())
	r.accept(node.Parameters())
}

func (r *metadataResolver) VisitMixinDeclaration(node *ast.MixinDeclaration) {
	r.accept(node.Metadata())
	r.accept(node.TypeParameters())
	r.withBodyScope(node.BodyScope(), func() { r.accept(node.Body()) })
}

func (r *metadataResolver) VisitNameWithTypeParameters(node *ast.NameWithTypeParameters) {
	r.accept(node.TypeParameters())
}

func (r *metadataResolver) VisitPartDirective(node *ast.PartDirective) {
	r.accept(node.Metadata())
}

func (r *metadataResolver) VisitPartOfDirective(node *ast.PartOfDirective) {
	r.accept(node.Metadata())
}

func (r *metadataResolver) VisitPrimaryConstructorBody(node *ast.PrimaryConstructorBody) {
	r.accept(node.Metadata())
}

func (r *metadataResolver) VisitPrimaryConstructorDeclaration(node *ast.PrimaryConstructorDeclaration) {
	r.accept(node.TypeParameters())
	r.accept(node.FormalParameters())
}

func (r *metadataResolver) VisitRegularFormalParameter(node *ast.RegularFormalParameter) {
	r.accept(node.Metadata())
	if suffix := node.FunctionTypedSuffix(); suffix != nil {
		r.accept(suffix.TypeParameters())
		r.accept(suffix.FormalParameters())
	}
}

func (r *metadataResolver) VisitSuperFormalParameter(node *ast.SuperFormalParameter) {
	r.accept(node.Metadata())
	if suffix := node.FunctionTypedSuffix(); suffix != nil {
		r.accept(suffix.FormalParameters())
	}
}

func (r *metadataResolver) VisitTopLevelVariableDeclaration(node *ast.TopLevelVariableDeclaration) {
	r.accept(node.Metadata())
}

func (r *metadataResolver) VisitTypeParameter(node *ast.TypeParameter) {
	r.accept(node.Metadata())
}

func (r *metadataResolver) VisitTypeParameterList(node *ast.TypeParameterList) {
	r.accept(node.TypeParameters())
}

// keepsResolvedInitializers reports whether linking needs a constructor's
// initializers resolved: a const or factory constructor keeps them as its constant
// initializers, and a redirecting one records its target. Other initializers are
// dropped with the linking syntax tree (a summary does not hold them either), and
// analysis resolves its own libraries' constructors again from a full parse.
func keepsResolvedInitializers(fragment ConstructorFragmentImpl, node *ast.ConstructorDeclaration) bool {
	if fragment.IsConst() || node.FactoryKeyword() != nil || node.RedirectedConstructor() != nil {
		return true
	}
	for _, initializer := range node.Initializers().Slice() {
		if _, ok := initializer.(*ast.RedirectingConstructorInvocation); ok {
			return true
		}
	}
	return false
}
