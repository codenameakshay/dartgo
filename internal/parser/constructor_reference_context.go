// Port of constructor_reference_context.dart.

package parser

type ConstructorReferenceContext int

const (
	ConstructorReferenceContextNew ConstructorReferenceContext = iota
	ConstructorReferenceContextConst
	ConstructorReferenceContextImplicit
	ConstructorReferenceContextRedirectingFactory
)

var constructorReferenceContextNames = [...]string{"New", "Const", "Implicit", "RedirectingFactory"}

var ConstructorReferenceContextValues = []ConstructorReferenceContext{ConstructorReferenceContextNew, ConstructorReferenceContextConst, ConstructorReferenceContextImplicit, ConstructorReferenceContextRedirectingFactory}

func (this ConstructorReferenceContext) Name() string { return constructorReferenceContextNames[this] }

func (this ConstructorReferenceContext) Index() int { return int(this) }

func (this ConstructorReferenceContext) String() string {
	return "ConstructorReferenceContext." + constructorReferenceContextNames[this]
}
