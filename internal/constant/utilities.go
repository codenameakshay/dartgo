// Ported from analyzer/lib/src/dart/constant/utilities.dart (first by tool/portgen, then by hand).

package constant

import (
	. "github.com/codenameakshay/dartgo/internal/model"
)

type ConstantExpressionsDependenciesFinder interface {
	RecursiveAstVisitor
	VisitConstantPattern(node ConstantPattern) any
	VisitDotShorthandConstructorInvocation(node DotShorthandConstructorInvocation)
	VisitInstanceCreationExpression(node InstanceCreationExpression)
	VisitListLiteral(node ListLiteral)
	VisitMapPatternEntry(node MapPatternEntry)
	VisitRecordLiteral(node RecordLiteral)
	VisitRelationalPattern(node RelationalPattern)
	VisitSetOrMapLiteral(node SetOrMapLiteral)
	VisitSwitchCase(node SwitchCase)
	_find(node CollectionElement)
	Dependencies() *rtOrderedSet[ConstantEvaluationTarget]
	SetDependencies(v *rtOrderedSet[ConstantEvaluationTarget])
	is_ConstantExpressionsDependenciesFinder()
}
type constantExpressionsDependenciesFinderObj struct {
	self           ConstantExpressionsDependenciesFinder
	f_dependencies *rtOrderedSet[ConstantEvaluationTarget]
}

func (this *constantExpressionsDependenciesFinderObj) is_ConstantExpressionsDependenciesFinder() {}
func (this *constantExpressionsDependenciesFinderObj) Dependencies() *rtOrderedSet[ConstantEvaluationTarget] {
	return this.f_dependencies
}
func (this *constantExpressionsDependenciesFinderObj) SetDependencies(v *rtOrderedSet[ConstantEvaluationTarget]) {
	rtAssertMutable(this.self)
	this.f_dependencies = v
}
func init_ConstantExpressionsDependenciesFinder(this *constantExpressionsDependenciesFinderObj, self ConstantExpressionsDependenciesFinder) {
	this.self = self
	this.f_dependencies = rtNewOrderedSet[ConstantEvaluationTarget]()
}

func NewConstantExpressionsDependenciesFinder() ConstantExpressionsDependenciesFinder {
	o := &constantExpressionsDependenciesFinderObj{}
	init_ConstantExpressionsDependenciesFinder(o, o)
	return o
}

func (this *constantExpressionsDependenciesFinderObj) VisitConstantPattern(node ConstantPattern) any {
	this.self._find(node.Expression())
	return nil
}

func (this *constantExpressionsDependenciesFinderObj) VisitDotShorthandConstructorInvocation(node DotShorthandConstructorInvocation) {
	if node.IsConst() {
		this.self._find(node)
	} else {
		node.VisitChildren(this.self)
	}
}

func (this *constantExpressionsDependenciesFinderObj) VisitInstanceCreationExpression(node InstanceCreationExpression) {
	if node.IsConst() {
		this.self._find(node)
	} else {
		node.VisitChildren(this.self)
	}
}

func (this *constantExpressionsDependenciesFinderObj) VisitListLiteral(node ListLiteral) {
	if node.IsConst() {
		this.self._find(node)
	} else {
		node.VisitChildren(this.self)
	}
}

func (this *constantExpressionsDependenciesFinderObj) VisitMapPatternEntry(node MapPatternEntry) {
	this.self._find(node.Key())
	node.VisitChildren(this.self)
}

func (this *constantExpressionsDependenciesFinderObj) VisitRecordLiteral(node RecordLiteral) {
	if node.IsConst() {
		this.self._find(node)
	} else {
		node.VisitChildren(this.self)
	}
}

func (this *constantExpressionsDependenciesFinderObj) VisitRelationalPattern(node RelationalPattern) {
	this.self._find(node.Operand())
}

func (this *constantExpressionsDependenciesFinderObj) VisitSetOrMapLiteral(node SetOrMapLiteral) {
	if node.IsConst() {
		this.self._find(node)
	} else {
		if node.IsMap() {
			for _, entry := range node.Elements().Slice() {
				this.self._find(entry)
			}
		} else if node.IsSet() {
			for _, entry := range node.Elements().Slice() {
				this.self._find(entry)
			}
		}
		node.VisitChildren(this.self)
	}
}

func (this *constantExpressionsDependenciesFinderObj) VisitSwitchCase(node SwitchCase) {
	this.self._find(node.Expression())
	node.Statements().Accept(this.self)
}

func (this *constantExpressionsDependenciesFinderObj) _find(node CollectionElement) {
	var referenceFinder ReferenceFinder = NewReferenceFinder(func(t ConstantEvaluationTarget) { this.f_dependencies.Add(t) })
	node.Accept(referenceFinder)
}

type ConstantFinder interface {
	RecursiveAstVisitor
	VisitAnnotation(node ASTAnnotationImpl)
	VisitClassDeclaration(node ClassDeclarationImpl)
	VisitConstructorDeclaration(node ConstructorDeclarationImpl)
	VisitEnumConstantDeclaration(node EnumConstantDeclarationImpl)
	VisitFieldFormalParameter(node FieldFormalParameterImpl)
	VisitRegularFormalParameter(node RegularFormalParameterImpl)
	VisitSuperFormalParameter(node SuperFormalParameterImpl)
	VisitVariableDeclaration(node VariableDeclarationImpl)
	_visitFormalParameter(node FormalParameterImpl)
	Configuration() CConstantEvaluationConfiguration
	ConstantsToCompute() []ConstantEvaluationTarget
	TreatFinalInstanceVarAsConst() bool
	SetConstantsToCompute(v []ConstantEvaluationTarget)
	SetTreatFinalInstanceVarAsConst(v bool)
	is_ConstantFinder()
}
type constantFinderObj struct {
	self                           ConstantFinder
	f_configuration                CConstantEvaluationConfiguration
	f_constantsToCompute           []ConstantEvaluationTarget
	f_treatFinalInstanceVarAsConst bool
}

func (this *constantFinderObj) is_ConstantFinder() {}
func (this *constantFinderObj) Configuration() CConstantEvaluationConfiguration {
	return this.f_configuration
}
func (this *constantFinderObj) ConstantsToCompute() []ConstantEvaluationTarget {
	return this.f_constantsToCompute
}
func (this *constantFinderObj) SetConstantsToCompute(v []ConstantEvaluationTarget) {
	rtAssertMutable(this.self)
	this.f_constantsToCompute = rtClip(v)
}
func (this *constantFinderObj) TreatFinalInstanceVarAsConst() bool {
	return this.f_treatFinalInstanceVarAsConst
}
func (this *constantFinderObj) SetTreatFinalInstanceVarAsConst(v bool) {
	rtAssertMutable(this.self)
	this.f_treatFinalInstanceVarAsConst = v
}
func init_ConstantFinder(this *constantFinderObj, self ConstantFinder, configuration CConstantEvaluationConfiguration) {
	this.self = self
	this.f_constantsToCompute = []ConstantEvaluationTarget{}
	this.f_treatFinalInstanceVarAsConst = false
	this.f_configuration = configuration
}

func NewConstantFinder(configuration CConstantEvaluationConfiguration) ConstantFinder {
	o := &constantFinderObj{}
	init_ConstantFinder(o, o, configuration)
	return o
}

func (this *constantFinderObj) VisitAnnotation(node ASTAnnotationImpl) {
	node.VisitChildren(this.self)
	var elementAnnotation ElementAnnotationImpl = rtAsNil[ElementAnnotationImpl](node.ElementAnnotation())
	if elementAnnotation == nil {
	} else {
		this.f_constantsToCompute = append(this.f_constantsToCompute, elementAnnotation)
	}
}

func (this *constantFinderObj) VisitClassDeclaration(node ClassDeclarationImpl) {
	var prevTreatFinalInstanceVarAsConst bool = this.f_treatFinalInstanceVarAsConst
	if rtAny(rtConvSlice[ConstructorFragmentImpl, ConstructorFragment](rtAsNil[ClassFragmentImpl](node.DeclaredFragment()).Constructors()), func(e ConstructorFragmentImpl) bool {
		return e.IsConst()
	}) && !(rtIs[PrimaryConstructorDeclaration](node.NamePart().(ClassNamePartImpl))) {
		this.f_treatFinalInstanceVarAsConst = true
	}
	func() {
		defer func() {
			this.f_treatFinalInstanceVarAsConst = prevTreatFinalInstanceVarAsConst
		}()
		node.VisitChildren(this.self)
	}()
}

func (this *constantFinderObj) VisitConstructorDeclaration(node ConstructorDeclarationImpl) {
	node.VisitChildren(this.self)
	if node.ConstKeyword() != nil {
		var fragment ConstructorFragmentImpl = rtAsNil[ConstructorFragmentImpl](node.DeclaredFragment())
		if fragment != nil {
			var element ConstructorElementImpl = fragment.Element().(ConstructorElementImpl)
			this.f_constantsToCompute = append(this.f_constantsToCompute, element)
			this.f_constantsToCompute = append(this.f_constantsToCompute, rtConvSlice[ConstantEvaluationTarget](element.BaseElement().(ConstructorElementImpl).FormalParameters())...)
		}
	}
}

func (this *constantFinderObj) VisitEnumConstantDeclaration(node EnumConstantDeclarationImpl) {
	node.VisitChildren(this.self)
	var element FieldElementImpl = rtAsNil[FieldFragmentImpl](node.DeclaredFragment()).Element().(FieldElementImpl)
	this.f_constantsToCompute = append(this.f_constantsToCompute, element)
	this.f_configuration.AddErrorNode(node, rtAsNil[ASTExpressionImpl](element.ConstantInitializer()))
}

func (this *constantFinderObj) VisitFieldFormalParameter(node FieldFormalParameterImpl) {
	node.VisitChildren(this.self)
	this.self._visitFormalParameter(node)
}

func (this *constantFinderObj) VisitRegularFormalParameter(node RegularFormalParameterImpl) {
	node.VisitChildren(this.self)
	this.self._visitFormalParameter(node)
}

func (this *constantFinderObj) VisitSuperFormalParameter(node SuperFormalParameterImpl) {
	node.VisitChildren(this.self)
	this.self._visitFormalParameter(node)
}

func (this *constantFinderObj) VisitVariableDeclaration(node VariableDeclarationImpl) {
	node.VisitChildren(this.self)
	var initializer ASTExpressionImpl = rtAsNil[ASTExpressionImpl](node.Initializer())
	var element VariableElementImpl = rtAsNil[VariableFragmentImpl](node.DeclaredFragment()).Element().(VariableElementImpl)
	if initializer != nil && (node.IsConst() || this.f_treatFinalInstanceVarAsConst && rtIs[FieldElementImpl](element) && node.IsFinal() && !element.(FieldElementImpl).IsStatic()) {
		this.f_constantsToCompute = append(this.f_constantsToCompute, element)
		{
			_s163 := rtAsNil[ASTExpressionImpl](element.ConstantInitializer())
			_ = _s163
			if _s163 != nil {
				var constantInitializer ASTExpressionImpl = _s163
				this.f_configuration.AddErrorNode(rtAsNil[ASTExpressionImpl](node.Initializer()), constantInitializer)
			}
		}
	}
}

func (this *constantFinderObj) _visitFormalParameter(node FormalParameterImpl) {
	if rtAsNil[FormalParameterDefaultClauseImpl](node.DefaultClause()) != nil && rtAsNil[FormalParameterFragmentImpl](node.DeclaredFragment()) != nil {
		this.f_constantsToCompute = append(this.f_constantsToCompute, rtAsNil[FormalParameterFragmentImpl](node.DeclaredFragment()).Element().(FormalParameterElementImpl))
	}
}

type ReferenceFinder interface {
	RecursiveAstVisitor
	VisitDotShorthandConstructorInvocation(node DotShorthandConstructorInvocationImpl)
	VisitInstanceCreationExpression(node InstanceCreationExpressionImpl)
	VisitLabel(node Label)
	VisitRedirectingConstructorInvocation(node RedirectingConstructorInvocationImpl)
	VisitSimpleIdentifier(node ASTSimpleIdentifier)
	VisitSuperConstructorInvocation(node SuperConstructorInvocationImpl)
	_callback() func(ConstantEvaluationTarget)
	is_ReferenceFinder()
}
type referenceFinderObj struct {
	self        ReferenceFinder
	f__callback func(ConstantEvaluationTarget)
}

func (this *referenceFinderObj) is_ReferenceFinder()                       {}
func (this *referenceFinderObj) _callback() func(ConstantEvaluationTarget) { return this.f__callback }
func init_ReferenceFinder(this *referenceFinderObj, self ReferenceFinder, callback func(ConstantEvaluationTarget)) {
	this.self = self
	this.f__callback = callback
}

func NewReferenceFinder(callback func(ConstantEvaluationTarget)) ReferenceFinder {
	o := &referenceFinderObj{}
	init_ReferenceFinder(o, o, callback)
	return o
}

func (this *referenceFinderObj) VisitDotShorthandConstructorInvocation(node DotShorthandConstructorInvocationImpl) {
	if isConstNode(node) {
		var constructor Element = func() Element {
			if _t164 := node.ConstructorName().Element(); _t164 != nil {
				return _t164.BaseElement()
			}
			return nil
		}()
		if rtIs[ConstructorElementImpl](constructor) && constructor.(ConstructorElementImpl).IsConst() {
			this.f__callback(constructor.(ConstructorElementImpl))
		}
	}
	node.VisitChildren(this.self)
}

func (this *referenceFinderObj) VisitInstanceCreationExpression(node InstanceCreationExpressionImpl) {
	if isConstNode(node) {
		var constructor ConstructorElementImpl = func() ConstructorElementImpl {
			if _t165 := rtAsNil[InternalConstructorElement](node.ConstructorName().Element()); _t165 != nil {
				return _t165.BaseElement().(ConstructorElementImpl)
			}
			return nil
		}()
		if constructor != nil && constructor.IsConst() {
			this.f__callback(constructor)
		}
	}
	node.VisitChildren(this.self)
}

func (this *referenceFinderObj) VisitLabel(node Label) {
}

func (this *referenceFinderObj) VisitRedirectingConstructorInvocation(node RedirectingConstructorInvocationImpl) {
	node.VisitChildren(this.self)
	var target ConstructorElementImpl = func() ConstructorElementImpl {
		if _t166 := rtAsNil[ConstructorElementImpl](node.Element()); _t166 != nil {
			return _t166.BaseElement().(ConstructorElementImpl)
		}
		return nil
	}()
	if target != nil {
		this.f__callback(target)
	}
}

func (this *referenceFinderObj) VisitSimpleIdentifier(node ASTSimpleIdentifier) {
	var element Element = node.Element()
	if rtIs[GetterElementImpl](element) {
		element = element.(GetterElementImpl).Variable().(PropertyInducingElementImpl)
	}
	if rtIs[VariableElementImpl](element) && element.(VariableElementImpl).IsConst() {
		this.f__callback(element.(VariableElementImpl))
	}
}

func (this *referenceFinderObj) VisitSuperConstructorInvocation(node SuperConstructorInvocationImpl) {
	node.VisitChildren(this.self)
	var constructor ConstructorElementImpl = func() ConstructorElementImpl {
		if _t167 := rtAsNil[InternalConstructorElement](node.Element()); _t167 != nil {
			return _t167.BaseElement().(ConstructorElementImpl)
		}
		return nil
	}()
	if constructor != nil {
		this.f__callback(constructor)
	}
}
