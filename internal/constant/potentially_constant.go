// Ported from analyzer/lib/src/dart/constant/potentially_constant.dart (first by tool/portgen, then by hand).

package constant

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// TemporaryConstConstructorElements holds the constructors that CanDeclareConst probes, with
// the goroutine that probes them: they stay non-const for the libraries analyzed meanwhile.
var TemporaryConstConstructorElements *rtExpando[uint64] = rtNewExpando[uint64]()

func GetNotPotentiallyConstants(node ASTAstNode, featureSet FeatureSet) []ASTAstNode {
	var collector _Collector = new_Collector(featureSet)
	collector.Collect(node)
	return collector.Nodes()
}

func IsConstantTypeExpression(node TypeAnnotation) bool {
	return new_ConstantTypeChecker(false).Check(node)
}

func IsPotentiallyConstantTypeExpression(node TypeAnnotation) bool {
	return new_ConstantTypeChecker(true).Check(node)
}

func _isConstantTypeName_(name Identifier) bool {
	var element Element = identifierElement(name)
	if rtIs[InterfaceElement](element) || rtIs[TypeAliasElement](element) {
		if rtIs[ASTPrefixedIdentifier](name) {
			if prefixedIsDeferred(name.(ASTPrefixedIdentifier)) {
				return false
			}
		}
		return true
	}
	return false
}

type _Collector interface {
	Collect(node ASTAstNode)
	_identifier(node Identifier)
	_methodInvocation(node MethodInvocation)
	_propertyAccess(node PropertyAccess)
	_recordLiteral(node RecordLiteral)
	_typeArgumentList(typeArgumentList TypeArgumentList)
	_typedLiteral(node TypedLiteral)
	FeatureSet() FeatureSet
	Nodes() []ASTAstNode
	SetNodes(v []ASTAstNode)
	is__Collector()
}
type _collectorObj struct {
	self         _Collector
	f_featureSet FeatureSet
	f_nodes      []ASTAstNode
}

func (this *_collectorObj) is__Collector()         {}
func (this *_collectorObj) FeatureSet() FeatureSet { return this.f_featureSet }
func (this *_collectorObj) Nodes() []ASTAstNode    { return this.f_nodes }
func (this *_collectorObj) SetNodes(v []ASTAstNode) {
	rtAssertMutable(this.self)
	this.f_nodes = rtClip(v)
}
func init__Collector(this *_collectorObj, self _Collector, featureSet FeatureSet) {
	this.self = self
	this.f_nodes = []ASTAstNode{}
	this.f_featureSet = featureSet
}

func new_Collector(featureSet FeatureSet) _Collector {
	o := &_collectorObj{}
	init__Collector(o, o, featureSet)
	return o
}

func (this *_collectorObj) Collect(node ASTAstNode) {
	if rtIs[BooleanLiteral](node) || rtIs[DoubleLiteral](node) || rtIs[IntegerLiteral](node) || rtIs[NullLiteral](node) || rtIs[SimpleStringLiteral](node) || rtIs[SymbolLiteral](node) {
		return
	}
	if rtIs[AdjacentStrings](node) {
		for _, string_ := range node.(AdjacentStrings).Strings().Slice() {
			this.self.Collect(string_)
		}
		return
	}
	if rtIs[DotShorthandPropertyAccess](node) {
		identifier := node.(DotShorthandPropertyAccess).PropertyName()
		element := identifier.Element()
		if !identifier.InvalidRead() {
			if getter, ok := element.(GetterElement); ok {
				if getter.Variable().IsConst() {
					return
				}
			} else if executable, ok := element.(ExecutableElement); ok && executable.IsStatic() {
				return
			}
		}
		this.f_nodes = append(this.f_nodes, node)
		return
	}
	if rtIs[DotShorthandConstructorInvocation](node) {
		if !node.(DotShorthandConstructorInvocation).IsConst() {
			this.f_nodes = append(this.f_nodes, node.(DotShorthandConstructorInvocation))
		}
		return
	}
	if rtIs[StringInterpolation](node) {
		for _, component := range node.(StringInterpolation).Elements().Slice() {
			if rtIs[InterpolationExpression](component) {
				this.self.Collect(component.(InterpolationExpression).Expression())
			}
		}
		return
	}
	if rtIs[Identifier](node) {
		this.self._identifier(node.(Identifier))
		return
	}
	if rtIs[InstanceCreationExpression](node) {
		if !node.(InstanceCreationExpression).IsConst() {
			this.f_nodes = append(this.f_nodes, node.(InstanceCreationExpression))
		}
		return
	}
	if rtIs[TypedLiteral](node) {
		this.self._typedLiteral(node.(TypedLiteral))
		return
	}
	if rtIs[ParenthesizedExpression](node) {
		this.self.Collect(node.(ParenthesizedExpression).Expression())
		return
	}
	if rtIs[RecordLiteral](node) {
		this.self._recordLiteral(node.(RecordLiteral))
		return
	}
	if rtIs[MethodInvocation](node) {
		this.self._methodInvocation(node.(MethodInvocation))
		return
	}
	if rtIs[NamedArgument](node) {
		this.self.Collect(node.(NamedArgument).ArgumentExpression())
		return
	}
	if rtIs[RecordLiteralNamedField](node) {
		this.self.Collect(node.(RecordLiteralNamedField).FieldExpression())
		return
	}
	if rtIs[BinaryExpression](node) {
		this.self.Collect(node.(BinaryExpression).LeftOperand())
		this.self.Collect(node.(BinaryExpression).RightOperand())
		return
	}
	if rtIs[PrefixExpression](node) {
		var operator ASTTokenType = node.(PrefixExpression).Operator().Type
		if operator == TokenType_BANG || operator == TokenType_MINUS || operator == TokenType_TILDE {
			this.self.Collect(node.(PrefixExpression).Operand())
			return
		}
		this.f_nodes = append(this.f_nodes, node.(PrefixExpression))
		return
	}
	if rtIs[ConditionalExpression](node) {
		this.self.Collect(node.(ConditionalExpression).Condition())
		this.self.Collect(node.(ConditionalExpression).ThenExpression())
		this.self.Collect(node.(ConditionalExpression).ElseExpression())
		return
	}
	if rtIs[PropertyAccess](node) {
		this.self._propertyAccess(node.(PropertyAccess))
		return
	}
	if rtIs[AsExpression](node) {
		if true {
			if !IsPotentiallyConstantTypeExpression(node.(AsExpression).Type()) {
				this.f_nodes = append(this.f_nodes, node.(AsExpression).Type())
			}
		} else {
			if !IsConstantTypeExpression(node.(AsExpression).Type()) {
				this.f_nodes = append(this.f_nodes, node.(AsExpression).Type())
			}
		}
		this.self.Collect(node.(AsExpression).Expression())
		return
	}
	if rtIs[IsExpression](node) {
		if true {
			if !IsPotentiallyConstantTypeExpression(node.(IsExpression).Type()) {
				this.f_nodes = append(this.f_nodes, node.(IsExpression).Type())
			}
		} else {
			if !IsConstantTypeExpression(node.(IsExpression).Type()) {
				this.f_nodes = append(this.f_nodes, node.(IsExpression).Type())
			}
		}
		this.self.Collect(node.(IsExpression).Expression())
		return
	}
	if rtIs[MapLiteralEntry](node) {
		this.self.Collect(node.(MapLiteralEntry).Key())
		this.self.Collect(node.(MapLiteralEntry).Value())
		return
	}
	if rtIs[SpreadElement](node) {
		this.self.Collect(node.(SpreadElement).Expression())
		return
	}
	if rtIs[IfElement](node) {
		this.self.Collect(node.(IfElement).Expression())
		this.self.Collect(node.(IfElement).ThenElement())
		if node.(IfElement).ElseElement() != nil {
			this.self.Collect(node.(IfElement).ElseElement())
		}
		return
	}
	if rtIs[ConstructorReference](node) {
		this.self._typeArgumentList(node.(ConstructorReference).ConstructorName().Type().TypeArguments())
		return
	}
	if rtIs[FunctionReference](node) {
		this.self._typeArgumentList(node.(FunctionReference).TypeArguments())
		this.self.Collect(node.(FunctionReference).Function())
		return
	}
	if rtIs[TypeLiteral](node) {
		var type_ ASTNamedType = node.(TypeLiteral).Type()
		var element Element = type_.Element()
		if rtIs[TypeParameterElement](element) && !this.f_featureSet.IsEnabled(Feature_constructor_tearoffs) {
			this.f_nodes = append(this.f_nodes, node.(TypeLiteral))
		}
		this.self._typeArgumentList(node.(TypeLiteral).Type().TypeArguments())
		return
	}
	this.f_nodes = append(this.f_nodes, node)
}

func (this *_collectorObj) _identifier(node Identifier) {
	var element Element = identifierElement(node)
	if rtIs[ASTPrefixedIdentifier](node) {
		if prefixedIsDeferred(node.(ASTPrefixedIdentifier)) {
			this.f_nodes = append(this.f_nodes, node.(ASTPrefixedIdentifier))
			return
		}
		if node.(ASTPrefixedIdentifier).Identifier().Name() == "length" {
			this.self.Collect(node.(ASTPrefixedIdentifier).Prefix())
			return
		}
		if rtIs[MethodElement](element) && element.(MethodElement).IsStatic() {
			if !_isConstantTypeName_(node.(ASTPrefixedIdentifier).Prefix()) {
				this.f_nodes = append(this.f_nodes, node.(ASTPrefixedIdentifier))
			}
			return
		}
	}
	if rtIs[FormalParameterElement](element) {
		var enclosing Element = element.(FormalParameterElement).EnclosingElement()
		if rtIs[ConstructorElement](enclosing) && _Collector_isConstConstructorElement(enclosing.(ConstructorElement)) {
			if rtAsNil[ASTConstructorInitializer](ast.ThisOrAncestorOfType[ast.ConstructorInitializer](node)) != nil {
				return
			}
			var fieldElement VariableElement = func() VariableElement {
				if _t168 := func() VariableFragment {
					if _t169 := rtAsNil[VariableDeclaration](ast.ThisOrAncestorOfType[*ast.VariableDeclaration](node)); _t169 != nil {
						return rtAsNil[VariableFragment](_t169.DeclaredFragment())
					}
					return nil
				}(); _t168 != nil {
					return _t168.Element().(VariableElement)
				}
				return nil
			}()
			if rtIs[FieldElement](fieldElement) && !fieldElement.(FieldElement).IsStatic() && !fieldElement.(FieldElement).IsLate() {
				return
			}
		}
		this.f_nodes = append(this.f_nodes, node)
		return
	}
	if rtIs[VariableElement](element) {
		if !element.(VariableElement).IsConst() {
			this.f_nodes = append(this.f_nodes, node)
		}
		return
	}
	if rtIs[GetterElement](element) {
		var variable PropertyInducingElement = element.(GetterElement).Variable()
		if !variable.IsConst() {
			this.f_nodes = append(this.f_nodes, node)
		}
		return
	}
	if _isConstantTypeName_(node) {
		return
	}
	if rtIs[TopLevelFunctionElement](element) {
		return
	}
	if rtIs[MethodElement](element) && element.(MethodElement).IsStatic() {
		return
	}
	if rtIs[TypeParameterElement](element) && this.f_featureSet.IsEnabled(Feature_constructor_tearoffs) {
		return
	}
	this.f_nodes = append(this.f_nodes, node)
}

func (this *_collectorObj) _methodInvocation(node MethodInvocation) {
	var arguments NodeList[Argument] = node.ArgumentList().Arguments()
	if len(arguments.Slice()) == 2 {
		var element Element = node.MethodName().Element()
		if rtIs[TopLevelFunctionElement](element) && element.(TopLevelFunctionElement).IsDartCoreIdentical() {
			this.self.Collect(arguments.OpIndex(0))
			this.self.Collect(arguments.OpIndex(1))
			return
		}
	}
	this.f_nodes = append(this.f_nodes, node)
}

func (this *_collectorObj) _propertyAccess(node PropertyAccess) {
	var target ASTExpression = node.Target()
	if node.PropertyName().Name() == "length" {
		this.self.Collect(target)
		return
	}
	if rtIs[ASTPrefixedIdentifier](target) {
		if prefixedIsDeferred(target.(ASTPrefixedIdentifier)) {
			this.f_nodes = append(this.f_nodes, node)
			return
		}
		var element Element = node.PropertyName().Element()
		if rtIs[GetterElement](element) {
			var variable PropertyInducingElement = element.(GetterElement).Variable()
			if !variable.IsConst() {
				this.f_nodes = append(this.f_nodes, node.PropertyName())
			}
			return
		} else if rtIs[MethodElement](element) {
			if !element.(MethodElement).IsStatic() {
				this.f_nodes = append(this.f_nodes, node.PropertyName())
			}
			return
		}
	}
	this.f_nodes = append(this.f_nodes, node)
}

func (this *_collectorObj) _recordLiteral(node RecordLiteral) {
	for _, field := range node.Fields().Slice() {
		this.self.Collect(field)
	}
}

func (this *_collectorObj) _typeArgumentList(typeArgumentList TypeArgumentList) {
	var typeArguments NodeList[TypeAnnotation] = func() NodeList[TypeAnnotation] {
		if _t170 := typeArgumentList; _t170 != nil {
			return _t170.Arguments()
		}
		return nil
	}()
	if typeArguments != nil {
		for _, typeArgument := range typeArguments.Slice() {
			if !IsPotentiallyConstantTypeExpression(typeArgument) {
				this.f_nodes = append(this.f_nodes, typeArgument)
			}
		}
	}
}

func (this *_collectorObj) _typedLiteral(node TypedLiteral) {
	if !typedLiteralIsConst(node) {
		this.f_nodes = append(this.f_nodes, node)
		return
	}
	if rtIs[ListLiteral](node) {
		var typeArguments NodeList[TypeAnnotation] = func() NodeList[TypeAnnotation] {
			if _t171 := node.(ListLiteral).TypeArguments(); _t171 != nil {
				return _t171.Arguments()
			}
			return nil
		}()
		if typeArguments != nil && len(typeArguments.Slice()) == 1 {
			var elementType TypeAnnotation = typeArguments.OpIndex(0)
			if !IsPotentiallyConstantTypeExpression(elementType) {
				this.f_nodes = append(this.f_nodes, elementType)
			}
		}
		for _, element := range node.(ListLiteral).Elements().Slice() {
			this.self.Collect(element)
		}
		return
	}
	if rtIs[SetOrMapLiteral](node) {
		var typeArguments NodeList[TypeAnnotation] = func() NodeList[TypeAnnotation] {
			if _t172 := node.(SetOrMapLiteral).TypeArguments(); _t172 != nil {
				return _t172.Arguments()
			}
			return nil
		}()
		if typeArguments != nil && len(typeArguments.Slice()) == 1 {
			var elementType TypeAnnotation = typeArguments.OpIndex(0)
			if !IsPotentiallyConstantTypeExpression(elementType) {
				this.f_nodes = append(this.f_nodes, elementType)
			}
		}
		if typeArguments != nil && len(typeArguments.Slice()) == 2 {
			var keyType TypeAnnotation = typeArguments.OpIndex(0)
			var valueType TypeAnnotation = typeArguments.OpIndex(1)
			if !IsConstantTypeExpression(keyType) {
				this.f_nodes = append(this.f_nodes, keyType)
			}
			if !IsConstantTypeExpression(valueType) {
				this.f_nodes = append(this.f_nodes, valueType)
			}
		}
		for _, element := range node.(SetOrMapLiteral).Elements().Slice() {
			this.self.Collect(element)
		}
	}
}

func _Collector_isConstConstructorElement(element ConstructorElement) bool {
	if element.IsConst() {
		return true
	}
	return func() bool {
		prober := TemporaryConstConstructorElements.Get(element)
		return prober != 0 && prober == GoroutineID()
	}()
}

type _ConstantTypeChecker interface {
	Check(node TypeAnnotation) bool
	_checkGenericFunctionType(node GenericFunctionType) bool
	_checkNamedType(node ASTNamedType) bool
	_checkRecordTypeAnnotation(node RecordTypeAnnotation) bool
	Potentially() bool
	is__ConstantTypeChecker()
}
type _constantTypeCheckerObj struct {
	self          _ConstantTypeChecker
	f_potentially bool
}

func (this *_constantTypeCheckerObj) is__ConstantTypeChecker() {}
func (this *_constantTypeCheckerObj) Potentially() bool        { return this.f_potentially }
func init__ConstantTypeChecker(this *_constantTypeCheckerObj, self _ConstantTypeChecker, potentially bool) {
	this.self = self
	this.f_potentially = potentially
}

func new_ConstantTypeChecker(potentially bool) _ConstantTypeChecker {
	o := &_constantTypeCheckerObj{}
	init__ConstantTypeChecker(o, o, potentially)
	return o
}

func (this *_constantTypeCheckerObj) Check(node TypeAnnotation) bool {
	if node == nil {
		return false
	}
	if this.f_potentially && rtIs[ASTNamedType](node) && rtIs[TypeParameterElement](node.(ASTNamedType).Element()) {
		return true
	}
	return func() bool {
		switch tsv := any(node).(type) {
		case ASTNamedType:
			_ = tsv
			return this.self._checkNamedType(node.(ASTNamedType))
		case GenericFunctionType:
			_ = tsv
			return this.self._checkGenericFunctionType(node.(GenericFunctionType))
		case RecordTypeAnnotation:
			_ = tsv
			return this.self._checkRecordTypeAnnotation(node.(RecordTypeAnnotation))
		}
		panic("unreachable")
	}()
}

func (this *_constantTypeCheckerObj) _checkGenericFunctionType(node GenericFunctionType) bool {
	var returnType TypeAnnotation = node.ReturnType()
	if returnType != nil {
		if !this.self.Check(returnType) {
			return false
		}
	}
	var typeParameters NodeList[TypeParameter] = func() NodeList[TypeParameter] {
		if _t175 := node.TypeParameters(); _t175 != nil {
			return _t175.TypeParameters()
		}
		return nil
	}()
	if typeParameters != nil {
		for _, parameter := range typeParameters.Slice() {
			var bound TypeAnnotation = parameter.Bound()
			if bound != nil && !this.self.Check(bound) {
				return false
			}
		}
	}
	var formalParameters NodeList[FormalParameter] = node.Parameters().Parameters()
	for _, formalParameter := range formalParameters.Slice() {
		if rtIs[RegularFormalParameter](formalParameter) && formalParameter.(RegularFormalParameter).FunctionTypedSuffix() == nil {
			if !this.self.Check(formalParameter.(RegularFormalParameter).Type()) {
				return false
			}
		}
	}
	return true
}

func (this *_constantTypeCheckerObj) _checkNamedType(node ASTNamedType) bool {
	if ext1_isConstantNamedType(node) {
		var arguments NodeList[TypeAnnotation] = func() NodeList[TypeAnnotation] {
			if _t176 := node.TypeArguments(); _t176 != nil {
				return _t176.Arguments()
			}
			return nil
		}()
		if arguments != nil && arguments.Any(func(argument TypeAnnotation) bool { return !this.self.Check(argument) }) {
			return false
		}
		return true
	}
	var type_ DartType = node.Type()
	if rtIs[DynamicTypeImpl](type_) || rtIs[NeverType](type_) || rtIs[VoidType](type_) {
		return true
	}
	return false
}

func (this *_constantTypeCheckerObj) _checkRecordTypeAnnotation(node RecordTypeAnnotation) bool {
	if rtAny(RecordTypeAnnotationExtension_fields(node), func(field RecordTypeAnnotationField) bool {
		return !this.self.Check(field.Type())
	}) {
		return false
	}
	return true
}

func ext1_isConstantNamedType(this ASTNamedType) bool {
	var element Element = this.Element()
	if rtIs[InterfaceElement](element) || rtIs[TypeAliasElement](element) {
		return !namedTypeIsDeferred(this)
	}
	return false
}
