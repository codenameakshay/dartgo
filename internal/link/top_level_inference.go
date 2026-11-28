package link

import (
	. "github.com/codenameakshay/dartgo/internal/model"
)

// performTopLevelInference is TopLevelInference.infer (top_level_inference.dart):
// override inference over the cycle's interfaces, then the types of fields and
// top-level variables without a declared type.
func performTopLevelInference(linker *linkerObj) {
	var toInfer []PropertyInducingElementImpl
	var inferring []*propertyTypeInference
	var builder LibBuilder
	add := func(e PropertyInducingElementImpl) {
		if e.IsOriginGetterSetter() || !e.HasImplicitType() {
			return
		}
		toInfer = append(toInfer, e)
		e.SetTypeInference(PropertyTypeInferenceFunc((&propertyTypeInference{linker: linker, inferring: &inferring, builder: builder, element: e}).Perform))
	}
	var interfaces []InterfaceElementImpl
	for _, builder = range linker.f_builderList {
		library := builder.Element()
		var instances []InstanceElementImpl
		for _, e := range library.Classes() {
			instances = append(instances, e.(InstanceElementImpl))
		}
		for _, e := range library.Enums() {
			instances = append(instances, e.(InstanceElementImpl))
		}
		for _, e := range library.Extensions() {
			instances = append(instances, e.(InstanceElementImpl))
		}
		for _, e := range library.ExtensionTypes() {
			instances = append(instances, e.(InstanceElementImpl))
		}
		for _, e := range library.Mixins() {
			instances = append(instances, e.(InstanceElementImpl))
		}
		for _, instance := range instances {
			for _, field := range instance.Fields() {
				add(field.(PropertyInducingElementImpl))
			}
		}
		for _, variable := range library.TopLevelVariables() {
			add(variable.(PropertyInducingElementImpl))
		}
		for _, child := range library.Children() {
			if i, ok := child.(InterfaceElementImpl); ok {
				interfaces = append(interfaces, i)
			}
		}
	}
	NewInstanceMemberInferrer(linker.f_inheritance).Perform(interfaces)
	for _, e := range toInfer {
		e.Type()
		e.SetTypeInference(nil)
	}
}

type inferenceStatus int

const (
	notInferred inferenceStatus = iota
	beingInferred
	inferred
)

// propertyTypeInference is _PropertyInducingElementTypeInference.
type propertyTypeInference struct {
	linker    *linkerObj
	inferring *[]*propertyTypeInference
	status    inferenceStatus
	builder   LibBuilder
	element   PropertyInducingElementImpl
}
