//go:build wip

// Ported from summary2/library_builder.dart (first by tool/portgen, then by hand).

package link

import (
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	. "github.com/codenameakshay/dartgo/internal/model"
)

type DefiningLinkingUnit interface {
	LinkingUnit
	is_DefiningLinkingUnit()
}
type definingLinkingUnitObj struct {
	linkingUnitObj
}

func (this *definingLinkingUnitObj) is_DefiningLinkingUnit() {}

func NewDefiningLinkingUnit(fragment LibraryFragmentImpl, node CompilationUnitImpl) DefiningLinkingUnit {
	return &definingLinkingUnitObj{linkingUnitObj{f_fragment: fragment, f_node: node}}
}

type LinkingUnit interface {
	Node() CompilationUnitImpl
	Fragment() LibraryFragmentImpl
	is_LinkingUnit()
}
type linkingUnitObj struct {
	f_node     CompilationUnitImpl
	f_fragment LibraryFragmentImpl
}

func (this *linkingUnitObj) is_LinkingUnit()               {}
func (this *linkingUnitObj) Node() CompilationUnitImpl     { return this.f_node }
func (this *linkingUnitObj) Fragment() LibraryFragmentImpl { return this.f_fragment }

func NewLinkingUnit(fragment LibraryFragmentImpl, node CompilationUnitImpl) LinkingUnit {
	return &linkingUnitObj{f_fragment: fragment, f_node: node}
}

type ImplicitEnumNodes interface {
	Fragment() EnumFragmentImpl
	ValuesTypeNode() NamedTypeImpl
	ValuesNode() VariableDeclarationImpl
	ValuesFragment() FieldFragmentImpl
	ValuesNames() map[string]struct{}
	ValuesInitializer() ListLiteralImpl
	SetValuesInitializer(v ListLiteralImpl)
	SetValuesNames(v map[string]struct{})
	is_ImplicitEnumNodes()
}
type implicitEnumNodesObj struct {
	self                ImplicitEnumNodes
	f_fragment          EnumFragmentImpl
	f_valuesTypeNode    NamedTypeImpl
	f_valuesNode        VariableDeclarationImpl
	f_valuesFragment    FieldFragmentImpl
	f_valuesNames       map[string]struct{}
	f_valuesInitializer ListLiteralImpl
}

func (this *implicitEnumNodesObj) is_ImplicitEnumNodes()                {}
func (this *implicitEnumNodesObj) Fragment() EnumFragmentImpl           { return this.f_fragment }
func (this *implicitEnumNodesObj) ValuesTypeNode() NamedTypeImpl        { return this.f_valuesTypeNode }
func (this *implicitEnumNodesObj) ValuesNode() VariableDeclarationImpl  { return this.f_valuesNode }
func (this *implicitEnumNodesObj) ValuesFragment() FieldFragmentImpl    { return this.f_valuesFragment }
func (this *implicitEnumNodesObj) ValuesNames() map[string]struct{}     { return this.f_valuesNames }
func (this *implicitEnumNodesObj) SetValuesNames(v map[string]struct{}) { this.f_valuesNames = v }
func (this *implicitEnumNodesObj) ValuesInitializer() ListLiteralImpl {
	return this.f_valuesInitializer
}
func (this *implicitEnumNodesObj) SetValuesInitializer(v ListLiteralImpl) {
	this.f_valuesInitializer = v
}
func init_ImplicitEnumNodes(this *implicitEnumNodesObj, self ImplicitEnumNodes, fragment EnumFragmentImpl, valuesFragment FieldFragmentImpl, valuesInitializer ListLiteralImpl, valuesNames map[string]struct{}, valuesNode VariableDeclarationImpl, valuesTypeNode NamedTypeImpl) {
	this.self = self
	this.f_fragment = fragment
	this.f_valuesFragment = valuesFragment
	this.f_valuesInitializer = valuesInitializer
	this.f_valuesNames = valuesNames
	this.f_valuesNode = valuesNode
	this.f_valuesTypeNode = valuesTypeNode
}

func NewImplicitEnumNodes(fragment EnumFragmentImpl, valuesFragment FieldFragmentImpl, valuesInitializer ListLiteralImpl, valuesNames map[string]struct{}, valuesNode VariableDeclarationImpl, valuesTypeNode NamedTypeImpl) ImplicitEnumNodes {
	o := &implicitEnumNodesObj{}
	init_ImplicitEnumNodes(o, o, fragment, valuesFragment, valuesInitializer, valuesNames, valuesNode, valuesTypeNode)
	return o
}

type LibBuilder interface {
	AddChildFragment(parent FragmentImpl, child FragmentImpl)
	AddExporters()
	AddTopFragment(parent LibraryFragmentImpl, fragment FragmentImpl)
	BuildClassSyntheticConstructors()
	BuildElements()
	BuildEnumChildren()
	BuildEnumSyntheticConstructors()
	BuildInitialExportScope()
	CollectMixinSuperInvokedNames()
	ComputeFieldPromotability()
	Declare(element Element, reference ExportableReference)
	ReplaceConstFieldsIfNoConstConstructor()
	ResolveConstructorFieldFormals()
	ResolveConstructors()
	ResolveDefaultValues()
	ResolveMetadata()
	ResolveTypes(nodesToBuildType NodesToBuildType)
	SetDefaultSupertypes()
	StoreExportScope()
	Linker() Linker
	File() *libgraph.File
	Uri() string
	Reference() LibraryReference
	Element() LibraryElementImpl
	Units() []LinkingUnit
	ImplicitEnumNodes() map[EnumFragmentImpl]ImplicitEnumNodes
	ExportScope() ExportScope
	Exports() []Export
	References() LibraryReferenceBuilder
	FinalInstanceFields() map[FieldFragmentImpl]struct{}
	SetExports(v []Export)
	is_LibraryBuilder()
}
type libraryBuilderObj struct {
	self                    LibBuilder
	f_linker                *linkerObj
	f_file                  *libgraph.File
	f_uri                   string
	f_reference             LibraryReference
	f_element               LibraryElementImpl
	f_units                 []LinkingUnit
	f_implicitEnumNodes     map[EnumFragmentImpl]ImplicitEnumNodes
	f__topFragments         map[LibraryFragmentImpl][]FragmentImpl
	f__parentChildFragments map[FragmentImpl][]FragmentImpl
	f__declaredReferences   map[string]ExportableReference
	f_exportScope           ExportScope
	f_exports               []Export
	f_references            LibraryReferenceBuilder
	f__nextLocalReferenceId int
	f_finalInstanceFields   map[FieldFragmentImpl]struct{}
}

func (this *libraryBuilderObj) is_LibraryBuilder()          {}
func (this *libraryBuilderObj) Linker() Linker              { return this.f_linker }
func (this *libraryBuilderObj) File() *libgraph.File        { return this.f_file }
func (this *libraryBuilderObj) Uri() string                 { return this.f_uri }
func (this *libraryBuilderObj) Reference() LibraryReference { return this.f_reference }
func (this *libraryBuilderObj) Element() LibraryElementImpl { return this.f_element }
func (this *libraryBuilderObj) Units() []LinkingUnit        { return this.f_units }
func (this *libraryBuilderObj) ImplicitEnumNodes() map[EnumFragmentImpl]ImplicitEnumNodes {
	return this.f_implicitEnumNodes
}
func (this *libraryBuilderObj) ExportScope() ExportScope            { return this.f_exportScope }
func (this *libraryBuilderObj) Exports() []Export                   { return this.f_exports }
func (this *libraryBuilderObj) SetExports(v []Export)               { this.f_exports = v }
func (this *libraryBuilderObj) References() LibraryReferenceBuilder { return this.f_references }
func (this *libraryBuilderObj) FinalInstanceFields() map[FieldFragmentImpl]struct{} {
	return this.f_finalInstanceFields
}

func NewLibraryBuilder_(element LibraryElementImpl, file *libgraph.File, linker *linkerObj, reference LibraryReference, units []LinkingUnit, uri string) LibBuilder {
	o := &libraryBuilderObj{
		f_implicitEnumNodes:     map[EnumFragmentImpl]ImplicitEnumNodes{},
		f__topFragments:         map[LibraryFragmentImpl][]FragmentImpl{},
		f__parentChildFragments: map[FragmentImpl][]FragmentImpl{},
		f__declaredReferences:   map[string]ExportableReference{},
		f_exportScope:           NewExportScope(),
		f_exports:               []Export{},
		f_finalInstanceFields:   map[FieldFragmentImpl]struct{}{},
		f_element:               element,
		f_file:                  file,
		f_linker:                linker,
		f_reference:             reference,
		f_units:                 units,
		f_uri:                   uri,
		f_references:            NewLibraryReferenceBuilder(reference),
	}
	o.self = o
	return o
}

func (this *libraryBuilderObj) AddChildFragment(parent FragmentImpl, child FragmentImpl) {
	child.SetEnclosingFragment(parent)
	this.f__parentChildFragments[parent] = append((func() []FragmentImpl {
		if this.f__parentChildFragments[parent] == nil {
			this.f__parentChildFragments[parent] = []FragmentImpl{}
		}
		return this.f__parentChildFragments[parent]
	}()), child)
}

func (this *libraryBuilderObj) AddExporters() {
	for fragmentIndex, fragment := range this.f_element.Internal().Fragments() {
		for exportIndex, export := range fragment.LibraryExports() {
			exportElement := export.(LibraryExportImpl)
			exportedLibrary := rtAsNil[LibraryElementImpl](exportElement.ExportedLibrary())
			if exportedLibrary == nil {
				continue
			}
			exportedBuilder := this.f_linker.Builders()[exportedLibrary.Uri()]
			combinators := NamespaceCombinatorListExtension_build(exportElement.Combinators())
			export := NewExport(combinators, this.self, NewExportLocation(exportIndex, fragmentIndex))
			if exportedBuilder != nil {
				exportedBuilder.SetExports(append(exportedBuilder.Exports(), export))
			} else {
				for _, entry := range exportedLibrary.ExportEntries() {
					export.AddToExportScope(entry)
				}
			}
		}
	}
}

func (this *libraryBuilderObj) AddTopFragment(parent LibraryFragmentImpl, fragment FragmentImpl) {
	fragment.SetEnclosingFragment(parent)
	this.f__topFragments[parent] = append((func() []FragmentImpl {
		if this.f__topFragments[parent] == nil {
			this.f__topFragments[parent] = []FragmentImpl{}
		}
		return this.f__topFragments[parent]
	}()), fragment)
}

func (this *libraryBuilderObj) BuildClassSyntheticConstructors() {
	for _, classElement := range this.f_element.Children() {
		if !(rtIs[ClassElementImpl](classElement)) {
			continue
		}
		if classElement.(ClassElementImpl).IsMixinApplication() {
			continue
		}
		if len(rtConvSlice[ConstructorElementImpl, ConstructorElement](classElement.(ClassElementImpl).Constructors())) > 0 {
			continue
		}
		var fragment ConstructorFragmentImpl = NewConstructorFragmentImpl("new")
		fragment.SetIsOriginImplicitDefault(true)
		fragment.SetTypeName(classElement.(ClassElementImpl).Name())
		classElement.(ClassElementImpl).FirstFragment().(ClassFragmentImpl).SetConstructors(rtCopy([]ConstructorFragmentImpl{fragment}))
		classElement.(ClassElementImpl).SetConstructors([]ConstructorElementImpl{NewConstructorElementImpl(fragment, fragment.Name(), classElement.(ClassElementImpl).Reference().(MemberContainerReference).DeclareConstructor("new"))})
	}
}

func (this *libraryBuilderObj) BuildElements() {
	this.buildDirectives(this.f_element.FirstFragment().(LibraryFragmentImpl), this.f_file, this.f_units[0].Node())
	for _, linkingUnit := range this.f_units {
		var fragmentBuilder FragmentBuilder = NewFragmentBuilder(this.self, linkingUnit.Fragment())
		fragmentBuilder.BuildDirectives(linkingUnit.Node())
		fragmentBuilder.BuildDeclarationFragments(linkingUnit.Node())
		if rtIs[DefiningLinkingUnit](linkingUnit) {
			fragmentBuilder.BuildLibraryMetadata(linkingUnit.Node())
		}
	}
	NewElementBuilder(this.self).BuildElements(this.f__parentChildFragments, this.f__topFragments)
	for _, linkingUnit := range this.f_units {
		applyInformativeData(linkingUnit.Fragment(), linkingUnit.Node())
	}
	this.declareDartCoreDynamicNever()
}

func (this *libraryBuilderObj) BuildEnumChildren() {
	var typeProvider TypeProviderImpl = this.f_element.TypeProvider().(TypeProviderImpl)
	for _, enum_ := range rtValues(this.f_implicitEnumNodes) {
		enum_.Fragment().Element().(EnumElementImpl).SetSupertype(func() InterfaceTypeImpl {
			if _v6 := rtAsNil[InterfaceTypeImpl](typeProvider.EnumType()); _v6 != nil {
				return _v6
			}
			return typeProvider.ObjectType().(InterfaceTypeImpl)
		}())
		var valuesType InterfaceTypeImpl = typeProvider.ListType(this.f_element.TypeSystem().(TypeSystemImpl).InstantiateInterfaceToBounds(EnumElementImplExtension_asElement2(enum_.Fragment()), typeProvider.ObjectType().(InterfaceTypeImpl).NullabilitySuffix()).(InterfaceTypeImpl)).(InterfaceTypeImpl)
		enum_.ValuesTypeNode().SetType(valuesType)
		enum_.ValuesFragment().Element().(FieldElementImpl).SetType(valuesType)
	}
}

func (this *libraryBuilderObj) BuildEnumSyntheticConstructors() {
	var hasConstructor func(enumElement EnumElementImpl) bool
	hasConstructor = func(enumElement EnumElementImpl) bool {
		for _, constructor := range rtConvSlice[ConstructorElementImpl, ConstructorElement](enumElement.Constructors()) {
			if constructor.IsGenerative() || rtPtrEq(constructor.Name(), "new") {
				return true
			}
		}
		return false
	}
	_ = hasConstructor
	for _, enumElement := range rtConvSlice[EnumElementImpl, EnumElement](this.f_element.Enums()) {
		if hasConstructor(enumElement) {
			continue
		}
		var constructorFragment ConstructorFragmentImpl = func() ConstructorFragmentImpl {
			_c7 := NewConstructorFragmentImpl("new")
			_c7.SetIsOriginImplicitDefault(true)
			_c7.SetIsConst(true)
			_c7.SetTypeName(enumElement.Name())
			return _c7
		}()
		enumElement.FirstFragment().(EnumFragmentImpl).AddConstructor(constructorFragment)
		var constructorElement ConstructorElementImpl = NewConstructorElementImpl(constructorFragment, constructorFragment.Name(), enumElement.Reference().(MemberContainerReference).DeclareConstructor("new"))
		enumElement.AddConstructor(constructorElement)
	}
}

func (this *libraryBuilderObj) BuildInitialExportScope() {
	this.f_exportScope = NewExportScope()
	rtForEachMap(this.f__declaredReferences, func(name string, reference ExportableReference) {
		if strings.HasPrefix(name, "_") {
			return
		}
		this.f_exportScope.Declare(name, reference)
	})
}

func (this *libraryBuilderObj) CollectMixinSuperInvokedNames() {
	for _, linkingUnit := range this.f_units {
		for _, declaration := range linkingUnit.Node().Declarations().Slice() {
			mixin, ok := declaration.(MixinDeclarationImpl)
			if !ok {
				continue
			}
			names := map[string]struct{}{}
			collector := NewMixinSuperInvokedNamesCollector(names)
			for _, executable := range mixin.Body().Members().Slice() {
				if method, ok := executable.(MethodDeclarationImpl); ok {
					method.Body().Accept(collector)
				}
			}
			fragment := rtAsNil[MixinFragmentImpl](mixin.DeclaredFragment())
			fragment.SetSuperInvokedNames(rtSorted(rtSetKeys(names), strings.Compare))
		}
	}
}

func (this *libraryBuilderObj) ComputeFieldPromotability() {
	p := &fieldPromotability{
		builder:       this,
		enabled:       this.f_element.FeatureSet().IsEnabled(Feature_inference_update_2),
		info:          map[string]*nonPromotabilityInfo{},
		interfaceSets: map[InterfaceElementImpl]map[string]struct{}{},
		implSets:      map[InterfaceElementImpl]map[string]struct{}{},
	}
	p.perform()
}

// ResolveConstructors stands for ConstructorInitializerResolver.resolve. Not ported yet.
func (this *libraryBuilderObj) ResolveConstructors() {}

// ResolveDefaultValues stands for DefaultValueResolver.resolve. Not ported yet.
func (this *libraryBuilderObj) ResolveDefaultValues() {}

// ResolveMetadata stands for MetadataResolver over each unit. Not ported yet.
func (this *libraryBuilderObj) ResolveMetadata() {}

func (this *libraryBuilderObj) Declare(element Element, reference ExportableReference) {
	{
		_s8 := element.LookupName()
		_ = _s8
		if _s8 != nil {
			var lookupName string = (*_s8)
			this.f__declaredReferences[lookupName] = reference
		}
	}
}

func (this *libraryBuilderObj) ReplaceConstFieldsIfNoConstConstructor() {
	var hasConstConstructorCache map[InterfaceElement]bool = map[InterfaceElement]bool{}
	var hasConstConstructor func(element Element) bool
	hasConstConstructor = func(element Element) bool {
		if rtIs[InterfaceElement](element) {
			var result *bool = rtGetPtr(hasConstConstructorCache, element.(InterfaceElement))
			if result == nil {
				result = rtPtr(rtAny(element.(InterfaceElement).Constructors(), func(e ConstructorElement) bool {
					return e.IsConst()
				}))
				hasConstConstructorCache[element.(InterfaceElement)] = (*result)
			}
			return (*result)
		}
		return false
	}
	_ = hasConstConstructor
	for fieldFragment := range this.f_finalInstanceFields {
		var enclosingElement InstanceElementImpl = fieldFragment.EnclosingFragment().(InstanceFragmentImpl).Element().(InstanceElementImpl)
		if !hasConstConstructor(enclosingElement) {
			fieldFragment.SetConstantInitializer(nil)
		}
	}
}

func (this *libraryBuilderObj) ResolveConstructorFieldFormals() {
	for _, interfaceElement := range this.f_element.Children() {
		if !(rtIs[InterfaceElementImpl](interfaceElement)) {
			continue
		}
		if rtIs[ClassElementImpl](interfaceElement.(InterfaceElementImpl)) && interfaceElement.(ClassElementImpl).IsMixinApplication() {
			continue
		}
		for _, constructor := range rtConvSlice[ConstructorElementImpl, ConstructorElement](interfaceElement.(InterfaceElementImpl).Constructors()) {
			for _, parameter := range constructor.FormalParametersIncludingRecovery() {
				if rtIs[FieldFormalParameterElementImpl](parameter) {
					parameter.(FieldFormalParameterElementImpl).SetField(rtAsNil[FieldElementImpl](interfaceElement.(InterfaceElementImpl).GetField(func() string {
						if _v9 := func() *string {
							if _v10 := parameter.(FieldFormalParameterElementImpl).PrivateName(); _v10 != nil {
								return _v10
							}
							return parameter.(FieldFormalParameterElementImpl).Name()
						}(); _v9 != nil {
							return *_v9
						}
						return ""
					}())))
				}
			}
		}
	}
}

func (this *libraryBuilderObj) ResolveTypes(nodesToBuildType NodesToBuildType) {
	for _, linkingUnit := range this.f_units {
		var resolver ReferenceResolver = NewReferenceResolver(this.f_linker, nodesToBuildType, this.f_element.TypeSystem().(TypeSystemImpl), linkingUnit.Fragment().Scope().(LibraryFragmentScope), linkingUnit.Fragment())
		acceptNode(resolver, linkingUnit.Node())
	}
}

func (this *libraryBuilderObj) SetDefaultSupertypes() {
	var shouldResetClassHierarchies bool = false
	var objectType InterfaceTypeImpl = this.f_element.TypeProvider().(TypeProviderImpl).ObjectType().(InterfaceTypeImpl)
	for _, classElement := range rtConvSlice[ClassElementImpl, ClassElement](this.f_element.Classes()) {
		if !classElement.IsDartCoreObject() {
			if rtAsNil[InterfaceTypeImpl](classElement.Supertype()) == nil {
				shouldResetClassHierarchies = true
				classElement.SetSupertype(objectType)
			}
		}
	}
	for _, mixinElement := range rtConvSlice[MixinElementImpl, MixinElement](this.f_element.Mixins()) {
		if len(rtConvSlice[InterfaceTypeImpl, InterfaceType](mixinElement.SuperclassConstraints())) == 0 {
			shouldResetClassHierarchies = true
			mixinElement.SetSuperclassConstraints([]InterfaceTypeImpl{objectType})
		}
	}
	if shouldResetClassHierarchies {
		this.f_element.Session().(AnalysisSessionImpl).ClassHierarchy().RemoveOfLibraries(map[string]struct{}{this.f_uri: {}})
	}
}

func (this *libraryBuilderObj) StoreExportScope() {
	this.f_element.SetExportEntries(this.f_exportScope.ToExportEntries())
	var definedNames map[string]Element = map[string]Element{}
	for _, entry := range rtValues(this.f_exportScope.EntriesByName()) {
		var element ElementImpl = this.f_linker.ElementFactory().ElementOfReference3(entry.Reference())
		definedNames[entry.Name()] = element
	}
	var namespace Namespace = NewNamespace(definedNames)
	this.f_element.SetExportNamespace(namespace)
	var entryPoint Element = namespace.Get2(TopLevelFunctionElement_MAIN_FUNCTION_NAME)
	if rtIs[TopLevelFunctionElementImpl](entryPoint) {
		this.f_element.SetEntryPoint(entryPoint.(TopLevelFunctionElementImpl))
	}
}

func buildCombinators(nodes *ast.NodeList[ast.Combinator]) []NamespaceCombinator {
	var out []NamespaceCombinator
	for _, node := range nodes.Slice() {
		switch node := node.(type) {
		case *ast.ShowCombinator:
			c := NewShowElementCombinatorImpl()
			c.SetOffset(node.Keyword().Offset)
			c.SetEnd(node.End())
			c.SetShownNames(identifierNames(node.ShownNames()))
			out = append(out, c)
		case *ast.HideCombinator:
			c := NewHideElementCombinatorImpl()
			c.SetOffset(node.Keyword().Offset)
			c.SetEnd(node.End())
			c.SetHiddenNames(identifierNames(node.HiddenNames()))
			out = append(out, c)
		}
	}
	return out
}

func identifierNames(list *ast.NodeList[*ast.SimpleIdentifier]) []string {
	out := []string{}
	for _, n := range list.Slice() {
		out = append(out, n.Name())
	}
	return out
}

// buildDirectives is _buildDirectives: the directives of a unit from its syntax
// tree, with the URIs the library graph resolved. The graph's directives of a file
// are the tree's import, export and part directives in order.
func (this *libraryBuilderObj) buildDirectives(containerUnit LibraryFragmentImpl, file *libgraph.File, node CompilationUnitImpl) {
	var importNodes []*ast.ImportDirective
	var exportNodes []*ast.ExportDirective
	var partNodes []*ast.PartDirective
	for _, d := range node.Directives().Slice() {
		switch d := d.(type) {
		case *ast.ImportDirective:
			importNodes = append(importNodes, d)
		case *ast.ExportDirective:
			exportNodes = append(exportNodes, d)
		case *ast.PartDirective:
			partNodes = append(partNodes, d)
		}
	}
	exports := []LibraryExportImpl{}
	for i, state := range file.Exports {
		exports = append(exports, this.buildLibraryExport(state, rtElementAtOrNull(exportNodes, i)))
	}
	containerUnit.SetLibraryExports(exports)
	imports := []LibraryImportImpl{}
	for i, state := range file.Imports {
		imports = append(imports, this.buildLibraryImport(containerUnit, state, rtElementAtOrNull(importNodes, i)))
	}
	if file == this.f_file && file.CoreImport != nil {
		imports = append(imports, this.buildLibraryImport(containerUnit, file.CoreImport, nil))
	}
	containerUnit.SetLibraryImports(imports)
	parts := []PartIncludeImpl{}
	for _, state := range file.Parts {
		parts = append(parts, this.buildPartInclude(containerUnit, file, state))
	}
	containerUnit.SetParts(parts)
}

func relativeUri(u libgraph.DirURI) string { return u.Relative.String() }

// directiveUri is the URI of an import or export as the analyzer links it.
func (this *libraryBuilderObj) directiveUri(state *libgraph.DirectiveState) DirectiveUri {
	u := state.SelectedURI()
	switch u.Kind {
	case libgraph.WithFile:
		if u.File.IsLibrary() {
			library := this.f_linker.ElementFactory().LibraryOfUri2(u.File.URIString())
			return NewDirectiveUriWithLibraryImpl(library, relativeUri(u), *u.Rel, library.Source())
		}
		return NewDirectiveUriWithSourceImpl(relativeUri(u), *u.Rel, sourceOf(u.File))
	case libgraph.WithURI:
		return NewDirectiveUriWithRelativeUriImpl(relativeUri(u), *u.Rel)
	case libgraph.WithString:
		return NewDirectiveUriWithRelativeUriStringImpl(*u.Rel)
	}
	return NewDirectiveUriImpl()
}

func (this *libraryBuilderObj) buildLibraryExport(state *libgraph.DirectiveState, node *ast.ExportDirective) LibraryExportImpl {
	var combinators []NamespaceCombinator
	if node != nil {
		combinators = buildCombinators(node.Combinators())
	}
	return NewLibraryExportImpl(combinators, state.Offset, this.directiveUri(state))
}

func (this *libraryBuilderObj) buildLibraryImport(containerUnit LibraryFragmentImpl, state *libgraph.DirectiveState, node *ast.ImportDirective) LibraryImportImpl {
	var prefixFragment PrefixFragmentImpl
	var combinators []NamespaceCombinator
	if node != nil {
		if prefix := node.Prefix(); prefix != nil {
			var name *string
			var nameOffset *int
			if !prefix.Token().IsSynthetic() {
				name, nameOffset = rtPtr(prefix.Name()), rtPtr(prefix.Token().Offset)
			}
			prefixFragment = this.buildLibraryImportPrefixFragment(node.DeferredKeyword() != nil, containerUnit, prefix.Token().Offset, name, nameOffset)
		}
		combinators = buildCombinators(node.Combinators())
	}
	return NewLibraryImportImpl(combinators, state.Offset, node == nil, prefixFragment, this.directiveUri(state))
}

func (this *libraryBuilderObj) buildLibraryImportPrefixFragment(isDeferred bool, libraryFragment LibraryFragmentImpl, offset int, name *string, nameOffset *int) PrefixFragmentImpl {
	fragment := NewPrefixFragmentImpl(nil, isDeferred, name, nameOffset)
	fragment.SetOffset(offset)
	id := ""
	if name != nil {
		id = *name
	} else {
		id = "#" + strconv.Itoa(this.f__nextLocalReferenceId)
		this.f__nextLocalReferenceId++
	}
	libraryFragment.BindLibraryImportPrefixElement(fragment, id)
	return fragment
}

func (this *libraryBuilderObj) buildPartInclude(containerUnit LibraryFragmentImpl, container *libgraph.File, state *libgraph.DirectiveState) PartIncludeImpl {
	u := state.SelectedURI()
	var directiveUri DirectiveUri
	switch u.Kind {
	case libgraph.WithFile:
		if part := libgraph.IncludedPart(container, state); part != nil {
			partUnitNode := this.f_linker.f_parse(part)
			libraryFragment := NewLibraryFragmentImpl(this.f_element, NewLineInfo(partUnitNode.LineInfo().LineStarts), sourceOf(part))
			partUnitNode.SetDeclaredFragment(libraryFragment)
			libraryFragment.SetIsOriginNotExistingFile(!part.Exists)
			libraryFragment.SetCodeRange(0, partUnitNode.Length())
			this.f_units = append(this.f_units, NewLinkingUnit(libraryFragment, partUnitNode))
			this.buildDirectives(libraryFragment, part, partUnitNode)
			directiveUri = NewDirectiveUriWithUnitImpl(libraryFragment, relativeUri(u), *u.Rel)
		} else {
			directiveUri = NewDirectiveUriWithSourceImpl(relativeUri(u), *u.Rel, sourceOf(u.File))
		}
	case libgraph.WithURI:
		directiveUri = NewDirectiveUriWithRelativeUriImpl(relativeUri(u), *u.Rel)
	case libgraph.WithString:
		directiveUri = NewDirectiveUriWithRelativeUriStringImpl(*u.Rel)
	default:
		directiveUri = NewDirectiveUriImpl()
	}
	return NewPartIncludeImpl(state.Offset, directiveUri)
}

func (this *libraryBuilderObj) createLoadLibraryReference() {
	this.f_element.SetLoadLibraryProvider(NewLoadLibraryFunctionProvider(this.f_references.DeclareTopLevelFunction(rtPtr(TopLevelFunctionElement_LOAD_LIBRARY_NAME))))
}

func (this *libraryBuilderObj) declareDartCoreDynamicNever() {
	if this.f_reference.UriString() == "dart:core" {
		this.f_reference.DynamicRef().SetElement(DynamicElementImpl_instance)
		this.self.Declare(DynamicElementImpl_instance, this.f_reference.DynamicRef())
		this.f_reference.NeverRef().SetElement(NeverElementImpl_instance)
		this.self.Declare(NeverElementImpl_instance, this.f_reference.NeverRef())
	}
}

// LibraryBuilder_build is LibraryBuilder.build: the element of a library file and
// its defining unit, registered with the linker.
func LibraryBuilder_build(libraryFile *libgraph.File, linker *linkerObj) {
	elementFactory := linker.ElementFactory()
	libraryReference := linker.RootReference().GetOrCreateLibrary(libraryFile.URIString())
	libraryUnitNode := linker.f_parse(libraryFile)
	name, nameOffset, nameLength := "", -1, 0
	for _, directive := range libraryUnitNode.Directives().Slice() {
		if directive, ok := directive.(LibraryDirectiveImpl); ok {
			if nameIdentifier := directive.Name(); nameIdentifier != nil {
				var parts []string
				for _, t := range nameIdentifier.Tokens() {
					parts = append(parts, t.Lexeme())
				}
				name = strings.Join(parts, "")
				nameOffset = nameIdentifier.Offset()
				nameLength = nameIdentifier.Length()
			}
			break
		}
	}
	libraryElement := NewLibraryElementImpl(elementFactory.AnalysisContext(), elementFactory.AnalysisSession(), name, nameOffset, nameLength, featureSet{libraryUnitNode.FeatureSet()})
	if !libraryFile.Exists {
		libraryElement.SetIsSynthetic(true)
	}
	libraryElement.SetLanguageVersion(languageVersion(libraryUnitNode.LanguageVersion()))
	libraryElement.SetReference(libraryReference)
	libraryReference.SetElement(libraryElement)
	libraryFragment := NewLibraryFragmentImpl(libraryElement, NewLineInfo(libraryUnitNode.LineInfo().LineStarts), sourceOf(libraryFile))
	libraryUnitNode.SetDeclaredFragment(libraryFragment)
	libraryFragment.SetIsOriginNotExistingFile(!libraryFile.Exists)
	libraryFragment.SetCodeRange(0, libraryUnitNode.Length())
	libraryElement.SetFirstFragment(libraryFragment)
	linkingUnits := []LinkingUnit{NewDefiningLinkingUnit(libraryFragment, libraryUnitNode)}
	builder := NewLibraryBuilder_(libraryElement, libraryFile, linker, libraryReference, linkingUnits, libraryFile.URIString()).(*libraryBuilderObj)
	builder.createLoadLibraryReference()
	elementFactory.SetLibraryTypeSystem(libraryElement)
	linker.addBuilder(builder)
}
