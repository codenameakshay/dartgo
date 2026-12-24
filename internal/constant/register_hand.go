package constant

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// The constant steps of LibraryAnalyzer: _computeConstants after resolution,
// then _computeConstantErrors (the ConstantVerifier) for each file.
func init() { libanalyzer.RegisterProvider(registerSteps) }

func registerSteps() {
	libanalyzer.Register(libanalyzer.Step{Name: "computeConstants", Order: libanalyzer.OrderComputeConstants, Library: computeLibraryConstants})
	libanalyzer.Register(libanalyzer.Step{Name: "ConstantVerifier", Order: libanalyzer.OrderConstantVerifier, File: func(lib *libanalyzer.Library, f *libanalyzer.File) {
		if lib.Element == nil {
			return
		}
		f.Unit.Accept(NewConstantVerifier(f.Reporter, lib.Element, lib.Element.DeclaredVariables(), false))
	}})
}

func computeLibraryConstants(lib *libanalyzer.Library) {
	if lib.Element == nil {
		return
	}
	configuration := CNewConstantEvaluationConfiguration()
	var constants []ConstantEvaluationTarget
	for _, f := range lib.Files {
		constants = append(constants, FindConstants(f.Unit, configuration)...)
	}
	CComputeConstants(configuration, constants, lib.Element.DeclaredVariables(), lib.Element.FeatureSet())
	for _, c := range constants {
		if v, ok := c.(VariableElementImpl); ok && IsLinked(v) && v.Library() == LibraryElement(lib.Element) && dependsOnEvaluator(v, configuration) {
			MarkOrderSensitive(v)
		}
	}
}

// dependsOnEvaluator reports whether the invalid result of v, a constant of the library with
// this configuration, or what others make of it, depends on which library evaluates it first.
func dependsOnEvaluator(v VariableElementImpl, configuration CConstantEvaluationConfiguration) bool {
	if _, invalid := v.EvaluationResult().(CInvalidConstant); !invalid {
		return false
	}
	// An instance creation evaluates the initializer of an instance field with its own type
	// arguments, unless the field has a result already.
	if f, ok := v.(FieldElementImpl); ok && !f.IsStatic() {
		return true
	}
	// Only this library knows the declaration of a constant without an initializer in the
	// source, such as an enum constant, and reports the error there.
	initializer := rtAsNil[ASTExpressionImpl](v.ConstantInitializer())
	if initializer == nil {
		return false
	}
	node := configuration.ErrorNode(initializer)
	return node.Offset() != initializer.Offset() || node.Length() != initializer.Length()
}

// markChangedDefault marks the library of a const constructor's parameter when verifying the
// default value gives another kind of result than evaluating it did: instance creations in
// other libraries read it.
func markChangedDefault(parameter FormalParameterElementImpl, result Constant) {
	constructor, ok := parameter.EnclosingElement().(ConstructorElementImpl)
	if !ok || !constructor.IsConst() || !IsLinked(parameter) {
		return
	}
	_, wasValue := parameter.EvaluationResult().(CDartObjectImpl)
	_, isValue := result.(CDartObjectImpl)
	if wasValue != isValue || (parameter.EvaluationResult() == nil) != (result == nil) {
		MarkOrderSensitive(parameter)
	}
}

// FindConstants is LibraryAnalyzer._findConstants: the constants of unit to compute.
func FindConstants(unit *ast.CompilationUnit, configuration CConstantEvaluationConfiguration) []ConstantEvaluationTarget {
	finder := NewConstantFinder(configuration)
	unit.Accept(finder)
	dependencies := NewConstantExpressionsDependenciesFinder()
	unit.Accept(dependencies)
	return append(append([]ConstantEvaluationTarget(nil), finder.ConstantsToCompute()...), dependencies.Dependencies().Items()...)
}

func (this *constantVerifierObj) VisitNode(n ast.Node) { n.VisitChildren(this.self) }
