package portproof

import "strings"

// Hand-written stand-ins for the parts of the analyzer's element model and type
// system that the translated type algebra and subtype files call into. The
// translated files never edit these; each stub is as small as the callers need.

type SharedType interface{}
type SharedDynamicType interface{}
type SharedFunctionType interface{}
type SharedInvalidType interface{}
type SharedNullType interface{}
type SharedRecordType interface{}
type SharedUnknownType interface{}
type SharedVoidType interface{}
type SharedNamedType interface{}

type Variance interface {
	IsCovariant() bool
	IsContravariant() bool
	IsInvariant() bool
}

type Element interface {
	Name() *string
	Library() LibraryElement
}

type LibraryElement interface {
	Element
	Uri() string
}

type LibraryElementImpl interface {
	LibraryElement
	IsDartAsync() bool
	IsDartCore() bool
	Internal() LibraryElementImplInternal
}

type LibraryElementImplInternal interface {
	InheritanceManager() InheritanceManager3
}

type TypeParameterElement interface {
	Element
	Bound() DartType
}

type TypeParameterElementImpl interface {
	TypeParameterElement
	IsLegacyCovariant() bool
	Variance() Variance
	SetVariance(v Variance)
	SetBound(v DartType)
	DefaultType() TypeImpl
	Instantiate(nullabilitySuffix NullabilitySuffix) TypeParameterTypeImpl
}

type TypeParameterFragmentImpl interface{}

type FormalParameterElement interface {
	Element
	Type() DartType
	IsNamed() bool
	IsOptional() bool
	IsPositional() bool
	IsRequiredNamed() bool
	IsRequiredPositional() bool
	IsOptionalPositional() bool
	IsOptionalNamed() bool
}

type InternalFormalParameterElement interface {
	FormalParameterElement
	IsRequired() bool
	Substitute(s Substitution) InternalFormalParameterElement
}

type FormalParameterElementImpl interface {
	InternalFormalParameterElement
}

type TypeParameterizedElement interface{ Element }

type ExecutableElement interface {
	Element
	FormalParameters() []FormalParameterElement
	ReturnType() DartType
	TypeParameters() []TypeParameterElement
}

type InternalExecutableElement interface {
	ExecutableElement
	Substitute(s Substitution) InternalExecutableElement
}
type MethodElement interface{ ExecutableElement }
type GetterElement interface{ ExecutableElement }
type SetterElement interface{ ExecutableElement }
type ConstructorElement interface{ ExecutableElement }
type InternalMethodElement interface {
	InternalExecutableElement
	MethodElement
}
type InternalGetterElement interface {
	InternalExecutableElement
	GetterElement
}
type InternalSetterElement interface {
	InternalExecutableElement
	SetterElement
}
type InternalConstructorElement interface {
	InternalExecutableElement
	ConstructorElement
}
type MethodElementImpl interface{ InternalMethodElement }
type GetterElementImpl interface{ InternalGetterElement }
type SetterElementImpl interface{ InternalSetterElement }
type ConstructorElementImpl interface {
	InternalConstructorElement
	IsAccessibleIn(library LibraryElement) bool
}

type InterfaceElement interface {
	Element
	TypeParameters() []TypeParameterElement
	Supertype() InterfaceType
	Interfaces() []InterfaceType
	Mixins() []InterfaceType
	AllSupertypes() []InterfaceType
	ThisType() InterfaceType
}

type InterfaceElementImpl interface {
	InterfaceElement
	Constructors() []ConstructorElement
	UnnamedConstructor() ConstructorElement
	GetNamedConstructor(name string) ConstructorElement
	GetGetter(name string) GetterElement
	GetMethod(name string) MethodElement
	GetSetter(name string) SetterElement
	Getters() []GetterElement
	Methods() []MethodElement
	Setters() []SetterElement
	InheritedConcreteMembers() map[Name]InternalExecutableElement
	InterfaceMembers() map[Name]InternalExecutableElement
	LookupStaticGetter(name string, library LibraryElement) GetterElement
	LookupStaticMethod(name string, library LibraryElement) MethodElement
	LookupStaticSetter(name string, library LibraryElement) SetterElement
}

type ExtensionTypeElement interface {
	InterfaceElement
	Representation() FieldElement
}

type FieldElement interface {
	Element
	Type() DartType
}

type ClassElementImpl interface {
	InterfaceElementImpl
	IsDartCoreEnum() bool
	InstantiateImpl(nullabilitySuffix NullabilitySuffix, typeArguments []TypeImpl) InterfaceTypeImpl
}
type MixinElementImpl interface {
	InterfaceElementImpl
	SuperclassConstraints() []InterfaceType
}

type TypeAliasElement interface{ Element }
type TypeAliasElementImpl interface{ TypeAliasElement }

type SubstitutedConstructorElementImpl interface{ InternalConstructorElement }

type DynamicElementImpl interface{ Element }
type NeverElementImpl interface{ Element }

type Name struct{ Library, Base string }

func NewName(library string, name string) Name { return Name{library, name} }

type InheritanceManager3 interface {
	GetInherited(element InterfaceElement, name Name) InternalExecutableElement
	GetMember3(t InterfaceType, name Name, concrete bool, forMixinIndex int, forSuper bool) InternalExecutableElement
}

type TypeSystemImpl interface {
	RelateTypeParameters(f []TypeParameterElementImpl, g []TypeParameterElementImpl) RelatedTypeParameters2
	TypeProvider() TypeProviderImpl
	NullNone() InterfaceTypeImpl
	ObjectNone() InterfaceTypeImpl
	ObjectQuestion() InterfaceTypeImpl
}

type TypeProviderImpl interface {
	FutureElement() InterfaceElementImpl
}

type ElementDisplayStringBuilder interface {
	WriteDynamicType()
	WriteFunctionType(t FunctionType)
	WriteInterfaceType(t InterfaceType)
	WriteInvalidType()
	WriteNeverType(t NeverType)
	WriteRecordType(t RecordType)
	WriteTypeParameterType(t TypeParameterType)
	WriteUnknownInferredType()
	WriteVoidType()
	String() string
}

type RelatedTypeParameters2 interface {
	TypeParameterTypes() []TypeParameterTypeImpl
}

type FunctionTypeBuilder interface {
	TypeImpl
	FormalParameters() []FormalParameterElementImpl
	ReturnType() TypeImpl
	TypeParameters() []TypeParameterElementImpl
}
type NamedTypeBuilder interface {
	TypeImpl
	Arguments() []TypeImpl
	Linker() any
	TypeSystem() TypeSystemImpl
}
type RecordTypeBuilder interface{ TypeImpl }

type Keyword struct{ lexeme string }

func (k Keyword) Lexeme() string { return k.lexeme }

var Keyword_DYNAMIC = Keyword{"dynamic"}
var Keyword_VOID = Keyword{"void"}

func FormalParameterElementMixinExtension_copyWith(p InternalFormalParameterElement, kind any, name *string, t TypeImpl) FormalParameterElementImpl {
	panic("stub")
}

func TypeParameterElement2Extension_freshCopy(p TypeParameterElement) TypeParameterElementImpl {
	panic("stub")
}

func TypeParameterElementImplExtension_asElement2(p TypeParameterFragmentImpl) TypeParameterElementImpl {
	panic("stub")
}

func NewTypeParameterElementImpl_synthetic(name string) TypeParameterElementImpl { panic("stub") }

func SubstitutedConstructorElementImpl_from2(c ConstructorElementImpl, t InterfaceType) InternalConstructorElement {
	panic("stub")
}

func NewFunctionTypeBuilder(formalParameters []FormalParameterElementImpl, alias InstantiatedTypeAliasElementImpl, nullabilitySuffix NullabilitySuffix, returnType TypeImpl, typeParameters []TypeParameterElementImpl) FunctionTypeBuilder {
	panic("stub")
}

func NewNamedTypeBuilder(arguments []TypeImpl, element Element, linker any, alias InstantiatedTypeAliasElementImpl, nullabilitySuffix NullabilitySuffix, typeSystem TypeSystemImpl) NamedTypeBuilder {
	panic("stub")
}

type displayBuilder struct {
	b               strings.Builder
	withNullability bool
}

func NewElementDisplayStringBuilder(multiline bool, preferTypeAlias bool, withNullability bool) ElementDisplayStringBuilder {
	return &displayBuilder{withNullability: withNullability}
}

func (d *displayBuilder) suffix(t DartType) {
	if d.withNullability && t.NullabilitySuffix() == NullabilitySuffix_question {
		d.b.WriteString("?")
	}
}

func (d *displayBuilder) WriteDynamicType() { d.b.WriteString("dynamic") }
func (d *displayBuilder) WriteVoidType()    { d.b.WriteString("void") }
func (d *displayBuilder) WriteInvalidType() { d.b.WriteString("InvalidType") }
func (d *displayBuilder) WriteUnknownInferredType() {
	d.b.WriteString("_")
}
func (d *displayBuilder) WriteNeverType(t NeverType) {
	d.b.WriteString("Never")
	d.suffix(t)
}
func (d *displayBuilder) WriteTypeParameterType(t TypeParameterType) {
	d.b.WriteString(*t.Element().Name())
	d.suffix(t)
}
func (d *displayBuilder) WriteInterfaceType(t InterfaceType) {
	d.b.WriteString(*t.Element().Name())
	if args := t.TypeArguments(); len(args) > 0 {
		d.b.WriteString("<")
		for i, a := range args {
			if i > 0 {
				d.b.WriteString(", ")
			}
			a.(TypeImpl).AppendTo(d)
		}
		d.b.WriteString(">")
	}
	d.suffix(t)
}
func (d *displayBuilder) WriteFunctionType(t FunctionType) { d.b.WriteString("Function") }
func (d *displayBuilder) WriteRecordType(t RecordType)     { d.b.WriteString("Record") }
func (d *displayBuilder) String() string                   { return d.b.String() }

type ExtensionTypeErasure interface{ Perform(t DartType) TypeImpl }

func NewExtensionTypeErasure() ExtensionTypeErasure { panic("stub") }

var DynamicElementImpl_instance DynamicElementImpl
var NeverElementImpl_instance NeverElementImpl

func IterableExtension_toFixedList[T any](s []T) []T                  { return s }
func IterableExtension_sortedBy[T any](s []T, key func(T) string) []T { return s }
func MapExtension_mapValue[K comparable, V any](m map[K]V, f func(V) InternalExecutableElement) map[K]ExecutableElement {
	r := make(map[K]ExecutableElement, len(m))
	for k, v := range m {
		r[k] = f(v)
	}
	return r
}
