package model

// typeParameterReplacer is generated/exhaustiveness.dart's TypeParameterReplacer:
// type parameters become their default types, or Never in contravariant
// positions. It lives here because ReplacementVisitor is subclassed by embedding.
type typeParameterReplacer struct {
	replacementVisitorObj
	typeSystem TypeSystemImpl
	// variance: 1 covariant, -1 contravariant, 0 invariant.
	variance int
}

func (this *typeParameterReplacer) ChangeVariance() {
	this.variance = -this.variance
}

func (this *typeParameterReplacer) VisitTypeParameterBound(type_ DartType) DartType {
	saved := this.variance
	this.variance = 0
	result := rtAsNil[DartType](type_.Accept(this))
	this.variance = saved
	return result
}

func (this *typeParameterReplacer) VisitTypeParameterType(type_ TypeParameterType) any {
	if this.variance < 0 {
		return this.replace(this.typeSystem.TypeProvider().NeverType().(TypeImpl))
	}
	return this.replace(type_.(TypeParameterTypeImpl).Element().(TypeParameterElementImpl).DefaultType())
}

func (this *typeParameterReplacer) replace(type_ TypeImpl) TypeImpl {
	if r := rtAsNil[TypeImpl](type_.Accept(this)); r != nil {
		return r
	}
	return type_
}

// TypeParameterReplacer_replaceTypeVariables is TypeParameterReplacer.replaceTypeVariables.
func TypeParameterReplacer_replaceTypeVariables(typeSystem TypeSystemImpl, type_ TypeImpl) TypeImpl {
	r := &typeParameterReplacer{typeSystem: typeSystem, variance: 1}
	init_ReplacementVisitor(&r.replacementVisitorObj, r)
	return r.replace(type_)
}
