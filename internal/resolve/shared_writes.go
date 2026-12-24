package resolve

import . "github.com/codenameakshay/dartgo/internal/model"

// The linker has resolved the types, bounds, default values and redirections of declared
// elements from the same text that resolution visits again. Dart writes them a second time.
// Here libraries that can see each other are analyzed at the same time, so what the linker
// set must not be written again. In code with errors the second value can differ, such as
// the bound of a type parameter that extends itself. Then KeepsLinked marks the library, and
// it is analyzed again in order, on elements that are not frozen.

func setFormalParameterType(element FormalParameterElementImpl, value TypeImpl) {
	if !KeepsLinked(element, func() bool { return SameType(element.Type(), value) }) {
		element.SetType(value)
	}
}

func setTypeParameterBound(element TypeParameterElementImpl, value TypeImpl) {
	if !KeepsLinked(element, func() bool { return SameType(element.Bound(), value) }) {
		element.SetBound(value)
	}
}

func setRedirectedConstructor(element ConstructorElementImpl, value InternalConstructorElement) {
	same := func() bool {
		linked := rtAsNil[InternalConstructorElement](element.RedirectedConstructor())
		if linked == nil || value == nil {
			return linked == nil && value == nil
		}
		return linked.BaseElement() == value.BaseElement() && SameType(linked.ReturnType(), value.ReturnType())
	}
	if !KeepsLinked(element, same) {
		element.SetRedirectedConstructor(value)
	}
}

func setDefaultValue(fragment FormalParameterFragmentImpl, value ExpressionImpl) {
	element := fragment.Element().(FormalParameterElementImpl)
	if !KeepsLinked(element, func() bool { return element.ConstantInitializer2() != nil && fragment.ConstantInitializer2() != nil }) {
		fragment.SetConstantInitializer(value)
		element.ResetConstantInitializer()
	}
}
