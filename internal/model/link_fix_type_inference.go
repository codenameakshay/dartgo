package model

// PropertyTypeInferenceFunc lets the linker, outside this package, supply a
// PropertyInducingElementTypeInference.
type PropertyTypeInferenceFunc func() Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl

func (f PropertyTypeInferenceFunc) Perform() Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl {
	return f()
}

func (PropertyTypeInferenceFunc) is_PropertyInducingElementTypeInference() {}
