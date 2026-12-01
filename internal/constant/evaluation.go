// Ported from analyzer/lib/src/dart/constant/evaluation.dart (first by tool/portgen, then by hand).

package constant

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	. "github.com/codenameakshay/dartgo/internal/model"
	"strings"
)

type CConstantEvaluationConfiguration interface {
	AddErrorNode(fromAst ASTAstNode, fromElement ASTAstNode)
	ErrorNode(node ASTAstNode) ASTAstNode
	_errorNodes() *rtOrderedMap[ASTAstNode, ASTAstNode]
	set_errorNodes(v *rtOrderedMap[ASTAstNode, ASTAstNode])
	is_ConstantEvaluationConfiguration()
}
type constantEvaluationConfigurationObj struct {
	self          CConstantEvaluationConfiguration
	f__errorNodes *rtOrderedMap[ASTAstNode, ASTAstNode]
}

func (this *constantEvaluationConfigurationObj) is_ConstantEvaluationConfiguration() {}
func (this *constantEvaluationConfigurationObj) _errorNodes() *rtOrderedMap[ASTAstNode, ASTAstNode] {
	return this.f__errorNodes
}
func (this *constantEvaluationConfigurationObj) set_errorNodes(v *rtOrderedMap[ASTAstNode, ASTAstNode]) {
	rtAssertMutable(this.self)
	this.f__errorNodes = v
}
func init_ConstantEvaluationConfiguration(this *constantEvaluationConfigurationObj, self CConstantEvaluationConfiguration) {
	this.self = self
	this.f__errorNodes = rtNewOrderedMap[ASTAstNode, ASTAstNode]()
}

func CNewConstantEvaluationConfiguration() CConstantEvaluationConfiguration {
	o := &constantEvaluationConfigurationObj{}
	init_ConstantEvaluationConfiguration(o, o)
	return o
}

func (this *constantEvaluationConfigurationObj) AddErrorNode(fromAst ASTAstNode, fromElement ASTAstNode) {
	if fromElement != nil && fromAst != nil {
		this.f__errorNodes.Put(fromElement, fromAst)
	}
}

func (this *constantEvaluationConfigurationObj) ErrorNode(node ASTAstNode) ASTAstNode {
	return func() ASTAstNode {
		if _v0 := this.f__errorNodes.Get(node); _v0 != nil {
			return _v0
		}
		return node
	}()
}

type ConstantEvaluationEngine interface {
	ComputeConstantValue(constant ConstantEvaluationTarget)
	ComputeDependencies(constant ConstantEvaluationTarget, callback func(ConstantEvaluationTarget))
	EvaluateAndFormatErrorsInConstructorCall(library LibraryElementImpl, node ASTAstNode, typeArguments []TypeImpl, arguments []Argument, constructor InternalConstructorElement, constantVisitor ConstantVisitor, invocation ConstructorInvocationImpl) Constant
	EvaluateConstructorCall(library LibraryElementImpl, node ASTAstNode, typeArguments []TypeImpl, arguments []Argument, constructor InternalConstructorElement, constantVisitor ConstantVisitor, implicitArgumentValues *rtOrderedMap[FormalParameterElement, CDartObjectImpl], invocation ConstructorInvocationImpl) Constant
	GenerateCycleError(cycle []ConstantEvaluationTarget, constant ConstantEvaluationTarget)
	_declaredVariables() DeclaredVariables
	Configuration() CConstantEvaluationConfiguration
	is_ConstantEvaluationEngine()
}
type constantEvaluationEngineObj struct {
	self                 ConstantEvaluationEngine
	f__declaredVariables DeclaredVariables
	f_configuration      CConstantEvaluationConfiguration
}

func (this *constantEvaluationEngineObj) is_ConstantEvaluationEngine() {}
func (this *constantEvaluationEngineObj) _declaredVariables() DeclaredVariables {
	return this.f__declaredVariables
}
func (this *constantEvaluationEngineObj) Configuration() CConstantEvaluationConfiguration {
	return this.f_configuration
}
func init_ConstantEvaluationEngine(this *constantEvaluationEngineObj, self ConstantEvaluationEngine, configuration CConstantEvaluationConfiguration, declaredVariables DeclaredVariables) {
	this.self = self
	this.f_configuration = configuration
	this.f__declaredVariables = declaredVariables
}

func NewConstantEvaluationEngine(configuration CConstantEvaluationConfiguration, declaredVariables DeclaredVariables) ConstantEvaluationEngine {
	o := &constantEvaluationEngineObj{}
	init_ConstantEvaluationEngine(o, o, configuration, declaredVariables)
	return o
}

func (this *constantEvaluationEngineObj) ComputeConstantValue(constant ConstantEvaluationTarget) {
	var libraryFragment LibraryFragmentImpl = targetLibraryFragment(constant)
	var library LibraryElementImpl = libraryFragment.Element().(LibraryElementImpl)
	if rtIs[FormalParameterElementImpl](constant) {
		var defaultValue ASTExpressionImpl = rtAsNil[ASTExpressionImpl](constant.(FormalParameterElementImpl).ConstantInitializer())
		if defaultValue != nil {
			var diagnosticListener RecordingDiagnosticListener = NewRecordingDiagnosticListener()
			var diagnosticReporter DiagnosticReporter = NewDiagnosticReporter(diagnosticListener, libraryFragment.Source())
			var constantVisitor ConstantVisitor = NewConstantVisitor(this.self, library, diagnosticReporter, nil, nil, nil)
			var dartConstant Constant = constantVisitor.EvaluateConstant(defaultValue, constant.(FormalParameterElementImpl).Type().(TypeImpl))
			constant.(FormalParameterElementImpl).SetEvaluationResult(dartConstant)
		} else {
			constant.(FormalParameterElementImpl).SetEvaluationResult(ConstantEvaluationEngine__nullObject(library))
		}
	} else if rtIs[VariableElementImpl](constant) {
		var constantInitializer ASTExpressionImpl = rtAsNil[ASTExpressionImpl](constant.(VariableElementImpl).ConstantInitializer())
		if constantInitializer != nil {
			var diagnosticReporter DiagnosticReporter = NewDiagnosticReporter(NewRecordingDiagnosticListener(), libraryFragment.Source())
			var constantVisitor ConstantVisitor = NewConstantVisitor(this.self, library, diagnosticReporter, nil, nil, nil)
			var dartConstant Constant = constantVisitor.EvaluateConstant(constantInitializer)
			if rtIs[CDartObjectImpl](dartConstant) {
				if constant.(VariableElementImpl).IsConst() {
					if !RuntimeExtensions_runtimeTypeMatch(library.TypeSystem().(TypeSystemImpl), dartConstant.(CDartObjectImpl), constant.(VariableElementImpl).Type().(TypeImpl)) {
						if library.TypeSystem().(TypeSystemImpl).IsAssignableTo(ExpressionImplExtension_typeOrThrow(constantInitializer), constant.(VariableElementImpl).Type().(TypeImpl), false) {
							constant.(VariableElementImpl).SetEvaluationResult(NewInvalidConstant_forEntity(false, constantInitializer, false, false, VariableTypeMismatch.WithArguments()(dartConstant.(CDartObjectImpl).Type().GetDisplayString(false, false, true), constant.(VariableElementImpl).Type().(TypeImpl).GetDisplayString(false, false, true))))
							return
						}
					}
					dartConstant = NewDartObjectImpl_forVariable(dartConstant.(CDartObjectImpl), constant.(VariableElementImpl))
				}
				var enumConstant _EnumConstant = ConstantEvaluationEngine__enumConstant(constant.(VariableElementImpl))
				if enumConstant != nil {
					dartConstant.(CDartObjectImpl).UpdateEnumConstant(enumConstant.Index(), enumConstant.Name())
				}
			}
			constant.(VariableElementImpl).SetEvaluationResult(dartConstant)
		}
	} else if rtIs[ConstructorElementImpl](constant) {
		if constant.(ConstructorElementImpl).IsConst() {
			constant.(ConstructorElementImpl).SetIsConstantEvaluated(true)
		}
	} else if rtIs[ElementAnnotationImpl](constant) {
		var constNode ASTAnnotationImpl = constant.(ElementAnnotationImpl).AnnotationAst().(ASTAnnotationImpl)
		var element Element = constant.(ElementAnnotationImpl).Element()
		if rtIs[PropertyAccessorElement](element) {
			var variableElement VariableElementImpl = rtAsNil[VariableElementImpl](element.(PropertyAccessorElement).Variable().BaseElement())
			var evaluationResult Constant = func() Constant {
				if _t1 := variableElement; _t1 != nil {
					return _t1.EvaluationResult()
				}
				return nil
			}()
			if evaluationResult != nil {
				constant.(ElementAnnotationImpl).SetEvaluationResult(evaluationResult)
			} else {
				constant.(ElementAnnotationImpl).SetEvaluationResult(nil)
			}
		} else if rtIs[InternalConstructorElement](element) && element.(InternalConstructorElement).IsConst() && rtAsNil[ArgumentListImpl](constNode.Arguments()) != nil {
			var diagnosticListener RecordingDiagnosticListener = NewRecordingDiagnosticListener()
			var diagnosticReporter DiagnosticReporter = NewDiagnosticReporter(diagnosticListener, libraryFragment.Source())
			var constantVisitor ConstantVisitor = NewConstantVisitor(this.self, library, diagnosticReporter, nil, nil, nil)
			var result Constant = this.self.EvaluateAndFormatErrorsInConstructorCall(library, constNode, rtConvSlice[TypeImpl, DartType](element.(InternalConstructorElement).ReturnType().(InterfaceTypeImpl).TypeArguments()), rtAsNil[ArgumentListImpl](constNode.Arguments()).Arguments().Slice(), element.(InternalConstructorElement), constantVisitor, nil)
			constant.(ElementAnnotationImpl).SetEvaluationResult(result)
			annotationAdditionalErrors.Store(constant, diagnosticListener.Diagnostics())
		} else {
			constant.(ElementAnnotationImpl).SetEvaluationResult(nil)
		}
	} else if rtIs[VariableElement](constant) {
	} else {
		AnalysisEngine_instance.InstrumentationService().LogError("Constant value computer trying to compute " + "the value of a node of type " + rtStr(rtTypeOf(constant)))
		return
	}
}

func (this *constantEvaluationEngineObj) ComputeDependencies(constant ConstantEvaluationTarget, callback func(ConstantEvaluationTarget)) {
	if rtIs[FieldElementImpl](constant) && constant.(FieldElementImpl).IsEnumConstant() {
		var enclosing InstanceElementImpl = constant.(FieldElementImpl).EnclosingElement().(InstanceElementImpl)
		if rtIs[EnumElementImpl](enclosing) {
			if rtPtrEq(enclosing.(EnumElementImpl).Name(), "values") {
				return
			}
			if rtPtrEqP(constant.(FieldElementImpl).Name(), enclosing.(EnumElementImpl).Name()) {
				return
			}
		}
	}
	var referenceFinder ReferenceFinder = NewReferenceFinder(callback)
	{
		_s2 := constant
		_ = _s2
		if rtIs[InternalConstructorElement](_s2) {
			var constructor InternalConstructorElement = any(_s2).(InternalConstructorElement)
			constant = constructor.BaseElement().(ConstructorElementImpl)
		}
	}
	if rtIs[VariableElementImpl](constant) {
		var declaration VariableElementImpl = constant.(VariableElementImpl)
		var initializer ASTExpressionImpl = rtAsNil[ASTExpressionImpl](declaration.ConstantInitializer())
		if initializer != nil {
			initializer.Accept(referenceFinder)
		}
	} else if rtIs[ConstructorElementImpl](constant) {
		if constant.(ConstructorElementImpl).IsConst() {
			var redirectedConstructor InternalConstructorElement = ConstantEvaluationEngine_getConstRedirectedConstructor(constant.(ConstructorElementImpl))
			if redirectedConstructor != nil {
				var redirectedConstructorBase ConstructorElementImpl = redirectedConstructor.BaseElement().(ConstructorElementImpl)
				callback(redirectedConstructorBase)
				return
			} else if constant.(ConstructorElementImpl).IsFactory() {
				return
			}
			var defaultSuperInvocationNeeded bool = true
			var initializers []ASTConstructorInitializer = constructorInitializers(constant.(ConstructorElementImpl))
			for _, initializer := range initializers {
				if rtIs[SuperConstructorInvocation](initializer) || rtIs[RedirectingConstructorInvocation](initializer) {
					defaultSuperInvocationNeeded = false
				}
				initializer.Accept(referenceFinder)
			}
			if defaultSuperInvocationNeeded {
				var superclass InterfaceTypeImpl = rtAsNil[InterfaceTypeImpl](constant.(ConstructorElementImpl).ReturnType().(InterfaceTypeImpl).Superclass())
				if superclass != nil && !superclass.IsDartCoreObject() {
					var unnamedConstructor ConstructorElementImpl = func() ConstructorElementImpl {
						if _t3 := rtAsNil[ConstructorElementImpl](superclass.Element().(InterfaceElementImpl).UnnamedConstructor()); _t3 != nil {
							return _t3.BaseElement().(ConstructorElementImpl)
						}
						return nil
					}()
					if unnamedConstructor != nil && unnamedConstructor.IsConst() {
						callback(unnamedConstructor)
					}
				}
			}
			for _, field := range rtConvSlice[FieldElementImpl, FieldElement](constant.(ConstructorElementImpl).EnclosingElement().(InterfaceElementImpl).Fields()) {
				if (field.IsFinal() || field.IsConst()) && !field.IsStatic() {
					{
						_s4 := rtAsNil[ASTExpressionImpl](field.ConstantInitializer())
						_ = _s4
						if _s4 != nil {
							var initializer ASTExpressionImpl = _s4
							initializer.Accept(referenceFinder)
						}
					}
				}
			}
			for _, parameterElement := range rtConvSlice[FormalParameterElementImpl, FormalParameterElement](constant.(ConstructorElementImpl).FormalParameters()) {
				callback(parameterElement.BaseElement().(FormalParameterElementImpl))
			}
		}
	} else if rtIs[ElementAnnotationImpl](constant) {
		var constNode ASTAnnotation = constant.(ElementAnnotationImpl).AnnotationAst().(ASTAnnotation)
		var element Element = constant.(ElementAnnotationImpl).Element()
		if rtIs[PropertyAccessorElement](element) {
			var baseElement VariableElementImpl = element.(PropertyAccessorElement).Variable().BaseElement().(VariableElementImpl)
			callback(baseElement)
		} else if rtIs[ConstructorElement](element) {
			var baseElement ConstructorElement = element.(ConstructorElement).BaseElement().(ConstructorElement)
			callback(baseElement.(ConstructorElementImpl))
		} else {
		}
		if constNode.Arguments() != nil {
			constNode.Arguments().Accept(referenceFinder)
		}
	} else if rtIs[VariableFragmentImpl](constant) {
	} else {
		AnalysisEngine_instance.InstrumentationService().LogError("Constant value computer trying to compute " + "the value of a node of type " + rtStr(rtTypeOf(constant)))
	}
}

func (this *constantEvaluationEngineObj) EvaluateAndFormatErrorsInConstructorCall(library LibraryElementImpl, node ASTAstNode, typeArguments []TypeImpl, arguments []Argument, constructor InternalConstructorElement, constantVisitor ConstantVisitor, invocation ConstructorInvocationImpl) Constant {
	var result Constant = _InstanceCreationEvaluator_evaluate(this.self, this.f__declaredVariables, library, node, constructor, typeArguments, arguments, constantVisitor, rtNewOrderedMap[FormalParameterElement, CDartObjectImpl](), invocation)
	if !(rtIs[CInvalidConstant](result)) {
		return result
	}
	if result.(CInvalidConstant).IsRuntimeException() {
		var formattedMessage string = diagnostic.Format(result.(CInvalidConstant).LocatableDiagnostic().DiagnosticCode().Problem, result.(CInvalidConstant).LocatableDiagnostic().Arguments())
		var contextMessage DiagnosticMessageImpl = NewDiagnosticMessageImpl(library.Source().FullName(), result.(CInvalidConstant).Length(), "The exception is '"+formattedMessage+"' and occurs here.", result.(CInvalidConstant).Offset(), nil)
		var errorNode ASTAstNode = this.f_configuration.ErrorNode(node)
		result = NewInvalidConstant_forEntity(false, errorNode, false, false, ConstEvalThrowsException.WithContextMessages(func() []DiagnosticMessage {
			var _l5 []DiagnosticMessage
			_l5 = append(_l5, result.(CInvalidConstant).LocatableDiagnostic().ContextMessages()...)
			_l5 = append(_l5, contextMessage)
			return _l5
		}()))
	}
	return result.(CInvalidConstant)
}

func (this *constantEvaluationEngineObj) EvaluateConstructorCall(library LibraryElementImpl, node ASTAstNode, typeArguments []TypeImpl, arguments []Argument, constructor InternalConstructorElement, constantVisitor ConstantVisitor, implicitArgumentValues *rtOrderedMap[FormalParameterElement, CDartObjectImpl], invocation ConstructorInvocationImpl) Constant {
	return _InstanceCreationEvaluator_evaluate(this.self, this.f__declaredVariables, library, node, constructor, typeArguments, arguments, constantVisitor, implicitArgumentValues, invocation)
}

func (this *constantEvaluationEngineObj) GenerateCycleError(cycle []ConstantEvaluationTarget, constant ConstantEvaluationTarget) {
	if rtIs[VariableElementImpl](constant) {
		var diagnosticSource Source = constant.(VariableElementImpl).LibraryFragment().Source()
		var diagnosticReporter DiagnosticReporter = NewDiagnosticReporter(NewRecordingDiagnosticListener(), diagnosticSource)
		LiterateDiagnosticReporter_report(diagnosticReporter, RecursiveCompileTimeConstant.AtSourceRange(elementDiagnosticRange(constant.(VariableElementImpl))))
		constant.(VariableElementImpl).SetEvaluationResult(NewInvalidConstant_forElement(false, constant.(VariableElementImpl), false, false, RecursiveCompileTimeConstant))
	} else if rtIs[ConstructorElementImpl](constant) {
	} else {
		AnalysisEngine_instance.InstrumentationService().LogError("Constant value computer trying to report a cycle error " + "for a node of type " + rtStr(rtTypeOf(constant)))
	}
}

func ConstantEvaluationEngine_getConstRedirectedConstructor(constructor InternalConstructorElement) InternalConstructorElement {
	if !constructor.IsFactory() {
		return nil
	}
	var typeProvider TypeProviderImpl = constructor.Library().(LibraryElementImpl).TypeProvider().(TypeProviderImpl)
	if constructor.EnclosingElement().(InterfaceElementImpl) == typeProvider.SymbolElement().(ClassElementImpl) {
		return nil
	}
	var redirectedConstructor InternalConstructorElement = rtAsNil[InternalConstructorElement](constructor.RedirectedConstructor())
	if redirectedConstructor == nil {
		return nil
	}
	if !redirectedConstructor.IsConst() {
		return nil
	}
	return redirectedConstructor
}

func ConstantEvaluationEngine__enumConstant(element VariableElementImpl) _EnumConstant {
	if rtIs[FieldElementImpl](element) && element.(FieldElementImpl).IsEnumConstant() {
		var enum_ InstanceElementImpl = element.(FieldElementImpl).EnclosingElement().(InstanceElementImpl)
		if rtIs[EnumElementImpl](enum_) {
			var index int = rtIndexOf(rtConvSlice[FieldElementImpl, FieldElement](enum_.(EnumElementImpl).Constants()), element.(FieldElementImpl))
			return new_EnumConstant(index, func() string {
				if _v6 := element.(FieldElementImpl).Name(); _v6 != nil {
					return *_v6
				}
				return ""
			}())
		}
	}
	return nil
}

func ConstantEvaluationEngine__nullObject(library LibraryElementImpl) CDartObjectImpl {
	return NewDartObjectImpl(library.TypeSystem().(TypeSystemImpl), library.TypeProvider().(TypeProviderImpl).NullType().(InterfaceTypeImpl), NullState_NULL_STATE, nil)
}

func ConstantEvaluationEngine__unresolvedObject(library LibraryElementImpl, defaultType TypeImpl) CDartObjectImpl {
	return NewDartObjectImpl(library.TypeSystem().(TypeSystemImpl), defaultType, NewNullState(true), nil)
}

type constantEvaluationTargetObj struct {
	self ConstantEvaluationTarget
}

func (this *constantEvaluationTargetObj) is_ConstantEvaluationTarget() {}
func init_ConstantEvaluationTarget(this *constantEvaluationTargetObj, self ConstantEvaluationTarget) {
	this.self = self
}

type ConstantVisitor interface {
	UnifyingAstVisitor
	EvaluateAndReportInvalidConstant(node ASTAstNode) Constant
	EvaluateConstant(node ASTAstNode, implicitCastType ...TypeImpl) Constant
	VisitAdjacentStrings(node AdjacentStrings) Constant
	VisitAsExpression(node AsExpression) Constant
	VisitBinaryExpression(node BinaryExpression) Constant
	VisitBooleanLiteral(node BooleanLiteral) Constant
	VisitConditionalExpression(node ConditionalExpression) Constant
	VisitConstructorReference(node ConstructorReference) Constant
	VisitDotShorthandConstructorInvocation(node DotShorthandConstructorInvocationImpl) Constant
	VisitDotShorthandInvocation(node DotShorthandInvocation) Constant
	VisitDotShorthandPropertyAccess(node DotShorthandPropertyAccessImpl) Constant
	VisitDoubleLiteral(node DoubleLiteral) Constant
	VisitFunctionReference(node FunctionReferenceImpl) Constant
	VisitGenericFunctionType(node GenericFunctionTypeImpl) Constant
	VisitInstanceCreationExpression(node InstanceCreationExpressionImpl) Constant
	VisitIntegerLiteral(node IntegerLiteral) Constant
	VisitInterpolationExpression(node InterpolationExpression) Constant
	VisitInterpolationString(node InterpolationString) Constant
	VisitIsExpression(node IsExpression) Constant
	VisitListLiteral(node ListLiteral) Constant
	VisitMethodInvocation(node MethodInvocation) Constant
	VisitNamedArgument(node NamedArgument) Constant
	VisitNamedType(node ASTNamedType) Constant
	VisitNode(node ASTAstNode) Constant
	VisitNullLiteral(node NullLiteral) Constant
	VisitParenthesizedExpression(node ParenthesizedExpression) Constant
	VisitPrefixedIdentifier(node PrefixedIdentifierImpl) Constant
	VisitPrefixExpression(node PrefixExpression) Constant
	VisitPropertyAccess(node PropertyAccessImpl) Constant
	VisitRecordLiteral(node RecordLiteral) Constant
	VisitRecordTypeAnnotation(node RecordTypeAnnotationImpl) Constant
	VisitSetOrMapLiteral(node SetOrMapLiteral) Constant
	VisitSimpleIdentifier(node ASTSimpleIdentifierImpl) Constant
	VisitSimpleStringLiteral(node SimpleStringLiteral) Constant
	VisitStringInterpolation(node StringInterpolation) Constant
	VisitSymbolLiteral(node SymbolLiteral) Constant
	VisitTypeLiteral(node TypeLiteral) Constant
	_buildListConstant(list_p *[]CDartObjectImpl, elements []CollectionElement, typeSystem TypeSystemImpl, listType InterfaceTypeImpl) Constant
	_buildMapConstant(map_ *rtHashMap[CDartObjectImpl, CDartObjectImpl], elements []CollectionElement, typeSystem TypeSystemImpl, mapType InterfaceTypeImpl) Constant
	_buildSetConstant(set *rtHashSet[CDartObjectImpl], elements []CollectionElement, typeSystem TypeSystemImpl, setType InterfaceTypeImpl) Constant
	_concatenateNodes(node ASTExpression, astNodes []ASTAstNode) Constant
	_evaluatePropertyAccess(targetResult CDartObjectImpl, identifier ASTSimpleIdentifier, errorNode ASTAstNode, isNullAware bool) Constant
	_getConstantValue(element Element, errorNode ASTAstNode, expression ASTExpression, givenType TypeImpl, identifier ASTSimpleIdentifierImpl) Constant
	_getDeferredLibraryError(node ASTAstNode, errorTarget SyntacticEntity) CInvalidConstant
	_instantiateFunctionType(node FunctionReferenceImpl, value CDartObjectImpl) CDartObjectImpl
	_instantiateFunctionTypeForSimpleIdentifier(node ASTSimpleIdentifierImpl, value CDartObjectImpl) Constant
	_invalidConstantForMethodInvocation(node ASTExpression) Constant
	_reportNotPotentialConstants(node ASTAstNode) CInvalidConstant
	_valueOf(expression ASTExpression, defaultType TypeImpl) Constant
	_evaluationEngine() ConstantEvaluationEngine
	_library() LibraryElementImpl
	_lexicalEnvironment() *rtOrderedMap[FormalParameterElement, CDartObjectImpl]
	_lexicalTypeEnvironment() *rtOrderedMap[TypeParameterElement, TypeImpl]
	_substitution() Substitution
	_diagnosticReporter() DiagnosticReporter
	_dartObjectComputer() DartObjectComputer
	TypeSystem() TypeSystemImpl
	_typeProvider() TypeProviderImpl
	set_dartObjectComputer(v DartObjectComputer)
	is_ConstantVisitor()
}
type constantVisitorObj struct {
	self                      ConstantVisitor
	f__evaluationEngine       ConstantEvaluationEngine
	f__library                LibraryElementImpl
	f__lexicalEnvironment     *rtOrderedMap[FormalParameterElement, CDartObjectImpl]
	f__lexicalTypeEnvironment *rtOrderedMap[TypeParameterElement, TypeImpl]
	f__substitution           Substitution
	f__diagnosticReporter     DiagnosticReporter
	f__dartObjectComputer     DartObjectComputer
}

func (this *constantVisitorObj) is_ConstantVisitor() {}
func (this *constantVisitorObj) _evaluationEngine() ConstantEvaluationEngine {
	return this.f__evaluationEngine
}
func (this *constantVisitorObj) _library() LibraryElementImpl { return this.f__library }
func (this *constantVisitorObj) _lexicalEnvironment() *rtOrderedMap[FormalParameterElement, CDartObjectImpl] {
	return this.f__lexicalEnvironment
}
func (this *constantVisitorObj) _lexicalTypeEnvironment() *rtOrderedMap[TypeParameterElement, TypeImpl] {
	return this.f__lexicalTypeEnvironment
}
func (this *constantVisitorObj) _substitution() Substitution { return this.f__substitution }
func (this *constantVisitorObj) _diagnosticReporter() DiagnosticReporter {
	return this.f__diagnosticReporter
}
func (this *constantVisitorObj) _dartObjectComputer() DartObjectComputer {
	return this.f__dartObjectComputer
}
func (this *constantVisitorObj) set_dartObjectComputer(v DartObjectComputer) {
	rtAssertMutable(this.self)
	this.f__dartObjectComputer = v
}
func init_ConstantVisitor(this *constantVisitorObj, self ConstantVisitor, evaluationEngine ConstantEvaluationEngine, library LibraryElementImpl, diagnosticReporter DiagnosticReporter, lexicalEnvironment *rtOrderedMap[FormalParameterElement, CDartObjectImpl], lexicalTypeEnvironment *rtOrderedMap[TypeParameterElement, TypeImpl], substitution Substitution) {
	this.self = self
	this.f__evaluationEngine = evaluationEngine
	this.f__library = library
	this.f__diagnosticReporter = diagnosticReporter
	this.f__lexicalEnvironment = lexicalEnvironment
	this.f__lexicalTypeEnvironment = lexicalTypeEnvironment
	this.f__substitution = substitution
	this.f__dartObjectComputer = NewDartObjectComputer(this.self.TypeSystem(), this.f__library.FeatureSet())
}

func NewConstantVisitor(evaluationEngine ConstantEvaluationEngine, library LibraryElementImpl, diagnosticReporter DiagnosticReporter, lexicalEnvironment *rtOrderedMap[FormalParameterElement, CDartObjectImpl], lexicalTypeEnvironment *rtOrderedMap[TypeParameterElement, TypeImpl], substitution Substitution) ConstantVisitor {
	o := &constantVisitorObj{}
	init_ConstantVisitor(o, o, evaluationEngine, library, diagnosticReporter, lexicalEnvironment, lexicalTypeEnvironment, substitution)
	return o
}

func (this *constantVisitorObj) TypeSystem() TypeSystemImpl {
	return this.f__library.TypeSystem().(TypeSystemImpl)
}

func (this *constantVisitorObj) _typeProvider() TypeProviderImpl {
	return this.f__library.TypeProvider().(TypeProviderImpl)
}

func (this *constantVisitorObj) EvaluateAndReportInvalidConstant(node ASTAstNode) Constant {
	var result Constant = this.self.EvaluateConstant(node)
	{
		_s7 := result
		_ = _s7
		if rtIs[CInvalidConstant](_s7) && _s7.(CInvalidConstant).AvoidReporting() == false {
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, result.(CInvalidConstant).LocatableDiagnostic().AtOffset(result.(CInvalidConstant).Length(), result.(CInvalidConstant).Offset()))
		}
	}
	return result
}

func (this *constantVisitorObj) EvaluateConstant(node ASTAstNode, implicitCastType ...TypeImpl) Constant {
	result := rtAsNil[Constant](node.Accept(this.self))
	if result == nil {
		panic("The constant evaluator returned an unexpected null value.")
	}
	if len(implicitCastType) > 0 && implicitCastType[0] != nil {
		if expression, ok := node.(ASTExpression); ok {
			if value, ok := result.(CDartObjectImpl); ok && !value.IsInvalid() &&
				!RuntimeExtensions_runtimeTypeMatch(this.self.TypeSystem(), value, implicitCastType[0]) &&
				this.self.TypeSystem().IsAssignableTo(ExpressionExtension_typeOrThrow(expression), implicitCastType[0], false) {
				return NewInvalidConstant_forEntity(false, node, false, false, ConstEvalThrowsException)
			}
		}
	}
	return result
}

func (this *constantVisitorObj) VisitAdjacentStrings(node AdjacentStrings) Constant {
	var stringBuffer *strings.Builder = &strings.Builder{}
	for _, string_ := range node.Strings().Slice() {
		var constant Constant = this.self.EvaluateConstant(string_)
		if !(rtIs[CDartObjectImpl](constant)) {
			return constant
		}
		{
			_s8 := constant.(CDartObjectImpl).State()
			_ = _s8
			if rtIs[StringState](_s8) && _s8.(StringState).Value() != nil {
				var stringValue string = (*_s8.(StringState).Value())
				stringBuffer.WriteString(stringValue)
			} else {
				return this.self._concatenateNodes(node, rtConvSlice[ASTAstNode](node.Strings().Slice()))
			}
		}
	}
	return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().StringType().(InterfaceTypeImpl), NewStringState(rtPtr(rtStr(stringBuffer))), nil)
}

func (this *constantVisitorObj) VisitAsExpression(node AsExpression) Constant {
	var expression Constant = this.self.EvaluateConstant(node.Expression())
	if !(rtIs[CDartObjectImpl](expression)) {
		return expression
	}
	var type_ Constant = this.self.EvaluateConstant(node.Type())
	if !(rtIs[CDartObjectImpl](type_)) {
		return type_
	}
	return this.f__dartObjectComputer.CastToType(node, expression.(CDartObjectImpl), type_.(CDartObjectImpl))
}

func (this *constantVisitorObj) VisitBinaryExpression(node BinaryExpression) Constant {
	var operatorElement MethodElement = node.Element()
	var operatorContainer Element = func() Element {
		if _t9 := operatorElement; _t9 != nil {
			return _t9.EnclosingElement()
		}
		return nil
	}()
	switch tsv := any(operatorContainer).(type) {
	case ExtensionElement:
		_ = tsv
		return NewInvalidConstant_forEntity(false, node, false, false, ConstEvalExtensionMethod)
	case ExtensionTypeElement:
		_ = tsv
		return NewInvalidConstant_forEntity(false, node, false, false, ConstEvalExtensionTypeMethod)
	}
	var operatorType ASTTokenType = node.Operator().Type
	var leftResult Constant = this.self.EvaluateConstant(node.LeftOperand())
	if !(rtIs[CDartObjectImpl](leftResult)) {
		return leftResult
	}
	var computeRightOperand func() CDartObjectImpl
	computeRightOperand = func() CDartObjectImpl {
		var constant Constant = this.self.EvaluateConstant(node.RightOperand())
		switch tsv := any(constant).(type) {
		case CDartObjectImpl:
			_ = tsv
			return constant.(CDartObjectImpl)
		case CInvalidConstant:
			_ = tsv
			panic(NewEvaluationException(constant.(CInvalidConstant).LocatableDiagnostic(), false))
		}
		panic("unreachable")
	}
	_ = computeRightOperand
	if operatorType == TokenType_AMPERSAND_AMPERSAND {
		if rtPtrEq(leftResult.(CDartObjectImpl).ToBoolValue(), false) {
			var error_ CInvalidConstant = this.self._reportNotPotentialConstants(node.RightOperand())
			if rtIs[CInvalidConstant](error_) {
				return error_
			}
		}
		return this.f__dartObjectComputer.LazyAnd(node, leftResult.(CDartObjectImpl), computeRightOperand)
	} else if operatorType == TokenType_BAR_BAR {
		if rtPtrEq(leftResult.(CDartObjectImpl).ToBoolValue(), true) {
			var error_ CInvalidConstant = this.self._reportNotPotentialConstants(node.RightOperand())
			if rtIs[CInvalidConstant](error_) {
				return error_
			}
		}
		return this.f__dartObjectComputer.LazyOr(node, leftResult.(CDartObjectImpl), computeRightOperand)
	} else if operatorType == TokenType_QUESTION_QUESTION {
		if !leftResult.(CDartObjectImpl).IsNull() {
			var error_ CInvalidConstant = this.self._reportNotPotentialConstants(node.RightOperand())
			if rtIs[CInvalidConstant](error_) {
				return error_
			}
		}
		return this.f__dartObjectComputer.LazyQuestionQuestion(node, leftResult.(CDartObjectImpl), func() Constant {
			return this.self.EvaluateConstant(node.RightOperand())
		})
	}
	var rightResult Constant = this.self.EvaluateConstant(node.RightOperand())
	if !(rtIs[CDartObjectImpl](rightResult)) {
		return rightResult
	}
	if operatorType == TokenType_AMPERSAND {
		return this.f__dartObjectComputer.EagerAnd(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_BANG_EQ {
		return this.f__dartObjectComputer.NotEqual(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_BAR {
		return this.f__dartObjectComputer.EagerOr(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_CARET {
		return this.f__dartObjectComputer.EagerXor(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_EQ_EQ {
		return this.f__dartObjectComputer.EqualEqual(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_GT {
		return this.f__dartObjectComputer.GreaterThan(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_GT_EQ {
		return this.f__dartObjectComputer.GreaterThanOrEqual(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_GT_GT {
		return this.f__dartObjectComputer.ShiftRight(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_GT_GT_GT {
		return this.f__dartObjectComputer.LogicalShiftRight(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_LT {
		return this.f__dartObjectComputer.LessThan(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_LT_EQ {
		return this.f__dartObjectComputer.LessThanOrEqual(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_LT_LT {
		return this.f__dartObjectComputer.ShiftLeft(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_MINUS {
		return this.f__dartObjectComputer.Minus(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_PERCENT {
		return this.f__dartObjectComputer.Remainder(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_PLUS {
		return this.f__dartObjectComputer.Add(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_STAR {
		return this.f__dartObjectComputer.Times(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_SLASH {
		return this.f__dartObjectComputer.Divide(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else if operatorType == TokenType_TILDE_SLASH {
		return this.f__dartObjectComputer.IntegerDivide(node, leftResult.(CDartObjectImpl), rightResult.(CDartObjectImpl))
	} else {
		return NewInvalidConstant_genericError(false, node)
	}
}

func (this *constantVisitorObj) VisitBooleanLiteral(node BooleanLiteral) Constant {
	return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().BoolType().(InterfaceTypeImpl), BoolState_from(node.Value()), nil)
}

func (this *constantVisitorObj) VisitConditionalExpression(node ConditionalExpression) Constant {
	var condition ASTExpression = node.Condition()
	var conditionConstant Constant = this.self.EvaluateConstant(condition)
	if !(rtIs[CDartObjectImpl](conditionConstant)) {
		return conditionConstant
	}
	if !conditionConstant.(CDartObjectImpl).IsBool() {
		return NewInvalidConstant_forEntity(false, condition, false, false, ConstEvalTypeBool)
	}
	conditionConstant = this.f__dartObjectComputer.ApplyBooleanConversion(condition, conditionConstant.(CDartObjectImpl))
	if !(rtIs[CDartObjectImpl](conditionConstant)) {
		return conditionConstant
	}
	var conditionResultBool *bool = conditionConstant.(CDartObjectImpl).ToBoolValue()
	if rtPtrEq(conditionResultBool, true) {
		var error_ CInvalidConstant = this.self._reportNotPotentialConstants(node.ElseExpression())
		if rtIs[CInvalidConstant](error_) {
			return error_
		}
		return this.self.EvaluateConstant(node.ThenExpression())
	} else if rtPtrEq(conditionResultBool, false) {
		var error_ CInvalidConstant = this.self._reportNotPotentialConstants(node.ThenExpression())
		if rtIs[CInvalidConstant](error_) {
			return error_
		}
		return this.self.EvaluateConstant(node.ElseExpression())
	} else {
		var thenConstant Constant = this.self.EvaluateConstant(node.ThenExpression())
		if rtIs[CInvalidConstant](thenConstant) {
			return thenConstant.(CInvalidConstant)
		}
		var elseConstant Constant = this.self.EvaluateConstant(node.ElseExpression())
		if rtIs[CInvalidConstant](elseConstant) {
			return elseConstant.(CInvalidConstant)
		}
		return NewDartObjectImpl_validWithUnknownValue(this.self.TypeSystem(), ExpressionExtension_typeOrThrow(node))
	}
}

func (this *constantVisitorObj) VisitConstructorReference(node ConstructorReference) Constant {
	var constructorFunctionType TypeImpl = ExpressionExtension_typeOrThrow(node)
	if !(rtIs[FunctionTypeImpl](constructorFunctionType)) {
		return NewInvalidConstant_forEntity(false, node, false, false, DiagInvalidConstant)
	}
	var classType InterfaceTypeImpl = constructorFunctionType.(FunctionTypeImpl).ReturnType().(TypeImpl).(InterfaceTypeImpl)
	var typeArguments []TypeImpl = rtConvSlice[TypeImpl, DartType](classType.TypeArguments())
	var typeElement Element = node.ConstructorName().Type().Element()
	var viaTypeAlias TypeAliasElementImpl
	if rtIs[TypeAliasElementImpl](typeElement) {
		if (len(rtConvSlice[TypeParameterElementImpl, TypeParameterElement](constructorFunctionType.(FunctionTypeImpl).TypeParameters())) > 0) && !typeElement.(TypeAliasElementImpl).IsProperRename() {
			viaTypeAlias = typeElement.(TypeAliasElementImpl)
		}
	}
	var constructorElement ConstructorElementImpl = func() ConstructorElementImpl {
		if _t12 := func() ConstructorElement {
			if _t13 := node.ConstructorName().Element(); _t13 != nil {
				return _t13.BaseElement().(ConstructorElement)
			}
			return nil
		}(); _t12 != nil {
			return rtTryCast[ConstructorElementImpl](_t12)
		}
		return nil
	}()
	if constructorElement == nil {
		return NewInvalidConstant_forEntity(false, node, false, false, DiagInvalidConstant)
	}
	return NewDartObjectImpl(this.self.TypeSystem(), ExpressionExtension_typeOrThrow(node), NewFunctionState(constructorElement, typeArguments, viaTypeAlias), nil)
}

func (this *constantVisitorObj) VisitDotShorthandConstructorInvocation(node DotShorthandConstructorInvocationImpl) Constant {
	if !isConstNode(node) {
		return NewInvalidConstant_genericError(false, node)
	}
	var constructor Element = node.ConstructorName().Element()
	if rtIs[InternalConstructorElement](constructor) {
		return this.f__evaluationEngine.EvaluateAndFormatErrorsInConstructorCall(this.f__library, node, rtConvSlice[TypeImpl, DartType](constructor.(InternalConstructorElement).ReturnType().(InterfaceTypeImpl).TypeArguments()), node.ArgumentList().Arguments().Slice(), constructor.(InternalConstructorElement), this.self, nil)
	}
	return NewInvalidConstant_forEntity(false, node, false, false, DiagInvalidConstant)
}

func (this *constantVisitorObj) VisitDotShorthandInvocation(node DotShorthandInvocation) Constant {
	return this.self._invalidConstantForMethodInvocation(node)
}

func (this *constantVisitorObj) VisitDotShorthandPropertyAccess(node DotShorthandPropertyAccessImpl) Constant {
	return this.self._getConstantValue(node.PropertyName().Element(), node, node, nil, node.PropertyName())
}

func (this *constantVisitorObj) VisitDoubleLiteral(node DoubleLiteral) Constant {
	return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().DoubleType().(InterfaceTypeImpl), NewDoubleState(rtPtr(node.Value())), nil)
}

func (this *constantVisitorObj) VisitFunctionReference(node FunctionReferenceImpl) Constant {
	var functionResult Constant = this.self.EvaluateConstant(node.Function().(ASTExpressionImpl))
	if !(rtIs[CDartObjectImpl](functionResult)) {
		return functionResult
	}
	if rtAsNil[TypeArgumentListImpl](node.TypeArguments()) == nil {
		var typeArgumentTypes []TypeImpl = node.TypeArgumentTypes()
		if typeArgumentTypes != nil {
			var instantiatedTypeArgumentTypes []TypeImpl = rtMapSeq(typeArgumentTypes, func(type_ TypeImpl) TypeImpl {
				if rtIs[TypeParameterType](type_) {
					return func() TypeImpl {
						if _v14 := func() TypeImpl {
							if _t15 := this.f__lexicalTypeEnvironment; _t15 != nil {
								return _t15.Get(type_.Element().(TypeParameterElement))
							}
							return nil
						}(); _v14 != nil {
							return _v14
						}
						return type_
					}()
				} else {
					return type_
				}
			})
			if rtAny(instantiatedTypeArgumentTypes, func(_x TypeImpl) bool { return HasTypeParameterReference(_x) }) {
				return NewInvalidConstant_forEntity(false, node, false, false, ConstWithTypeParametersFunctionTearoff)
			}
		}
	}
	var typeArgumentList TypeArgumentListImpl = rtAsNil[TypeArgumentListImpl](node.TypeArguments())
	if typeArgumentList == nil {
		return this.self._instantiateFunctionType(node, functionResult.(CDartObjectImpl))
	}
	var typeArguments []TypeImpl = []TypeImpl{}
	for _, typeArgument := range typeArgumentList.Arguments().Slice() {
		var typeArgumentConstant Constant = this.self.EvaluateConstant(typeArgument)
		{
			_s16 := typeArgumentConstant
			_ = _s16
			switch {
			case rtIs[CInvalidConstant](_s16) && _s16.(CInvalidConstant).LocatableDiagnostic() == ConstTypeParameter:
				return NewInvalidConstant_forEntity(false, typeArgument, false, false, ConstWithTypeParametersFunctionTearoff)
			case rtIs[CInvalidConstant](_s16):
				return typeArgumentConstant.(CInvalidConstant)
			case rtIs[CDartObjectImpl](_s16):
				var typeArgumentType TypeImpl = typeArgumentConstant.(CDartObjectImpl).ToTypeValue()
				if typeArgumentType == nil {
					return NewInvalidConstant_forEntity(false, typeArgument, false, false, DiagInvalidConstant)
				}
				typeArguments = append(typeArguments, typeArgumentType)
			}
		}
	}
	return this.f__dartObjectComputer.TypeInstantiate(functionResult.(CDartObjectImpl), typeArguments, node.Function().(ASTExpressionImpl), typeArgumentList)
}

func (this *constantVisitorObj) VisitGenericFunctionType(node GenericFunctionTypeImpl) Constant {
	return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().TypeType().(InterfaceTypeImpl), NewTypeState(rtAsNil[TypeImpl](node.Type())), nil)
}

func (this *constantVisitorObj) VisitInstanceCreationExpression(node InstanceCreationExpressionImpl) Constant {
	if !isConstNode(node) {
		return NewInvalidConstant_genericError(false, node)
	}
	var constructor InternalConstructorElement = rtAsNil[InternalConstructorElement](node.ConstructorName().Element())
	if constructor == nil {
		return NewInvalidConstant_forEntity(false, node, false, false, DiagInvalidConstant)
	}
	return this.f__evaluationEngine.EvaluateAndFormatErrorsInConstructorCall(this.f__library, node, rtConvSlice[TypeImpl, DartType](constructor.ReturnType().(InterfaceTypeImpl).TypeArguments()), node.ArgumentList().Arguments().Slice(), constructor, this.self, nil)
}

func (this *constantVisitorObj) VisitIntegerLiteral(node IntegerLiteral) Constant {
	return this.evaluateIntegerLiteral(node, false)
}

func (this *constantVisitorObj) evaluateIntegerLiteral(node IntegerLiteral, negated bool) Constant {
	if node.StaticType() == this.self._typeProvider().DoubleType().(InterfaceTypeImpl) {
		return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().DoubleType().(InterfaceTypeImpl), NewDoubleState(parseIntegerDouble(node, negated)), nil)
	}
	return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().IntType().(InterfaceTypeImpl), NewIntState(parseIntegerInt(node, negated)), nil)
}

func (this *constantVisitorObj) VisitInterpolationExpression(node InterpolationExpression) Constant {
	var result Constant = this.self.EvaluateConstant(node.Expression())
	if !(rtIs[CDartObjectImpl](result)) {
		return result
	}
	if !result.(CDartObjectImpl).IsBoolNumStringOrNull() {
		return NewInvalidConstant_forEntity(false, node, false, false, ConstEvalTypeBoolNumString)
	}
	return this.f__dartObjectComputer.PerformToString(node, result.(CDartObjectImpl))
}

func (this *constantVisitorObj) VisitInterpolationString(node InterpolationString) Constant {
	return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().StringType().(InterfaceTypeImpl), NewStringState(rtPtr(node.Value())), nil)
}

func (this *constantVisitorObj) VisitIsExpression(node IsExpression) Constant {
	var expression Constant = this.self.EvaluateConstant(node.Expression())
	if !(rtIs[CDartObjectImpl](expression)) {
		return expression
	}
	var type_ Constant = this.self.EvaluateConstant(node.Type())
	if !(rtIs[CDartObjectImpl](type_)) {
		return type_
	}
	return this.f__dartObjectComputer.TypeTest(node, expression.(CDartObjectImpl), type_.(CDartObjectImpl))
}

func (this *constantVisitorObj) VisitListLiteral(node ListLiteral) Constant {
	if !isConstNode(node) {
		return NewInvalidConstant_forEntity(false, node, false, false, MissingConstInListLiteral)
	}
	var nodeType DartType = node.StaticType()
	var elementType TypeImpl = func() TypeImpl {
		if rtIs[InterfaceTypeImpl](nodeType) && (len(rtConvSlice[TypeImpl, DartType](nodeType.(InterfaceTypeImpl).TypeArguments())) > 0) {
			return rtConvSlice[TypeImpl, DartType](nodeType.(InterfaceTypeImpl).TypeArguments())[0]
		}
		return this.self._typeProvider().DynamicType().(TypeImpl)
	}()
	var listType InterfaceTypeImpl = this.self._typeProvider().ListType(elementType).(InterfaceTypeImpl)
	var list []CDartObjectImpl = []CDartObjectImpl{}
	return this.self._buildListConstant(&list, node.Elements().Slice(), this.self.TypeSystem(), listType)
}

func (this *constantVisitorObj) VisitMethodInvocation(node MethodInvocation) Constant {
	var element Element = node.MethodName().Element()
	if rtIs[TopLevelFunctionElementImpl](element) {
		if element.(TopLevelFunctionElementImpl).IsDartCoreIdentical() {
			var arguments NodeList[Argument] = node.ArgumentList().Arguments()
			var leftArgument Constant = this.self.EvaluateConstant(arguments.OpIndex(0))
			if !(rtIs[CDartObjectImpl](leftArgument)) {
				return leftArgument
			}
			var rightArgument Constant = this.self.EvaluateConstant(arguments.OpIndex(1))
			if !(rtIs[CDartObjectImpl](rightArgument)) {
				return rightArgument
			}
			return this.f__dartObjectComputer.IsIdentical(node, leftArgument.(CDartObjectImpl), rightArgument.(CDartObjectImpl))
		}
	}
	return this.self._invalidConstantForMethodInvocation(node)
}

func (this *constantVisitorObj) VisitNamedArgument(node NamedArgument) Constant {
	return this.self.EvaluateConstant(node.ArgumentExpression())
}

func (this *constantVisitorObj) VisitNamedType(node ASTNamedType) Constant {
	var type_ TypeImpl = TypeAnnotationExtension_typeOrThrow(node)
	if ext0_isTypeLiteralInConstantPattern(node) && HasTypeParameterReference(type_) {
		return NewInvalidConstant_forEntity(false, node, false, false, ConstTypeParameter)
	} else if namedTypeIsDeferred(node) {
		return this.self._getDeferredLibraryError(node, node.Name())
	}
	if this.f__substitution != nil {
		type_ = this.f__substitution.SubstituteType(type_, false)
	}
	return this.self._getConstantValue(node.Element(), node, nil, type_, nil)
}

func (this *constantVisitorObj) VisitNode(node ASTAstNode) Constant {
	return NewInvalidConstant_genericError(false, node)
}

func (this *constantVisitorObj) VisitNullLiteral(node NullLiteral) Constant {
	return ConstantEvaluationEngine__nullObject(this.f__library)
}

func (this *constantVisitorObj) VisitParenthesizedExpression(node ParenthesizedExpression) Constant {
	return this.self.EvaluateConstant(node.Expression())
}

func (this *constantVisitorObj) VisitPrefixedIdentifier(node PrefixedIdentifierImpl) Constant {
	var prefixNode ASTSimpleIdentifierImpl = node.Prefix()
	var prefixElement Element = prefixNode.Element()
	if rtIs[PrefixElement](prefixElement) {
		if prefixedIsDeferred(node) {
			return this.self._getDeferredLibraryError(node, node.Identifier())
		}
	} else if !(rtIs[ExtensionElement](prefixElement)) {
		var prefixResult Constant = this.self.EvaluateConstant(prefixNode)
		if !(rtIs[CDartObjectImpl](prefixResult)) {
			return prefixResult
		}
		if !(rtIs[InterfaceElement](prefixElement)) {
			var propertyAccessResult Constant = this.self._evaluatePropertyAccess(prefixResult.(CDartObjectImpl), node.Identifier(), node, false)
			if propertyAccessResult != nil {
				return propertyAccessResult
			}
		}
	}
	return this.self._getConstantValue(node.Identifier().Element(), node, node, nil, node.Identifier())
}

func (this *constantVisitorObj) VisitPrefixExpression(node PrefixExpression) Constant {
	if node.Operator().Lexeme() == "++" || node.Operator().Lexeme() == "--" {
		return NewInvalidConstant_genericError(false, node)
	}
	var operatorElement MethodElement = node.Element()
	var operatorContainer Element = func() Element {
		if _t18 := operatorElement; _t18 != nil {
			return _t18.EnclosingElement()
		}
		return nil
	}()
	switch tsv := any(operatorContainer).(type) {
	case ExtensionElement:
		_ = tsv
		return NewInvalidConstant_forEntity(false, node, false, false, ConstEvalExtensionMethod)
	case ExtensionTypeElement:
		_ = tsv
		return NewInvalidConstant_forEntity(false, node, false, false, ConstEvalExtensionTypeMethod)
	}
	if node.Operator().Type == TokenType_MINUS {
		if literal, ok := node.Operand().(IntegerLiteral); ok {
			return this.evaluateIntegerLiteral(literal, true)
		}
	}
	var operand Constant = this.self.EvaluateConstant(node.Operand())
	if !(rtIs[CDartObjectImpl](operand)) {
		return operand
	}
	if node.Operator().Type == TokenType_BANG {
		return this.f__dartObjectComputer.LogicalNot(node, operand.(CDartObjectImpl))
	} else if node.Operator().Type == TokenType_TILDE {
		return this.f__dartObjectComputer.BitNot(node, operand.(CDartObjectImpl))
	} else if node.Operator().Type == TokenType_MINUS {
		return this.f__dartObjectComputer.Negated(node, operand.(CDartObjectImpl))
	} else {
		return NewInvalidConstant_genericError(false, node)
	}
}

func (this *constantVisitorObj) VisitPropertyAccess(node PropertyAccessImpl) Constant {
	var target ASTExpressionImpl = rtAsNil[ASTExpressionImpl](node.Target())
	if target != nil {
		if rtIs[PrefixedIdentifierImpl](target) && (rtIs[ExtensionElement](target.(PrefixedIdentifierImpl).Element()) || rtIs[ExtensionTypeElement](target.(PrefixedIdentifierImpl).Element())) {
			var prefix ASTSimpleIdentifierImpl = target.(PrefixedIdentifierImpl).Prefix()
			if rtIs[PrefixElement](prefix.Element()) && prefixedIsDeferred(target.(PrefixedIdentifierImpl)) {
				return this.self._getDeferredLibraryError(node, target.(PrefixedIdentifierImpl).Identifier())
			}
			return this.self._getConstantValue(node.PropertyName().Element(), node, node, nil, node.PropertyName())
		}
		var prefixResult Constant = this.self.EvaluateConstant(target)
		if !(rtIs[CDartObjectImpl](prefixResult)) {
			return prefixResult
		}
		var propertyAccessResult Constant = this.self._evaluatePropertyAccess(prefixResult.(CDartObjectImpl), node.PropertyName(), node, node.IsNullAware())
		if propertyAccessResult != nil {
			return propertyAccessResult
		}
	}
	return this.self._getConstantValue(node.PropertyName().Element(), node, node, nil, node.PropertyName())
}

func (this *constantVisitorObj) VisitRecordLiteral(node RecordLiteral) Constant {
	var positionalFields []CDartObjectImpl = []CDartObjectImpl{}
	var namedFields *rtOrderedMap[string, CDartObjectImpl] = rtNewOrderedMap[string, CDartObjectImpl]()
	for _, field := range node.Fields().Slice() {
		if rtIs[RecordLiteralNamedField](field) {
			var name string = field.(RecordLiteralNamedField).Name().Lexeme()
			var value Constant = this.self.EvaluateConstant(field.(RecordLiteralNamedField).FieldExpression())
			if !(rtIs[CDartObjectImpl](value)) {
				return value
			}
			namedFields.Put(name, value.(CDartObjectImpl))
		} else {
			var value Constant = this.self.EvaluateConstant(field)
			if !(rtIs[CDartObjectImpl](value)) {
				return value
			}
			positionalFields = append(positionalFields, value.(CDartObjectImpl))
		}
	}
	var nodeType RecordTypeImpl = recordTypeOf(namedFields, positionalFields)
	return NewDartObjectImpl(this.self.TypeSystem(), nodeType, NewRecordState(positionalFields, namedFields), nil)
}

func (this *constantVisitorObj) VisitRecordTypeAnnotation(node RecordTypeAnnotationImpl) Constant {
	return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().TypeType().(InterfaceTypeImpl), NewTypeState(rtAsNil[TypeImpl](node.Type())), nil)
}

func (this *constantVisitorObj) VisitSetOrMapLiteral(node SetOrMapLiteral) Constant {
	var isMap bool = !node.IsSet()
	if isMap {
		if !isConstNode(node) {
			return NewInvalidConstant_forEntity(false, node, false, false, MissingConstInMapLiteral)
		}
		var keyType TypeImpl = this.self._typeProvider().DynamicType().(TypeImpl)
		var valueType TypeImpl = this.self._typeProvider().DynamicType().(TypeImpl)
		var nodeType DartType = node.StaticType()
		if rtIs[InterfaceTypeImpl](nodeType) {
			var typeArguments []TypeImpl = rtConvSlice[TypeImpl, DartType](nodeType.(InterfaceTypeImpl).TypeArguments())
			if len(typeArguments) >= 2 {
				keyType = typeArguments[0]
				valueType = typeArguments[1]
			}
		}
		var mapType InterfaceTypeImpl = this.self._typeProvider().MapType(keyType, valueType).(InterfaceTypeImpl)
		var map_ *rtHashMap[CDartObjectImpl, CDartObjectImpl] = rtNewHashMap[CDartObjectImpl, CDartObjectImpl]()
		var result Constant = this.self._buildMapConstant(map_, node.Elements().Slice(), this.self.TypeSystem(), mapType)
		if rtIs[CInvalidConstant](result) && !node.IsMap() {
			result.(CInvalidConstant).SetAvoidReporting(true)
		}
		return result
	} else {
		if !isConstNode(node) {
			return NewInvalidConstant_forEntity(false, node, false, false, MissingConstInSetLiteral)
		}
		var nodeType DartType = node.StaticType()
		var elementType TypeImpl = func() TypeImpl {
			if rtIs[InterfaceTypeImpl](nodeType) && (len(rtConvSlice[TypeImpl, DartType](nodeType.(InterfaceTypeImpl).TypeArguments())) > 0) {
				return rtConvSlice[TypeImpl, DartType](nodeType.(InterfaceTypeImpl).TypeArguments())[0]
			}
			return this.self._typeProvider().DynamicType().(TypeImpl)
		}()
		var setType InterfaceTypeImpl = this.self._typeProvider().SetType(elementType).(InterfaceTypeImpl)
		var set *rtHashSet[CDartObjectImpl] = rtNewHashSet[CDartObjectImpl]()
		return this.self._buildSetConstant(set, node.Elements().Slice(), this.self.TypeSystem(), setType)
	}
}

func (this *constantVisitorObj) VisitSimpleIdentifier(node ASTSimpleIdentifierImpl) Constant {
	{
		_s20 := node.Element()
		_ = _s20
		if rtIs[FormalParameterElement](_s20) {
			var element FormalParameterElement = _s20.(FormalParameterElement)
			var value CDartObjectImpl = func() CDartObjectImpl {
				if _t21 := this.f__lexicalEnvironment; _t21 != nil {
					return _t21.Get(element.BaseElement().(FormalParameterElement))
				}
				return nil
			}()
			if value != nil {
				return this.self._instantiateFunctionTypeForSimpleIdentifier(node, value)
			}
		}
	}
	return this.self._getConstantValue(node.Element(), node, node, nil, node)
}

func (this *constantVisitorObj) VisitSimpleStringLiteral(node SimpleStringLiteral) Constant {
	return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().StringType().(InterfaceTypeImpl), NewStringState(rtPtr(node.Value())), nil)
}

func (this *constantVisitorObj) VisitStringInterpolation(node StringInterpolation) Constant {
	return this.self._concatenateNodes(node, rtConvSlice[ASTAstNode](node.Elements().Slice()))
}

func (this *constantVisitorObj) VisitSymbolLiteral(node SymbolLiteral) Constant {
	var buffer *strings.Builder = &strings.Builder{}
	var components []ASTToken = node.Components()
	for i := 0; i < len(components); i++ {
		if i > 0 {
			buffer.WriteRune(rune(46))
		}
		buffer.WriteString(components[i].Lexeme())
	}
	return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().SymbolType().(InterfaceTypeImpl), NewSymbolState(rtPtr(rtStr(buffer))), nil)
}

func (this *constantVisitorObj) VisitTypeLiteral(node TypeLiteral) Constant {
	return this.self.EvaluateConstant(node.Type())
}

func (this *constantVisitorObj) _buildListConstant(list_p *[]CDartObjectImpl, elements []CollectionElement, typeSystem TypeSystemImpl, listType InterfaceTypeImpl) Constant {
	var list []CDartObjectImpl
	if list_p != nil {
		list = *list_p
	}
	defer func() {
		if list_p != nil {
			*list_p = list
		}
	}()
	for _, element := range elements {
		switch tsv := any(element).(type) {
		case ASTExpression:
			_ = tsv
			var expression Constant = this.self.EvaluateConstant(element.(ASTExpression))
			switch tsv := any(expression).(type) {
			case CInvalidConstant:
				_ = tsv
				return expression.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				list = append(list, expression.(CDartObjectImpl))
			}
		case ForElement:
			_ = tsv
			return NewInvalidConstant_forEntity(false, element.(ForElement), false, false, ConstEvalForElement)
		case IfElement:
			_ = tsv
			var condition Constant = this.self.EvaluateConstant(element.(IfElement).Expression())
			switch tsv := any(condition).(type) {
			case CInvalidConstant:
				_ = tsv
				return condition.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				if condition.(CDartObjectImpl).IsUnknown() {
					var elementType TypeImpl = rtFirst(rtConvSlice[TypeImpl, DartType](listType.TypeArguments()))
					return NewDartObjectImpl(typeSystem, listType, NewListState_unknown(elementType), nil)
				}
				var conditionValue *bool = condition.(CDartObjectImpl).ToBoolValue()
				var branchResult Constant
				if conditionValue == nil {
					return NewInvalidConstant_forEntity(false, element.(IfElement).Expression(), false, false, NonBoolCondition)
				} else if *conditionValue {
					branchResult = this.self._buildListConstant(&list, []CollectionElement{element.(IfElement).ThenElement()}, typeSystem, listType)
				} else if element.(IfElement).ElseElement() != nil {
					branchResult = this.self._buildListConstant(&list, []CollectionElement{element.(IfElement).ElseElement()}, typeSystem, listType)
				}
				if rtIs[CInvalidConstant](branchResult) {
					return branchResult.(CInvalidConstant)
				}
			}
		case MapLiteralEntry:
			_ = tsv
			return NewInvalidConstant_forEntity(false, element.(MapLiteralEntry), false, false, MapEntryNotInMap)
		case SpreadElement:
			_ = tsv
			var spread Constant = this.self.EvaluateConstant(element.(SpreadElement).Expression())
			switch tsv := any(spread).(type) {
			case CInvalidConstant:
				_ = tsv
				return spread.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				if spread.(CDartObjectImpl).IsNull() && element.(SpreadElement).IsNullAware() {
					continue
				}
				var listValue []CDartObjectImpl = func() []CDartObjectImpl {
					if _v26 := spread.(CDartObjectImpl).ToListValue(); _v26 != nil {
						return _v26
					}
					return spread.(CDartObjectImpl).ToSetValueRt().Items()
				}()
				if listValue == nil {
					return NewInvalidConstant_forEntity(false, element.(SpreadElement).Expression(), false, false, ConstSpreadExpectedListOrSet)
				}
				list = append(list, listValue...)
			}
		case NullAwareElement:
			_ = tsv
			var value Constant = this.self.EvaluateConstant(element.(NullAwareElement).Value())
			switch tsv := any(value).(type) {
			case CInvalidConstant:
				_ = tsv
				return value.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				if value.(CDartObjectImpl).IsNull() {
					continue
				}
				var result Constant = this.self._buildListConstant(&list, []CollectionElement{element.(NullAwareElement).Value()}, typeSystem, listType)
				return result
			}
		case CollectionElementImpl:
			_ = tsv
			panic("Impossible CollectionElementImpl instance")
		}
	}
	var elementType TypeImpl = rtFirst(rtConvSlice[TypeImpl, DartType](listType.TypeArguments()))
	return NewDartObjectImpl(typeSystem, listType, NewListState(elementType, list, false), nil)
}

func (this *constantVisitorObj) _buildMapConstant(map_ *rtHashMap[CDartObjectImpl, CDartObjectImpl], elements []CollectionElement, typeSystem TypeSystemImpl, mapType InterfaceTypeImpl) Constant {
	for _, element := range elements {
		switch tsv := any(element).(type) {
		case ASTExpression:
			_ = tsv
			return NewInvalidConstant_forEntity(false, element.(ASTExpression), false, false, ExpressionInMap)
		case ForElement:
			_ = tsv
			return NewInvalidConstant_forEntity(false, element.(ForElement), false, false, ConstEvalForElement)
		case IfElement:
			_ = tsv
			var condition Constant = this.self.EvaluateConstant(element.(IfElement).Expression())
			switch tsv := any(condition).(type) {
			case CInvalidConstant:
				_ = tsv
				return condition.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				if condition.(CDartObjectImpl).IsUnknown() {
					var keyType TypeImpl = rtConvSlice[TypeImpl, DartType](mapType.TypeArguments())[0]
					var valueType TypeImpl = rtConvSlice[TypeImpl, DartType](mapType.TypeArguments())[1]
					return NewDartObjectImpl(typeSystem, mapType, NewMapState_unknown(keyType, valueType), nil)
				}
				var branchResult Constant
				var conditionValue *bool = condition.(CDartObjectImpl).ToBoolValue()
				if conditionValue == nil {
					return NewInvalidConstant_forEntity(false, element.(IfElement).Expression(), false, false, NonBoolCondition)
				} else if *conditionValue {
					branchResult = this.self._buildMapConstant(map_, []CollectionElement{element.(IfElement).ThenElement()}, typeSystem, mapType)
				} else if element.(IfElement).ElseElement() != nil {
					branchResult = this.self._buildMapConstant(map_, []CollectionElement{element.(IfElement).ElseElement()}, typeSystem, mapType)
				}
				if rtIs[CInvalidConstant](branchResult) {
					return branchResult.(CInvalidConstant)
				}
			}
		case MapLiteralEntry:
			_ = tsv
			var keyResult Constant = this.self.EvaluateConstant(element.(MapLiteralEntry).Key())
			var valueResult Constant = this.self.EvaluateConstant(element.(MapLiteralEntry).Value())
			switch tsv := any(keyResult).(type) {
			case CInvalidConstant:
				_ = tsv
				return keyResult.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				switch tsv := any(valueResult).(type) {
				case CInvalidConstant:
					_ = tsv
					return valueResult.(CInvalidConstant)
				case CDartObjectImpl:
					_ = tsv
					map_.Put(keyResult.(CDartObjectImpl), valueResult.(CDartObjectImpl))
				}
			}
		case SpreadElement:
			_ = tsv
			var spread Constant = this.self.EvaluateConstant(element.(SpreadElement).Expression())
			switch tsv := any(spread).(type) {
			case CInvalidConstant:
				_ = tsv
				return spread.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				if spread.(CDartObjectImpl).IsNull() && element.(SpreadElement).IsNullAware() {
					continue
				}
				var mapValue *rtHashMap[CDartObjectImpl, CDartObjectImpl] = spread.(CDartObjectImpl).ToMapValue()
				if mapValue == nil {
					return NewInvalidConstant_forEntity(false, element.(SpreadElement).Expression(), false, false, ConstSpreadExpectedMap)
				}
				map_.AddAll(mapValue)
			}
		case NullAwareElement:
			_ = tsv
			return NewInvalidConstant_forEntity(false, element.(NullAwareElement), false, false, ExpressionInMap)
		case CollectionElementImpl:
			_ = tsv
			panic("Impossible CollectionElementImpl instance")
		}
	}
	var keyType TypeImpl = rtConvSlice[TypeImpl, DartType](mapType.TypeArguments())[0]
	var valueType TypeImpl = rtConvSlice[TypeImpl, DartType](mapType.TypeArguments())[1]
	return NewDartObjectImpl(typeSystem, mapType, NewMapState(map_, false, keyType, valueType), nil)
}

func (this *constantVisitorObj) _buildSetConstant(set *rtHashSet[CDartObjectImpl], elements []CollectionElement, typeSystem TypeSystemImpl, setType InterfaceTypeImpl) Constant {
	for _, element := range elements {
		switch tsv := any(element).(type) {
		case ASTExpression:
			_ = tsv
			var expression Constant = this.self.EvaluateConstant(element.(ASTExpression))
			switch tsv := any(expression).(type) {
			case CInvalidConstant:
				_ = tsv
				return expression.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				set.Add(expression.(CDartObjectImpl))
			}
		case ForElement:
			_ = tsv
			return NewInvalidConstant_forEntity(false, element.(ForElement), false, false, ConstEvalForElement)
		case IfElement:
			_ = tsv
			var condition Constant = this.self.EvaluateConstant(element.(IfElement).Expression())
			switch tsv := any(condition).(type) {
			case CInvalidConstant:
				_ = tsv
				return condition.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				if condition.(CDartObjectImpl).IsUnknown() {
					var elementType TypeImpl = rtFirst(rtConvSlice[TypeImpl, DartType](setType.TypeArguments()))
					return NewDartObjectImpl(typeSystem, setType, NewSetState_unknown(elementType), nil)
				}
				var branchResult Constant
				var conditionValue *bool = condition.(CDartObjectImpl).ToBoolValue()
				if conditionValue == nil {
					return NewInvalidConstant_forEntity(false, element.(IfElement).Expression(), false, false, NonBoolCondition)
				} else if *conditionValue {
					branchResult = this.self._buildSetConstant(set, []CollectionElement{element.(IfElement).ThenElement()}, typeSystem, setType)
				} else if element.(IfElement).ElseElement() != nil {
					branchResult = this.self._buildSetConstant(set, []CollectionElement{element.(IfElement).ElseElement()}, typeSystem, setType)
				}
				if rtIs[CInvalidConstant](branchResult) {
					return branchResult.(CInvalidConstant)
				}
			}
		case MapLiteralEntry:
			_ = tsv
			return NewInvalidConstant_forEntity(false, element.(MapLiteralEntry), false, false, MapEntryNotInMap)
		case SpreadElement:
			_ = tsv
			var spread Constant = this.self.EvaluateConstant(element.(SpreadElement).Expression())
			switch tsv := any(spread).(type) {
			case CInvalidConstant:
				_ = tsv
				return spread.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				if spread.(CDartObjectImpl).IsNull() && element.(SpreadElement).IsNullAware() {
					continue
				}
				var setValue []CDartObjectImpl = func() []CDartObjectImpl {
					if _v37 := spread.(CDartObjectImpl).ToSetValueRt(); _v37 != nil {
						return _v37.Items()
					}
					return spread.(CDartObjectImpl).ToListValue()
				}()
				if setValue == nil {
					return NewInvalidConstant_forEntity(false, element.(SpreadElement).Expression(), false, false, ConstSpreadExpectedListOrSet)
				}
				set.AddAll(setValue)
			}
		case NullAwareElement:
			_ = tsv
			var value Constant = this.self.EvaluateConstant(element.(NullAwareElement).Value())
			switch tsv := any(value).(type) {
			case CInvalidConstant:
				_ = tsv
				return value.(CInvalidConstant)
			case CDartObjectImpl:
				_ = tsv
				if value.(CDartObjectImpl).IsNull() {
					continue
				}
				var result Constant = this.self._buildSetConstant(set, []CollectionElement{element.(NullAwareElement).Value()}, typeSystem, setType)
				return result
			}
		case CollectionElementImpl:
			_ = tsv
			panic("Impossible CollectionElementImpl instance")
		}
	}
	var elementType TypeImpl = rtFirst(rtConvSlice[TypeImpl, DartType](setType.TypeArguments()))
	return NewDartObjectImpl(typeSystem, setType, NewSetState(elementType, set, false), nil)
}

func (this *constantVisitorObj) _concatenateNodes(node ASTExpression, astNodes []ASTAstNode) Constant {
	var result Constant
	for _, astNode := range astNodes {
		var constant Constant = this.self.EvaluateConstant(astNode)
		if !(rtIs[CDartObjectImpl](constant)) {
			return constant
		}
		if result == nil {
			result = constant.(CDartObjectImpl)
		} else if rtIs[CDartObjectImpl](result) {
			result = this.f__dartObjectComputer.Concatenate(node, result.(CDartObjectImpl), constant.(CDartObjectImpl))
			if rtIs[CInvalidConstant](result) {
				return result.(CInvalidConstant)
			}
		}
	}
	if result == nil {
		return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().StringType().(InterfaceTypeImpl), StringState_UNKNOWN_VALUE, nil)
	}
	return result
}

func (this *constantVisitorObj) _evaluatePropertyAccess(targetResult CDartObjectImpl, identifier ASTSimpleIdentifier, errorNode ASTAstNode, isNullAware bool) Constant {
	var propertyElement Element = identifier.Element()
	if rtIs[GetterElement](propertyElement) && propertyElement.(GetterElement).IsStatic() {
		return nil
	}
	var propertyContainer Element = func() Element {
		if _t39 := propertyElement; _t39 != nil {
			return _t39.EnclosingElement()
		}
		return nil
	}()
	switch tsv := any(propertyContainer).(type) {
	case ExtensionElement:
		_ = tsv
		return NewInvalidConstant_forEntity(false, errorNode, false, false, ConstEvalExtensionMethod)
	case ExtensionTypeElement:
		_ = tsv
		return NewInvalidConstant_forEntity(false, errorNode, false, false, ConstEvalExtensionTypeMethod)
	}
	var targetType TypeImpl = targetResult.Type()
	if identifier.Name() == "length" {
		if rtIs[InterfaceType](targetType) && targetType.IsDartCoreString() {
			return this.f__dartObjectComputer.StringLength(errorNode, targetResult)
		} else if targetType.IsDartCoreNull() && isNullAware {
			return ConstantEvaluationEngine__nullObject(this.f__library)
		}
	}
	var element Element = identifier.Element()
	if element != nil && rtIs[ExecutableElement](element) && element.(ExecutableElement).IsStatic() {
		return nil
	}
	return NewInvalidConstant_forEntity(false, errorNode, false, false, ConstEvalPropertyAccess.WithArguments()(identifier.Name(), targetType.GetDisplayString(false, false, true)))
}

func (this *constantVisitorObj) _getConstantValue(element Element, errorNode ASTAstNode, expression ASTExpression, givenType TypeImpl, identifier ASTSimpleIdentifierImpl) Constant {
	var errorNode2 ASTAstNode = this.f__evaluationEngine.Configuration().ErrorNode(errorNode)
	element = func() Element {
		if _t41 := element; _t41 != nil {
			return _t41.BaseElement()
		}
		return nil
	}()
	if identifier != nil && identifier.InvalidRead() && !rtIs[VariableElement](element) && !rtIs[ExecutableElement](element) {
		element = nil
	}
	var variableElement Element = func() Element {
		if rtIs[PropertyAccessorElement](element) {
			return element.(PropertyAccessorElement).Variable()
		}
		return element
	}()
	if rtIs[ASTSimpleIdentifier](expression) && (func() bool {
		if _v42 := func() *bool {
			if _t43 := expression.(ASTSimpleIdentifier).TearOffTypeArgumentTypes(); _t43 != nil {
				return rtPtr(rtAny(_t43, func(t TypeImpl) bool { return HasTypeParameterReference(t) }))
			}
			return nil
		}(); _v42 != nil {
			return *_v42
		}
		return false
	}()) {
		return NewInvalidConstant_forEntity(false, expression.(ASTSimpleIdentifier), false, false, ConstTypeParameter)
	}
	if rtIs[VariableElementImpl](variableElement) {
		var evaluationResult Constant = variableElement.(VariableElementImpl).EvaluationResult()
		if variableElement.(VariableElementImpl).IsConst() {
			{
				_s44 := evaluationResult
				_ = _s44
				switch {
				case _s44 == nil:
					return NewInvalidConstant_genericError(true, errorNode)
				case rtIs[CDartObjectImpl](_s44):
					if identifier == nil {
						return NewInvalidConstant_forEntity(false, errorNode, false, false, DiagInvalidConstant)
					}
					return this.self._instantiateFunctionTypeForSimpleIdentifier(identifier, evaluationResult.(CDartObjectImpl))
				case rtIs[CInvalidConstant](_s44):
					return NewInvalidConstant_forEntity(true, errorNode, false, true, DiagInvalidConstant)
				}
			}
		}
	} else if rtIs[ConstructorElementImpl](variableElement) && expression != nil {
		return NewDartObjectImpl(this.self.TypeSystem(), ExpressionExtension_typeOrThrow(expression), NewFunctionState(variableElement.(ConstructorElementImpl), nil, nil), nil)
	} else if rtIs[ExecutableElementImpl](variableElement) {
		if variableElement.(ExecutableElementImpl).IsStatic() {
			var rawType CDartObjectImpl = NewDartObjectImpl(this.self.TypeSystem(), variableElement.(ExecutableElementImpl).Type().(TypeImpl), NewFunctionState(variableElement.(ExecutableElementImpl), nil, nil), nil)
			if identifier == nil {
				return NewInvalidConstant_forEntity(false, errorNode, false, false, DiagInvalidConstant)
			}
			return this.self._instantiateFunctionTypeForSimpleIdentifier(identifier, rawType)
		}
	} else if rtIs[InterfaceElementImpl](variableElement) {
		var type_ TypeImpl = func() TypeImpl {
			if _v45 := givenType; _v45 != nil {
				return _v45
			}
			return variableElement.(InterfaceElementImpl).InstantiateImpl(NullabilitySuffix_none, rtCopy(rtMapSeq(rtConvSlice[TypeParameterElementImpl, TypeParameterElement](variableElement.(InterfaceElementImpl).TypeParameters()), func(t TypeParameterElementImpl) TypeImpl {
				return this.self._typeProvider().DynamicType().(TypeImpl)
			})))
		}()
		return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().TypeType().(InterfaceTypeImpl), NewTypeState(type_), nil)
	} else if rtIs[DynamicElementImpl](variableElement) {
		return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().TypeType().(InterfaceTypeImpl), NewTypeState(func() TypeImpl {
			if _v46 := givenType; _v46 != nil {
				return _v46
			}
			return this.self._typeProvider().DynamicType().(TypeImpl)
		}()), nil)
	} else if rtIs[TypeAliasElementImpl](variableElement) {
		var type_ TypeImpl = func() TypeImpl {
			if _v47 := givenType; _v47 != nil {
				return _v47
			}
			return variableElement.(TypeAliasElementImpl).Instantiate(NullabilitySuffix_none, rtConvSlice[DartType, TypeImpl](rtCopy(rtMapSeq(rtConvSlice[TypeParameterElementImpl, TypeParameterElement](variableElement.(TypeAliasElementImpl).TypeParameters()), func(t TypeParameterElementImpl) TypeImpl {
				return func() TypeImpl {
					if _v48 := rtAsNil[TypeImpl](t.Bound()); _v48 != nil {
						return _v48
					}
					return this.self._typeProvider().DynamicType().(TypeImpl)
				}()
			})))).(TypeImpl)
		}()
		return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().TypeType().(InterfaceTypeImpl), NewTypeState(type_), nil)
	} else if rtIs[NeverElementImpl](variableElement) {
		return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().TypeType().(InterfaceTypeImpl), NewTypeState(func() TypeImpl {
			if _v49 := givenType; _v49 != nil {
				return _v49
			}
			return this.self._typeProvider().NeverType().(NeverTypeImpl)
		}()), nil)
	} else if rtIs[TypeParameterElement](variableElement) {
		if this.f__library.FeatureSet().IsEnabled(Feature_constructor_tearoffs) {
			var typeArgument TypeImpl = func() TypeImpl {
				if _t50 := this.f__lexicalTypeEnvironment; _t50 != nil {
					return _t50.Get(variableElement.(TypeParameterElement))
				}
				return nil
			}()
			if typeArgument != nil {
				return NewDartObjectImpl(this.self.TypeSystem(), this.self._typeProvider().TypeType().(InterfaceTypeImpl), NewTypeState(typeArgument), nil)
			}
			return NewInvalidConstant_forEntity(false, errorNode2, false, false, ConstTypeParameter)
		} else {
			return NewInvalidConstant_forEntity(false, errorNode2, false, false, ConstTypeParameter)
		}
	}
	if expression != nil && rtIs[InvalidType](expression.StaticType()) {
		return NewInvalidConstant_genericError(true, errorNode)
	}
	return NewInvalidConstant_genericError(false, errorNode2)
}

func (this *constantVisitorObj) _getDeferredLibraryError(node ASTAstNode, errorTarget SyntacticEntity) CInvalidConstant {
	var errorCode DiagnosticWithoutArguments = (func() DiagnosticWithoutArguments {
		var previous ASTAstNode
		for current := node; current != nil; {
			if rtIs[ASTAnnotation](current) {
				return InvalidAnnotationConstantValueFromDeferredLibrary
			} else if rtIs[ConstantContextForExpressionImpl](current) {
				return ConstInitializedWithNonConstantValueFromDeferredLibrary
			} else if rtIs[FormalParameterDefaultClause](current) {
				return NonConstantDefaultValueFromDeferredLibrary
			} else if rtIs[IfElement](current) && current.(IfElement).Expression() == node {
				return IfElementConditionFromDeferredLibrary
			} else if rtIs[InstanceCreationExpression](current) {
				return ConstConstructorConstantFromDeferredLibrary
			} else if rtIs[ListLiteral](current) {
				return NonConstantListElementFromDeferredLibrary
			} else if rtIs[MapLiteralEntry](current) {
				if previous == current.(MapLiteralEntry).Key() {
					return NonConstantMapKeyFromDeferredLibrary
				} else {
					return NonConstantMapValueFromDeferredLibrary
				}
			} else if rtIs[RecordLiteral](current) {
				return NonConstantRecordFieldFromDeferredLibrary
			} else if rtIs[SetOrMapLiteral](current) {
				return SetElementFromDeferredLibrary
			} else if rtIs[SpreadElement](current) {
				return SpreadExpressionFromDeferredLibrary
			} else if rtIs[SwitchCase](current) {
				return NonConstantCaseExpressionFromDeferredLibrary
			} else if rtIs[SwitchPatternCase](current) {
				return PatternConstantFromDeferredLibrary
			} else if rtIs[VariableDeclaration](current) {
				return ConstInitializedWithNonConstantValueFromDeferredLibrary
			}
			previous = current
			current = current.Parent()
		}
		// A detached linked initializer: the analyzer's ConstantContextForExpressionImpl.
		return ConstInitializedWithNonConstantValueFromDeferredLibrary
	})()
	if errorCode != nil {
		return NewInvalidConstant_forEntity(false, errorTarget, false, false, errorCode)
	}
	return NewInvalidConstant_forEntity(false, node, false, false, DiagInvalidConstant)
}

func (this *constantVisitorObj) _instantiateFunctionType(node FunctionReferenceImpl, value CDartObjectImpl) CDartObjectImpl {
	var functionElement InternalExecutableElement = value.ToFunctionValue()
	if !(rtIs[InternalExecutableElement](functionElement)) {
		return value
	}
	var valueType FunctionTypeImpl = functionElement.Type().(FunctionTypeImpl)
	if len(rtConvSlice[TypeParameterElementImpl, TypeParameterElement](valueType.TypeParameters())) > 0 {
		var typeArgumentTypes []TypeImpl = node.TypeArgumentTypes()
		if typeArgumentTypes != nil && (len(typeArgumentTypes) > 0) {
			var instantiatedType FunctionTypeImpl = functionElement.Type().(FunctionTypeImpl).Instantiate(rtConvSlice[DartType, TypeImpl](typeArgumentTypes)).(FunctionTypeImpl)
			var substitution Substitution = this.f__substitution
			if substitution != nil {
				instantiatedType = substitution.MapFunctionType(instantiatedType)
			}
			return value.TypeInstantiate(this.self.TypeSystem(), instantiatedType, typeArgumentTypes)
		}
	}
	return value
}

func (this *constantVisitorObj) _instantiateFunctionTypeForSimpleIdentifier(node ASTSimpleIdentifierImpl, value CDartObjectImpl) Constant {
	var functionElement InternalExecutableElement = value.ToFunctionValue()
	if !(rtIs[InternalExecutableElement](functionElement)) {
		return value
	}
	var valueType FunctionTypeImpl = functionElement.Type().(FunctionTypeImpl)
	if len(rtConvSlice[TypeParameterElementImpl, TypeParameterElement](valueType.TypeParameters())) > 0 {
		var tearOffTypeArgumentTypes []TypeImpl = node.TearOffTypeArgumentTypes()
		if tearOffTypeArgumentTypes != nil && (len(tearOffTypeArgumentTypes) > 0) {
			var instantiatedType FunctionTypeImpl = functionElement.Type().(FunctionTypeImpl).Instantiate(rtConvSlice[DartType, TypeImpl](tearOffTypeArgumentTypes)).(FunctionTypeImpl)
			return value.TypeInstantiate(this.self.TypeSystem(), instantiatedType, tearOffTypeArgumentTypes)
		}
	}
	return value
}

func (this *constantVisitorObj) _invalidConstantForMethodInvocation(node ASTExpression) Constant {
	if rtIs[InvalidType](node.StaticType()) {
		return NewInvalidConstant_forEntity(false, node, false, true, DiagInvalidConstant)
	}
	return NewInvalidConstant_forEntity(false, node, false, false, ConstEvalMethodInvocation)
}

func (this *constantVisitorObj) _reportNotPotentialConstants(node ASTAstNode) CInvalidConstant {
	var notPotentiallyConstants []ASTAstNode = GetNotPotentiallyConstants(node, this.f__library.FeatureSet())
	if len(notPotentiallyConstants) == 0 {
		return nil
	}
	return NewInvalidConstant_forEntity(false, rtFirst(notPotentiallyConstants), false, false, DiagInvalidConstant)
}

func (this *constantVisitorObj) _valueOf(expression ASTExpression, defaultType TypeImpl) Constant {
	var expressionValue Constant = this.self.EvaluateConstant(expression)
	{
		_s51 := expressionValue
		_ = _s51
		switch {
		case rtIs[CInvalidConstant](_s51) && _s51.(CInvalidConstant).IsUnresolved() == true:
			if !expressionValue.(CInvalidConstant).AvoidReporting() {
				LiterateDiagnosticReporter_report(this.f__diagnosticReporter, expressionValue.(CInvalidConstant).LocatableDiagnostic().AtOffset(expressionValue.(CInvalidConstant).Length(), expressionValue.(CInvalidConstant).Offset()))
			}
			return ConstantEvaluationEngine__unresolvedObject(this.f__library, defaultType)
		case true:
			return expressionValue
		}
	}
	panic("unreachable")
}

type DartObjectComputer interface {
	Add(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	ApplyBooleanConversion(node ASTAstNode, evaluationResult CDartObjectImpl) Constant
	BitNot(node ASTExpression, evaluationResult CDartObjectImpl) Constant
	CastToType(node AsExpression, expression CDartObjectImpl, type_ CDartObjectImpl) Constant
	Concatenate(node ASTExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	Divide(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	EagerAnd(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	EagerOr(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	EagerXor(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	EqualEqual(node ASTExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	GreaterThan(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	GreaterThanOrEqual(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	IntegerDivide(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	IsIdentical(node ASTExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	LazyAnd(node BinaryExpression, leftOperand CDartObjectImpl, rightOperandComputer func() CDartObjectImpl) Constant
	LazyOr(node BinaryExpression, leftOperand CDartObjectImpl, rightOperandComputer func() CDartObjectImpl) Constant
	LazyQuestionQuestion(node ASTExpression, leftOperand CDartObjectImpl, rightOperandComputer func() Constant) Constant
	LessThan(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	LessThanOrEqual(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	LogicalNot(node ASTExpression, evaluationResult CDartObjectImpl) Constant
	LogicalShiftRight(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	Minus(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	Negated(node ASTExpression, evaluationResult CDartObjectImpl) Constant
	NotEqual(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	PerformToString(node ASTAstNode, evaluationResult CDartObjectImpl) Constant
	Remainder(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	ShiftLeft(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	ShiftRight(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	StringLength(node ASTAstNode, evaluationResult CDartObjectImpl) Constant
	Times(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant
	TypeInstantiate(function CDartObjectImpl, typeArguments []TypeImpl, node ASTExpression, typeArgumentsErrorNode TypeArgumentList) Constant
	TypeTest(node IsExpression, expression CDartObjectImpl, type_ CDartObjectImpl) Constant
	_typeSystem() TypeSystemImpl
	_featureSet() FeatureSet
	is_DartObjectComputer()
}
type dartObjectComputerObj struct {
	self          DartObjectComputer
	f__typeSystem TypeSystemImpl
	f__featureSet FeatureSet
}

func (this *dartObjectComputerObj) is_DartObjectComputer()      {}
func (this *dartObjectComputerObj) _typeSystem() TypeSystemImpl { return this.f__typeSystem }
func (this *dartObjectComputerObj) _featureSet() FeatureSet     { return this.f__featureSet }
func init_DartObjectComputer(this *dartObjectComputerObj, self DartObjectComputer, typeSystem TypeSystemImpl, featureSet FeatureSet) {
	this.self = self
	this.f__typeSystem = typeSystem
	this.f__featureSet = featureSet
}

func NewDartObjectComputer(typeSystem TypeSystemImpl, featureSet FeatureSet) DartObjectComputer {
	o := &dartObjectComputerObj{}
	init_DartObjectComputer(o, o, typeSystem, featureSet)
	return o
}

func (this *dartObjectComputerObj) Add(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr52 Constant
	var _tr52d bool
	func() {
		defer func() {
			if _r53 := recover(); _r53 != nil {
				if rtIs[EvaluationException](_r53) {
					var exception EvaluationException = _r53.(EvaluationException)
					_tr52 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr52d = true
					return
				} else {
					panic(_r53)
				}
			}
		}()
		_tr52 = leftOperand.Add(this.f__typeSystem, rightOperand)
		_tr52d = true
		return
	}()
	if _tr52d {
		return _tr52
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) ApplyBooleanConversion(node ASTAstNode, evaluationResult CDartObjectImpl) Constant {
	var _tr54 Constant
	var _tr54d bool
	func() {
		defer func() {
			if _r55 := recover(); _r55 != nil {
				if rtIs[EvaluationException](_r55) {
					var exception EvaluationException = _r55.(EvaluationException)
					_tr54 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr54d = true
					return
				} else {
					panic(_r55)
				}
			}
		}()
		_tr54 = evaluationResult.ConvertToBool(this.f__typeSystem)
		_tr54d = true
		return
	}()
	if _tr54d {
		return _tr54
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) BitNot(node ASTExpression, evaluationResult CDartObjectImpl) Constant {
	var _tr56 Constant
	var _tr56d bool
	func() {
		defer func() {
			if _r57 := recover(); _r57 != nil {
				if rtIs[EvaluationException](_r57) {
					var exception EvaluationException = _r57.(EvaluationException)
					_tr56 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr56d = true
					return
				} else {
					panic(_r57)
				}
			}
		}()
		_tr56 = evaluationResult.BitNot(this.f__typeSystem)
		_tr56d = true
		return
	}()
	if _tr56d {
		return _tr56
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) CastToType(node AsExpression, expression CDartObjectImpl, type_ CDartObjectImpl) Constant {
	var _tr58 Constant
	var _tr58d bool
	func() {
		defer func() {
			if _r59 := recover(); _r59 != nil {
				if rtIs[EvaluationException](_r59) {
					var exception EvaluationException = _r59.(EvaluationException)
					_tr58 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr58d = true
					return
				} else {
					panic(_r59)
				}
			}
		}()
		_tr58 = expression.CastToType(this.f__typeSystem, type_)
		_tr58d = true
		return
	}()
	if _tr58d {
		return _tr58
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) Concatenate(node ASTExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr60 Constant
	var _tr60d bool
	func() {
		defer func() {
			if _r61 := recover(); _r61 != nil {
				if rtIs[EvaluationException](_r61) {
					var exception EvaluationException = _r61.(EvaluationException)
					_tr60 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr60d = true
					return
				} else {
					panic(_r61)
				}
			}
		}()
		_tr60 = leftOperand.Concatenate(this.f__typeSystem, rightOperand)
		_tr60d = true
		return
	}()
	if _tr60d {
		return _tr60
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) Divide(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr62 Constant
	var _tr62d bool
	func() {
		defer func() {
			if _r63 := recover(); _r63 != nil {
				if rtIs[EvaluationException](_r63) {
					var exception EvaluationException = _r63.(EvaluationException)
					_tr62 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr62d = true
					return
				} else {
					panic(_r63)
				}
			}
		}()
		_tr62 = leftOperand.Divide(this.f__typeSystem, rightOperand)
		_tr62d = true
		return
	}()
	if _tr62d {
		return _tr62
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) EagerAnd(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr64 Constant
	var _tr64d bool
	func() {
		defer func() {
			if _r65 := recover(); _r65 != nil {
				if rtIs[EvaluationException](_r65) {
					var exception EvaluationException = _r65.(EvaluationException)
					_tr64 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr64d = true
					return
				} else {
					panic(_r65)
				}
			}
		}()
		_tr64 = leftOperand.EagerAnd(this.f__typeSystem, rightOperand)
		_tr64d = true
		return
	}()
	if _tr64d {
		return _tr64
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) EagerOr(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr66 Constant
	var _tr66d bool
	func() {
		defer func() {
			if _r67 := recover(); _r67 != nil {
				if rtIs[EvaluationException](_r67) {
					var exception EvaluationException = _r67.(EvaluationException)
					_tr66 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr66d = true
					return
				} else {
					panic(_r67)
				}
			}
		}()
		_tr66 = leftOperand.EagerOr(this.f__typeSystem, rightOperand)
		_tr66d = true
		return
	}()
	if _tr66d {
		return _tr66
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) EagerXor(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr68 Constant
	var _tr68d bool
	func() {
		defer func() {
			if _r69 := recover(); _r69 != nil {
				if rtIs[EvaluationException](_r69) {
					var exception EvaluationException = _r69.(EvaluationException)
					_tr68 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr68d = true
					return
				} else {
					panic(_r69)
				}
			}
		}()
		_tr68 = leftOperand.EagerXor(this.f__typeSystem, rightOperand)
		_tr68d = true
		return
	}()
	if _tr68d {
		return _tr68
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) EqualEqual(node ASTExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr70 Constant
	var _tr70d bool
	func() {
		defer func() {
			if _r71 := recover(); _r71 != nil {
				if rtIs[EvaluationException](_r71) {
					var exception EvaluationException = _r71.(EvaluationException)
					_tr70 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr70d = true
					return
				} else {
					panic(_r71)
				}
			}
		}()
		_tr70 = leftOperand.EqualEqual(this.f__typeSystem, this.f__featureSet, rightOperand)
		_tr70d = true
		return
	}()
	if _tr70d {
		return _tr70
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) GreaterThan(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr72 Constant
	var _tr72d bool
	func() {
		defer func() {
			if _r73 := recover(); _r73 != nil {
				if rtIs[EvaluationException](_r73) {
					var exception EvaluationException = _r73.(EvaluationException)
					_tr72 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr72d = true
					return
				} else {
					panic(_r73)
				}
			}
		}()
		_tr72 = leftOperand.GreaterThan(this.f__typeSystem, rightOperand)
		_tr72d = true
		return
	}()
	if _tr72d {
		return _tr72
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) GreaterThanOrEqual(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr74 Constant
	var _tr74d bool
	func() {
		defer func() {
			if _r75 := recover(); _r75 != nil {
				if rtIs[EvaluationException](_r75) {
					var exception EvaluationException = _r75.(EvaluationException)
					_tr74 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr74d = true
					return
				} else {
					panic(_r75)
				}
			}
		}()
		_tr74 = leftOperand.GreaterThanOrEqual(this.f__typeSystem, rightOperand)
		_tr74d = true
		return
	}()
	if _tr74d {
		return _tr74
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) IntegerDivide(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr76 Constant
	var _tr76d bool
	func() {
		defer func() {
			if _r77 := recover(); _r77 != nil {
				if rtIs[EvaluationException](_r77) {
					var exception EvaluationException = _r77.(EvaluationException)
					_tr76 = NewInvalidConstant_forEntity(false, node, exception.IsRuntimeException(), false, exception.LocatableDiagnostic())
					_tr76d = true
					return
				} else {
					panic(_r77)
				}
			}
		}()
		_tr76 = leftOperand.IntegerDivide(this.f__typeSystem, rightOperand)
		_tr76d = true
		return
	}()
	if _tr76d {
		return _tr76
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) IsIdentical(node ASTExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr78 Constant
	var _tr78d bool
	func() {
		defer func() {
			if _r79 := recover(); _r79 != nil {
				if rtIs[EvaluationException](_r79) {
					var exception EvaluationException = _r79.(EvaluationException)
					_tr78 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr78d = true
					return
				} else {
					panic(_r79)
				}
			}
		}()
		_tr78 = leftOperand.IsIdentical2(this.f__typeSystem, rightOperand)
		_tr78d = true
		return
	}()
	if _tr78d {
		return _tr78
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) LazyAnd(node BinaryExpression, leftOperand CDartObjectImpl, rightOperandComputer func() CDartObjectImpl) Constant {
	var _tr80 Constant
	var _tr80d bool
	func() {
		defer func() {
			if _r81 := recover(); _r81 != nil {
				if rtIs[EvaluationException](_r81) {
					var exception EvaluationException = _r81.(EvaluationException)
					_tr80 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr80d = true
					return
				} else {
					panic(_r81)
				}
			}
		}()
		_tr80 = leftOperand.LazyAnd(this.f__typeSystem, rightOperandComputer)
		_tr80d = true
		return
	}()
	if _tr80d {
		return _tr80
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) LazyOr(node BinaryExpression, leftOperand CDartObjectImpl, rightOperandComputer func() CDartObjectImpl) Constant {
	var _tr82 Constant
	var _tr82d bool
	func() {
		defer func() {
			if _r83 := recover(); _r83 != nil {
				if rtIs[EvaluationException](_r83) {
					var exception EvaluationException = _r83.(EvaluationException)
					_tr82 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr82d = true
					return
				} else {
					panic(_r83)
				}
			}
		}()
		_tr82 = leftOperand.LazyOr(this.f__typeSystem, rightOperandComputer)
		_tr82d = true
		return
	}()
	if _tr82d {
		return _tr82
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) LazyQuestionQuestion(node ASTExpression, leftOperand CDartObjectImpl, rightOperandComputer func() Constant) Constant {
	if leftOperand.IsNull() {
		return rightOperandComputer()
	}
	return leftOperand
}

func (this *dartObjectComputerObj) LessThan(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr84 Constant
	var _tr84d bool
	func() {
		defer func() {
			if _r85 := recover(); _r85 != nil {
				if rtIs[EvaluationException](_r85) {
					var exception EvaluationException = _r85.(EvaluationException)
					_tr84 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr84d = true
					return
				} else {
					panic(_r85)
				}
			}
		}()
		_tr84 = leftOperand.LessThan(this.f__typeSystem, rightOperand)
		_tr84d = true
		return
	}()
	if _tr84d {
		return _tr84
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) LessThanOrEqual(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr86 Constant
	var _tr86d bool
	func() {
		defer func() {
			if _r87 := recover(); _r87 != nil {
				if rtIs[EvaluationException](_r87) {
					var exception EvaluationException = _r87.(EvaluationException)
					_tr86 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr86d = true
					return
				} else {
					panic(_r87)
				}
			}
		}()
		_tr86 = leftOperand.LessThanOrEqual(this.f__typeSystem, rightOperand)
		_tr86d = true
		return
	}()
	if _tr86d {
		return _tr86
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) LogicalNot(node ASTExpression, evaluationResult CDartObjectImpl) Constant {
	var _tr88 Constant
	var _tr88d bool
	func() {
		defer func() {
			if _r89 := recover(); _r89 != nil {
				if rtIs[EvaluationException](_r89) {
					var exception EvaluationException = _r89.(EvaluationException)
					_tr88 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr88d = true
					return
				} else {
					panic(_r89)
				}
			}
		}()
		_tr88 = evaluationResult.LogicalNot(this.f__typeSystem)
		_tr88d = true
		return
	}()
	if _tr88d {
		return _tr88
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) LogicalShiftRight(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr90 Constant
	var _tr90d bool
	func() {
		defer func() {
			if _r91 := recover(); _r91 != nil {
				if rtIs[EvaluationException](_r91) {
					var exception EvaluationException = _r91.(EvaluationException)
					_tr90 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr90d = true
					return
				} else {
					panic(_r91)
				}
			}
		}()
		_tr90 = leftOperand.LogicalShiftRight(this.f__typeSystem, rightOperand)
		_tr90d = true
		return
	}()
	if _tr90d {
		return _tr90
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) Minus(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr92 Constant
	var _tr92d bool
	func() {
		defer func() {
			if _r93 := recover(); _r93 != nil {
				if rtIs[EvaluationException](_r93) {
					var exception EvaluationException = _r93.(EvaluationException)
					_tr92 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr92d = true
					return
				} else {
					panic(_r93)
				}
			}
		}()
		_tr92 = leftOperand.Minus(this.f__typeSystem, rightOperand)
		_tr92d = true
		return
	}()
	if _tr92d {
		return _tr92
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) Negated(node ASTExpression, evaluationResult CDartObjectImpl) Constant {
	var _tr94 Constant
	var _tr94d bool
	func() {
		defer func() {
			if _r95 := recover(); _r95 != nil {
				if rtIs[EvaluationException](_r95) {
					var exception EvaluationException = _r95.(EvaluationException)
					_tr94 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr94d = true
					return
				} else {
					panic(_r95)
				}
			}
		}()
		_tr94 = evaluationResult.Negated(this.f__typeSystem)
		_tr94d = true
		return
	}()
	if _tr94d {
		return _tr94
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) NotEqual(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr96 Constant
	var _tr96d bool
	func() {
		defer func() {
			if _r97 := recover(); _r97 != nil {
				if rtIs[EvaluationException](_r97) {
					var exception EvaluationException = _r97.(EvaluationException)
					_tr96 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr96d = true
					return
				} else {
					panic(_r97)
				}
			}
		}()
		_tr96 = leftOperand.NotEqual(this.f__typeSystem, this.f__featureSet, rightOperand)
		_tr96d = true
		return
	}()
	if _tr96d {
		return _tr96
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) PerformToString(node ASTAstNode, evaluationResult CDartObjectImpl) Constant {
	var _tr98 Constant
	var _tr98d bool
	func() {
		defer func() {
			if _r99 := recover(); _r99 != nil {
				if rtIs[EvaluationException](_r99) {
					var exception EvaluationException = _r99.(EvaluationException)
					_tr98 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr98d = true
					return
				} else {
					panic(_r99)
				}
			}
		}()
		_tr98 = evaluationResult.PerformToString(this.f__typeSystem)
		_tr98d = true
		return
	}()
	if _tr98d {
		return _tr98
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) Remainder(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr100 Constant
	var _tr100d bool
	func() {
		defer func() {
			if _r101 := recover(); _r101 != nil {
				if rtIs[EvaluationException](_r101) {
					var exception EvaluationException = _r101.(EvaluationException)
					_tr100 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr100d = true
					return
				} else {
					panic(_r101)
				}
			}
		}()
		_tr100 = leftOperand.Remainder(this.f__typeSystem, rightOperand)
		_tr100d = true
		return
	}()
	if _tr100d {
		return _tr100
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) ShiftLeft(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr102 Constant
	var _tr102d bool
	func() {
		defer func() {
			if _r103 := recover(); _r103 != nil {
				if rtIs[EvaluationException](_r103) {
					var exception EvaluationException = _r103.(EvaluationException)
					_tr102 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr102d = true
					return
				} else {
					panic(_r103)
				}
			}
		}()
		_tr102 = leftOperand.ShiftLeft(this.f__typeSystem, rightOperand)
		_tr102d = true
		return
	}()
	if _tr102d {
		return _tr102
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) ShiftRight(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr104 Constant
	var _tr104d bool
	func() {
		defer func() {
			if _r105 := recover(); _r105 != nil {
				if rtIs[EvaluationException](_r105) {
					var exception EvaluationException = _r105.(EvaluationException)
					_tr104 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr104d = true
					return
				} else {
					panic(_r105)
				}
			}
		}()
		_tr104 = leftOperand.ShiftRight(this.f__typeSystem, rightOperand)
		_tr104d = true
		return
	}()
	if _tr104d {
		return _tr104
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) StringLength(node ASTAstNode, evaluationResult CDartObjectImpl) Constant {
	var _tr106 Constant
	var _tr106d bool
	func() {
		defer func() {
			if _r107 := recover(); _r107 != nil {
				if rtIs[EvaluationException](_r107) {
					var exception EvaluationException = _r107.(EvaluationException)
					_tr106 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr106d = true
					return
				} else {
					panic(_r107)
				}
			}
		}()
		_tr106 = evaluationResult.StringLength(this.f__typeSystem)
		_tr106d = true
		return
	}()
	if _tr106d {
		return _tr106
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) Times(node BinaryExpression, leftOperand CDartObjectImpl, rightOperand CDartObjectImpl) Constant {
	var _tr108 Constant
	var _tr108d bool
	func() {
		defer func() {
			if _r109 := recover(); _r109 != nil {
				if rtIs[EvaluationException](_r109) {
					var exception EvaluationException = _r109.(EvaluationException)
					_tr108 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr108d = true
					return
				} else {
					panic(_r109)
				}
			}
		}()
		_tr108 = leftOperand.Times(this.f__typeSystem, rightOperand)
		_tr108d = true
		return
	}()
	if _tr108d {
		return _tr108
	}
	panic("unreachable")
}

func (this *dartObjectComputerObj) TypeInstantiate(function CDartObjectImpl, typeArguments []TypeImpl, node ASTExpression, typeArgumentsErrorNode TypeArgumentList) Constant {
	var rawType TypeImpl = function.Type()
	if rtIs[FunctionTypeImpl](rawType) {
		if len(typeArguments) != len(rtConvSlice[TypeParameterElementImpl, TypeParameterElement](rawType.(FunctionTypeImpl).TypeParameters())) {
			var target InvocationTarget
			if rtIs[ASTSimpleIdentifier](node) {
				{
					_s110 := node.(ASTSimpleIdentifier).Element()
					_ = _s110
					if rtIs[ExecutableElement](_s110) {
						var e ExecutableElement = _s110.(ExecutableElement)
						target = NewInvocationTargetExecutableElement(e)
					}
				}
			}
			if target == nil {
				target = NewInvocationTargetFunctionTypedExpression(rawType.(FunctionTypeImpl))
			}
			return NewInvalidConstant_forEntity(false, typeArgumentsErrorNode, false, false, target.WrongNumberOfTypeArgumentsError(len(typeArguments), len(rtConvSlice[TypeParameterElementImpl, TypeParameterElement](rawType.(FunctionTypeImpl).TypeParameters()))))
		}
		var type_ FunctionTypeImpl = rawType.(FunctionTypeImpl).Instantiate(rtConvSlice[DartType, TypeImpl](typeArguments)).(FunctionTypeImpl)
		return function.TypeInstantiate(this.f__typeSystem, type_, typeArguments)
	} else {
		return NewInvalidConstant_forEntity(false, node, false, false, DiagInvalidConstant)
	}
}

func (this *dartObjectComputerObj) TypeTest(node IsExpression, expression CDartObjectImpl, type_ CDartObjectImpl) Constant {
	var _tr111 Constant
	var _tr111d bool
	func() {
		defer func() {
			if _r112 := recover(); _r112 != nil {
				if rtIs[EvaluationException](_r112) {
					var exception EvaluationException = _r112.(EvaluationException)
					_tr111 = NewInvalidConstant_forEntity(false, node, false, false, exception.LocatableDiagnostic())
					_tr111d = true
					return
				} else {
					panic(_r112)
				}
			}
		}()
		var result CDartObjectImpl = expression.HasType(this.f__typeSystem, type_)
		if node.NotOperator() != nil {
			_tr111 = result.LogicalNot(this.f__typeSystem)
			_tr111d = true
			return
		}
		_tr111 = result
		_tr111d = true
		return
	}()
	if _tr111d {
		return _tr111
	}
	panic("unreachable")
}

type _EnumConstant interface {
	Index() int
	Name() string
	is__EnumConstant()
}
type _enumConstantObj struct {
	self    _EnumConstant
	f_index int
	f_name  string
}

func (this *_enumConstantObj) is__EnumConstant() {}
func (this *_enumConstantObj) Index() int        { return this.f_index }
func (this *_enumConstantObj) Name() string      { return this.f_name }
func init__EnumConstant(this *_enumConstantObj, self _EnumConstant, index int, name string) {
	this.self = self
	this.f_index = index
	this.f_name = name
}

func new_EnumConstant(index int, name string) _EnumConstant {
	o := &_enumConstantObj{}
	init__EnumConstant(o, o, index, name)
	return o
}

type _InitializersEvaluationResult interface {
	Result() Constant
	EvaluationIsComplete() bool
	SuperName() *string
	SuperArguments() []Argument
	is__InitializersEvaluationResult()
}
type _initializersEvaluationResultObj struct {
	self                   _InitializersEvaluationResult
	f_result               Constant
	f_evaluationIsComplete bool
	f_superName            *string
	f_superArguments       []Argument
}

func (this *_initializersEvaluationResultObj) is__InitializersEvaluationResult() {}
func (this *_initializersEvaluationResultObj) Result() Constant                  { return this.f_result }
func (this *_initializersEvaluationResultObj) EvaluationIsComplete() bool {
	return this.f_evaluationIsComplete
}
func (this *_initializersEvaluationResultObj) SuperName() *string { return this.f_superName }
func (this *_initializersEvaluationResultObj) SuperArguments() []Argument {
	return this.f_superArguments
}
func init__InitializersEvaluationResult(this *_initializersEvaluationResultObj, self _InitializersEvaluationResult, result Constant, evaluationIsComplete bool, superArguments []Argument, superName *string) {
	this.self = self
	this.f_result = result
	this.f_evaluationIsComplete = evaluationIsComplete
	this.f_superArguments = superArguments
	this.f_superName = superName
}

func new_InitializersEvaluationResult(result Constant, evaluationIsComplete bool, superArguments []Argument, superName *string) _InitializersEvaluationResult {
	o := &_initializersEvaluationResultObj{}
	init__InitializersEvaluationResult(o, o, result, evaluationIsComplete, superArguments, superName)
	return o
}

type _InstanceCreationEvaluator interface {
	EvaluateFactoryConstructorCall(arguments []Argument) Constant
	EvaluateGenerativeConstructorCall() Constant
	_checkFields() CInvalidConstant
	_checkFromEnvironmentArguments(arguments []Argument, expectedDefaultValueType InterfaceTypeImpl) bool
	_checkInitializers() _InitializersEvaluationResult
	_checkParameters() CInvalidConstant
	_checkSuperConstructorCall(superArguments []Argument, superName *string) CInvalidConstant
	_checkSymbolArguments(arguments []Argument) bool
	_checkTypeParameters()
	_collectImplicitSuperFormalArguments() *rtOrderedMap[FormalParameterElementImpl, CDartObjectImpl]
	_stackTraceContextMessage(superConstructor InternalConstructorElement, constructor InternalConstructorElement) *DiagnosticMessageImpl
	_evaluationEngine() ConstantEvaluationEngine
	_declaredVariables() DeclaredVariables
	_library() LibraryElementImpl
	_externalDiagnosticListener() BooleanDiagnosticListener
	_externalDiagnosticReporter() DiagnosticReporter
	_initializerVisitor() ConstantVisitor
	_errorNode() ASTAstNode
	_constructor() InternalConstructorElement
	_typeArguments() []TypeImpl
	_invocation() ConstructorInvocationImpl
	_argumentValues() []CDartObjectImpl
	_argumentValueMap() *rtOrderedMap[FormalParameterElement, CDartObjectImpl]
	_argumentNodeMap() *rtOrderedMap[FormalParameterElement, ASTAstNode]
	_typeParameterMap() *rtOrderedMap[TypeParameterElement, TypeImpl]
	_parameterMap() *rtOrderedMap[FormalParameterElement, CDartObjectImpl]
	_fieldMap() *rtOrderedMap[string, CDartObjectImpl]
	DefiningType() InterfaceTypeImpl
	FirstArgument() CDartObjectImpl
	TypeProvider() TypeProviderImpl
	TypeSystem() TypeSystemImpl
	set_argumentValues(v []CDartObjectImpl)
	set_argumentValueMap(v *rtOrderedMap[FormalParameterElement, CDartObjectImpl])
	set_argumentNodeMap(v *rtOrderedMap[FormalParameterElement, ASTAstNode])
	set_typeParameterMap(v *rtOrderedMap[TypeParameterElement, TypeImpl])
	set_parameterMap(v *rtOrderedMap[FormalParameterElement, CDartObjectImpl])
	set_fieldMap(v *rtOrderedMap[string, CDartObjectImpl])
	is__InstanceCreationEvaluator()
}
type _instanceCreationEvaluatorObj struct {
	self                          _InstanceCreationEvaluator
	f__evaluationEngine           ConstantEvaluationEngine
	f__declaredVariables          DeclaredVariables
	f__library                    LibraryElementImpl
	f__externalDiagnosticListener BooleanDiagnosticListener
	f__externalDiagnosticReporter DiagnosticReporter
	f__initializerVisitor         ConstantVisitor
	f__errorNode                  ASTAstNode
	f__constructor                InternalConstructorElement
	f__typeArguments              []TypeImpl
	f__invocation                 ConstructorInvocationImpl
	f__argumentValues             []CDartObjectImpl
	f__argumentValueMap           *rtOrderedMap[FormalParameterElement, CDartObjectImpl]
	f__argumentNodeMap            *rtOrderedMap[FormalParameterElement, ASTAstNode]
	f__typeParameterMap           *rtOrderedMap[TypeParameterElement, TypeImpl]
	f__parameterMap               *rtOrderedMap[FormalParameterElement, CDartObjectImpl]
	f__fieldMap                   *rtOrderedMap[string, CDartObjectImpl]
}

func (this *_instanceCreationEvaluatorObj) is__InstanceCreationEvaluator() {}
func (this *_instanceCreationEvaluatorObj) _evaluationEngine() ConstantEvaluationEngine {
	return this.f__evaluationEngine
}
func (this *_instanceCreationEvaluatorObj) _declaredVariables() DeclaredVariables {
	return this.f__declaredVariables
}
func (this *_instanceCreationEvaluatorObj) _library() LibraryElementImpl { return this.f__library }
func (this *_instanceCreationEvaluatorObj) _externalDiagnosticListener() BooleanDiagnosticListener {
	return this.f__externalDiagnosticListener
}
func (this *_instanceCreationEvaluatorObj) _externalDiagnosticReporter() DiagnosticReporter {
	return this.f__externalDiagnosticReporter
}
func (this *_instanceCreationEvaluatorObj) _initializerVisitor() ConstantVisitor {
	return this.f__initializerVisitor
}
func (this *_instanceCreationEvaluatorObj) _errorNode() ASTAstNode { return this.f__errorNode }
func (this *_instanceCreationEvaluatorObj) _constructor() InternalConstructorElement {
	return this.f__constructor
}
func (this *_instanceCreationEvaluatorObj) _typeArguments() []TypeImpl { return this.f__typeArguments }
func (this *_instanceCreationEvaluatorObj) _invocation() ConstructorInvocationImpl {
	return this.f__invocation
}
func (this *_instanceCreationEvaluatorObj) _argumentValues() []CDartObjectImpl {
	return this.f__argumentValues
}
func (this *_instanceCreationEvaluatorObj) set_argumentValues(v []CDartObjectImpl) {
	rtAssertMutable(this.self)
	this.f__argumentValues = v
}
func (this *_instanceCreationEvaluatorObj) _argumentValueMap() *rtOrderedMap[FormalParameterElement, CDartObjectImpl] {
	return this.f__argumentValueMap
}
func (this *_instanceCreationEvaluatorObj) set_argumentValueMap(v *rtOrderedMap[FormalParameterElement, CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f__argumentValueMap = v
}
func (this *_instanceCreationEvaluatorObj) _argumentNodeMap() *rtOrderedMap[FormalParameterElement, ASTAstNode] {
	return this.f__argumentNodeMap
}
func (this *_instanceCreationEvaluatorObj) set_argumentNodeMap(v *rtOrderedMap[FormalParameterElement, ASTAstNode]) {
	rtAssertMutable(this.self)
	this.f__argumentNodeMap = v
}
func (this *_instanceCreationEvaluatorObj) _typeParameterMap() *rtOrderedMap[TypeParameterElement, TypeImpl] {
	return this.f__typeParameterMap
}
func (this *_instanceCreationEvaluatorObj) set_typeParameterMap(v *rtOrderedMap[TypeParameterElement, TypeImpl]) {
	rtAssertMutable(this.self)
	this.f__typeParameterMap = v
}
func (this *_instanceCreationEvaluatorObj) _parameterMap() *rtOrderedMap[FormalParameterElement, CDartObjectImpl] {
	return this.f__parameterMap
}
func (this *_instanceCreationEvaluatorObj) set_parameterMap(v *rtOrderedMap[FormalParameterElement, CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f__parameterMap = v
}
func (this *_instanceCreationEvaluatorObj) _fieldMap() *rtOrderedMap[string, CDartObjectImpl] {
	return this.f__fieldMap
}
func (this *_instanceCreationEvaluatorObj) set_fieldMap(v *rtOrderedMap[string, CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f__fieldMap = v
}
func init__InstanceCreationEvaluator_(this *_instanceCreationEvaluatorObj, self _InstanceCreationEvaluator, evaluationEngine ConstantEvaluationEngine, declaredVariables DeclaredVariables, library LibraryElementImpl, errorNode ASTAstNode, constructor InternalConstructorElement, typeArguments []TypeImpl, argumentNodeMap *rtOrderedMap[FormalParameterElement, ASTAstNode], argumentValueMap *rtOrderedMap[FormalParameterElement, CDartObjectImpl], argumentValues []CDartObjectImpl, invocation ConstructorInvocationImpl) {
	this.self = self
	this.f__externalDiagnosticListener = NewBooleanDiagnosticListener()
	this.f__typeParameterMap = rtMapFromGo(make(map[TypeParameterElement]TypeImpl))
	this.f__parameterMap = rtMapFromGo(make(map[FormalParameterElement]CDartObjectImpl))
	this.f__fieldMap = rtMapFromGo(make(map[string]CDartObjectImpl))
	this.f__evaluationEngine = evaluationEngine
	this.f__declaredVariables = declaredVariables
	this.f__library = library
	this.f__errorNode = errorNode
	this.f__constructor = constructor
	this.f__typeArguments = typeArguments
	this.f__argumentValues = argumentValues
	this.f__argumentValueMap = argumentValueMap
	this.f__argumentNodeMap = argumentNodeMap
	this.f__invocation = invocation
	this.f__externalDiagnosticReporter = NewDiagnosticReporter(this.f__externalDiagnosticListener, this.f__constructor.BaseElement().(ConstructorElementImpl).FirstFragmentLocation().LibraryFragment().Source())
	this.f__initializerVisitor = NewConstantVisitor(this.f__evaluationEngine, this.f__constructor.Library().(LibraryElementImpl), this.f__externalDiagnosticReporter, this.f__parameterMap, this.f__typeParameterMap, Substitution_fromInterfaceType(this.self.DefiningType()))
}

func new_InstanceCreationEvaluator_(evaluationEngine ConstantEvaluationEngine, declaredVariables DeclaredVariables, library LibraryElementImpl, errorNode ASTAstNode, constructor InternalConstructorElement, typeArguments []TypeImpl, argumentNodeMap *rtOrderedMap[FormalParameterElement, ASTAstNode], argumentValueMap *rtOrderedMap[FormalParameterElement, CDartObjectImpl], argumentValues []CDartObjectImpl, invocation ConstructorInvocationImpl) _InstanceCreationEvaluator {
	o := &_instanceCreationEvaluatorObj{}
	init__InstanceCreationEvaluator_(o, o, evaluationEngine, declaredVariables, library, errorNode, constructor, typeArguments, argumentNodeMap, argumentValueMap, argumentValues, invocation)
	return o
}

var _InstanceCreationEvaluator__defaultValueParam string = "defaultValue"

func (this *_instanceCreationEvaluatorObj) DefiningType() InterfaceTypeImpl {
	return this.f__constructor.ReturnType().(InterfaceTypeImpl)
}

func (this *_instanceCreationEvaluatorObj) FirstArgument() CDartObjectImpl {
	return this.f__argumentValues[0]
}

func (this *_instanceCreationEvaluatorObj) TypeProvider() TypeProviderImpl {
	return this.f__library.TypeProvider().(TypeProviderImpl)
}

func (this *_instanceCreationEvaluatorObj) TypeSystem() TypeSystemImpl {
	return this.f__library.TypeSystem().(TypeSystemImpl)
}

func (this *_instanceCreationEvaluatorObj) EvaluateFactoryConstructorCall(arguments []Argument) Constant {
	var definingClass InterfaceElementImpl = this.f__constructor.EnclosingElement().(InterfaceElementImpl)
	var argumentCount int = len(arguments)
	if rtPtrEq(this.f__constructor.Name(), "fromEnvironment") {
		if !this.self._checkFromEnvironmentArguments(arguments, this.self.DefiningType()) {
			return NewInvalidConstant_forEntity(false, this.f__errorNode, false, false, ConstEvalThrowsException)
		}
		var name *string = func() *string {
			if argumentCount < 1 {
				return nil
			}
			return func() *string {
				if _t113 := this.self.FirstArgument(); _t113 != nil {
					return _t113.ToStringValue()
				}
				return nil
			}()
		}()
		var defaultValueParameter InternalFormalParameterElement = rtFirstOrNull(rtWhere(rtConvSlice[InternalFormalParameterElement, FormalParameterElement](this.f__constructor.FormalParameters()), func(p InternalFormalParameterElement) bool {
			return rtPtrEq(p.Name(), _InstanceCreationEvaluator__defaultValueParam)
		}))
		var defaultValue CDartObjectImpl = func() CDartObjectImpl {
			if defaultValueParameter != nil {
				return this.f__argumentValueMap.Get(defaultValueParameter.BaseElement().(FormalParameterElementImpl))
			}
			return nil
		}()
		if definingClass == this.self.TypeProvider().BoolElement().(ClassElementImpl) {
			if rtPtrEq(name, "dart.library.js_util") || rtPtrEq(name, "dart.library.js_interop") {
				return NewDartObjectImpl(this.self.TypeSystem(), this.self.TypeProvider().BoolType().(InterfaceTypeImpl), BoolState_UNKNOWN_VALUE, nil)
			}
			return NewFromEnvironmentEvaluator(this.self.TypeSystem(), this.f__declaredVariables).GetBool(name, defaultValue)
		} else if definingClass == this.self.TypeProvider().IntElement().(ClassElementImpl) {
			return NewFromEnvironmentEvaluator(this.self.TypeSystem(), this.f__declaredVariables).GetInt(name, defaultValue)
		} else if definingClass == this.self.TypeProvider().StringElement().(ClassElementImpl) {
			return NewFromEnvironmentEvaluator(this.self.TypeSystem(), this.f__declaredVariables).GetString(name, defaultValue)
		}
	} else if rtPtrEq(this.f__constructor.Name(), "hasEnvironment") && definingClass == this.self.TypeProvider().BoolElement().(ClassElementImpl) {
		var name *string = func() *string {
			if argumentCount < 1 {
				return nil
			}
			return func() *string {
				if _t114 := this.self.FirstArgument(); _t114 != nil {
					return _t114.ToStringValue()
				}
				return nil
			}()
		}()
		return NewFromEnvironmentEvaluator(this.self.TypeSystem(), this.f__declaredVariables).HasEnvironment(name)
	} else if rtPtrEq(this.f__constructor.Name(), "new") && definingClass == this.self.TypeProvider().SymbolElement().(ClassElementImpl) && argumentCount == 1 {
		if !this.self._checkSymbolArguments(arguments) {
			return NewInvalidConstant_forEntity(false, this.f__errorNode, false, false, ConstEvalThrowsException)
		}
		return NewDartObjectImpl(this.self.TypeSystem(), this.self.DefiningType(), NewSymbolState(func() *string {
			if _t115 := this.self.FirstArgument(); _t115 != nil {
				return _t115.ToStringValue()
			}
			return nil
		}()), nil)
	}
	return NewDartObjectImpl_validWithUnknownValue(this.self.TypeSystem(), this.self.DefiningType())
}

func (this *_instanceCreationEvaluatorObj) EvaluateGenerativeConstructorCall() Constant {
	var error_ CInvalidConstant
	this.self._checkTypeParameters()
	error_ = this.self._checkParameters()
	if error_ != nil {
		return error_
	}
	if !rtAny(constructorInitializers(this.f__constructor.BaseElement().(ConstructorElementImpl)), func(e ASTConstructorInitializer) bool {
		return rtIs[RedirectingConstructorInvocation](e)
	}) {
		error_ = this.self._checkFields()
		if error_ != nil {
			return error_
		}
	}
	var evaluationResult _InitializersEvaluationResult = this.self._checkInitializers()
	var result Constant = evaluationResult.Result()
	if result != nil && evaluationResult.EvaluationIsComplete() {
		return result
	}
	error_ = this.self._checkSuperConstructorCall(evaluationResult.SuperArguments(), evaluationResult.SuperName())
	if error_ != nil {
		return error_
	}
	var definingType InterfaceTypeImpl = this.self.DefiningType()
	{
		_s116 := definingType.Element().(InterfaceElementImpl)
		_ = _s116
		if rtIs[ExtensionTypeElement](_s116) {
			var element ExtensionTypeElement = any(_s116).(ExtensionTypeElement)
			var representation CDartObjectImpl = this.f__fieldMap.Get((*element.Representation().Name()))
			if representation != nil {
				return NewDartObjectImpl_withExtensionType(representation.State(), representation.Type(), definingType, this.self.TypeSystem(), representation.Variable())
			}
		}
	}
	return NewDartObjectImpl(this.self.TypeSystem(), definingType, NewGenericState(this.f__fieldMap, this.f__invocation, false), nil)
}

func (this *_instanceCreationEvaluatorObj) _checkFields() CInvalidConstant {
	var substitution MapSubstitution = Substitution_fromInterfaceType(this.f__constructor.ReturnType().(InterfaceTypeImpl))
	var interfaceElement InterfaceElementImpl = this.f__constructor.BaseElement().(ConstructorElementImpl).EnclosingElement().(InterfaceElementImpl)
	var canReuseFieldValue bool = rtAsNil[ConstructorElementImpl](interfaceElement.PrimaryConstructor()) == nil
	for _, field := range rtConvSlice[FieldElementImpl, FieldElement](interfaceElement.Fields()) {
		if (field.IsFinal() || field.IsConst()) && !field.IsStatic() {
			var initializer ASTExpressionImpl = rtAsNil[ASTExpressionImpl](field.ConstantInitializer())
			if initializer == nil {
				continue
			}
			var fieldValue Constant = func() Constant {
				if canReuseFieldValue {
					return field.EvaluationResult()
				}
				return nil
			}()
			if fieldValue == nil {
				fieldValue = this.f__initializerVisitor.EvaluateConstant(initializer)
			}
			if rtIs[CInvalidConstant](fieldValue) {
				return fieldValue.(CInvalidConstant)
			}
			if !(rtIs[CDartObjectImpl](fieldValue)) {
				continue
			}
			var fieldType TypeImpl = substitution.SubstituteType(field.Type().(TypeImpl), false)
			if !RuntimeExtensions_runtimeTypeMatch(this.self.TypeSystem(), fieldValue.(CDartObjectImpl), fieldType) {
				var isRuntimeException bool = HasTypeParameterReference(field.Type().(TypeImpl))
				return NewInvalidConstant_forEntity(false, initializer, isRuntimeException, false, ConstConstructorFieldTypeMismatch.WithArguments()(func() string {
					if _v117 := field.Name(); _v117 != nil {
						return *_v117
					}
					return ""
				}(), fieldType.GetDisplayString(false, false, true), fieldValue.(CDartObjectImpl).Type().GetDisplayString(false, false, true)))
			}
			{
				_s118 := field.Name()
				_ = _s118
				if _s118 != nil {
					var fieldName string = (*_s118)
					if !this.f__fieldMap.Has(fieldName) {
						this.f__fieldMap.Put(fieldName, fieldValue.(CDartObjectImpl))
					}
				}
			}
		}
	}
	return nil
}

func (this *_instanceCreationEvaluatorObj) _checkFromEnvironmentArguments(arguments []Argument, expectedDefaultValueType InterfaceTypeImpl) bool {
	var argumentCount int = len(arguments)
	if argumentCount < 1 || argumentCount > 2 {
		return false
	}
	if rtIs[NamedArgument](arguments[0]) {
		return false
	}
	if this.self.FirstArgument().Type() != this.self.TypeProvider().StringType().(InterfaceTypeImpl) {
		return false
	}
	if argumentCount == 2 {
		var secondArgument Argument = arguments[1]
		if rtIs[NamedArgument](secondArgument) {
			if !(secondArgument.(NamedArgument).Name().Lexeme() == _InstanceCreationEvaluator__defaultValueParam) {
				return false
			}
			var element FormalParameterElement = rtAsNil[FormalParameterElement](ast.ArgumentCorrespondingParameter(secondArgument))
			if !(rtIs[FormalParameterElement](element)) {
				return false
			}
			var defaultValue CDartObjectImpl = this.f__argumentValueMap.Get(element.BaseElement().(FormalParameterElement))
			if defaultValue == nil {
				return false
			}
			var defaultValueType TypeImpl = defaultValue.Type()
			if !(defaultValueType == expectedDefaultValueType || defaultValueType == this.self.TypeProvider().NullType().(InterfaceTypeImpl)) {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

func (this *_instanceCreationEvaluatorObj) _checkInitializers() _InitializersEvaluationResult {
	var constructorBase ConstructorElementImpl = this.f__constructor.BaseElement().(ConstructorElementImpl)
	var superName *string
	var superArguments []Argument
	for _, initializer := range constructorBase.ConstantInitializers() {
		if rtIs[ConstructorFieldInitializer](initializer) {
			var initializerExpression ASTExpression = initializer.(ConstructorFieldInitializer).Expression()
			var evaluationResult Constant = this.f__initializerVisitor.EvaluateConstant(initializerExpression)
			{
				_s119 := evaluationResult
				_ = _s119
				switch {
				case rtIs[CDartObjectImpl](_s119):
					var fieldName string = initializer.(ConstructorFieldInitializer).FieldName().Name()
					this.f__fieldMap.Put(fieldName, evaluationResult.(CDartObjectImpl))
					var getter InternalGetterElement = rtAsNil[InternalGetterElement](this.self.DefiningType().GetGetter(fieldName))
					if getter != nil {
						var field InternalPropertyInducingElement = getter.Variable().(InternalPropertyInducingElement)
						if !RuntimeExtensions_runtimeTypeMatch(this.self.TypeSystem(), evaluationResult.(CDartObjectImpl), field.Type().(TypeImpl)) {
							var isRuntimeException bool = this.f__library.TypeSystem().(TypeSystemImpl).IsAssignableTo(ExpressionExtension_typeOrThrow(initializerExpression), field.Type().(TypeImpl), false)
							var errorNode ASTAstNode = func() ASTAstNode {
								if isRuntimeException {
									return initializerExpression
								}
								return this.f__errorNode
							}()
							return new_InitializersEvaluationResult(NewInvalidConstant_forEntity(false, errorNode, isRuntimeException, false, ConstConstructorFieldTypeMismatch.WithArguments()(fieldName, field.Type().(TypeImpl).GetDisplayString(false, false, true), evaluationResult.(CDartObjectImpl).Type().GetDisplayString(false, false, true))), true, nil, nil)
						}
					}
				case rtIs[CInvalidConstant](_s119) && _s119.(CInvalidConstant).IsRuntimeException() == false:
					if len(evaluationResult.(CInvalidConstant).LocatableDiagnostic().ContextMessages()) == 0 {
						evaluationResult.(CInvalidConstant).SetLocatableDiagnostic(evaluationResult.(CInvalidConstant).LocatableDiagnostic().WithContextMessages([]DiagnosticMessage{NewDiagnosticMessageImpl(this.f__constructor.FirstFragment().(ConstructorFragmentImpl).LibraryFragment().(LibraryFragmentImpl).Source().FullName(), evaluationResult.(CInvalidConstant).Length(), "The error is in the field initializer of "+"'"+this.f__constructor.DisplayName()+"', and occurs here.", evaluationResult.(CInvalidConstant).Offset(), nil)}))
					}
					return new_InitializersEvaluationResult(NewInvalidConstant_copyWithEntity(this.f__errorNode, evaluationResult.(CInvalidConstant)), true, nil, nil)
				case rtIs[CInvalidConstant](_s119):
					return new_InitializersEvaluationResult(evaluationResult.(CInvalidConstant), true, nil, nil)
				}
			}
		} else if rtIs[SuperConstructorInvocation](initializer) {
			var name ASTSimpleIdentifier = initializer.(SuperConstructorInvocation).ConstructorName()
			if name != nil {
				superName = rtPtr(name.Name())
			}
			superArguments = initializer.(SuperConstructorInvocation).ArgumentList().Arguments().Slice()
		} else if rtIs[RedirectingConstructorInvocationImpl](initializer) {
			var baseElement ConstructorElementImpl = rtAsNil[ConstructorElementImpl](initializer.(RedirectingConstructorInvocationImpl).Element())
			if baseElement != nil && baseElement.IsConst() {
				var constructor InternalConstructorElement = SubstitutedConstructorElementImpl_from2(baseElement, this.self.DefiningType())
				var result Constant = this.f__evaluationEngine.EvaluateConstructorCall(this.f__library, this.f__errorNode, this.f__typeArguments, initializer.(RedirectingConstructorInvocationImpl).ArgumentList().Arguments().Slice(), constructor, this.f__initializerVisitor, rtNewOrderedMap[FormalParameterElement, CDartObjectImpl](), this.f__invocation)
				return new_InitializersEvaluationResult(result, true, nil, nil)
			}
		} else if rtIs[AssertInitializer](initializer) {
			var condition ASTExpression = initializer.(AssertInitializer).Condition()
			var evaluationResult Constant = this.f__initializerVisitor.EvaluateConstant(condition)
			{
				_s120 := evaluationResult
				_ = _s120
				switch {
				case rtIs[CDartObjectImpl](_s120):
					if !evaluationResult.(CDartObjectImpl).IsBool() || rtPtrEq(evaluationResult.(CDartObjectImpl).ToBoolValue(), false) {
						var invalidConstant CInvalidConstant
						{
							_s121 := initializer.(AssertInitializer).Message()
							_ = _s121
							if _s121 != nil {
								var message ASTExpression = _s121
								var messageConstant Constant = this.f__initializerVisitor.EvaluateConstant(message)
								if rtIs[CDartObjectImpl](messageConstant) {
									{
										_s122 := messageConstant.(CDartObjectImpl).ToStringValue()
										_ = _s122
										if _s122 != nil {
											var assertMessage string = (*_s122)
											invalidConstant = NewInvalidConstant_forEntity(false, initializer.(AssertInitializer), true, false, ConstEvalAssertionFailureWithMessage.WithArguments()(assertMessage))
										}
									}
								}
							}
						}
						if invalidConstant == nil {
							invalidConstant = NewInvalidConstant_forEntity(false, initializer.(AssertInitializer), true, false, ConstEvalAssertionFailure)
						}
						return new_InitializersEvaluationResult(invalidConstant, true, nil, nil)
					}
				case rtIs[CInvalidConstant](_s120) && _s120.(CInvalidConstant).IsRuntimeException() == false:
					if len(evaluationResult.(CInvalidConstant).LocatableDiagnostic().ContextMessages()) == 0 {
						evaluationResult.(CInvalidConstant).SetLocatableDiagnostic(evaluationResult.(CInvalidConstant).LocatableDiagnostic().WithContextMessages([]DiagnosticMessage{NewDiagnosticMessageImpl(this.f__constructor.FirstFragmentLocation().LibraryFragment().Source().FullName(), evaluationResult.(CInvalidConstant).Length(), "The error is in the assert initializer of "+"'"+this.f__constructor.DisplayName()+"', and occurs here.", evaluationResult.(CInvalidConstant).Offset(), nil)}))
					}
					return new_InitializersEvaluationResult(NewInvalidConstant_copyWithEntity(this.f__errorNode, evaluationResult.(CInvalidConstant)), true, nil, nil)
				case rtIs[CInvalidConstant](_s120):
					return new_InitializersEvaluationResult(evaluationResult.(CInvalidConstant), true, nil, nil)
				}
			}
		}
	}
	if rtAsNil[InterfaceTypeImpl](this.self.DefiningType().Superclass()) != nil && superArguments == nil {
		superArguments = []Argument{}
	}
	return new_InitializersEvaluationResult(nil, false, superArguments, superName)
}

func (this *_instanceCreationEvaluatorObj) _checkParameters() CInvalidConstant {
	var parameters []InternalFormalParameterElement = rtConvSlice[InternalFormalParameterElement, FormalParameterElement](this.f__constructor.FormalParameters())
	var parameterCount int = len(parameters)
	for i := 0; i < parameterCount; i++ {
		var parameter InternalFormalParameterElement = parameters[i]
		var baseParameter FormalParameterElementImpl = parameter.BaseElement().(FormalParameterElementImpl)
		var argumentValue CDartObjectImpl = this.f__argumentValueMap.Get(baseParameter)
		var errorTarget ASTAstNode = this.f__argumentNodeMap.Get(baseParameter)
		if errorTarget == nil {
			errorTarget = this.f__errorNode
		}
		if argumentValue == nil && baseParameter.IsOptional() {
			var evaluationResult Constant = baseParameter.EvaluationResult()
			if evaluationResult == nil {
				argumentValue = ConstantEvaluationEngine__nullObject(this.f__library)
			} else if rtIs[CDartObjectImpl](evaluationResult) {
				argumentValue = evaluationResult.(CDartObjectImpl)
			}
		}
		if argumentValue != nil {
			if err := checkArgumentType(this.self.TypeSystem(), argumentValue, parameter.Type().(TypeImpl), errorTarget); err != nil {
				return err
			}
			if rtIs[FieldFormalParameterElement](baseParameter) {
				var field FieldElement = (any(parameter).(FieldFormalParameterElement)).Field()
				if field != nil {
					var fieldType TypeImpl = field.Type().(TypeImpl)
					if fieldType != parameter.Type().(TypeImpl) {
						if !argumentValue.IsInvalid() && !RuntimeExtensions_runtimeTypeMatch(this.self.TypeSystem(), argumentValue, fieldType) {
							return NewInvalidConstant_forEntity(false, errorTarget, false, false, ConstConstructorParamTypeMismatch.WithArguments()(fieldType.GetDisplayString(false, false, true), argumentValue.Type().GetDisplayString(false, false, true)))
						}
					}
					var fieldName string = func() string {
						if _v123 := field.Name(); _v123 != nil {
							return *_v123
						}
						return ""
					}()
					this.f__fieldMap.Put(fieldName, argumentValue)
				}
			}
			this.f__parameterMap.Put(baseParameter, argumentValue)
		}
	}
	return nil
}

func (this *_instanceCreationEvaluatorObj) _checkSuperConstructorCall(superArguments []Argument, superName *string) CInvalidConstant {
	var superclass InterfaceTypeImpl = rtAsNil[InterfaceTypeImpl](this.self.DefiningType().Superclass())
	if superclass != nil && !superclass.IsDartCoreObject() {
		var superConstructor InternalConstructorElement = rtAsNil[InternalConstructorElement](superclass.LookUpConstructor(superName, this.f__constructor.Library().(LibraryElementImpl)))
		if superConstructor == nil {
			return nil
		}
		if superConstructor.IsConst() {
			var implicitSuperArguments *rtOrderedMap[FormalParameterElementImpl, CDartObjectImpl] = this.self._collectImplicitSuperFormalArguments()
			var evaluationResult Constant = this.f__evaluationEngine.EvaluateConstructorCall(this.f__library, this.f__errorNode, rtConvSlice[TypeImpl, DartType](superclass.TypeArguments()), func() []Argument {
				if _v124 := superArguments; _v124 != nil {
					return _v124
				}
				return []Argument{}
			}(), superConstructor, this.f__initializerVisitor, rtConvOrderedMapKV[FormalParameterElement, CDartObjectImpl, FormalParameterElementImpl, CDartObjectImpl](implicitSuperArguments), nil)
			{
				_s125 := evaluationResult
				_ = _s125
				switch {
				case rtIs[CDartObjectImpl](_s125):
					this.f__fieldMap.Put(GenericState_SUPERCLASS_FIELD, evaluationResult.(CDartObjectImpl))
				case rtIs[CInvalidConstant](_s125) && _s125.(CInvalidConstant).IsRuntimeException() == false:
					if len(evaluationResult.(CInvalidConstant).LocatableDiagnostic().ContextMessages()) == 0 {
						evaluationResult.(CInvalidConstant).SetLocatableDiagnostic(evaluationResult.(CInvalidConstant).LocatableDiagnostic().WithContextMessages([]DiagnosticMessage{NewDiagnosticMessageImpl(this.f__constructor.FirstFragment().(ConstructorFragmentImpl).LibraryFragment().(LibraryFragmentImpl).Source().FullName(), evaluationResult.(CInvalidConstant).Length(), "The error is in the super constructor invocation "+"of '"+this.f__constructor.DisplayName()+"', and occurs here.", evaluationResult.(CInvalidConstant).Offset(), nil)}))
					} else {
						evaluationResult.(CInvalidConstant).SetLocatableDiagnostic(evaluationResult.(CInvalidConstant).LocatableDiagnostic().WithContextMessages(stackTraceMessages(this.self._stackTraceContextMessage(superConstructor, this.f__constructor))))
					}
					return NewInvalidConstant_copyWithEntity(this.f__errorNode, evaluationResult.(CInvalidConstant))
				case rtIs[CInvalidConstant](_s125):
					evaluationResult.(CInvalidConstant).SetLocatableDiagnostic(evaluationResult.(CInvalidConstant).LocatableDiagnostic().WithContextMessages(stackTraceMessages(this.self._stackTraceContextMessage(superConstructor, this.f__constructor))))
					return evaluationResult.(CInvalidConstant)
				}
			}
		}
	}
	return nil
}

func (this *_instanceCreationEvaluatorObj) _checkSymbolArguments(arguments []Argument) bool {
	if len(arguments) != 1 {
		return false
	}
	if rtIs[NamedArgument](arguments[0]) {
		return false
	}
	if this.self.FirstArgument().Type() != this.self.TypeProvider().StringType().(InterfaceTypeImpl) {
		return false
	}
	var name *string = func() *string {
		if _t126 := this.self.FirstArgument(); _t126 != nil {
			return _t126.ToStringValue()
		}
		return nil
	}()
	if name == nil {
		return false
	}
	return true
}

func (this *_instanceCreationEvaluatorObj) _checkTypeParameters() {
	var typeParameters []TypeParameterElementImpl = rtConvSlice[TypeParameterElementImpl, TypeParameterElement](this.f__constructor.BaseElement().(ConstructorElementImpl).EnclosingElement().(InterfaceElementImpl).TypeParameters())
	var typeArguments []TypeImpl = this.f__typeArguments
	if (len(typeParameters) > 0) && typeArguments != nil && len(typeParameters) == len(typeArguments) {
		for i := 0; i < len(typeParameters); i++ {
			var typeParameter TypeParameterElementImpl = typeParameters[i]
			var typeArgument TypeImpl = typeArguments[i]
			this.f__typeParameterMap.Put(typeParameter, typeArgument)
		}
	}
}

func (this *_instanceCreationEvaluatorObj) _collectImplicitSuperFormalArguments() *rtOrderedMap[FormalParameterElementImpl, CDartObjectImpl] {
	return func() *rtOrderedMap[FormalParameterElementImpl, CDartObjectImpl] {
		_m127 := rtNewOrderedMap[FormalParameterElementImpl, CDartObjectImpl]()
		for _, parameter := range rtConvSlice[InternalFormalParameterElement, FormalParameterElement](this.f__constructor.FormalParameters()) {
			if rtIs[InternalSuperFormalParameterElement](parameter) {
				_m127.Put(func() FormalParameterElementImpl {
					if _t128 := rtAsNil[InternalFormalParameterElement](parameter.(InternalSuperFormalParameterElement).SuperConstructorParameter()); _t128 != nil {
						return _t128.BaseElement().(FormalParameterElementImpl)
					}
					return nil
				}(), this.f__parameterMap.Get(parameter.(InternalSuperFormalParameterElement).BaseElement().(SuperFormalParameterElementImpl)))
			}
		}
		return _m127
	}()
}

func (this *_instanceCreationEvaluatorObj) _stackTraceContextMessage(superConstructor InternalConstructorElement, constructor InternalConstructorElement) *DiagnosticMessageImpl {
	fragment := constructor.FirstFragment().(ConstructorFragmentImpl)
	library := fragment.LibraryFragment()
	if library == nil {
		return nil
	}
	offset, name := fragment.NameOffset(), fragment.Name()
	if offset == nil {
		offset, name = fragment.TypeNameOffset(), fragment.TypeName()
	}
	if offset == nil {
		enclosing := fragment.EnclosingFragment()
		if enclosing == nil {
			return nil
		}
		offset, name = enclosing.NameOffset(), enclosing.Name()
	}
	if offset == nil || name == nil {
		return nil
	}
	message := NewDiagnosticMessageImpl(library.Source().FullName(), rtUTF16Length(*name), "The evaluated constructor '"+superConstructor.DisplayName()+"' "+"is called by '"+constructor.DisplayName()+"' and "+"'"+constructor.DisplayName()+"' is defined here.", *offset, nil)
	return &message
}

func _InstanceCreationEvaluator_evaluate(evaluationEngine ConstantEvaluationEngine, declaredVariables DeclaredVariables, library LibraryElementImpl, node ASTAstNode, constructor InternalConstructorElement, typeArguments []TypeImpl, arguments []Argument, constantVisitor ConstantVisitor, implicitArgumentValues *rtOrderedMap[FormalParameterElement, CDartObjectImpl], invocation ConstructorInvocationImpl) Constant {
	if !constructor.IsConst() {
		var keyword ASTToken
		if rtIs[InstanceCreationExpression](node) {
			keyword = node.(InstanceCreationExpression).Keyword()
		} else if rtIs[DotShorthandConstructorInvocation](node) {
			keyword = node.(DotShorthandConstructorInvocation).ConstKeyword()
		}
		return NewInvalidConstant_forEntity(false, func() SyntacticEntity {
			if _v129 := keyword; _v129 != nil {
				return _v129
			}
			return node
		}(), false, false, ConstWithNonConst)
	}
	if !constructor.BaseElement().(ConstructorElementImpl).IsCycleFree() {
		return NewDartObjectImpl_validWithUnknownValue(library.TypeSystem().(TypeSystemImpl), constructor.ReturnType().(InterfaceTypeImpl))
	}
	var positionalParameters []InternalFormalParameterElement = rtCopy(rtWhere(rtConvSlice[InternalFormalParameterElement, FormalParameterElement](constructor.FormalParameters()), func(parameter InternalFormalParameterElement) bool {
		return parameter.IsPositional()
	}))
	var positionalParameterIndex int = 0
	var argumentValueMap map[FormalParameterElement]CDartObjectImpl = make(map[FormalParameterElement]CDartObjectImpl)
	var argumentNodeMap map[FormalParameterElement]ASTAstNode = make(map[FormalParameterElement]ASTAstNode)
	for i := 0; i < len(arguments); i++ {
		var argument Argument = arguments[i]
		if rtIs[NamedArgumentImpl](argument) {
			var parameterType TypeImpl = func() TypeImpl {
				if _v130 := func() TypeImpl {
					if _t131 := ast.ArgumentCorrespondingParameter(argument); _t131 != nil {
						return _t131.Type().(TypeImpl)
					}
					return nil
				}(); _v130 != nil {
					return _v130
				}
				return InvalidTypeImpl_instance
			}()
			var argumentConstant Constant = constantVisitor._valueOf(argument.(NamedArgumentImpl).ArgumentExpression(), parameterType)
			if !(rtIs[CDartObjectImpl](argumentConstant)) {
				return argumentConstant
			}
			{
				_s132 := func() FormalParameterElementImpl {
					if _t133 := ast.ArgumentCorrespondingParameter(argument); _t133 != nil {
						return _t133.BaseElement().(FormalParameterElementImpl)
					}
					return nil
				}()
				_ = _s132
				if rtIs[FormalParameterElement](_s132) {
					var baseParameter FormalParameterElement = any(_s132).(FormalParameterElement)
					argumentValueMap[baseParameter] = argumentConstant.(CDartObjectImpl)
					argumentNodeMap[baseParameter] = argument.(NamedArgumentImpl)
				}
			}
		} else {
			var parameter InternalFormalParameterElement
			if positionalParameterIndex < len(positionalParameters) {
				parameter = positionalParameters[positionalParameterIndex]
			}
			positionalParameterIndex++
			var parameterType TypeImpl = func() TypeImpl {
				if _v134 := func() TypeImpl {
					if _t135 := parameter; _t135 != nil {
						return _t135.Type().(TypeImpl)
					}
					return nil
				}(); _v134 != nil {
					return _v134
				}
				return InvalidTypeImpl_instance
			}()
			var argumentConstant Constant = constantVisitor._valueOf(argument.(ASTExpressionImpl), parameterType)
			if !(rtIs[CDartObjectImpl](argumentConstant)) {
				return argumentConstant
			}
			if parameter != nil {
				var baseParameter FormalParameterElementImpl = parameter.BaseElement().(FormalParameterElementImpl)
				argumentValueMap[baseParameter] = argumentConstant.(CDartObjectImpl)
				argumentNodeMap[baseParameter] = argument.(ASTExpressionImpl)
			}
		}
	}
	for _, entry := range implicitArgumentValues.Entries() {
		var baseParameter FormalParameterElement = entry.Key.BaseElement().(FormalParameterElement)
		argumentValueMap[baseParameter] = entry.Value
		argumentNodeMap[baseParameter] = nil
	}
	var invocationPositionalValues []CDartObjectImpl = []CDartObjectImpl{}
	var invocationPositionalNodes []ASTAstNode = []ASTAstNode{}
	var invocationNamedValues *rtOrderedMap[string, CDartObjectImpl] = rtNewOrderedMap[string, CDartObjectImpl]()
	var invocationNamedNodes *rtOrderedMap[string, ASTAstNode] = rtNewOrderedMap[string, ASTAstNode]()
	for _, parameter := range rtConvSlice[InternalFormalParameterElement, FormalParameterElement](constructor.FormalParameters()) {
		var baseParameter FormalParameterElementImpl = parameter.BaseElement().(FormalParameterElementImpl)
		var value CDartObjectImpl = argumentValueMap[baseParameter]
		if value != nil {
			if parameter.IsPositional() {
				invocationPositionalValues = append(invocationPositionalValues, value)
				invocationPositionalNodes = append(invocationPositionalNodes, argumentNodeMap[baseParameter])
			} else {
				{
					_s136 := parameter.Name()
					_ = _s136
					if _s136 != nil {
						var parameterName string = (*_s136)
						invocationNamedValues.Put(parameterName, value)
						invocationNamedNodes.Put(parameterName, argumentNodeMap[baseParameter])
					}
				}
			}
		}
	}
	if invocation == nil {
		invocation = NewConstructorInvocationImpl(constructor, invocationPositionalValues, invocationNamedValues)
	}
	var redirectionResult _RedirectionResult = _InstanceCreationEvaluator__followConstantRedirectionChain(rtMapFromGo(argumentNodeMap), rtMapFromGo(argumentValueMap), constructor, invocationNamedNodes, invocationNamedValues, invocationPositionalNodes, invocationPositionalValues)
	if redirectionResult.Constructor() != constructor {
		for _, parameter := range constructor.FormalParameters() {
			base := parameter.BaseElement().(FormalParameterElementImpl)
			if value := argumentValueMap[base]; value != nil {
				target := argumentNodeMap[base]
				if target == nil {
					target = node
				}
				if err := checkArgumentType(library.TypeSystem().(TypeSystemImpl), value, parameter.Type().(TypeImpl), target); err != nil {
					return err
				}
			}
		}
	}
	constructor = redirectionResult.Constructor()
	var evaluator _InstanceCreationEvaluator = new_InstanceCreationEvaluator_(evaluationEngine, declaredVariables, library, evaluationEngine.Configuration().ErrorNode(node), constructor, typeArguments, redirectionResult.ArgumentNodeMap(), redirectionResult.ArgumentValueMap(), invocationPositionalValues, invocation)
	if constructor.IsFactory() {
		return evaluator.EvaluateFactoryConstructorCall(arguments)
	} else {
		return evaluator.EvaluateGenerativeConstructorCall()
	}
}

func _InstanceCreationEvaluator__followConstantRedirectionChain(argumentNodeMap *rtOrderedMap[FormalParameterElement, ASTAstNode], argumentValueMap *rtOrderedMap[FormalParameterElement, CDartObjectImpl], constructor InternalConstructorElement, namedNodes *rtOrderedMap[string, ASTAstNode], namedValues *rtOrderedMap[string, CDartObjectImpl], positionalNodes []ASTAstNode, positionalValues []CDartObjectImpl) _RedirectionResult {
	var originalConstructor InternalConstructorElement = constructor
	var constructorsVisited map[InternalConstructorElement]struct{} = map[InternalConstructorElement]struct{}{}
	for {
		var redirectedConstructor InternalConstructorElement = ConstantEvaluationEngine_getConstRedirectedConstructor(constructor)
		if redirectedConstructor == nil {
			break
		} else {
			var constructorBase ConstructorElementImpl = constructor.BaseElement().(ConstructorElementImpl)
			rtSetAdd[InternalConstructorElement](constructorsVisited, constructorBase)
			var redirectedConstructorBase ConstructorElementImpl = redirectedConstructor.BaseElement().(ConstructorElementImpl)
			if rtSetHas[InternalConstructorElement](constructorsVisited, redirectedConstructorBase) {
				break
			}
		}
		constructor = redirectedConstructor
	}
	if constructor == originalConstructor {
		return new_RedirectionResult(argumentNodeMap, argumentValueMap, constructor)
	}
	var resultArgumentValueMap map[FormalParameterElement]CDartObjectImpl = make(map[FormalParameterElement]CDartObjectImpl)
	var resultArgumentNodeMap map[FormalParameterElement]ASTAstNode = make(map[FormalParameterElement]ASTAstNode)
	var positionalIndex int = 0
	for _, parameter := range rtConvSlice[InternalFormalParameterElement, FormalParameterElement](constructor.FormalParameters()) {
		var baseParameter FormalParameterElementImpl = parameter.BaseElement().(FormalParameterElementImpl)
		if parameter.IsPositional() {
			if positionalIndex < len(positionalValues) {
				resultArgumentValueMap[baseParameter] = positionalValues[positionalIndex]
				resultArgumentNodeMap[baseParameter] = positionalNodes[positionalIndex]
			}
			positionalIndex++
		} else {
			{
				_s137 := parameter.Name()
				_ = _s137
				if _s137 != nil {
					var parameterName string = (*_s137)
					{
						_s138 := namedValues.Get(parameterName)
						_ = _s138
						if _s138 != nil {
							var value CDartObjectImpl = _s138
							resultArgumentValueMap[baseParameter] = value
							resultArgumentNodeMap[baseParameter] = namedNodes.Get(parameterName)
						}
					}
				}
			}
		}
	}
	return new_RedirectionResult(rtMapFromGo(resultArgumentNodeMap), rtMapFromGo(resultArgumentValueMap), constructor)
}

type _RedirectionResult interface {
	Constructor() InternalConstructorElement
	ArgumentValueMap() *rtOrderedMap[FormalParameterElement, CDartObjectImpl]
	ArgumentNodeMap() *rtOrderedMap[FormalParameterElement, ASTAstNode]
	SetArgumentValueMap(v *rtOrderedMap[FormalParameterElement, CDartObjectImpl])
	SetArgumentNodeMap(v *rtOrderedMap[FormalParameterElement, ASTAstNode])
	is__RedirectionResult()
}
type _redirectionResultObj struct {
	self               _RedirectionResult
	f_constructor      InternalConstructorElement
	f_argumentValueMap *rtOrderedMap[FormalParameterElement, CDartObjectImpl]
	f_argumentNodeMap  *rtOrderedMap[FormalParameterElement, ASTAstNode]
}

func (this *_redirectionResultObj) is__RedirectionResult() {}
func (this *_redirectionResultObj) Constructor() InternalConstructorElement {
	return this.f_constructor
}
func (this *_redirectionResultObj) ArgumentValueMap() *rtOrderedMap[FormalParameterElement, CDartObjectImpl] {
	return this.f_argumentValueMap
}
func (this *_redirectionResultObj) SetArgumentValueMap(v *rtOrderedMap[FormalParameterElement, CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f_argumentValueMap = v
}
func (this *_redirectionResultObj) ArgumentNodeMap() *rtOrderedMap[FormalParameterElement, ASTAstNode] {
	return this.f_argumentNodeMap
}
func (this *_redirectionResultObj) SetArgumentNodeMap(v *rtOrderedMap[FormalParameterElement, ASTAstNode]) {
	rtAssertMutable(this.self)
	this.f_argumentNodeMap = v
}
func init__RedirectionResult(this *_redirectionResultObj, self _RedirectionResult, argumentNodeMap *rtOrderedMap[FormalParameterElement, ASTAstNode], argumentValueMap *rtOrderedMap[FormalParameterElement, CDartObjectImpl], constructor InternalConstructorElement) {
	this.self = self
	this.f_argumentNodeMap = argumentNodeMap
	this.f_argumentValueMap = argumentValueMap
	this.f_constructor = constructor
}

func new_RedirectionResult(argumentNodeMap *rtOrderedMap[FormalParameterElement, ASTAstNode], argumentValueMap *rtOrderedMap[FormalParameterElement, CDartObjectImpl], constructor InternalConstructorElement) _RedirectionResult {
	o := &_redirectionResultObj{}
	init__RedirectionResult(o, o, argumentNodeMap, argumentValueMap, constructor)
	return o
}

func ext0_isTypeLiteralInConstantPattern(this ASTNamedType) bool {
	var parent ASTAstNode = this.Parent()
	return rtIs[TypeLiteral](parent) && rtIs[ConstantPattern](func() ASTAstNode {
		if _t139 := parent.(TypeLiteral).Parent(); _t139 != nil {
			return _t139.Parent()
		}
		return nil
	}())
}

func RuntimeExtensions_runtimeTypeMatch(this TypeSystemImpl, obj CDartObjectImpl, type_ TypeImpl) bool {
	type_ = type_.ExtensionTypeErasure().(TypeImpl)
	var objType TypeImpl = obj.Type()
	return this.IsSubtypeOf(objType, type_)
}
