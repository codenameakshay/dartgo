package resolve

import . "github.com/codenameakshay/dartgo/internal/model"

// The linker has resolved the types, bounds, default values and redirections of declared
// elements from the same text that resolution visits again. Dart writes them a second time.
// Here libraries that can see each other are analyzed at the same time, so what the linker
// set must not be written again.

func setFormalParameterType(element FormalParameterElementImpl, value TypeImpl) {
	if !IsLinked(element) {
		element.SetType(value)
	}
}

func setTypeParameterBound(element TypeParameterElementImpl, value TypeImpl) {
	if !IsLinked(element) {
		element.SetBound(value)
	}
}

// hasLinkedTypeParameters reports whether the linker computed the default types of list.
func hasLinkedTypeParameters(list TypeParameterListImpl) bool {
	for _, p := range list.TypeParameters().Slice() {
		return IsLinked(rtAsNil[TypeParameterFragmentImpl](p.DeclaredFragment()).Element().(TypeParameterElementImpl))
	}
	return false
}

func setRedirectedConstructor(element ConstructorElementImpl, value InternalConstructorElement) {
	if !IsLinked(element) {
		element.SetRedirectedConstructor(value)
	}
}

func setDefaultValue(fragment FormalParameterFragmentImpl, value ExpressionImpl) {
	if element := fragment.Element().(FormalParameterElementImpl); !IsLinked(element) {
		fragment.SetConstantInitializer(value)
		element.ResetConstantInitializer()
	}
}
