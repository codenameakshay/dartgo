// Ported from analyzer/lib/src/dart/constant/constant_verifier.dart (first by tool/portgen, then by hand).

package constant

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	ex "github.com/codenameakshay/dartgo/internal/exhaustive"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"strings"
)

type ConstantVerifier interface {
	RecursiveAstVisitor
	VisitAnnotation(node ASTAnnotation)
	VisitAnonymousMethodInvocation(node AnonymousMethodInvocationImpl)
	VisitConstantPattern(node ConstantPatternImpl)
	VisitConstructorDeclaration(node ConstructorDeclarationImpl)
	VisitConstructorReference(node ConstructorReference)
	VisitDotShorthandConstructorInvocation(node DotShorthandConstructorInvocation)
	VisitEnumConstantDeclaration(node EnumConstantDeclarationImpl)
	VisitFunctionExpression(node FunctionExpressionImpl)
	VisitFunctionReference(node FunctionReference)
	VisitGenericFunctionType(node GenericFunctionType)
	VisitInstanceCreationExpression(node InstanceCreationExpressionImpl)
	VisitListLiteral(node ListLiteral)
	VisitMapPattern(node MapPattern)
	VisitMethodDeclaration(node MethodDeclarationImpl)
	VisitPrimaryConstructorBody(node PrimaryConstructorBodyImpl)
	VisitPrimaryConstructorDeclaration(node PrimaryConstructorDeclarationImpl)
	VisitRecordLiteral(node RecordLiteral)
	VisitRelationalPattern(node RelationalPattern)
	VisitSetOrMapLiteral(node SetOrMapLiteral)
	VisitSwitchExpression(node SwitchExpression)
	VisitSwitchStatement(node SwitchStatement)
	VisitVariableDeclaration(node VariableDeclarationImpl)
	_canBeEqual(constantType TypeImpl, valueType TypeImpl) bool
	_checkForConstWithTypeParameters(type_ TypeAnnotation, locatableDiagnostic LocatableDiagnostic, allowedTypeParameters *rtOrderedSet[TypeParameterElement])
	_evaluateAndReportError(expression ASTExpression, diagnosticCode DiagnosticCode, implicitCastType ...TypeImpl) Constant
	_reportError(error_ CInvalidConstant, defaultDiagnosticCode DiagnosticCode)
	_reportNotPotentialConstants(node ASTAstNode)
	_reportNotPotentialConstantsArguments(argumentList ArgumentList)
	_runtimeTypeMatch(obj CDartObjectImpl, type_ TypeImpl) bool
	_validateConstantArguments(argumentList ArgumentList)
	_validateConstructorInitializers(initializers NodeList[ConstructorInitializerImpl])
	_validateConstructorInvocation(node ASTAstNode, constructor InternalConstructorElement, argumentList ArgumentList)
	_validateDefaultValues(parameters FormalParameterListImpl)
	_validateFieldInitializers(members []ClassMember, constKeyword ASTToken, isEnumDeclaration bool)
	_validatePrimaryFieldInitializers(errorToken ASTToken, isEnumDeclaration bool, members []ClassMember)
	_validateSwitchExhaustiveness(caseNodes []ASTAstNode, constantPatternValues *rtOrderedMap[ConstantPattern, CDartObjectImpl], isSwitchExpression bool, mapPatternKeyValues *rtOrderedMap[ASTExpression, CDartObjectImpl], mustBeExhaustive bool, node ASTAstNode, scrutinee ASTExpression, switchKeyword ASTToken)
	_validateSwitchStatement_nullSafety(node SwitchStatement)
	_withConstantPatternValues(f func(*rtOrderedMap[ASTExpression, CDartObjectImpl], *rtOrderedMap[ConstantPattern, CDartObjectImpl]))
	_diagnosticReporter() DiagnosticReporter
	_typeSystem() TypeSystemImpl
	_currentLibrary() LibraryElementImpl
	_evaluationEngine() ConstantEvaluationEngine
	_diagnosticFactory() DiagnosticFactory
	_exhaustivenessCache() AnalyzerExhaustivenessCache
	_constantPatternValues() *rtOrderedMap[ConstantPattern, CDartObjectImpl]
	_mapPatternKeyValues() *rtOrderedMap[ASTExpression, CDartObjectImpl]
	set_constantPatternValues(v *rtOrderedMap[ConstantPattern, CDartObjectImpl])
	set_mapPatternKeyValues(v *rtOrderedMap[ASTExpression, CDartObjectImpl])
	is_ConstantVerifier()
}
type constantVerifierObj struct {
	self                     ConstantVerifier
	f__diagnosticReporter    DiagnosticReporter
	f__typeSystem            TypeSystemImpl
	f__currentLibrary        LibraryElementImpl
	f__evaluationEngine      ConstantEvaluationEngine
	f__diagnosticFactory     DiagnosticFactory
	f__exhaustivenessCache   AnalyzerExhaustivenessCache
	f__constantPatternValues *rtOrderedMap[ConstantPattern, CDartObjectImpl]
	f__mapPatternKeyValues   *rtOrderedMap[ASTExpression, CDartObjectImpl]
}

func (this *constantVerifierObj) is_ConstantVerifier() {}
func (this *constantVerifierObj) _diagnosticReporter() DiagnosticReporter {
	return this.f__diagnosticReporter
}
func (this *constantVerifierObj) _typeSystem() TypeSystemImpl         { return this.f__typeSystem }
func (this *constantVerifierObj) _currentLibrary() LibraryElementImpl { return this.f__currentLibrary }
func (this *constantVerifierObj) _evaluationEngine() ConstantEvaluationEngine {
	return this.f__evaluationEngine
}
func (this *constantVerifierObj) _diagnosticFactory() DiagnosticFactory {
	return this.f__diagnosticFactory
}
func (this *constantVerifierObj) _exhaustivenessCache() AnalyzerExhaustivenessCache {
	return this.f__exhaustivenessCache
}
func (this *constantVerifierObj) _constantPatternValues() *rtOrderedMap[ConstantPattern, CDartObjectImpl] {
	return this.f__constantPatternValues
}
func (this *constantVerifierObj) set_constantPatternValues(v *rtOrderedMap[ConstantPattern, CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f__constantPatternValues = v
}
func (this *constantVerifierObj) _mapPatternKeyValues() *rtOrderedMap[ASTExpression, CDartObjectImpl] {
	return this.f__mapPatternKeyValues
}
func (this *constantVerifierObj) set_mapPatternKeyValues(v *rtOrderedMap[ASTExpression, CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f__mapPatternKeyValues = v
}
func init_ConstantVerifier(this *constantVerifierObj, self ConstantVerifier, diagnosticReporter DiagnosticReporter, currentLibrary LibraryElementImpl, declaredVariables DeclaredVariables, retainDataForTesting bool) {
	this.self = self
	this.f__diagnosticFactory = NewDiagnosticFactory()
	init_ConstantVerifier_(this, self, diagnosticReporter, currentLibrary, currentLibrary.TypeSystem().(TypeSystemImpl), declaredVariables, NewAnalyzerExhaustivenessCache(currentLibrary.TypeSystem().(TypeSystemImpl), currentLibrary), retainDataForTesting)
}

func NewConstantVerifier(diagnosticReporter DiagnosticReporter, currentLibrary LibraryElementImpl, declaredVariables DeclaredVariables, retainDataForTesting bool) ConstantVerifier {
	o := &constantVerifierObj{}
	init_ConstantVerifier(o, o, diagnosticReporter, currentLibrary, declaredVariables, retainDataForTesting)
	return o
}

func init_ConstantVerifier_(this *constantVerifierObj, self ConstantVerifier, diagnosticReporter DiagnosticReporter, currentLibrary LibraryElementImpl, typeSystem TypeSystemImpl, declaredVariables DeclaredVariables, exhaustivenessCache AnalyzerExhaustivenessCache, retainDataForTesting bool) {
	this.self = self
	this.f__diagnosticFactory = NewDiagnosticFactory()
	this.f__diagnosticReporter = diagnosticReporter
	this.f__currentLibrary = currentLibrary
	this.f__typeSystem = typeSystem
	this.f__exhaustivenessCache = exhaustivenessCache
	this.f__evaluationEngine = NewConstantEvaluationEngine(CNewConstantEvaluationConfiguration(), declaredVariables)
}

func NewConstantVerifier_(diagnosticReporter DiagnosticReporter, currentLibrary LibraryElementImpl, typeSystem TypeSystemImpl, declaredVariables DeclaredVariables, exhaustivenessCache AnalyzerExhaustivenessCache, retainDataForTesting bool) ConstantVerifier {
	o := &constantVerifierObj{}
	init_ConstantVerifier_(o, o, diagnosticReporter, currentLibrary, typeSystem, declaredVariables, exhaustivenessCache, retainDataForTesting)
	return o
}

// olderVisitAnnotation is visitAnnotation up to Dart 3.13, which checked the arguments but did
// not evaluate the constructor call.
func (this *constantVerifierObj) olderVisitAnnotation(node ASTAnnotation) {
	node.VisitChildren(this.self)
	element, ok := node.Element().(ConstructorElement)
	if !ok {
		return
	}
	if !element.IsConst() {
		LiterateDiagnosticReporter_report(this.f__diagnosticReporter, diagnostic.NonConstantAnnotationConstructor.At(node))
		return
	}
	argumentList := node.Arguments()
	if argumentList == nil {
		LiterateDiagnosticReporter_report(this.f__diagnosticReporter, NoAnnotationConstructorArguments.At(node))
		return
	}
	this.self._validateConstantArguments(argumentList)
}

func (this *constantVerifierObj) VisitAnnotation(node ASTAnnotation) {
	if sdkver.Before(3, 14, 0) {
		this.olderVisitAnnotation(node)
		return
	}
	if node.Arguments() != nil {
		if typeArguments := node.TypeArguments(); typeArguments != nil {
			for _, argument := range typeArguments.Arguments().Slice() {
				this.self._checkForConstWithTypeParameters(argument, ConstWithTypeParameters, nil)
			}
		}
	}
	var element Element = node.Element()
	if rtIs[ConstructorElement](element) {
		var argumentList ArgumentList = node.Arguments()
		if argumentList == nil {
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, NoAnnotationConstructorArguments.At(node))
			return
		}
		if !element.(ConstructorElement).IsConst() {
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, ConstWithNonConst.At(sourceRange{node.Name().Offset(), node.End() - node.Name().Offset()}))
			return
		}
		if name, ok := node.Name().(*ast.PrefixedIdentifier); ok && prefixedIsDeferred(name) {
			end := name.End()
			if constructorName := node.ConstructorName(); constructorName != nil {
				end = constructorName.End()
			}
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, diagnostic.ConstDeferredClass.At(sourceRange{name.Offset(), end - name.Offset()}))
		}
		this.self._validateConstructorInvocation(node, element.(InternalConstructorElement), argumentList)
	} else if node.Arguments() == nil {
		// The arguments of an unresolved constructor are not checked.
		node.VisitChildren(this.self)
	}
}

func (this *constantVerifierObj) VisitAnonymousMethodInvocation(node AnonymousMethodInvocationImpl) {
	node.VisitChildren(this.self)
	this.self._validateDefaultValues(rtAsNil[FormalParameterListImpl](node.Parameters()))
}

func (this *constantVerifierObj) VisitConstantPattern(node ConstantPatternImpl) {
	var expression ASTExpressionImpl = node.Expression().(ASTExpressionImpl).UnParenthesized().(ASTExpressionImpl)
	if rtIs[InvalidType](ExpressionImplExtension_typeOrThrow(expression)) {
		return
	}
	var value Constant = this.self._evaluateAndReportError(expression, ConstantPatternWithNonConstantExpression)
	if rtIs[CDartObjectImpl](value) {
		if this.f__currentLibrary.FeatureSet().IsEnabled(Feature_patterns) {
			if _na0 := this.f__constantPatternValues; _na0 != nil {
				_na0.Put(node, value.(CDartObjectImpl))
			}
			if value.(CDartObjectImpl).HasPrimitiveEquality(this.f__currentLibrary.FeatureSet()) {
				var constantType TypeImpl = value.(CDartObjectImpl).Type().(TypeImpl)
				var matchedValueType TypeImpl = rtAsNil[TypeImpl](node.MatchedValueType())
				matchedValueType = func() TypeImpl {
					if _t1 := matchedValueType; _t1 != nil {
						return _t1.ExtensionTypeErasure().(TypeImpl)
					}
					return nil
				}()
				if matchedValueType != nil {
					if !this.self._canBeEqual(constantType, matchedValueType) {
						LiterateDiagnosticReporter_report(this.f__diagnosticReporter, ConstantPatternNeverMatchesValueType.WithArguments()(constantType, matchedValueType).At(node))
						return
					}
				}
			}
		}
		node.VisitChildren(this.self)
	}
}

func (this *constantVerifierObj) VisitConstructorDeclaration(node ConstructorDeclarationImpl) {
	var constKeyword ASTToken = node.ConstKeyword()
	if constKeyword != nil {
		var element ConstructorElementImpl = rtAsNil[ConstructorFragmentImpl](node.DeclaredFragment()).Element().(ConstructorElementImpl)
		if !element.IsCycleFree() && element.IsGenerative() && (!element.IsInRedirectingConstructorCycle() || sdkver.Before(3, 14, 0)) {
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, RecursiveConstantConstructor.AtSourceRange(constructorErrorRange(node)))
		}
		this.self._validateConstructorInitializers(node.Initializers())
		if node.FactoryKeyword() == nil && rtAsNil[ConstructorElementImpl](element.EnclosingElement().(InterfaceElementImpl).PrimaryConstructor()) == nil {
			this.self._validateFieldInitializers(classMembers(node.Parent()), constKeyword, rtIs[EnumElementImpl](element.EnclosingElement().(InterfaceElementImpl)))
		}
	}
	this.self._validateDefaultValues(node.Parameters())
	node.VisitChildren(this.self)
}

func (this *constantVerifierObj) VisitConstructorReference(node ConstructorReference) {
	node.VisitChildren(this.self)
	if node.InConstantContext() || ext0_inConstantExpression(node) {
		this.self._checkForConstWithTypeParameters(node.ConstructorName().Type(), ConstWithTypeParametersConstructorTearoff, nil)
	}
}

func (this *constantVerifierObj) VisitDotShorthandConstructorInvocation(node DotShorthandConstructorInvocation) {
	if node.IsConst() {
		var constructor Element = node.ConstructorName().Element()
		if rtIs[InternalConstructorElement](constructor) {
			this.self._validateConstructorInvocation(node, constructor.(InternalConstructorElement), node.ArgumentList())
		}
	} else {
		node.VisitChildren(this.self)
	}
}

func (this *constantVerifierObj) VisitEnumConstantDeclaration(node EnumConstantDeclarationImpl) {
	node.VisitChildren(this.self)
	var argumentList ArgumentListImpl = func() ArgumentListImpl {
		if _t2 := rtAsNil[EnumConstantArgumentsImpl](node.Arguments()); _t2 != nil {
			return _t2.ArgumentList()
		}
		return nil
	}()
	if argumentList != nil {
		this.self._validateConstantArguments(argumentList)
	}
	var element FieldElementImpl = rtAsNil[FieldFragmentImpl](node.DeclaredFragment()).Element().(FieldElementImpl)
	var result Constant = element.EvaluationResult()
	if rtIs[CInvalidConstant](result) {
		this.self._reportError(result.(CInvalidConstant), nil)
	}
}

func (this *constantVerifierObj) VisitFunctionExpression(node FunctionExpressionImpl) {
	node.VisitChildren(this.self)
	this.self._validateDefaultValues(rtAsNil[FormalParameterListImpl](node.Parameters()))
}

func (this *constantVerifierObj) VisitFunctionReference(node FunctionReference) {
	node.VisitChildren(this.self)
	if node.InConstantContext() || ext0_inConstantExpression(node) {
		var typeArguments TypeArgumentList = node.TypeArguments()
		if typeArguments == nil {
			return
		}
		for _, typeArgument := range typeArguments.Arguments().Slice() {
			this.self._checkForConstWithTypeParameters(typeArgument, ConstWithTypeParametersFunctionTearoff, nil)
		}
	}
}

func (this *constantVerifierObj) VisitGenericFunctionType(node GenericFunctionType) {
	node.VisitChildren(this.self)
	var parent ASTAstNode = node.Parent()
	if (rtIs[AsExpression](parent) || rtIs[IsExpression](parent)) && (parent.(ASTExpression)).InConstantContext() {
		this.self._checkForConstWithTypeParameters(node, ConstWithTypeParameters, nil)
	}
}

func (this *constantVerifierObj) VisitInstanceCreationExpression(node InstanceCreationExpressionImpl) {
	if node.IsConst() {
		var namedType NamedTypeImpl = node.ConstructorName().Type()
		this.self._checkForConstWithTypeParameters(namedType, ConstWithTypeParameters, nil)
		var constructor InternalConstructorElement = rtAsNil[InternalConstructorElement](node.ConstructorName().Element())
		if constructor != nil {
			this.self._validateConstructorInvocation(node, constructor, node.ArgumentList())
		}
	} else {
		node.VisitChildren(this.self)
	}
}

func (this *constantVerifierObj) VisitListLiteral(node ListLiteral) {
	node.VisitChildren(this.self)
	if node.IsConst() {
		var nodeType InterfaceTypeImpl = node.StaticType().(InterfaceTypeImpl)
		var elementType TypeImpl = rtConvSlice[TypeImpl, DartType](nodeType.TypeArguments())[0]
		var verifier _ConstLiteralVerifier = new_ConstLiteralVerifier(this.self, NonConstantListElement, elementType, nil, nil)
		for _, element := range node.Elements().Slice() {
			verifier.Verify(element)
		}
	}
}

func (this *constantVerifierObj) VisitMapPattern(node MapPattern) {
	func() {
		if _t3 := node.TypeArguments(); _t3 != nil {
			_t3.Accept(this.self)
		}
	}()
	var featureSet FeatureSet = this.f__currentLibrary.FeatureSet()
	type uniqueKey struct {
		value CDartObjectImpl
		key   ASTExpression
	}
	var uniqueKeys []uniqueKey
	lookup := func(v CDartObjectImpl) ASTExpression {
		for _, u := range uniqueKeys {
			if b := u.value.IsIdentical2(this.f__typeSystem, v).ToBoolValue(); b != nil && *b {
				return u.key
			}
			if u.value.HasPrimitiveEquality(featureSet) && v.HasPrimitiveEquality(featureSet) && u.value.Equal(v) {
				return u.key
			}
		}
		return nil
	}
	var duplicateKeys *rtOrderedMap[ASTExpression, ASTExpression] = rtNewOrderedMap[ASTExpression, ASTExpression]()
	for _, element := range node.Elements().Slice() {
		element.Accept(this.self)
		if rtIs[MapPatternEntry](element) {
			var key ASTExpression = element.(MapPatternEntry).Key()
			var keyValue Constant = this.self._evaluateAndReportError(key, NonConstantMapPatternKey)
			if rtIs[CDartObjectImpl](keyValue) {
				if _na4 := this.f__mapPatternKeyValues; _na4 != nil {
					_na4.Put(key, keyValue.(CDartObjectImpl))
				}
				var existingKey ASTExpression = lookup(keyValue.(CDartObjectImpl))
				if existingKey != nil {
					duplicateKeys.Put(key, existingKey)
				} else {
					uniqueKeys = append(uniqueKeys, uniqueKey{keyValue.(CDartObjectImpl), key})
				}
			}
		}
	}
	for _, duplicateEntry := range duplicateKeys.Entries() {
		LiterateDiagnosticReporter_report(this.f__diagnosticReporter, this.f__diagnosticFactory.EqualKeysInMapPattern(this.f__diagnosticReporter.Source(), duplicateEntry.Key, duplicateEntry.Value))
	}
}

func (this *constantVerifierObj) VisitMethodDeclaration(node MethodDeclarationImpl) {
	node.VisitChildren(this.self)
	this.self._validateDefaultValues(rtAsNil[FormalParameterListImpl](node.Parameters()))
}

func (this *constantVerifierObj) VisitPrimaryConstructorBody(node PrimaryConstructorBodyImpl) {
	var element ConstructorElementImpl = func() ConstructorElementImpl {
		if _t5 := func() ConstructorFragmentImpl {
			if _t6 := rtAsNil[PrimaryConstructorDeclarationImpl](node.Declaration()); _t6 != nil {
				return rtAsNil[ConstructorFragmentImpl](_t6.DeclaredFragment())
			}
			return nil
		}(); _t5 != nil {
			return _t5.Element().(ConstructorElementImpl)
		}
		return nil
	}()
	if rtIs[ConstructorElementImpl](element) && element.IsConst() {
		this.self._validateConstructorInitializers(node.Initializers())
	}
	node.VisitChildren(this.self)
}

func (this *constantVerifierObj) VisitPrimaryConstructorDeclaration(node PrimaryConstructorDeclarationImpl) {
	node.VisitChildren(this.self)
	var element ConstructorElementImpl = rtAsNil[ConstructorFragmentImpl](node.DeclaredFragment()).Element().(ConstructorElementImpl)
	if element.IsConst() {
		this.self._validatePrimaryFieldInitializers(func() ASTToken {
			if _v7 := node.ConstKeyword(); _v7 != nil {
				return _v7
			}
			return node.TypeName()
		}(), rtIs[EnumElementImpl](element.EnclosingElement().(InterfaceElementImpl)), classMembers(node.Parent()))
	}
	this.self._validateDefaultValues(node.FormalParameters())
}

func (this *constantVerifierObj) VisitRecordLiteral(node RecordLiteral) {
	node.VisitChildren(this.self)
	if node.IsConst() {
		for _, field := range node.Fields().Slice() {
			this.self._evaluateAndReportError(field.FieldExpression(), NonConstantRecordField)
		}
	}
}

func (this *constantVerifierObj) VisitRelationalPattern(node RelationalPattern) {
	node.VisitChildren(this.self)
	this.self._evaluateAndReportError(node.Operand(), NonConstantRelationalPatternExpression)
}

func (this *constantVerifierObj) VisitSetOrMapLiteral(node SetOrMapLiteral) {
	node.VisitChildren(this.self)
	if node.IsSet() {
		if node.IsConst() {
			var nodeType InterfaceTypeImpl = node.StaticType().(InterfaceTypeImpl)
			var elementType TypeImpl = rtConvSlice[TypeImpl, DartType](nodeType.TypeArguments())[0]
			var config _SetVerifierConfig = new_SetVerifierConfig(elementType)
			var verifier _ConstLiteralVerifier = new_ConstLiteralVerifier(this.self, NonConstantSetElement, nil, nil, config)
			for _, element := range node.Elements().Slice() {
				verifier.Verify(element)
			}
			for _, duplicateEntry := range config.DuplicateElements().Entries() {
				LiterateDiagnosticReporter_report(this.f__diagnosticReporter, this.f__diagnosticFactory.EqualElementsInConstSet(this.f__diagnosticReporter.Source(), duplicateEntry.Key, duplicateEntry.Value))
			}
		}
	} else if node.IsMap() {
		if node.IsConst() {
			var nodeType InterfaceTypeImpl = node.StaticType().(InterfaceTypeImpl)
			var keyType TypeImpl = rtConvSlice[TypeImpl, DartType](nodeType.TypeArguments())[0]
			var valueType TypeImpl = rtConvSlice[TypeImpl, DartType](nodeType.TypeArguments())[1]
			var config _MapVerifierConfig = new_MapVerifierConfig(keyType, valueType)
			var verifier _ConstLiteralVerifier = new_ConstLiteralVerifier(this.self, NonConstantMapElement, nil, config, nil)
			for _, entry := range node.Elements().Slice() {
				verifier.Verify(entry)
			}
			for _, duplicateEntry := range config.DuplicateKeys().Entries() {
				LiterateDiagnosticReporter_report(this.f__diagnosticReporter, this.f__diagnosticFactory.EqualKeysInConstMap(this.f__diagnosticReporter.Source(), duplicateEntry.Key, duplicateEntry.Value))
			}
		}
	}
}

func (this *constantVerifierObj) VisitSwitchExpression(node SwitchExpression) {
	this.self._withConstantPatternValues(func(mapPatternKeyValues *rtOrderedMap[ASTExpression, CDartObjectImpl], constantPatternValues *rtOrderedMap[ConstantPattern, CDartObjectImpl]) {
		node.VisitChildren(this.self)
		this.self._validateSwitchExhaustiveness(node.Cases().Nodes(), constantPatternValues, true, mapPatternKeyValues, true, node, node.Expression(), node.SwitchKeyword())
	})
}

func (this *constantVerifierObj) VisitSwitchStatement(node SwitchStatement) {
	this.self._withConstantPatternValues(func(mapPatternKeyValues *rtOrderedMap[ASTExpression, CDartObjectImpl], constantPatternValues *rtOrderedMap[ConstantPattern, CDartObjectImpl]) {
		node.VisitChildren(this.self)
		if this.f__currentLibrary.FeatureSet().IsEnabled(Feature_patterns) {
			this.self._validateSwitchExhaustiveness(node.Members().Nodes(), constantPatternValues, false, mapPatternKeyValues, this.f__typeSystem.IsAlwaysExhaustive(ExpressionExtension_typeOrThrow(node.Expression())), node, node.Expression(), node.SwitchKeyword())
		} else {
			this.self._validateSwitchStatement_nullSafety(node)
		}
	})
}

func (this *constantVerifierObj) VisitVariableDeclaration(node VariableDeclarationImpl) {
	node.VisitChildren(this.self)
	var initializer ASTExpressionImpl = rtAsNil[ASTExpressionImpl](node.Initializer())
	if initializer != nil && (node.IsConst() || node.IsFinal()) {
		var element VariableElementImpl = rtAsNil[VariableFragmentImpl](node.DeclaredFragment()).Element().(VariableElementImpl)
		if rtIs[FieldElementImpl](element) && !element.(FieldElementImpl).IsStatic() {
			var enclosingElement InstanceElementImpl = element.(FieldElementImpl).EnclosingElement().(InstanceElementImpl)
			if rtIs[ClassElementImpl](enclosingElement) && !enclosingElement.(ClassElementImpl).HasGenerativeConstConstructor() {
				return
			}
		}
		var result Constant = element.EvaluationResult()
		if result == nil {
			return
		}
		if rtIs[CInvalidConstant](result) {
			if node.IsConst() {
				this.self._reportError(result.(CInvalidConstant), ConstInitializedWithNonConstantValue)
			} else {
				this.self._reportError(result.(CInvalidConstant), nil)
			}
		}
	}
}

func (this *constantVerifierObj) _canBeEqual(constantType TypeImpl, valueType TypeImpl) bool {
	if rtIs[InterfaceType](constantType) {
		if rtIs[InterfaceTypeImpl](valueType) {
			if constantType.IsDartCoreInt() && valueType.(InterfaceTypeImpl).IsDartCoreDouble() {
				return true
			}
			var valueTypeGreatest TypeImpl = NewPatternGreatestClosureHelper(NeverTypeImpl_instance, this.f__typeSystem.ObjectQuestion()).EliminateToGreatest(valueType.(InterfaceTypeImpl))
			return this.f__typeSystem.IsSubtypeOf(constantType, valueTypeGreatest)
		} else if rtIs[TypeParameterTypeImpl](valueType) {
			var bound TypeImpl = func() TypeImpl {
				if _v8 := valueType.(TypeParameterTypeImpl).PromotedBound(); _v8 != nil {
					return _v8
				}
				return rtAsNil[TypeImpl](valueType.(TypeParameterTypeImpl).Element().(TypeParameterElementImpl).Bound())
			}()
			if bound != nil && !HasTypeParameterReference(bound) {
				var lowestBound TypeImpl = func() TypeImpl {
					if valueType.(TypeParameterTypeImpl).NullabilitySuffix() == NullabilitySuffix_question {
						return this.f__typeSystem.MakeNullable(bound)
					}
					return bound
				}()
				return this.self._canBeEqual(constantType, lowestBound)
			}
		} else if rtIs[FunctionType](valueType) {
			if constantType.IsDartCoreNull() {
				return this.f__typeSystem.IsNullable(valueType)
			}
			return false
		} else if rtIs[RecordType](valueType) {
			if constantType.IsDartCoreNull() {
				return this.f__typeSystem.IsNullable(valueType)
			}
			return false
		}
	}
	return true
}

func (this *constantVerifierObj) _checkForConstWithTypeParameters(type_ TypeAnnotation, locatableDiagnostic LocatableDiagnostic, allowedTypeParameters *rtOrderedSet[TypeParameterElement]) {
	allowedTypeParameters = func() *rtOrderedSet[TypeParameterElement] {
		_m9 := rtNewOrderedSet[TypeParameterElement]()
		if allowedTypeParameters.Items() != nil {
			for _, _x := range allowedTypeParameters.Items() {
				_m9.Add(_x)
			}
		}
		return _m9
	}()
	if rtIs[ASTNamedType](type_) {
		if rtIs[TypeParameterElement](type_.(ASTNamedType).Element()) && !allowedTypeParameters.Has(type_.(ASTNamedType).Element().(TypeParameterElement)) {
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, locatableDiagnostic.At(type_.(ASTNamedType)))
			return
		}
		var typeArguments TypeArgumentList = type_.(ASTNamedType).TypeArguments()
		if typeArguments != nil {
			for _, argument := range typeArguments.Arguments().Slice() {
				this.self._checkForConstWithTypeParameters(argument, locatableDiagnostic, allowedTypeParameters)
			}
		}
	} else if rtIs[GenericFunctionType](type_) {
		var typeParameters TypeParameterList = type_.(GenericFunctionType).TypeParameters()
		if typeParameters != nil {
			for _, tp := range typeParameters.TypeParameters().Slice() {
				if f := tp.DeclaredFragment(); f != nil {
					allowedTypeParameters.Add(f.Element().(TypeParameterElement))
				}
			}
			for _, typeParameter := range typeParameters.TypeParameters().Slice() {
				var bound TypeAnnotation = typeParameter.Bound()
				if bound != nil {
					this.self._checkForConstWithTypeParameters(bound, locatableDiagnostic, allowedTypeParameters)
				}
			}
		}
		var returnType TypeAnnotation = type_.(GenericFunctionType).ReturnType()
		if returnType != nil {
			this.self._checkForConstWithTypeParameters(returnType, locatableDiagnostic, allowedTypeParameters)
		}
		for _, parameter := range type_.(GenericFunctionType).Parameters().Parameters().Slice() {
			if rtIs[RegularFormalParameter](parameter) && parameter.(RegularFormalParameter).FunctionTypedSuffix() == nil {
				var parameterType TypeAnnotation = parameter.(RegularFormalParameter).Type()
				if parameterType != nil {
					this.self._checkForConstWithTypeParameters(parameterType, locatableDiagnostic, allowedTypeParameters)
				}
			}
		}
	} else if record, ok := type_.(RecordTypeAnnotation); ok && !sdkver.Before(3, 14, 0) {
		for _, field := range record.PositionalFields().Slice() {
			this.self._checkForConstWithTypeParameters(field.Type(), locatableDiagnostic, allowedTypeParameters)
		}
		if named := record.NamedFields(); named != nil {
			for _, field := range named.Fields().Slice() {
				this.self._checkForConstWithTypeParameters(field.Type(), locatableDiagnostic, allowedTypeParameters)
			}
		}
	}
}

func (this *constantVerifierObj) _evaluateAndReportError(expression ASTExpression, diagnosticCode DiagnosticCode, implicitCastType ...TypeImpl) Constant {
	var diagnosticListener RecordingDiagnosticListener = NewRecordingDiagnosticListener()
	var subDiagnosticReporter DiagnosticReporter = NewDiagnosticReporter(diagnosticListener, this.f__diagnosticReporter.Source().(Source))
	var constantVisitor ConstantVisitor = NewConstantVisitor(this.f__evaluationEngine, this.f__currentLibrary, subDiagnosticReporter, nil, nil, nil)
	var result Constant = constantVisitor.EvaluateConstant(expression, implicitCastType...)
	if rtIs[CInvalidConstant](result) {
		this.self._reportError(result.(CInvalidConstant), diagnosticCode)
	}
	return result
}

func (this *constantVerifierObj) _reportError(error_ CInvalidConstant, defaultDiagnosticCode DiagnosticCode) {
	if error_.AvoidReporting() {
		return
	}
	var diagnosticCode *diagnostic.Code = error_.LocatableDiagnostic().DiagnosticCode()
	if isCode(diagnosticCode, ConstEvalExtensionMethod) || isCode(diagnosticCode, ConstEvalExtensionTypeMethod) || isCode(diagnosticCode, ConstEvalForElement) || isCode(diagnosticCode, ConstEvalMethodInvocation) || isCode(diagnosticCode, ConstEvalPrimitiveEquality) || isCode(diagnosticCode, ConstEvalPropertyAccess) || isCode(diagnosticCode, ConstEvalThrowsException) || isCode(diagnosticCode, ConstEvalThrowsIdbze) || isCode(diagnosticCode, ConstEvalTypeBoolNumString) || isCode(diagnosticCode, ConstEvalTypeBool) || isCode(diagnosticCode, ConstEvalTypeBoolInt) || isCode(diagnosticCode, ConstEvalTypeInt) || isCode(diagnosticCode, ConstEvalTypeNum) || isCode(diagnosticCode, ConstEvalTypeNumString) || isCode(diagnosticCode, ConstEvalTypeString) || isCode(diagnosticCode, RecursiveCompileTimeConstant) || isCode(diagnosticCode, ConstConstructorFieldTypeMismatch) || isCode(diagnosticCode, ConstConstructorParamTypeMismatch) || isCode(diagnosticCode, ConstTypeParameter) || isCode(diagnosticCode, ConstWithTypeParametersFunctionTearoff) || isCode(diagnosticCode, ConstSpreadExpectedListOrSet) || isCode(diagnosticCode, ConstSpreadExpectedMap) || isCode(diagnosticCode, ExpressionInMap) || isCode(diagnosticCode, VariableTypeMismatch) || isCode(diagnosticCode, NonBoolCondition) || isCode(diagnosticCode, NonConstantDefaultValueFromDeferredLibrary) || isCode(diagnosticCode, NonConstantMapKeyFromDeferredLibrary) || isCode(diagnosticCode, NonConstantMapValueFromDeferredLibrary) || isCode(diagnosticCode, SetElementFromDeferredLibrary) || isCode(diagnosticCode, SpreadExpressionFromDeferredLibrary) || isCode(diagnosticCode, NonConstantCaseExpressionFromDeferredLibrary) || isCode(diagnosticCode, InvalidAnnotationConstantValueFromDeferredLibrary) || isCode(diagnosticCode, IfElementConditionFromDeferredLibrary) || isCode(diagnosticCode, ConstInitializedWithNonConstantValueFromDeferredLibrary) || isCode(diagnosticCode, NonConstantListElementFromDeferredLibrary) || isCode(diagnosticCode, NonConstantRecordFieldFromDeferredLibrary) || isCode(diagnosticCode, ConstInitializedWithNonConstantValueFromDeferredLibrary) || isCode(diagnosticCode, PatternConstantFromDeferredLibrary) || isCode(diagnosticCode, WrongNumberOfTypeArgumentsElement) || isCode(diagnosticCode, WrongNumberOfTypeArgumentsFunction) {
		reportInvalid(this.f__diagnosticReporter, error_)
	} else if defaultDiagnosticCode != nil {
		this.f__diagnosticReporter.AtEvaluated(error_.Offset(), error_.Length(), defaultDiagnosticCode, nil, nil)
	}
}

func (this *constantVerifierObj) _reportNotPotentialConstants(node ASTAstNode) {
	var notPotentiallyConstants []ASTAstNode = GetNotPotentiallyConstants(node, this.f__currentLibrary.FeatureSet())
	if len(notPotentiallyConstants) == 0 {
		return
	}
	for _, notConst := range notPotentiallyConstants {
		LiterateDiagnosticReporter_report(this.f__diagnosticReporter, DiagInvalidConstant.At(notConst))
	}
}

func (this *constantVerifierObj) _reportNotPotentialConstantsArguments(argumentList ArgumentList) {
	for _, argument := range argumentList.Arguments().Slice() {
		this.self._reportNotPotentialConstants(argument.ArgumentExpression())
	}
}

func (this *constantVerifierObj) _runtimeTypeMatch(obj CDartObjectImpl, type_ TypeImpl) bool {
	return RuntimeExtensions_runtimeTypeMatch(this.f__currentLibrary.TypeSystem().(TypeSystemImpl), obj, type_)
}

func (this *constantVerifierObj) _validateConstantArguments(argumentList ArgumentList) {
	for _, argument := range argumentList.Arguments().Slice() {
		var realArgument ASTExpression = argument.ArgumentExpression()
		this.self._evaluateAndReportError(realArgument, ConstWithNonConstantArgument)
	}
}

func (this *constantVerifierObj) _validateConstructorInitializers(initializers NodeList[ConstructorInitializerImpl]) {
	for _, initializer := range initializers.Slice() {
		if rtIs[AssertInitializer](initializer) {
			this.self._reportNotPotentialConstants(initializer.(AssertInitializer).Condition())
			var message ASTExpression = initializer.(AssertInitializer).Message()
			if message != nil {
				this.self._reportNotPotentialConstants(message)
			}
		} else if rtIs[ConstructorFieldInitializer](initializer) {
			this.self._reportNotPotentialConstants(initializer.(ConstructorFieldInitializer).Expression())
		} else if rtIs[RedirectingConstructorInvocation](initializer) {
			this.self._reportNotPotentialConstantsArguments(initializer.(RedirectingConstructorInvocation).ArgumentList())
		} else if rtIs[SuperConstructorInvocation](initializer) {
			this.self._reportNotPotentialConstantsArguments(initializer.(SuperConstructorInvocation).ArgumentList())
		}
	}
}

func (this *constantVerifierObj) _validateConstructorInvocation(node ASTAstNode, constructor InternalConstructorElement, argumentList ArgumentList) {
	var constantVisitor ConstantVisitor = NewConstantVisitor(this.f__evaluationEngine, this.f__currentLibrary, this.f__diagnosticReporter, nil, nil, nil)
	var result Constant = this.f__evaluationEngine.EvaluateAndFormatErrorsInConstructorCall(this.f__currentLibrary, node, rtConvSlice[TypeImpl, DartType](constructor.ReturnType().(InterfaceTypeImpl).TypeArguments()), argumentList.Arguments().Slice(), constructor, constantVisitor, nil)
	switch tsv := any(result).(type) {
	case CInvalidConstant:
		_ = tsv
		if !result.(CInvalidConstant).AvoidReporting() {
			reportInvalid(this.f__diagnosticReporter, result.(CInvalidConstant))
		}
	case CDartObjectImpl:
		_ = tsv
		argumentList.Accept(this.self)
	}
}

func (this *constantVerifierObj) _validateDefaultValues(parameters FormalParameterListImpl) {
	if parameters == nil {
		return
	}
	for _, parameter := range parameters.Parameters().Slice() {
		{
			_s11 := rtAsNil[FormalParameterDefaultClauseImpl](parameter.DefaultClause())
			_ = _s11
			if _s11 != nil {
				var defaultClause FormalParameterDefaultClauseImpl = _s11
				var defaultValue ASTExpressionImpl = defaultClause.Value().(ASTExpressionImpl)
				var element FormalParameterElementImpl = rtAsNil[FormalParameterFragmentImpl](parameter.DeclaredFragment()).Element().(FormalParameterElementImpl)
				var result Constant
				if rtIs[InvalidType](ExpressionImplExtension_typeOrThrow(defaultValue)) {
				} else {
					var implicitCast []TypeImpl
					if !sdkver.Before(3, 14, 0) {
						implicitCast = []TypeImpl{element.Type().(TypeImpl)}
					}
					result = this.self._evaluateAndReportError(defaultValue, NonConstantDefaultValue, implicitCast...)
				}
				markChangedDefault(element, result)
				element.SetEvaluationResult(result)
			}
		}
	}
}

func (this *constantVerifierObj) _validateFieldInitializers(members []ClassMember, constKeyword ASTToken, isEnumDeclaration bool) {
	for _, member := range members {
		if rtIs[FieldDeclaration](member) && !member.(FieldDeclaration).IsStatic() {
			for _, variableDeclaration := range member.(FieldDeclaration).Fields().Variables().Slice() {
				if isEnumDeclaration && variableDeclaration.Name().Lexeme() == "values" {
					continue
				}
				var initializer ASTExpression = variableDeclaration.Initializer()
				if initializer != nil {
					var subDiagnosticReporter DiagnosticReporter = NewDiagnosticReporter(nil, this.f__diagnosticReporter.Source().(Source))
					var result Constant = rtAsNil[Constant](initializer.Accept(NewConstantVisitor(this.f__evaluationEngine, this.f__currentLibrary, subDiagnosticReporter, nil, nil, nil)))
					if !(rtIs[CDartObjectImpl](result)) {
						LiterateDiagnosticReporter_report(this.f__diagnosticReporter, ConstConstructorWithFieldInitializedByNonConst.WithArguments()(variableDeclaration.Name().Lexeme()).At(constKeyword))
					}
				}
			}
		}
	}
}

func (this *constantVerifierObj) _validatePrimaryFieldInitializers(errorToken ASTToken, isEnumDeclaration bool, members []ClassMember) {
	for _, member := range members {
		if rtIs[FieldDeclaration](member) && !member.(FieldDeclaration).IsStatic() {
			for _, variableDeclaration := range member.(FieldDeclaration).Fields().Variables().Slice() {
				if isEnumDeclaration && variableDeclaration.Name().Lexeme() == "values" {
					continue
				}
				var initializer ASTExpression = variableDeclaration.Initializer()
				if initializer == nil {
					continue
				}
				var notPotentiallyConstants []ASTAstNode = GetNotPotentiallyConstants(initializer, this.f__currentLibrary.FeatureSet())
				if len(notPotentiallyConstants) > 0 {
					LiterateDiagnosticReporter_report(this.f__diagnosticReporter, ConstConstructorWithFieldInitializedByNonConst.WithArguments()(variableDeclaration.Name().Lexeme()).At(errorToken))
				}
			}
		}
	}
}

func (this *constantVerifierObj) _validateSwitchExhaustiveness(caseNodes []ASTAstNode, constantPatternValues *rtOrderedMap[ConstantPattern, CDartObjectImpl], isSwitchExpression bool, mapPatternKeyValues *rtOrderedMap[ASTExpression, CDartObjectImpl], mustBeExhaustive bool, node ASTAstNode, scrutinee ASTExpression, switchKeyword ASTToken) {
	scrutineeType := ExpressionExtension_typeOrThrow(scrutinee)
	scrutineeTypeEx := this.f__exhaustivenessCache.GetStaticType(scrutineeType)
	var caseNodesWithSpace []ast.Node
	var caseIsGuarded []bool
	var caseSpaces []*ex.Space
	var defaultNode *ast.SwitchDefault
	patternConverter := NewPatternConverter(this.f__exhaustivenessCache, constantPatternValues, this.f__currentLibrary.FeatureSet(), this.f__currentLibrary.LanguageVersion().Effective(), mapPatternKeyValues)
	if _, ok := scrutineeType.(InvalidType); ok {
		patternConverter.hasInvalidType = true
	}
	for _, caseNode := range caseNodes {
		var guarded *ast.GuardedPattern
		switch c := caseNode.(type) {
		case *ast.SwitchCase:
			continue
		case *ast.SwitchDefault:
			defaultNode = c
			continue
		case *ast.SwitchExpressionCase:
			guarded = c.GuardedPattern()
		case *ast.SwitchPatternCase:
			guarded = c.GuardedPattern()
		default:
			panic("unexpected case node")
		}
		caseNodesWithSpace = append(caseNodesWithSpace, caseNode)
		caseIsGuarded = append(caseIsGuarded, guarded.WhenClause() != nil)
		caseSpaces = append(caseSpaces, patternConverter.CreateRootSpace(scrutineeTypeEx, guarded.Pattern()))
	}
	reportNonExhaustive := mustBeExhaustive && defaultNode == nil
	if patternConverter.HasInvalidType() {
		return
	}
	var caseUnreachabilities []*ex.CaseUnreachability
	nonExhaustiveness := ex.ComputeExhaustiveness(this.f__exhaustivenessCache, scrutineeTypeEx, caseIsGuarded, caseSpaces, &caseUnreachabilities)
	for _, u := range caseUnreachabilities {
		var errorToken *scanner.Token
		switch c := caseNodesWithSpace[u.Index].(type) {
		case *ast.SwitchExpressionCase:
			errorToken = c.Arrow()
		case *ast.SwitchPatternCase:
			errorToken = c.Keyword()
		}
		LiterateDiagnosticReporter_report(this.f__diagnosticReporter, UnreachableSwitchCase.At(errorToken))
	}
	if nonExhaustiveness != nil {
		if !reportNonExhaustive {
			return
		}
		witness := nonExhaustiveness.Witnesses[0]
		errorBuffer := ex.NewSimpleDartBuffer()
		witness.ToDart(errorBuffer, false)
		correctionTextBuffer := ex.NewSimpleDartBuffer()
		witness.ToDart(correctionTextBuffer, true)
		valueType := nonExhaustiveness.ValueType
		private := valueType.IsPrivate()
		if !private {
			private = true
			for _, w := range nonExhaustiveness.Witnesses {
				if !strings.Contains(w.AsWitness(), "._") {
					private = false
					break
				}
			}
		}
		if valueType.IsEnumSubtype() && valueType.LibraryUri() != rtStr(this.f__currentLibrary.Uri()) && private {
			code := NonExhaustiveSwitchStatementPrivate
			if isSwitchExpression {
				code = NonExhaustiveSwitchExpressionPrivate
			}
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, code.WithArguments()(scrutineeType).At(switchKeyword))
		} else {
			code := NonExhaustiveSwitchStatement
			if isSwitchExpression {
				code = NonExhaustiveSwitchExpression
			}
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, code.WithArguments()(correctionTextBuffer.String(), scrutineeType, errorBuffer.String()).At(switchKeyword))
		}
	} else if defaultNode != nil && mustBeExhaustive {
		LiterateDiagnosticReporter_report(this.f__diagnosticReporter, UnreachableSwitchDefault.At(defaultNode.Keyword()))
	}
}

func (this *constantVerifierObj) _validateSwitchStatement_nullSafety(node SwitchStatement) {
	var validateExpression func(expression ASTExpression)
	validateExpression = func(expression ASTExpression) {
		var expressionValue Constant = this.self._evaluateAndReportError(expression, NonConstantCaseExpression)
		if !(rtIs[CDartObjectImpl](expressionValue)) {
			return
		}
		var featureSet FeatureSet = this.f__currentLibrary.FeatureSet()
		if !featureSet.IsEnabled(Feature_patterns) {
			var expressionType TypeImpl = expressionValue.(CDartObjectImpl).Type().(TypeImpl)
			if !expressionValue.(CDartObjectImpl).HasPrimitiveEquality(featureSet) {
				LiterateDiagnosticReporter_report(this.f__diagnosticReporter, CaseExpressionTypeImplementsEquals.WithArguments()(expressionType).At(expression))
			}
		}
	}
	_ = validateExpression
	for _, switchMember := range node.Members().Slice() {
		if rtIs[SwitchCase](switchMember) {
			validateExpression(switchMember.(SwitchCase).Expression())
		} else if rtIs[SwitchPatternCase](switchMember) {
			if this.f__currentLibrary.FeatureSet().IsEnabled(Feature_patterns) {
				switchMember.(SwitchPatternCase).Accept(this.self)
			} else {
				var pattern DartPattern = switchMember.(SwitchPatternCase).GuardedPattern().Pattern()
				if rtIs[ConstantPattern](pattern) {
					validateExpression(pattern.(ConstantPattern).Expression().UnParenthesized())
				}
			}
		}
	}
}

func (this *constantVerifierObj) _withConstantPatternValues(f func(*rtOrderedMap[ASTExpression, CDartObjectImpl], *rtOrderedMap[ConstantPattern, CDartObjectImpl])) {
	var previousMapKeyValues *rtOrderedMap[ASTExpression, CDartObjectImpl] = this.f__mapPatternKeyValues
	var previousConstantPatternValues *rtOrderedMap[ConstantPattern, CDartObjectImpl] = this.f__constantPatternValues
	var mapKeyValues *rtOrderedMap[ASTExpression, CDartObjectImpl] = func() *rtOrderedMap[ASTExpression, CDartObjectImpl] {
		_v15 := rtNewOrderedMap[ASTExpression, CDartObjectImpl]()
		this.f__mapPatternKeyValues = _v15
		return _v15
	}()
	var constantValues *rtOrderedMap[ConstantPattern, CDartObjectImpl] = func() *rtOrderedMap[ConstantPattern, CDartObjectImpl] {
		_v16 := rtNewOrderedMap[ConstantPattern, CDartObjectImpl]()
		this.f__constantPatternValues = _v16
		return _v16
	}()
	f(mapKeyValues, constantValues)
	this.f__mapPatternKeyValues = previousMapKeyValues
	this.f__constantPatternValues = previousConstantPatternValues
}

type _ConstLiteralVerifier interface {
	Verify(element CollectionElement) bool
	_reportNotPotentialConstants(node ASTAstNode) bool
	_validateListExpression(listElementType TypeImpl, expression ASTExpression, value CDartObjectImpl) bool
	_validateListOrSetSpread(element SpreadElement, value CDartObjectImpl) bool
	_validateMapLiteralEntry(entry MapLiteralEntry) bool
	_validateMapSpread(config _MapVerifierConfig, element SpreadElement, value CDartObjectImpl) bool
	_validateSetExpression(config _SetVerifierConfig, expression ASTExpression, value CDartObjectImpl) bool
	Verifier() ConstantVerifier
	DiagnosticCode() DiagnosticCode
	ListElementType() TypeImpl
	SetConfig() _SetVerifierConfig
	MapConfig() _MapVerifierConfig
	is__ConstLiteralVerifier()
}
type _constLiteralVerifierObj struct {
	self              _ConstLiteralVerifier
	f_verifier        ConstantVerifier
	f_diagnosticCode  DiagnosticCode
	f_listElementType TypeImpl
	f_setConfig       _SetVerifierConfig
	f_mapConfig       _MapVerifierConfig
}

func (this *_constLiteralVerifierObj) is__ConstLiteralVerifier()      {}
func (this *_constLiteralVerifierObj) Verifier() ConstantVerifier     { return this.f_verifier }
func (this *_constLiteralVerifierObj) DiagnosticCode() DiagnosticCode { return this.f_diagnosticCode }
func (this *_constLiteralVerifierObj) ListElementType() TypeImpl      { return this.f_listElementType }
func (this *_constLiteralVerifierObj) SetConfig() _SetVerifierConfig  { return this.f_setConfig }
func (this *_constLiteralVerifierObj) MapConfig() _MapVerifierConfig  { return this.f_mapConfig }
func init__ConstLiteralVerifier(this *_constLiteralVerifierObj, self _ConstLiteralVerifier, verifier ConstantVerifier, diagnosticCode DiagnosticCode, listElementType TypeImpl, mapConfig _MapVerifierConfig, setConfig _SetVerifierConfig) {
	this.self = self
	this.f_verifier = verifier
	this.f_diagnosticCode = diagnosticCode
	this.f_listElementType = listElementType
	this.f_mapConfig = mapConfig
	this.f_setConfig = setConfig
}

func new_ConstLiteralVerifier(verifier ConstantVerifier, diagnosticCode DiagnosticCode, listElementType TypeImpl, mapConfig _MapVerifierConfig, setConfig _SetVerifierConfig) _ConstLiteralVerifier {
	o := &_constLiteralVerifierObj{}
	init__ConstLiteralVerifier(o, o, verifier, diagnosticCode, listElementType, mapConfig, setConfig)
	return o
}

func (this *_constLiteralVerifierObj) Verify(element CollectionElement) bool {
	if rtIs[ASTExpression](element) {
		var value Constant = this.f_verifier._evaluateAndReportError(element.(ASTExpression), this.f_diagnosticCode)
		if !(rtIs[CDartObjectImpl](value)) {
			return false
		}
		var listElementType TypeImpl = this.self.ListElementType()
		if listElementType != nil {
			return this.self._validateListExpression(listElementType, element.(ASTExpression), value.(CDartObjectImpl))
		}
		var setConfig _SetVerifierConfig = this.self.SetConfig()
		if setConfig != nil {
			return this.self._validateSetExpression(setConfig, element.(ASTExpression), value.(CDartObjectImpl))
		}
		return true
	} else if rtIs[ForElement](element) {
		LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), ConstEvalForElement.At(element.(ForElement)))
		return false
	} else if rtIs[IfElement](element) {
		var conditionConstant Constant = this.f_verifier._evaluateAndReportError(element.(IfElement).Expression(), this.f_diagnosticCode)
		if !(rtIs[CDartObjectImpl](conditionConstant)) {
			return false
		}
		if !conditionConstant.(CDartObjectImpl).IsBool() {
			return false
		}
		var conditionValue *bool = conditionConstant.(CDartObjectImpl).ToBoolValue()
		var thenValid bool = true
		var elseValid bool = true
		var thenElement CollectionElement = element.(IfElement).ThenElement()
		var elseElement CollectionElement = element.(IfElement).ElseElement()
		if conditionValue == nil {
			thenValid = this.self._reportNotPotentialConstants(thenElement)
			if elseElement != nil {
				elseValid = this.self._reportNotPotentialConstants(elseElement)
			}
			return thenValid && elseValid
		}
		if *conditionValue {
			thenValid = this.self.Verify(thenElement)
			if elseElement != nil {
				elseValid = this.self._reportNotPotentialConstants(elseElement)
			}
		} else {
			thenValid = this.self._reportNotPotentialConstants(thenElement)
			if elseElement != nil {
				elseValid = this.self.Verify(elseElement)
			}
		}
		return thenValid && elseValid
	} else if rtIs[MapLiteralEntry](element) {
		return this.self._validateMapLiteralEntry(element.(MapLiteralEntry))
	} else if rtIs[SpreadElement](element) {
		var value Constant = this.f_verifier._evaluateAndReportError(element.(SpreadElement).Expression(), this.f_diagnosticCode)
		if !(rtIs[CDartObjectImpl](value)) {
			return false
		}
		if this.f_listElementType != nil || this.f_setConfig != nil {
			return this.self._validateListOrSetSpread(element.(SpreadElement), value.(CDartObjectImpl))
		}
		var mapConfig _MapVerifierConfig = this.self.MapConfig()
		if mapConfig != nil {
			return this.self._validateMapSpread(mapConfig, element.(SpreadElement), value.(CDartObjectImpl))
		}
		return true
	} else if rtIs[NullAwareElement](element) {
		var value Constant = this.f_verifier._evaluateAndReportError(element.(NullAwareElement).Value(), this.f_diagnosticCode)
		if !(rtIs[CDartObjectImpl](value)) {
			return false
		}
		var listElementType TypeImpl = this.self.ListElementType()
		if listElementType != nil {
			return this.self._validateListExpression(this.f_verifier._typeSystem().MakeNullable(listElementType), element.(NullAwareElement).Value(), value.(CDartObjectImpl))
		}
		var setConfig _SetVerifierConfig = this.self.SetConfig()
		if setConfig != nil && !value.(CDartObjectImpl).Type().(TypeImpl).IsDartCoreNull() {
			return this.self._validateSetExpression(setConfig, element.(NullAwareElement).Value(), value.(CDartObjectImpl))
		}
		return true
	}
	panic("Unhandled type of collection element: " + rtStr(rtTypeOf(element)))
}

func (this *_constLiteralVerifierObj) _reportNotPotentialConstants(node ASTAstNode) bool {
	var notPotentiallyConstants []ASTAstNode = GetNotPotentiallyConstants(node, this.f_verifier._currentLibrary().FeatureSet())
	if len(notPotentiallyConstants) == 0 {
		return true
	}
	for _, notConst := range notPotentiallyConstants {
		var diagnosticCode LocatableDiagnostic
		if this.f_listElementType != nil {
			diagnosticCode = NonConstantListElement
		} else if this.f_mapConfig != nil {
			diagnosticCode = NonConstantMapElement
			for parent := notConst; parent != nil; parent = parent.Parent() {
				if rtIs[MapLiteralEntry](parent) {
					if parent.(MapLiteralEntry).Key() == notConst {
						diagnosticCode = NonConstantMapKey
					} else {
						diagnosticCode = NonConstantMapValue
					}
					break
				}
			}
		} else if this.f_setConfig != nil {
			diagnosticCode = NonConstantSetElement
		} else {
			panic("UnimplementedError")
		}
		LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), diagnosticCode.At(notConst))
	}
	return false
}

func (this *_constLiteralVerifierObj) _validateListExpression(listElementType TypeImpl, expression ASTExpression, value CDartObjectImpl) bool {
	if !this.f_verifier._runtimeTypeMatch(value, listElementType) {
		if this.f_verifier._runtimeTypeMatch(value, this.f_verifier._typeSystem().MakeNullable(listElementType)) {
			LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), ListElementTypeNotAssignableNullability.WithArguments()(value.Type().(TypeImpl), listElementType).At(expression))
		} else {
			LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), ListElementTypeNotAssignable.WithArguments()(value.Type().(TypeImpl), listElementType).At(expression))
		}
		return false
	}
	return true
}

func (this *_constLiteralVerifierObj) _validateListOrSetSpread(element SpreadElement, value CDartObjectImpl) bool {
	listValue := value.ToListValue()
	var iterableValue []CDartObjectImpl = listValue
	if iterableValue == nil {
		if setValue := value.ToSetValueRt(); setValue != nil {
			iterableValue = setValue.Items()
		}
	}
	if iterableValue == nil {
		if value.IsNull() && element.IsNullAware() {
			return true
		}
		LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), ConstSpreadExpectedListOrSet.At(element.Expression()))
		return false
	}
	var setConfig _SetVerifierConfig = this.self.SetConfig()
	if setConfig == nil {
		return true
	}
	if listValue != nil {
		var featureSet FeatureSet = this.f_verifier._currentLibrary().FeatureSet()
		if !rtEvery(listValue, func(e CDartObjectImpl) bool {
			return e.HasPrimitiveEquality(featureSet)
		}) {
			LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), ConstSetElementNotPrimitiveEquality.WithArguments()(value.Type().(TypeImpl)).At(element))
			return false
		}
	}
	for _, item := range iterableValue {
		var expression ASTExpression = element.Expression()
		var existingValue ASTExpression = setConfig.UniqueValues().Get(item)
		if existingValue != nil {
			setConfig.DuplicateElements().Put(expression, existingValue)
		} else {
			setConfig.UniqueValues().Put(item, expression)
		}
	}
	return true
}

func (this *_constLiteralVerifierObj) _validateMapLiteralEntry(entry MapLiteralEntry) bool {
	var config _MapVerifierConfig = this.f_mapConfig
	if config == nil {
		return false
	}
	var keyExpression ASTExpression = entry.Key()
	var valueExpression ASTExpression = entry.Value()
	var isKeyNullAware bool = entry.KeyQuestion() != nil
	var isValueNullAware bool = entry.ValueQuestion() != nil
	var keyValue Constant = this.f_verifier._evaluateAndReportError(keyExpression, NonConstantMapKey)
	var valueValue Constant = this.f_verifier._evaluateAndReportError(valueExpression, NonConstantMapValue)
	if rtIs[CDartObjectImpl](keyValue) {
		var keyType TypeImpl = keyValue.(CDartObjectImpl).Type().(TypeImpl)
		var expectedKeyType TypeImpl = config.KeyType()
		if isKeyNullAware {
			expectedKeyType = this.f_verifier._typeSystem().MakeNullable(expectedKeyType)
		}
		if !this.f_verifier._runtimeTypeMatch(keyValue.(CDartObjectImpl), expectedKeyType) {
			if !isKeyNullAware && this.f_verifier._runtimeTypeMatch(keyValue.(CDartObjectImpl), this.f_verifier._typeSystem().MakeNullable(expectedKeyType)) {
				LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), MapKeyTypeNotAssignableNullability.WithArguments()(keyType, expectedKeyType).At(keyExpression))
			} else {
				LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), MapKeyTypeNotAssignable.WithArguments()(keyType, expectedKeyType).At(keyExpression))
			}
		}
		var featureSet FeatureSet = this.f_verifier._currentLibrary().FeatureSet()
		if !keyValue.(CDartObjectImpl).HasPrimitiveEquality(featureSet) {
			LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), ConstMapKeyNotPrimitiveEquality.WithArguments()(keyType).At(keyExpression))
		}
		if (!isKeyNullAware || !keyValue.(CDartObjectImpl).Type().(TypeImpl).IsDartCoreNull()) && (!isValueNullAware || rtIs[CDartObjectImpl](valueValue) && !valueValue.(CDartObjectImpl).Type().(TypeImpl).IsDartCoreNull()) {
			var existingKey ASTExpression = config.UniqueKeys().Get(keyValue.(CDartObjectImpl))
			if existingKey != nil {
				config.DuplicateKeys().Put(keyExpression, existingKey)
			} else {
				config.UniqueKeys().Put(keyValue.(CDartObjectImpl), keyExpression)
			}
		}
	}
	var expectedValueType TypeImpl = config.ValueType()
	if isValueNullAware {
		expectedValueType = this.f_verifier._typeSystem().MakeNullable(expectedValueType)
	}
	if rtIs[CDartObjectImpl](valueValue) {
		if !this.f_verifier._runtimeTypeMatch(valueValue.(CDartObjectImpl), expectedValueType) {
			if !isValueNullAware && this.f_verifier._runtimeTypeMatch(valueValue.(CDartObjectImpl), this.f_verifier._typeSystem().MakeNullable(expectedValueType)) {
				LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), MapValueTypeNotAssignableNullability.WithArguments()(valueValue.(CDartObjectImpl).Type().(TypeImpl), expectedValueType).At(valueExpression))
			} else {
				LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), MapValueTypeNotAssignable.WithArguments()(valueValue.(CDartObjectImpl).Type().(TypeImpl), expectedValueType).At(valueExpression))
			}
		}
	}
	return true
}

func (this *_constLiteralVerifierObj) _validateMapSpread(config _MapVerifierConfig, element SpreadElement, value CDartObjectImpl) bool {
	if value.IsNull() && element.IsNullAware() {
		return true
	}
	if map_ := value.ToMapValue(); map_ != nil {
		for _, keyValue := range map_.Keys() {
			var existingKey ASTExpression = config.UniqueKeys().Get(keyValue)
			if existingKey != nil {
				config.DuplicateKeys().Put(element.Expression(), existingKey)
			} else {
				config.UniqueKeys().Put(keyValue, element.Expression())
			}
		}
		return true
	}
	LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), ConstSpreadExpectedMap.At(element.Expression()))
	return false
}

func (this *_constLiteralVerifierObj) _validateSetExpression(config _SetVerifierConfig, expression ASTExpression, value CDartObjectImpl) bool {
	if !this.f_verifier._runtimeTypeMatch(value, config.ElementType()) {
		if this.f_verifier._runtimeTypeMatch(value, this.f_verifier._typeSystem().MakeNullable(config.ElementType())) {
			LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), SetElementTypeNotAssignableNullability.WithArguments()(value.Type().(TypeImpl), config.ElementType()).At(expression))
		} else {
			LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), SetElementTypeNotAssignable.WithArguments()(value.Type().(TypeImpl), config.ElementType()).At(expression))
		}
		return false
	}
	var featureSet FeatureSet = this.f_verifier._currentLibrary().FeatureSet()
	if !value.HasPrimitiveEquality(featureSet) {
		LiterateDiagnosticReporter_report(this.f_verifier._diagnosticReporter(), ConstSetElementNotPrimitiveEquality.WithArguments()(value.Type().(TypeImpl)).At(expression))
		return false
	}
	var existingValue ASTExpression = config.UniqueValues().Get(value)
	if existingValue != nil {
		config.DuplicateElements().Put(expression, existingValue)
	} else {
		config.UniqueValues().Put(value, expression)
	}
	return true
}

type _MapVerifierConfig interface {
	KeyType() TypeImpl
	ValueType() TypeImpl
	UniqueKeys() *rtHashMap[DartObject, ASTExpression]
	DuplicateKeys() *rtOrderedMap[ASTExpression, ASTExpression]
	SetUniqueKeys(v *rtHashMap[DartObject, ASTExpression])
	SetDuplicateKeys(v *rtOrderedMap[ASTExpression, ASTExpression])
	is__MapVerifierConfig()
}
type _mapVerifierConfigObj struct {
	self            _MapVerifierConfig
	f_keyType       TypeImpl
	f_valueType     TypeImpl
	f_uniqueKeys    *rtHashMap[DartObject, ASTExpression]
	f_duplicateKeys *rtOrderedMap[ASTExpression, ASTExpression]
}

func (this *_mapVerifierConfigObj) is__MapVerifierConfig() {}
func (this *_mapVerifierConfigObj) KeyType() TypeImpl      { return this.f_keyType }
func (this *_mapVerifierConfigObj) ValueType() TypeImpl    { return this.f_valueType }
func (this *_mapVerifierConfigObj) UniqueKeys() *rtHashMap[DartObject, ASTExpression] {
	return this.f_uniqueKeys
}
func (this *_mapVerifierConfigObj) SetUniqueKeys(v *rtHashMap[DartObject, ASTExpression]) {
	rtAssertMutable(this.self)
	this.f_uniqueKeys = v
}
func (this *_mapVerifierConfigObj) DuplicateKeys() *rtOrderedMap[ASTExpression, ASTExpression] {
	return this.f_duplicateKeys
}
func (this *_mapVerifierConfigObj) SetDuplicateKeys(v *rtOrderedMap[ASTExpression, ASTExpression]) {
	rtAssertMutable(this.self)
	this.f_duplicateKeys = v
}
func init__MapVerifierConfig(this *_mapVerifierConfigObj, self _MapVerifierConfig, keyType TypeImpl, valueType TypeImpl) {
	this.self = self
	this.f_uniqueKeys = rtNewHashMap[DartObject, ASTExpression]()
	this.f_duplicateKeys = rtNewOrderedMap[ASTExpression, ASTExpression]()
	this.f_keyType = keyType
	this.f_valueType = valueType
}

func new_MapVerifierConfig(keyType TypeImpl, valueType TypeImpl) _MapVerifierConfig {
	o := &_mapVerifierConfigObj{}
	init__MapVerifierConfig(o, o, keyType, valueType)
	return o
}

type _SetVerifierConfig interface {
	ElementType() TypeImpl
	UniqueValues() *rtHashMap[DartObject, ASTExpression]
	DuplicateElements() *rtOrderedMap[ASTExpression, ASTExpression]
	SetUniqueValues(v *rtHashMap[DartObject, ASTExpression])
	SetDuplicateElements(v *rtOrderedMap[ASTExpression, ASTExpression])
	is__SetVerifierConfig()
}
type _setVerifierConfigObj struct {
	self                _SetVerifierConfig
	f_elementType       TypeImpl
	f_uniqueValues      *rtHashMap[DartObject, ASTExpression]
	f_duplicateElements *rtOrderedMap[ASTExpression, ASTExpression]
}

func (this *_setVerifierConfigObj) is__SetVerifierConfig() {}
func (this *_setVerifierConfigObj) ElementType() TypeImpl  { return this.f_elementType }
func (this *_setVerifierConfigObj) UniqueValues() *rtHashMap[DartObject, ASTExpression] {
	return this.f_uniqueValues
}
func (this *_setVerifierConfigObj) SetUniqueValues(v *rtHashMap[DartObject, ASTExpression]) {
	rtAssertMutable(this.self)
	this.f_uniqueValues = v
}
func (this *_setVerifierConfigObj) DuplicateElements() *rtOrderedMap[ASTExpression, ASTExpression] {
	return this.f_duplicateElements
}
func (this *_setVerifierConfigObj) SetDuplicateElements(v *rtOrderedMap[ASTExpression, ASTExpression]) {
	rtAssertMutable(this.self)
	this.f_duplicateElements = v
}
func init__SetVerifierConfig(this *_setVerifierConfigObj, self _SetVerifierConfig, elementType TypeImpl) {
	this.self = self
	this.f_uniqueValues = rtNewHashMap[DartObject, ASTExpression]()
	this.f_duplicateElements = rtNewOrderedMap[ASTExpression, ASTExpression]()
	this.f_elementType = elementType
}

func new_SetVerifierConfig(elementType TypeImpl) _SetVerifierConfig {
	o := &_setVerifierConfigObj{}
	init__SetVerifierConfig(o, o, elementType)
	return o
}

func ext0_inConstantExpression(this ASTExpression) bool {
	var child ASTAstNode = this
	var parent ASTAstNode = child.Parent()
	for parent != nil {
		if rtIs[FormalParameterDefaultClause](parent) && child == parent.(FormalParameterDefaultClause).Value() {
			return true
		} else if rtIs[VariableDeclaration](parent) && child == parent.(VariableDeclaration).Initializer() {
			var declarationList ASTAstNode = parent.(VariableDeclaration).Parent()
			if rtIs[VariableDeclarationList](declarationList) {
				var declarationListParent ASTAstNode = declarationList.(VariableDeclarationList).Parent()
				if rtIs[FieldDeclaration](declarationListParent) && !declarationListParent.(FieldDeclaration).IsStatic() {
					var body ASTAstNode = declarationListParent.(FieldDeclaration).Parent()
					if rtIs[BlockClassBody](body) {
						var container ASTAstNode = body.(BlockClassBody).Parent()
						if rtIs[ClassDeclaration](container) {
							var enclosingClass ClassElement = rtAsNil[ClassFragment](container.(ClassDeclaration).DeclaredFragment()).Element().(ClassElement)
							if rtIs[ClassElementImpl](enclosingClass) {
								return enclosingClass.(ClassElementImpl).HasGenerativeConstConstructor()
							}
						}
					}
				}
			}
			return false
		} else {
			child = parent
			parent = child.Parent()
		}
	}
	return false
}
