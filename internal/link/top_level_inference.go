package link

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// performTopLevelInference is TopLevelInference.infer (top_level_inference.dart):
// override inference over the cycle's interfaces, then the types of fields and
// top-level variables without a declared type.
func performTopLevelInference(linker *linkerObj) {
	var toInfer []PropertyInducingElementImpl
	add := func(e PropertyInducingElementImpl) {
		if e.IsOriginGetterSetter() || !e.HasImplicitType() {
			return
		}
		toInfer = append(toInfer, e)
		e.SetTypeInference(PropertyTypeInferenceFunc((&propertyTypeInference{linker: linker, element: e}).Perform))
	}
	var interfaces []InterfaceElementImpl
	for _, builder := range linker.f_builderList {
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

// propertyTypeInference is _PropertyInducingElementTypeInference without the
// AstResolver: an initializer's type is known only for an enum constant (the
// enum's type, which its synthetic `E(...)` creation has) and a literal
// (literalInitializerType); any other initializer is dynamic until expression
// resolution is ported.
type propertyTypeInference struct {
	linker  *linkerObj
	element PropertyInducingElementImpl
}

func (p *propertyTypeInference) Perform() Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl {
	library := p.element.Library().(LibraryElementImpl)
	if field, ok := p.element.(FieldElementImpl); ok && field.IsEnumConstant() {
		if enum, ok := field.EnclosingElement().(EnumElementImpl); ok {
			return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{IsTypeInferredFromInitializer: true, Type: enum.ThisType().(TypeImpl)}
		}
	}
	var initializer ast.Expression
	for _, fragment := range p.element.Fragments() {
		switch node := p.linker.GetLinkingNode(fragment.(FragmentImpl)).(type) {
		case *ast.VariableDeclaration:
			if node.Initializer() != nil {
				initializer = node.Initializer()
			}
		case ast.FormalParameter:
			if clause := node.DefaultClause(); clause != nil {
				initializer = clause.Value()
			} else if _, regular := node.(*ast.RegularFormalParameter); regular && node.FunctionTypedSuffix() == nil {
				return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: library.TypeSystem().(TypeSystemImpl).ObjectQuestion()}
			}
		}
	}
	if initializer == nil {
		return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: DynamicTypeImpl_instance}
	}
	t := literalInitializerType(library, initializer)
	if t == nil {
		return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{Type: DynamicTypeImpl_instance}
	}
	if t.IsDartCoreNull() {
		if field, ok := p.element.(FieldElementImpl); ok && field.DeclaringFormalParameter() != nil {
			t = library.TypeSystem().(TypeSystemImpl).ObjectQuestion()
		} else {
			t = DynamicTypeImpl_instance
		}
	}
	return Rec_IsTypeInferredFromInitializer_bool_Type_TypeImpl{IsTypeInferredFromInitializer: true, Type: t}
}

// literalInitializerType is the static type of a literal expression, or nil.
func literalInitializerType(library LibraryElementImpl, e ast.Expression) TypeImpl {
	tp := library.TypeProvider()
	switch e := e.(type) {
	case *ast.ParenthesizedExpression:
		return literalInitializerType(library, e.Expression())
	case *ast.IntegerLiteral:
		return tp.IntType().(TypeImpl)
	case *ast.DoubleLiteral:
		return tp.DoubleType().(TypeImpl)
	case *ast.BooleanLiteral:
		return tp.BoolType().(TypeImpl)
	case *ast.SimpleStringLiteral, *ast.AdjacentStrings, *ast.StringInterpolation:
		return tp.StringType().(TypeImpl)
	case *ast.NullLiteral:
		return tp.NullType().(TypeImpl)
	}
	return nil
}
