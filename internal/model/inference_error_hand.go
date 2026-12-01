package model

// TopLevelInferenceErrorDifferentGetterAndSetterTypes records the combined
// accessor signatures that could not be used to infer a variable type.
// Mirrors analyzer/src/error/inference_error.dart.
type TopLevelInferenceErrorDifferentGetterAndSetterTypes interface {
	TopLevelInferenceError
	GetterType() string
	SetterType() string
	Equal(other any) bool
}

type topLevelInferenceErrorDifferentGetterAndSetterTypesObj struct {
	getterType, setterType string
}

func NewTopLevelInferenceErrorDifferentGetterAndSetterTypes(getterType, setterType string) TopLevelInferenceErrorDifferentGetterAndSetterTypes {
	return &topLevelInferenceErrorDifferentGetterAndSetterTypesObj{getterType, setterType}
}

func (*topLevelInferenceErrorDifferentGetterAndSetterTypesObj) is_TopLevelInferenceError() {}
func (e *topLevelInferenceErrorDifferentGetterAndSetterTypesObj) GetterType() string {
	return e.getterType
}
func (e *topLevelInferenceErrorDifferentGetterAndSetterTypesObj) SetterType() string {
	return e.setterType
}
func (e *topLevelInferenceErrorDifferentGetterAndSetterTypesObj) Equal(other any) bool {
	x, ok := other.(TopLevelInferenceErrorDifferentGetterAndSetterTypes)
	return ok && x.GetterType() == e.getterType && x.SetterType() == e.setterType
}
