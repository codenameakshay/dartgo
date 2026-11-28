package model

import (
	"github.com/codenameakshay/dartgo/internal/flow"
	"github.com/codenameakshay/dartgo/internal/typeinfer"
)

type taOps = typeinfer.TypeAnalyzerOperations[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type taMixinObj = typeinfer.TypeAnalyzerOperationsMixinObj[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type TypeSystemOperations interface {
	typeinfer.TypeAnalyzerOperationsMixin[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]
	StrictCasts() bool
	TypeSystem() TypeSystemImpl
}

type typeSystemOperationsObj struct {
	taMixinObj
	self          TypeSystemOperations
	f_strictCasts bool
	f_typeSystem  TypeSystemImpl
}

func NewTypeSystemOperations(typeSystem TypeSystemImpl, strictCasts bool) TypeSystemOperations {
	o := &typeSystemOperationsObj{}
	o.self = o
	typeinfer.Init_TypeAnalyzerOperationsMixin(&o.taMixinObj, o)
	o.f_typeSystem = typeSystem
	o.f_strictCasts = strictCasts
	return o
}

func (this *typeSystemOperationsObj) StrictCasts() bool          { return this.f_strictCasts }
func (this *typeSystemOperationsObj) TypeSystem() TypeSystemImpl { return this.f_typeSystem }

func tsoView(t TypeImpl) flow.SharedTypeView { return flow.NewSharedTypeView(t) }

func tsoSchema(t TypeImpl) flow.SharedTypeSchemaView { return flow.NewSharedTypeSchemaView(t) }

func tsoType(v flow.SharedTypeView) TypeImpl { return v.Unwrap().(TypeImpl) }

func tsoSchemaType(v flow.SharedTypeSchemaView) TypeImpl { return v.Unwrap().(TypeImpl) }

func tsoTypeOrNil(t flow.SharedType) TypeImpl {
	if t == nil {
		return nil
	}
	return t.(TypeImpl)
}

func dartShared(t DartType) flow.SharedType {
	if t == nil {
		return nil
	}
	return t.(TypeImpl)
}

func tsoTypeParameters(ps []flow.SharedTypeParameter) []TypeParameterElementImpl {
	out := make([]TypeParameterElementImpl, len(ps))
	for i, p := range ps {
		out[i] = p.(TypeParameterElementImpl)
	}
	return out
}

func (this *typeSystemOperationsObj) BoolType() flow.SharedTypeView {
	return tsoView(this.f_typeSystem.TypeProvider().BoolType().(TypeImpl))
}

func (this *typeSystemOperationsObj) DoubleType() flow.SharedTypeView {
	panic("TODO(paulberry)")
}

func (this *typeSystemOperationsObj) DynamicType() flow.SharedTypeView {
	return tsoView(this.f_typeSystem.TypeProvider().DynamicType().(TypeImpl))
}

func (this *typeSystemOperationsObj) ErrorType() flow.SharedTypeView {
	return tsoView(InvalidTypeImpl_instance)
}

func (this *typeSystemOperationsObj) IntType() flow.SharedTypeView {
	panic("TODO(paulberry)")
}

func (this *typeSystemOperationsObj) NeverType() flow.SharedTypeView {
	return tsoView(this.f_typeSystem.TypeProvider().NeverType().(TypeImpl))
}

func (this *typeSystemOperationsObj) NullType() flow.SharedTypeView {
	return tsoView(this.f_typeSystem.TypeProvider().NullType().(TypeImpl))
}

func (this *typeSystemOperationsObj) ObjectQuestionType() flow.SharedTypeView {
	return tsoView(this.f_typeSystem.ObjectQuestion())
}

func (this *typeSystemOperationsObj) ObjectType() flow.SharedTypeView {
	return tsoView(this.f_typeSystem.ObjectNone())
}

func (this *typeSystemOperationsObj) UnknownType() flow.SharedTypeSchemaView {
	return tsoSchema(UnknownInferredType_instance)
}

func (this *typeSystemOperationsObj) ClassifyType(type_ flow.SharedTypeView) flow.TypeClassification {
	unwrapped := tsoType(type_)
	if _, ok := unwrapped.(InvalidType); ok {
		return flow.TypeClassification_potentiallyNullable
	} else if this.self.IsSubtypeOfInternal(unwrapped, this.f_typeSystem.TypeProvider().ObjectType().(TypeImpl)) {
		return flow.TypeClassification_nonNullable
	} else if this.self.IsSubtypeOfInternal(unwrapped, this.f_typeSystem.TypeProvider().NullType().(TypeImpl)) {
		return flow.TypeClassification_nullOrEquivalent
	}
	return flow.TypeClassification_potentiallyNullable
}

func (this *typeSystemOperationsObj) CreateTypeConstraintGenerator(inferenceUsingBoundsIsEnabled bool, typeAnalyzerOperations taOps, typeConstraintGenerationDataForTesting typeinfer.TypeConstraintGenerationDataForTesting[PromotableElementImpl, AstNodeImpl], typeParametersToInfer []flow.SharedTypeParameterView) typeinfer.TypeConstraintGenerator[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl] {
	params := make([]TypeParameterElementImpl, len(typeParametersToInfer))
	for i, p := range typeParametersToInfer {
		params[i] = p.UnwrapTypeParameterViewAsTypeParameterStructure().(TypeParameterElementImpl)
	}
	return NewTypeConstraintGatherer(typeConstraintGenerationDataForTesting, inferenceUsingBoundsIsEnabled, params, typeAnalyzerOperations.(TypeSystemOperations))
}

func (this *typeSystemOperationsObj) ExtensionTypeErasure(type_ flow.SharedTypeView) flow.SharedTypeView {
	return tsoView(tsoType(type_).ExtensionTypeErasure().(TypeImpl))
}

func (this *typeSystemOperationsObj) Factor(from flow.SharedTypeView, what flow.SharedTypeView) flow.SharedTypeView {
	return tsoView(this.f_typeSystem.Factor(tsoType(from), tsoType(what)))
}

func (this *typeSystemOperationsObj) Flatten(type_ flow.SharedTypeView) flow.SharedTypeView {
	return tsoView(this.f_typeSystem.Flatten(tsoType(type_)).(TypeImpl))
}

func (this *typeSystemOperationsObj) FutureOrTypeInternal(argumentType flow.SharedType) flow.SharedType {
	return this.f_typeSystem.TypeProvider().FutureOrType(argumentType.(TypeImpl)).(TypeImpl)
}

func (this *typeSystemOperationsObj) FutureTypeInternal(argumentType flow.SharedType) flow.SharedType {
	return this.f_typeSystem.TypeProvider().FutureType(argumentType.(TypeImpl)).(TypeImpl)
}

func (this *typeSystemOperationsObj) GetTypeDeclarationKindInternal(type_ flow.SharedType) *typeinfer.TypeDeclarationKind {
	if this.self.IsInterfaceTypeInternal(type_) {
		return rtPtr(typeinfer.TypeDeclarationKind_interfaceDeclaration)
	} else if this.self.IsExtensionTypeInternal(type_) {
		return rtPtr(typeinfer.TypeDeclarationKind_extensionTypeDeclaration)
	}
	return nil
}

func (this *typeSystemOperationsObj) GetTypeParameterVariance(typeDeclaration InterfaceElementImpl, parameterIndex int) flow.Variance {
	return typeDeclaration.TypeParameters()[parameterIndex].(TypeParameterElementImpl).Variance()
}

func (this *typeSystemOperationsObj) GlbInternal(type1 flow.SharedType, type2 flow.SharedType) flow.SharedType {
	return this.f_typeSystem.GreatestLowerBound(type1.(TypeImpl), type2.(TypeImpl)).(TypeImpl)
}

func (this *typeSystemOperationsObj) GreatestClosureOfSchema(schema flow.SharedTypeSchemaView, topType *flow.SharedTypeView) flow.SharedTypeView {
	return tsoView(this.f_typeSystem.GreatestClosureOfSchema(tsoSchemaType(schema)))
}

func (this *typeSystemOperationsObj) GreatestClosureOfTypeInternal(type_ flow.SharedType, typeParametersToEliminate []flow.SharedTypeParameter) flow.SharedType {
	return this.f_typeSystem.GreatestClosure(type_.(TypeImpl), tsoTypeParameters(typeParametersToEliminate))
}

func (this *typeSystemOperationsObj) IsAlwaysExhaustiveType(type_ flow.SharedTypeView) bool {
	return this.f_typeSystem.IsAlwaysExhaustive(tsoType(type_))
}

func (this *typeSystemOperationsObj) IsAssignableTo(fromType flow.SharedTypeView, toType flow.SharedTypeView) bool {
	return this.f_typeSystem.IsAssignableTo(tsoType(fromType), tsoType(toType), this.f_strictCasts)
}

func (this *typeSystemOperationsObj) IsBottomType(type_ flow.SharedTypeView) bool {
	return tsoType(type_).IsBottom()
}

func (this *typeSystemOperationsObj) IsBoundOmitted(typeParameter flow.SharedTypeParameter) bool {
	return typeParameter.BoundShared() == nil
}

func (this *typeSystemOperationsObj) IsDartCoreFunctionInternal(type_ flow.SharedType) bool {
	t := type_.(TypeImpl)
	return t.NullabilitySuffix() == NullabilitySuffix_none && t.IsDartCoreFunction()
}

func (this *typeSystemOperationsObj) IsDartCoreRecordInternal(type_ flow.SharedType) bool {
	t := type_.(TypeImpl)
	return t.NullabilitySuffix() == NullabilitySuffix_none && t.IsDartCoreRecord()
}

func (this *typeSystemOperationsObj) IsExtensionTypeInternal(type_ flow.SharedType) bool {
	if t, ok := type_.(InterfaceType); ok {
		_, isExt := t.Element().(ExtensionTypeElement)
		return isExt
	}
	return false
}

func (this *typeSystemOperationsObj) IsFinal(variable PromotableElementImpl) bool {
	return variable.IsFinal()
}

func (this *typeSystemOperationsObj) IsInterfaceTypeInternal(type_ flow.SharedType) bool {
	t, ok := type_.(InterfaceType)
	if !ok {
		return false
	}
	_, isExt := t.Element().(ExtensionTypeElement)
	return !t.IsDartCoreNull() && !t.IsDartAsyncFutureOr() && !isExt
}

func (this *typeSystemOperationsObj) IsInvalidType(type_ flow.SharedTypeView) bool {
	_, ok := tsoType(type_).(InvalidType)
	return ok
}

func (this *typeSystemOperationsObj) IsKnownType(typeSchema flow.SharedTypeSchemaView) bool {
	return UnknownInferredType_isKnown(tsoSchemaType(typeSchema))
}

func (this *typeSystemOperationsObj) IsNonNullableInternal(type_ flow.SharedType) bool {
	return this.f_typeSystem.IsNonNullable(type_.(TypeImpl))
}

func (this *typeSystemOperationsObj) IsNullableInternal(type_ flow.SharedType) bool {
	return this.f_typeSystem.IsNullable(type_.(TypeImpl))
}

func (this *typeSystemOperationsObj) IsObject(type_ flow.SharedTypeView) bool {
	return tsoType(type_).IsDartCoreObject() && !type_.IsQuestionType()
}

func (this *typeSystemOperationsObj) IsPropertyPromotable(property any) bool {
	accessor, ok := property.(PropertyAccessorElement)
	if !ok {
		return false
	}
	field, ok := accessor.Variable().(FieldElement)
	if !ok {
		return false
	}
	return field.IsPromotable()
}

func (this *typeSystemOperationsObj) IsSubtypeOfInternal(leftType flow.SharedType, rightType flow.SharedType) bool {
	return this.f_typeSystem.IsSubtypeOf(leftType.(TypeImpl), rightType.(TypeImpl))
}

func (this *typeSystemOperationsObj) IsTypeParameterType(type_ flow.SharedTypeView) bool {
	_, ok := tsoType(type_).(TypeParameterType)
	return ok
}

func (this *typeSystemOperationsObj) IsTypeSchemaSatisfied(type_ flow.SharedTypeView, typeSchema flow.SharedTypeSchemaView) bool {
	return this.f_typeSystem.IsSubtypeOf(tsoType(type_), tsoSchemaType(typeSchema))
}

func (this *typeSystemOperationsObj) IsVariableFinal(element PromotableElementImpl) bool {
	return element.IsFinal()
}

func (this *typeSystemOperationsObj) IterableTypeSchema(elementTypeSchema flow.SharedTypeSchemaView) flow.SharedTypeSchemaView {
	return tsoSchema(this.f_typeSystem.TypeProvider().IterableType(tsoSchemaType(elementTypeSchema)).(TypeImpl))
}

func (this *typeSystemOperationsObj) LeastClosureOfSchema(schema flow.SharedTypeSchemaView) flow.SharedTypeView {
	return tsoView(this.f_typeSystem.LeastClosureOfSchema(tsoSchemaType(schema)))
}

func (this *typeSystemOperationsObj) LeastClosureOfTypeInternal(type_ flow.SharedType, typeParametersToEliminate []flow.SharedTypeParameter) flow.SharedType {
	return this.f_typeSystem.LeastClosure(type_.(TypeImpl), tsoTypeParameters(typeParametersToEliminate))
}

func (this *typeSystemOperationsObj) ListTypeInternal(elementType flow.SharedType) flow.SharedType {
	return this.f_typeSystem.TypeProvider().ListType(elementType.(TypeImpl)).(TypeImpl)
}

func (this *typeSystemOperationsObj) LookupMemberTypeInternal(type_ flow.SharedType, lookupName string) flow.SharedType {
	panic("TODO(cstefantsova): Implement lookupMemberTypeInternal.")
}

func (this *typeSystemOperationsObj) LubInternal(type1 flow.SharedType, type2 flow.SharedType) flow.SharedType {
	return this.f_typeSystem.LeastUpperBound(type1.(TypeImpl), type2.(TypeImpl)).(TypeImpl)
}

func (this *typeSystemOperationsObj) MakeNullableInternal(type_ flow.SharedType) flow.SharedType {
	return this.f_typeSystem.MakeNullable(type_.(TypeImpl))
}

func (this *typeSystemOperationsObj) MapTypeInternal(keyType flow.SharedType, valueType flow.SharedType) flow.SharedType {
	return this.f_typeSystem.TypeProvider().MapType(keyType.(TypeImpl), valueType.(TypeImpl)).(TypeImpl)
}

func (this *typeSystemOperationsObj) MatchFutureOrInternal(type_ flow.SharedType) flow.SharedType {
	if t, ok := type_.(InterfaceTypeImpl); ok && t.IsDartAsyncFutureOr() {
		return t.TypeArguments()[0].(TypeImpl)
	}
	return nil
}

func (this *typeSystemOperationsObj) MatchInferableParameterInternal(type_ flow.SharedType) flow.SharedTypeParameter {
	if t, ok := type_.(TypeParameterTypeImpl); ok {
		return t.Element().(TypeParameterElementImpl)
	}
	return nil
}

func (this *typeSystemOperationsObj) MatchIterableTypeInternal(type_ flow.SharedType) flow.SharedType {
	iterableElement := this.f_typeSystem.TypeProvider().IterableElement()
	listType := type_.(TypeImpl).AsInstanceOf(iterableElement)
	if listType == nil {
		return nil
	}
	return listType.TypeArguments()[0].(TypeImpl)
}

func (this *typeSystemOperationsObj) MatchListType(type_ flow.SharedTypeView) *flow.SharedTypeView {
	listElement := this.f_typeSystem.TypeProvider().ListElement()
	listType := tsoType(type_).AsInstanceOf(listElement)
	if listType == nil {
		return nil
	}
	return rtPtr(tsoView(listType.TypeArguments()[0].(TypeImpl)))
}

func (this *typeSystemOperationsObj) MatchMapType(type_ flow.SharedTypeView) *flow.Rec_KeyType_SharedTypeView_ValueType_SharedTypeView {
	mapElement := this.f_typeSystem.TypeProvider().MapElement()
	mapType := tsoType(type_).AsInstanceOf(mapElement)
	if mapType != nil {
		return &flow.Rec_KeyType_SharedTypeView_ValueType_SharedTypeView{
			KeyType:   tsoView(mapType.TypeArguments()[0].(TypeImpl)),
			ValueType: tsoView(mapType.TypeArguments()[1].(TypeImpl)),
		}
	}
	return nil
}

func (this *typeSystemOperationsObj) MatchStreamType(type_ flow.SharedTypeView) *flow.SharedTypeView {
	streamElement := this.f_typeSystem.TypeProvider().StreamElement()
	listType := tsoType(type_).AsInstanceOf(streamElement)
	if listType == nil {
		return nil
	}
	return rtPtr(tsoView(listType.TypeArguments()[0].(TypeImpl)))
}

func (this *typeSystemOperationsObj) MatchTypeDeclarationTypeInternal(type_ flow.SharedType) typeinfer.TypeDeclarationMatchResult[InterfaceTypeImpl, InterfaceElementImpl] {
	if this.self.IsInterfaceTypeInternal(type_) {
		interfaceType := type_.(InterfaceTypeImpl)
		return typeinfer.NewTypeDeclarationMatchResult[InterfaceTypeImpl, InterfaceElementImpl](dartTypesToShared(interfaceType.TypeArguments()), interfaceType.Element().(InterfaceElementImpl), typeinfer.TypeDeclarationKind_interfaceDeclaration, interfaceType)
	} else if this.self.IsExtensionTypeInternal(type_) {
		interfaceType := type_.(InterfaceTypeImpl)
		return typeinfer.NewTypeDeclarationMatchResult[InterfaceTypeImpl, InterfaceElementImpl](dartTypesToShared(interfaceType.TypeArguments()), interfaceType.Element().(InterfaceElementImpl), typeinfer.TypeDeclarationKind_extensionTypeDeclaration, interfaceType)
	}
	return nil
}

func dartTypesToShared(ts []DartType) []flow.SharedType {
	out := make([]flow.SharedType, len(ts))
	for i, t := range ts {
		out[i] = t.(TypeImpl)
	}
	return out
}

func (this *typeSystemOperationsObj) MatchTypeParameterBoundInternal(type_ flow.SharedType) flow.SharedType {
	if t, ok := type_.(TypeParameterTypeImpl); ok && t.NullabilitySuffix() == NullabilitySuffix_none {
		if b := t.PromotedBound(); b != nil {
			return b
		}
		return dartShared(t.Element().(TypeParameterElementImpl).Bound())
	}
	return nil
}

func (this *typeSystemOperationsObj) Normalize(type_ flow.SharedTypeView) flow.SharedTypeView {
	return tsoView(this.f_typeSystem.Normalize(tsoType(type_)))
}

func (this *typeSystemOperationsObj) PromoteToNonNull(type_ flow.SharedTypeView) flow.SharedTypeView {
	return tsoView(this.f_typeSystem.PromoteToNonNull(tsoType(type_)).(TypeImpl))
}

func (this *typeSystemOperationsObj) RecordTypeInternal(named []flow.Rec_F0_string_F1_SharedType, positional []flow.SharedType) flow.SharedType {
	positionalFields := make([]RecordTypePositionalFieldImpl, len(positional))
	for i, t := range positional {
		positionalFields[i] = NewRecordTypePositionalFieldImpl(t.(DartType))
	}
	namedFields := make([]RecordTypeNamedFieldImpl, len(named))
	for i, n := range named {
		namedFields[i] = NewRecordTypeNamedFieldImpl(n.F0, n.F1.(DartType))
	}
	return NewRecordTypeImpl(nil, namedFields, NullabilitySuffix_none, positionalFields)
}

func (this *typeSystemOperationsObj) StreamTypeSchema(elementTypeSchema flow.SharedTypeSchemaView) flow.SharedTypeSchemaView {
	return tsoSchema(this.f_typeSystem.TypeProvider().StreamType(tsoSchemaType(elementTypeSchema)).(TypeImpl))
}

func (this *typeSystemOperationsObj) SubstituteTypeFromIterables(typeToSubstitute flow.SharedType, typeParameters []flow.SharedTypeParameter, types []flow.SharedType) flow.SharedType {
	ps := make([]TypeParameterElement, len(typeParameters))
	for i, p := range typeParameters {
		ps[i] = p.(TypeParameterElement)
	}
	ts := make([]DartType, len(types))
	for i, t := range types {
		ts[i] = t.(DartType)
	}
	return Substitution_fromPairs2(ps, ts).SubstituteType(typeToSubstitute.(TypeImpl), false)
}

func (this *typeSystemOperationsObj) TryPromoteToType(to flow.SharedTypeView, from flow.SharedTypeView) *flow.SharedTypeView {
	result := this.f_typeSystem.TryPromoteToType(tsoType(to), tsoType(from))
	if result == nil {
		return nil
	}
	return rtPtr(tsoView(result))
}

func (this *typeSystemOperationsObj) VariableType(variable PromotableElementImpl) flow.SharedTypeView {
	return tsoView(variable.Type().(TypeImpl))
}

func (this *typeSystemOperationsObj) WhyPropertyIsNotPromotable(property any) *flow.PropertyNonPromotabilityReason {
	p := property.(ExecutableElement)
	if p.IsPublic() {
		return rtPtr(flow.PropertyNonPromotabilityReason_isNotPrivate)
	}
	accessor, ok := p.(PropertyAccessorElement)
	if !ok {
		return rtPtr(flow.PropertyNonPromotabilityReason_isNotField)
	}
	field, ok := accessor.Variable().(FieldElement)
	if !ok {
		return rtPtr(flow.PropertyNonPromotabilityReason_isNotField)
	}
	if field.IsOriginGetterSetter() {
		return rtPtr(flow.PropertyNonPromotabilityReason_isNotField)
	}
	if field.IsPromotable() {
		return nil
	}
	if field.IsExternal() {
		return rtPtr(flow.PropertyNonPromotabilityReason_isExternal)
	}
	if !field.IsFinal() {
		return rtPtr(flow.PropertyNonPromotabilityReason_isNotFinal)
	}
	return nil
}
