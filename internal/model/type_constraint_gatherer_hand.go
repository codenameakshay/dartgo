package model

import (
	"github.com/codenameakshay/dartgo/internal/flow"
	"github.com/codenameakshay/dartgo/internal/typeinfer"
	"strconv"
)

type GeneratedTypeConstraint = typeinfer.GeneratedTypeConstraint[PromotableElementImpl]

type MergedTypeConstraint = typeinfer.MergedTypeConstraint[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type TypeConstraintFromArgument = typeinfer.TypeConstraintFromArgument[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type TypeConstraintFromExtendsClause = typeinfer.TypeConstraintFromExtendsClause[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type TypeConstraintFromFunctionContext = typeinfer.TypeConstraintFromFunctionContext[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type TypeConstraintFromReturnType = typeinfer.TypeConstraintFromReturnType[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type TypeConstraintGenerationDataForTesting = typeinfer.TypeConstraintGenerationDataForTesting[PromotableElementImpl, AstNodeImpl]

type TypeConstraintOrigin = typeinfer.TypeConstraintOrigin[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type UnknownTypeConstraintOrigin = typeinfer.UnknownTypeConstraintOrigin[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type tcgObj = typeinfer.TypeConstraintGeneratorObj[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type tcgMixinObj = typeinfer.TypeConstraintGeneratorMixinObj[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]

type TypeConstraintGatherer interface {
	typeinfer.TypeConstraintGeneratorMixin[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]
	IsConstraintSetEmpty() bool
	DataForTesting() TypeConstraintGenerationDataForTesting
}

type typeConstraintGathererObj struct {
	tcgObj
	tcgMixinObj
	self                        TypeConstraintGatherer
	f_typeParametersToConstrain []TypeParameterElementImpl
	f__constraints              []GeneratedTypeConstraint
	f__typeSystemOperations     TypeSystemOperations
	f_dataForTesting            TypeConstraintGenerationDataForTesting
}

func NewTypeConstraintGatherer(dataForTesting TypeConstraintGenerationDataForTesting, inferenceUsingBoundsIsEnabled bool, typeParameters []TypeParameterElementImpl, typeSystemOperations TypeSystemOperations) TypeConstraintGatherer {
	o := &typeConstraintGathererObj{}
	o.self = o
	typeinfer.Init_TypeConstraintGenerator(&o.tcgObj, o, inferenceUsingBoundsIsEnabled)
	typeinfer.Init_TypeConstraintGeneratorMixin(&o.tcgMixinObj, o)
	o.f__typeSystemOperations = typeSystemOperations
	o.f_dataForTesting = dataForTesting
	for _, p := range typeParameters {
		seen := false
		for _, q := range o.f_typeParametersToConstrain {
			if q == p {
				seen = true
				break
			}
		}
		if !seen {
			o.f_typeParametersToConstrain = append(o.f_typeParametersToConstrain, p)
		}
	}
	return o
}

func (this *typeConstraintGathererObj) Is_TypeConstraintGenerator()      {}
func (this *typeConstraintGathererObj) Is_TypeConstraintGeneratorMixin() {}

func (this *typeConstraintGathererObj) DataForTesting() TypeConstraintGenerationDataForTesting {
	return this.f_dataForTesting
}

func (this *typeConstraintGathererObj) TypeParametersToConstrain() []flow.SharedTypeParameter {
	out := make([]flow.SharedTypeParameter, len(this.f_typeParametersToConstrain))
	for i, p := range this.f_typeParametersToConstrain {
		out[i] = p
	}
	return out
}

func (this *typeConstraintGathererObj) CurrentState() typeinfer.TypeConstraintGeneratorState {
	return typeinfer.TypeConstraintGeneratorState(len(this.f__constraints))
}

func (this *typeConstraintGathererObj) EnableDiscrepantObliviousnessOfNullabilitySuffixOfFutureOr() bool {
	return false
}

func (this *typeConstraintGathererObj) IsConstraintSetEmpty() bool {
	return len(this.f__constraints) == 0
}

func (this *typeConstraintGathererObj) TypeAnalyzerOperations() typeinfer.TypeAnalyzerOperations[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl] {
	return this.f__typeSystemOperations
}

func (this *typeConstraintGathererObj) record(c GeneratedTypeConstraint, astNodeForTesting AstNodeImpl) {
	this.f__constraints = append(this.f__constraints, c)
	if this.f_dataForTesting != nil && astNodeForTesting != nil {
		m := this.f_dataForTesting.GeneratedTypeConstraints()
		if m == nil {
			m = map[AstNodeImpl][]GeneratedTypeConstraint{}
			this.f_dataForTesting.SetGeneratedTypeConstraints(m)
		}
		m[astNodeForTesting] = append(m[astNodeForTesting], c)
	}
}

func (this *typeConstraintGathererObj) AddLowerConstraintForParameter(element flow.SharedTypeParameter, lower flow.SharedType, astNodeForTesting AstNodeImpl) {
	this.record(typeinfer.NewGeneratedTypeConstraint_lower[PromotableElementImpl](flow.NewSharedTypeParameterView(element), flow.NewSharedTypeSchemaView(lower)), astNodeForTesting)
}

func (this *typeConstraintGathererObj) AddUpperConstraintForParameter(element flow.SharedTypeParameter, upper flow.SharedType, astNodeForTesting AstNodeImpl) {
	this.record(typeinfer.NewGeneratedTypeConstraint_upper[PromotableElementImpl](flow.NewSharedTypeParameterView(element), flow.NewSharedTypeSchemaView(upper)), astNodeForTesting)
}

func (this *typeConstraintGathererObj) ComputeConstraints() *typeinfer.ConstraintMap[MergedTypeConstraint] {
	result := typeinfer.NewConstraintMap[MergedTypeConstraint]()
	for _, parameter := range this.f_typeParametersToConstrain {
		result.Put(parameter, typeinfer.NewMergedTypeConstraint(flow.NewSharedTypeSchemaView(UnknownInferredType_instance), typeinfer.NewUnknownTypeConstraintOrigin[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl](), flow.NewSharedTypeSchemaView(UnknownInferredType_instance)))
	}
	for _, constraint := range this.f__constraints {
		parameter := constraint.TypeParameter().UnwrapTypeParameterViewAsTypeParameterStructure().(flow.SharedTypeParameter)
		result.Get(parameter).MergeIn(constraint, this.f__typeSystemOperations)
	}
	return result
}

func (this *typeConstraintGathererObj) EliminateTypeParametersInGeneratedConstraints(eliminator []flow.SharedTypeParameter, eliminationStartState typeinfer.TypeConstraintGeneratorState, astNodeForTesting AstNodeImpl) {
	constraints := append([]GeneratedTypeConstraint(nil), this.f__constraints[eliminationStartState:]...)
	this.f__constraints = this.f__constraints[:eliminationStartState]
	for _, constraint := range constraints {
		parameter := constraint.TypeParameter().UnwrapTypeParameterViewAsTypeParameterStructure().(flow.SharedTypeParameter)
		if constraint.IsUpper() {
			this.AddUpperConstraintForParameter(parameter, this.f__typeSystemOperations.LeastClosureOfTypeInternal(constraint.Constraint().UnwrapTypeSchemaView().(flow.SharedType), eliminator), astNodeForTesting)
		} else {
			this.AddLowerConstraintForParameter(parameter, this.f__typeSystemOperations.GreatestClosureOfTypeInternal(constraint.Constraint().UnwrapTypeSchemaView().(flow.SharedType), eliminator), astNodeForTesting)
		}
	}
}

func (this *typeConstraintGathererObj) GetTypeArgumentsAsInstanceOf(type_ InterfaceTypeImpl, typeDeclaration InterfaceElementImpl) []flow.SharedType {
	for _, interface_ := range type_.Element().(InterfaceElementImpl).AllSupertypes() {
		if interface_.Element() == typeDeclaration {
			substitution := Substitution_fromInterfaceType(type_)
			return dartTypesToShared(substitution.MapInterfaceType(interface_.(InterfaceTypeImpl)).TypeArguments())
		}
	}
	return nil
}

func (this *typeConstraintGathererObj) InstantiateFunctionTypesAndProvideFreshTypeParameters(P flow.SharedFunctionType, Q flow.SharedFunctionType, leftSchema bool) flow.Rec_F0_SharedType_F1_SharedType_TypePara_ef76f537 {
	pf := P.(FunctionTypeImpl)
	qf := Q.(FunctionTypeImpl)
	var newTypeParameters []TypeParameterElementImpl
	for i := range pf.TypeParameters() {
		Z := NewTypeParameterElementImpl_synthetic("Z" + strconv.Itoa(i))
		if leftSchema {
			Z.SetBound(tpBound(pf.TypeParameters()[i]))
		} else {
			Z.SetBound(tpBound(qf.TypeParameters()[i]))
		}
		newTypeParameters = append(newTypeParameters, Z)
	}
	typeArguments := make([]DartType, len(newTypeParameters))
	for i, e := range newTypeParameters {
		typeArguments[i] = e.Instantiate(NullabilitySuffix_none)
	}
	pi := pf.Instantiate(typeArguments)
	qi := qf.Instantiate(typeArguments)
	eliminate := make([]flow.SharedTypeParameter, len(newTypeParameters))
	for i, p := range newTypeParameters {
		eliminate[i] = p
	}
	return flow.Rec_F0_SharedType_F1_SharedType_TypePara_ef76f537{F0: pi.(TypeImpl), F1: qi.(TypeImpl), TypeParametersToEliminate: eliminate}
}

func (this *typeConstraintGathererObj) RestoreState(state typeinfer.TypeConstraintGeneratorState) {
	this.f__constraints = this.f__constraints[:state]
}

func NewTypeConstraintFromArgument(argumentType flow.SharedTypeView, parameterName string, parameterType flow.SharedTypeView) TypeConstraintFromArgument {
	return typeinfer.NewTypeConstraintFromArgument[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl](argumentType, parameterName, parameterType)
}

func NewTypeConstraintFromFunctionContext(contextType flow.SharedType, functionType flow.SharedType) TypeConstraintFromFunctionContext {
	return typeinfer.NewTypeConstraintFromFunctionContext[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl](contextType, functionType)
}

func NewTypeConstraintFromReturnType(contextType flow.SharedType, declaredType flow.SharedType) TypeConstraintFromReturnType {
	return typeinfer.NewTypeConstraintFromReturnType[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl](contextType, declaredType)
}

func NewMergedTypeConstraint_fromExtends(boundType flow.SharedTypeView, extendsType flow.SharedTypeView, typeAnalyzerOperations taOps, typeParameterName string) MergedTypeConstraint {
	return typeinfer.NewMergedTypeConstraint_fromExtends[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl](boundType, extendsType, typeAnalyzerOperations, typeParameterName)
}

func NewUnknownTypeConstraintOrigin() UnknownTypeConstraintOrigin {
	return typeinfer.NewUnknownTypeConstraintOrigin[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl]()
}

func NewMergedTypeConstraint(lower flow.SharedTypeSchemaView, origin TypeConstraintOrigin, upper flow.SharedTypeSchemaView) MergedTypeConstraint {
	return typeinfer.NewMergedTypeConstraint[PromotableElementImpl, InterfaceTypeImpl, InterfaceElementImpl, AstNodeImpl](lower, origin, upper)
}

func tpBound(p TypeParameterElement) TypeImpl {
	b := p.(TypeParameterElementImpl).Bound()
	if b == nil {
		return nil
	}
	return b.(TypeImpl)
}
