//go:build wip

package link

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// ResolveConstructors is the part of ConstructorInitializerResolver.resolve the
// element model keeps: each constructor's redirectedConstructor. The analyzer
// resolves the whole declaration with AstResolver; here the redirect's type goes
// through the reference resolver and types builder, and the constructor is looked
// up as ElementResolver does.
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
			element := c.(ConstructorElementImpl)
			if !element.IsOriginDeclaration() {
				continue
			}
			for _, fragment := range element.Fragments() {
				node, ok := this.f_linker.GetLinkingNode(fragment.(FragmentImpl)).(*ast.ConstructorDeclaration)
				if !ok {
					continue
				}
				if node.FactoryKeyword() != nil {
					if redirect := node.RedirectedConstructor(); redirect != nil {
						element.SetRedirectedConstructor(this.redirectedFactoryTarget(interfaceElement, fragment.(FragmentImpl), node, redirect))
					}
					continue
				}
				for _, initializer := range node.Initializers().Slice() {
					invocation, ok := initializer.(*ast.RedirectingConstructorInvocation)
					if !ok {
						continue
					}
					name := "new"
					if n := invocation.ConstructorName(); n != nil {
						name = n.Name()
					}
					if target := rtAsNil[ConstructorElementImpl](interfaceElement.GetNamedConstructor(name)); target != nil {
						element.SetRedirectedConstructor(target)
					}
				}
			}
		}
	}
}

// redirectedFactoryTarget is ElementResolver.visitConstructorName for the
// redirect of a factory: InterfaceTypeImpl.lookUpConstructor on its type.
func (this *libraryBuilderObj) redirectedFactoryTarget(enclosing InterfaceElementImpl, fragment FragmentImpl, node *ast.ConstructorDeclaration, redirect *ast.ConstructorName) InternalConstructorElement {
	scope := node.FormalParameterInitializerScope()
	if scope == nil {
		return nil
	}
	typeNode := redirect.Type()
	if redirect.Name() == nil && typeNode.ImportPrefix() != nil && typeNode.TypeArguments() == nil {
		if _, isPrefix := scope.Lookup(typeNode.ImportPrefix().Name().Lexeme()).Getter().(PrefixElement); !isPrefix {
			return rawRedirectTarget(scope, typeNode.ImportPrefix().Name().Lexeme(), typeNode.Name().Lexeme(), this.f_element, enclosing)
		}
	}
	nodes := NewNodesToBuildType()
	libraryFragment := fragment.LibraryFragment().(LibraryFragmentImpl)
	acceptNode(NewReferenceResolver(this.f_linker, nodes, this.f_element.TypeSystem().(TypeSystemImpl), scope, libraryFragment), redirect.Type())
	NewTypesBuilder(this.f_linker).Build(nodes)
	t, ok := redirect.Type().Type().(InterfaceTypeImpl)
	if !ok || t == nil {
		return nil
	}
	if e, isInterface := typeNode.Element().(InterfaceElementImpl); isInterface && typeNode.TypeArguments() == nil {
		t = inferRedirectedConstructorType(e, enclosing, this.f_element)
	}
	var name *string
	if n := redirect.Name(); n != nil {
		name = rtPtr(n.Name())
	}
	return rtAsNil[InternalConstructorElement](t.LookUpConstructor(name, this.f_element))
}

// rawRedirectTarget is the redirect `= C.name` the parser read as the type `name`
// with the import prefix `C`: NamedTypeResolver rewrites it to the type C and the
// constructor name. Only a class (or an alias of one) without type parameters is
// handled; a generic alias needs the type arguments the analyzer infers.
func rawRedirectTarget(scope Scope, typeName, constructorName string, library LibraryElementImpl, enclosing InterfaceElementImpl) InternalConstructorElement {
	var t InterfaceTypeImpl
	switch e := scope.Lookup(typeName).Getter().(type) {
	case InterfaceElementImpl:
		t = inferRedirectedConstructorType(e, enclosing, library)
	case TypeAliasElementImpl:
		if len(e.TypeParameters()) == 0 {
			t, _ = e.AliasedType().(InterfaceTypeImpl)
		}
	}
	if t == nil {
		return nil
	}
	return rtAsNil[InternalConstructorElement](t.LookUpConstructor(&constructorName, library))
}

// inferRedirectedConstructorType is NamedTypeResolver._inferRedirectedConstructor:
// the type of a redirect to element written without type arguments, inferred
// from the enclosing class's type.
func inferRedirectedConstructorType(element, enclosing InterfaceElementImpl, library LibraryElementImpl) InterfaceTypeImpl {
	if element == enclosing || len(element.TypeParameters()) == 0 {
		t, _ := element.ThisType().(InterfaceTypeImpl)
		return t
	}
	typeSystem := library.TypeSystem().(TypeSystemImpl)
	features := library.FeatureSet()
	inferrer := typeSystem.SetupGenericTypeInference(enclosing.ThisType().(TypeImpl), nil, element.ThisType().(TypeImpl), nil, nil,
		features.IsEnabled(Feature_generic_metadata), features.IsEnabled(Feature_inference_using_bounds), false, nil, false, false,
		rtConvSlice[TypeParameterElementImpl, TypeParameterElement](element.TypeParameters()), NewTypeSystemOperations(typeSystem, false))
	return element.InstantiateImpl(NullabilitySuffix_none, inferrer.ChooseFinalTypes())
}
