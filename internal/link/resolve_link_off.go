//go:build !dartgo_resolve

package link

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// The linker without expression resolution: build without the dartgo_resolve
// tag until internal/resolve is complete.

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
// constructor name. An alias is instantiated to its bounds.
func rawRedirectTarget(scope Scope, typeName, constructorName string, library LibraryElementImpl, enclosing InterfaceElementImpl) InternalConstructorElement {
	var t InterfaceTypeImpl
	switch e := scope.Lookup(typeName).Getter().(type) {
	case InterfaceElementImpl:
		t = inferRedirectedConstructorType(e, enclosing, library)
	case TypeAliasElementImpl:
		t, _ = library.TypeSystem().(TypeSystemImpl).InstantiateTypeAliasToBounds(e, NullabilitySuffix_none).(InterfaceTypeImpl)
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

// propertyTypeInference is _PropertyInducingElementTypeInference without the
// AstResolver: an initializer's type is known only for an enum constant (the
// enum's type, which its synthetic `E(...)` creation has) and a literal
// (literalInitializerType); any other initializer is dynamic until expression
// resolution is ported.
func (p *propertyTypeInference) Perform() Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl {
	library := p.element.Library().(LibraryElementImpl)
	if field, ok := p.element.(FieldElementImpl); ok && field.IsEnumConstant() {
		if enum, ok := field.EnclosingElement().(EnumElementImpl); ok {
			return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{IsTypeInferredFromInitializer: true, Type: enum.ThisType().(TypeImpl)}
		}
	}
	var initializer ast.Expression
	for _, fragment := range p.element.Fragments() {
		switch node := p.linker.GetLinkingNode(fragment.(FragmentImpl)).(type) {
		case *ast.VariableDeclaration:
			if node.Initializer() != nil {
				initializer = node.Initializer()
			}
		case ast.FormalParameter:
			if clause := node.DefaultClause(); clause != nil {
				initializer = clause.Value()
			} else if _, regular := node.(*ast.RegularFormalParameter); regular && node.FunctionTypedSuffix() == nil {
				return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: library.TypeSystem().(TypeSystemImpl).ObjectQuestion()}
			}
		}
	}
	if initializer == nil {
		return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: DynamicTypeImpl_instance}
	}
	t := literalInitializerType(library, initializer)
	if t == nil {
		return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: DynamicTypeImpl_instance}
	}
	if t.IsDartCoreNull() {
		if field, ok := p.element.(FieldElementImpl); ok && field.DeclaringFormalParameter() != nil {
			t = library.TypeSystem().(TypeSystemImpl).ObjectQuestion()
		} else {
			t = DynamicTypeImpl_instance
		}
	}
	return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{IsTypeInferredFromInitializer: true, Type: t}
}

// literalInitializerType is the static type of a literal expression, or nil.
func literalInitializerType(library LibraryElementImpl, e ast.Expression) TypeImpl {
	tp := library.TypeProvider()
	switch e := e.(type) {
	case *ast.ParenthesizedExpression:
		return literalInitializerType(library, e.Expression())
	case *ast.IntegerLiteral:
		return tp.IntType().(TypeImpl)
	case *ast.DoubleLiteral:
		return tp.DoubleType().(TypeImpl)
	case *ast.BooleanLiteral:
		return tp.BoolType().(TypeImpl)
	case *ast.SimpleStringLiteral, *ast.AdjacentStrings, *ast.StringInterpolation:
		return tp.StringType().(TypeImpl)
	case *ast.NullLiteral:
		return tp.NullType().(TypeImpl)
	}
	return nil
}

// resolveConstantInitializers stands for ConstantInitializersResolver.perform.
func resolveConstantInitializers(*linkerObj) {}

// ResolveDefaultValues stands for DefaultValueResolver.resolve.
func (this *libraryBuilderObj) ResolveDefaultValues() {}

// ResolveMetadata stands for MetadataResolver over each unit.
func (this *libraryBuilderObj) ResolveMetadata() {}
