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
