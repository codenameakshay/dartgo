// Ported from summary2/link.dart (first by tool/portgen, then by hand).

package link

import (
	"sync"

	"github.com/codenameakshay/dartgo/internal/libgraph"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// Link builds the elements of one library cycle. The libraries of the cycles it
// depends on must have been linked into the same factory.
func Link(elementFactory ElementFactory, inputLibraries []*libgraph.File, parse ParseFunc) Linker {
	return linkWith(elementFactory, inputLibraries, parse, nil)
}

// linkWith is Link that runs the per-library steps with parallel (see linkerObj.parallel).
func linkWith(elementFactory ElementFactory, inputLibraries []*libgraph.File, parse ParseFunc, parallel func(n int, f func(i int))) Linker {
	linker := NewLinker(elementFactory, parse)
	linker.(*linkerObj).parallel = parallel
	linker.Link(inputLibraries)
	return linker
}

type DeclaringFormalParameterInfo interface {
	Node() FormalParameterImpl
	FieldFragment() FieldFragmentImpl
	FormalFragment() FormalParameterFragmentImpl
	is_DeclaringFormalParameterInfo()
}
type declaringFormalParameterInfoObj struct {
	self             DeclaringFormalParameterInfo
	f_node           FormalParameterImpl
	f_fieldFragment  FieldFragmentImpl
	f_formalFragment FormalParameterFragmentImpl
}

func (this *declaringFormalParameterInfoObj) is_DeclaringFormalParameterInfo() {}
func (this *declaringFormalParameterInfoObj) Node() FormalParameterImpl        { return this.f_node }
func (this *declaringFormalParameterInfoObj) FieldFragment() FieldFragmentImpl {
	return this.f_fieldFragment
}
func (this *declaringFormalParameterInfoObj) FormalFragment() FormalParameterFragmentImpl {
	return this.f_formalFragment
}

func NewDeclaringFormalParameterInfo(fieldFragment FieldFragmentImpl, formalFragment FormalParameterFragmentImpl, node FormalParameterImpl) DeclaringFormalParameterInfo {
	o := &declaringFormalParameterInfoObj{f_fieldFragment: fieldFragment, f_formalFragment: formalFragment, f_node: node}
	o.self = o
	return o
}

type Linker interface {
	GetLinkingNode(fragment FragmentImpl) ASTAstNode
	IsLinkingElement(element Element) bool
	Link(inputLibraries []*libgraph.File)
	SetFragmentNode(fragment FragmentImpl, node ASTAstNode)
	ElementFactory() ElementFactory
	Parse() ParseFunc
	// Builders is the builders by library URI; BuilderList is the same builders in
	// the order the libraries were given, for phases whose result depends on order.
	Builders() map[string]LibBuilder
	BuilderList() []LibBuilder
	DeclaringFormalParameters() map[FormalParameterImpl]DeclaringFormalParameterInfo
	Inheritance() InheritanceManager3
	AnalysisContext() AnalysisContext
	DeclaredVariables() DeclaredVariables
	RootReference() RootReference
	is_Linker()
}

type fragmentNodeShard struct {
	mu sync.RWMutex
	m  map[FragmentImpl]ASTAstNode
}

type linkerObj struct {
	self                        Linker
	f_elementFactory            ElementFactory
	f_parse                     ParseFunc
	f_builders                  map[string]LibBuilder
	f_builderList               []LibBuilder
	fragmentNodes               [32]fragmentNodeShard
	nodesFrozen                 bool
	f_declaringFormalParameters map[FormalParameterImpl]DeclaringFormalParameterInfo
	f_inheritance               InheritanceManager3

	// parallel runs f(0..n-1), on more cores when some are idle; nil runs them in
	// order. Steps given to it touch only their own library, apart from the maps
	// under fragmentNodes/declaringMu.
	parallel    func(n int, f func(i int))
	declaringMu sync.RWMutex // f_declaringFormalParameters
}

// forEachLibrary runs f for each library of the cycle, in parallel when it can.
func (this *linkerObj) forEachLibrary(f func(LibBuilder)) {
	this.parallelIndex(len(this.f_builderList), func(i int) { f(this.f_builderList[i]) })
}

func (this *linkerObj) parallelIndex(n int, f func(i int)) {
	if this.parallel == nil || n < 2 {
		for i := range n {
			f(i)
		}
		return
	}
	this.parallel(n, f)
}

func (this *linkerObj) declareFormal(node FormalParameterImpl, info DeclaringFormalParameterInfo) {
	this.declaringMu.Lock()
	this.f_declaringFormalParameters[node] = info
	this.declaringMu.Unlock()
}

func (this *linkerObj) is_Linker()                       {}
func (this *linkerObj) ElementFactory() ElementFactory   { return this.f_elementFactory }
func (this *linkerObj) Parse() ParseFunc                 { return this.f_parse }
func (this *linkerObj) Builders() map[string]LibBuilder  { return this.f_builders }
func (this *linkerObj) BuilderList() []LibBuilder        { return this.f_builderList }
func (this *linkerObj) Inheritance() InheritanceManager3 { return this.f_inheritance }
func (this *linkerObj) DeclaringFormalParameters() map[FormalParameterImpl]DeclaringFormalParameterInfo {
	return this.f_declaringFormalParameters
}

func NewLinker(elementFactory ElementFactory, parse ParseFunc) Linker {
	o := &linkerObj{
		f_elementFactory:            elementFactory,
		f_parse:                     parse,
		f_builders:                  map[string]LibBuilder{},
		f_declaringFormalParameters: map[FormalParameterImpl]DeclaringFormalParameterInfo{},
	}
	o.self = o
	return o
}

func (this *linkerObj) addBuilder(builder LibBuilder) {
	this.f_builders[builder.Uri()] = builder
	this.f_builderList = append(this.f_builderList, builder)
}

func (this *linkerObj) AnalysisContext() AnalysisContext {
	return this.f_elementFactory.AnalysisContext()
}

func (this *linkerObj) DeclaredVariables() DeclaredVariables {
	return this.self.AnalysisContext().DeclaredVariables()
}

func (this *linkerObj) RootReference() RootReference {
	return this.f_elementFactory.RootReference()
}

func (this *linkerObj) isLinkingDartCore() bool {
	return rtHasKey(this.f_builders, "dart:core")
}

func (this *linkerObj) GetLinkingNode(fragment FragmentImpl) ASTAstNode {
	if fragment == nil {
		return nil
	}
	shard := &this.fragmentNodes[uint(fragment.Id())&31]
	if this.nodesFrozen {
		return shard.m[fragment]
	}
	shard.mu.RLock()
	node := shard.m[fragment]
	shard.mu.RUnlock()
	return node
}

func (this *linkerObj) IsLinkingElement(element Element) bool {
	library := element.Library()
	if library == nil {
		return false
	}
	return rtHasKey(this.f_builders, library.Uri())
}

func (this *linkerObj) Link(inputLibraries []*libgraph.File) {
	for _, inputLibrary := range inputLibraries {
		LibraryBuilder_build(inputLibrary, this)
	}
	this.buildOutlines()
}

func (this *linkerObj) SetFragmentNode(fragment FragmentImpl, node ASTAstNode) {
	if fragment == nil {
		return
	}
	shard := &this.fragmentNodes[uint(fragment.Id())&31]
	shard.mu.Lock()
	if shard.m == nil {
		shard.m = make(map[FragmentImpl]ASTAstNode, 16)
	}
	shard.m[fragment] = node
	shard.mu.Unlock()
}

func (this *linkerObj) buildOutlines() {
	if !this.isLinkingDartCore() {
		this.createTypeSystem()
	}
	this.computeLibraryScopes()
	this.createTypeSystem()
	this.resolveTypes()
	this.computeHasNonFinalField()
	for _, library := range this.f_builderList {
		library.SetDefaultSupertypes()
	}
	for _, library := range this.f_builderList {
		library.BuildClassSyntheticConstructors()
	}
	for _, library := range this.f_builderList {
		library.BuildEnumSyntheticConstructors()
	}
	for _, library := range this.f_builderList {
		library.ReplaceConstFieldsIfNoConstConstructor()
	}
	for _, library := range this.f_builderList {
		library.ResolveConstructorFieldFormals()
	}
	for _, library := range this.f_builderList {
		library.BuildEnumChildren()
	}
	this.forEachLibrary(LibBuilder.ComputeFieldPromotability)
	NewSuperConstructorResolver(this.self).Perform()
	performTopLevelInference(this)
	BuildExtensionTypes(this.self)
	this.forEachLibrary(LibBuilder.ResolveConstructors)
	computeRedirectingConstructorCycles(this)
	resolveConstantInitializers(this)
	this.forEachLibrary(LibBuilder.ResolveDefaultValues)
	this.forEachLibrary(LibBuilder.ResolveMetadata)
	this.forEachLibrary(LibBuilder.CollectMixinSuperInvokedNames)
	NewEnclosingTypeParameterReferenceFlag(this.self).Perform()
	this.forEachLibrary(func(builder LibBuilder) {
		element := builder.Element()
		element.SetNameUnion(ElementNameUnion_forLibrary(element))
		// Import scopes in dependent cycles read these lazily cached flags.
		for _, fragment := range element.Internal().Fragments() {
			for _, export := range fragment.LibraryExports() {
				export.Metadata().(MetadataImpl).HasDeprecated()
			}
		}
	})
	// Not at the same time: it can read the constructors of another library of the cycle.
	for _, builder := range this.f_builderList {
		MarkLinked(builder.Element())
	}
}

func (this *linkerObj) buildExportScopes() {
	for _, library := range this.f_builderList {
		library.BuildInitialExportScope()
	}
	exportingBuilders := map[LibBuilder]struct{}{}
	var exportedBuilders []LibBuilder
	for _, library := range this.f_builderList {
		library.AddExporters()
	}
	for _, library := range this.f_builderList {
		if len(library.Exports()) > 0 {
			exportedBuilders = append(exportedBuilders, library)
			for _, export := range library.Exports() {
				exportingBuilders[export.Exporter()] = struct{}{}
			}
		}
	}
	var both []LibBuilder
	for _, exported := range exportedBuilders {
		if _, ok := exportingBuilders[exported]; ok {
			both = append(both, exported)
		}
		for _, export := range exported.Exports() {
			exported.ExportScope().ForEach(func(entry ExportEntry) { export.AddToExportScope(entry) })
		}
	}
	var additionalExports []_AdditionalExport
	addExport := func(export Export, entry ExportEntry) {
		if export.AddToExportScope(entry) {
			additionalExports = append(additionalExports, _AdditionalExport{export.Exporter(), entry})
		}
	}
	for _, exported := range both {
		for _, export := range exported.Exports() {
			exported.ExportScope().ForEach(func(entry ExportEntry) {
				addExport(export, entry)
			})
		}
	}
	for len(additionalExports) > 0 {
		additionalExport := rtRemoveLast(&additionalExports)
		for _, export := range additionalExport.exportedLibrary.Exports() {
			addExport(export, additionalExport.entry)
		}
	}
	for _, library := range this.f_builderList {
		library.StoreExportScope()
	}
}

func (this *linkerObj) computeHasNonFinalField() {
	linkingElements := map[InterfaceElementImpl]struct{}{}
	var ordered []InterfaceElementImpl
	for _, builder := range this.f_builderList {
		for _, child := range builder.Element().Children() {
			if e, ok := child.(InterfaceElementImpl); ok {
				if _, seen := linkingElements[e]; !seen {
					linkingElements[e] = struct{}{}
					ordered = append(ordered, e)
				}
			}
		}
	}
	alreadyComputed := map[InterfaceElementImpl]struct{}{}
	var computeFor func(element InterfaceElementImpl) bool
	computeFor = func(element InterfaceElementImpl) bool {
		_, linking := linkingElements[element]
		_, done := alreadyComputed[element]
		if !linking || done {
			return element.HasNonFinalField()
		}
		alreadyComputed[element] = struct{}{}
		var supertypes []InterfaceTypeImpl
		if s := rtAsNil[InterfaceTypeImpl](element.Supertype()); s != nil {
			supertypes = append(supertypes, s)
		}
		supertypes = append(supertypes, rtConvSlice[InterfaceTypeImpl, InterfaceType](element.Mixins())...)
		hasNonFinalField := rtAny(supertypes, func(type_ InterfaceTypeImpl) bool {
			return computeFor(type_.Element().(InterfaceElementImpl))
		})
		hasNonFinalField = hasNonFinalField || !rtEvery(rtWhere(rtConvSlice[FieldElementImpl, FieldElement](element.Fields()), func(field FieldElementImpl) bool {
			return field.IsInstanceField()
		}), func(field FieldElementImpl) bool {
			if (field.IsOriginDeclaration() && !field.IsAbstract()) || field.IsOriginDeclaringFormalParameter() {
				return field.IsFinal() || field.IsConst()
			}
			return true
		})
		element.SetHasNonFinalField(hasNonFinalField)
		return hasNonFinalField
	}
	for _, element := range ordered {
		computeFor(element)
	}
}

func (this *linkerObj) computeLibraryScopes() {
	this.forEachLibrary(LibBuilder.BuildElements)
	// All SetFragmentNode calls happen in BuildElements; fragmentNodes is read-only hereafter.
	this.nodesFrozen = true
	this.buildExportScopes()
}

func (this *linkerObj) createTypeSystem() {
	this.f_elementFactory.CreateTypeProviders(this.f_elementFactory.DartCoreElement(), this.f_elementFactory.DartAsyncElement())
	this.f_inheritance = NewInheritanceManager3()
}

func (this *linkerObj) resolveTypes() {
	perLibrary := make([]NodesToBuildType, len(this.f_builderList))
	this.parallelIndex(len(perLibrary), func(i int) {
		perLibrary[i] = NewNodesToBuildType()
		this.f_builderList[i].ResolveTypes(perLibrary[i])
	})
	nodesToBuildType := NewNodesToBuildType()
	for _, n := range perLibrary { // in library order, as one pass over them gives
		nodesToBuildType.SetDeclarations(append(nodesToBuildType.Declarations(), n.Declarations()...))
		nodesToBuildType.SetTypeBuilders(append(nodesToBuildType.TypeBuilders(), n.TypeBuilders()...))
	}
	NewVarianceBuilder(this.self).Perform()
	ComputeSimplyBounded(this.self)
	NewTypeAliasSelfReferenceFinder().Perform(this.self)
	NewTypesBuilder(this.self).Build(nodesToBuildType)
}

type _AdditionalExport struct {
	exportedLibrary LibBuilder
	entry           ExportEntry
}

// computeRedirectingConstructorCycles mirrors Linker._computeRedirectingConstructorCycles.
func computeRedirectingConstructorCycles(linker *linkerObj) {
	visited := map[ConstructorElementImpl]bool{}
	for _, builder := range linker.f_builderList {
		for _, child := range builder.Element().Children() {
			element, ok := child.(InterfaceElementImpl)
			if !ok {
				continue
			}
			for _, c := range element.Constructors() {
				constructor := c.(ConstructorElementImpl)
				if visited[constructor] {
					continue
				}
				if constructor.RedirectedConstructor() == nil {
					visited[constructor] = true
					continue
				}
				var path []ConstructorElementImpl
				current := constructor
				for current != nil && !visited[current] {
					visited[current] = true
					path = append(path, current)
					next := current.RedirectedConstructor()
					if next == nil {
						current = nil
					} else {
						current = next.BaseElement().(ConstructorElementImpl)
					}
				}
				if current != nil {
					isInCycle := false
					for _, member := range path {
						if member == current {
							isInCycle = true
						}
						if isInCycle {
							member.SetIsInRedirectingConstructorCycle(true)
						}
					}
				}
			}
		}
	}
}
