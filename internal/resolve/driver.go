package resolve

import (
	"fmt"
	"runtime/debug"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// ResolveLibrary resolves the fully parsed units of one linked library, as
// LibraryAnalyzer._resolveFile does for each file (dart/analysis/library_analyzer.dart):
// bind the declarations' elements, run ResolutionVisitor, then ResolverVisitor.
// units are the library file's then its parts', in the order of library.Fragments().
func ResolveLibrary(library LibraryElementImpl, units []*ast.CompilationUnit, inheritance InheritanceManager3, options AnalysisOptions) (err error) {
	fragments := library.Fragments()
	if len(fragments) != len(units) {
		return fmt.Errorf("resolve: %d units for %d fragments", len(units), len(fragments))
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("resolve: %v\n%s", r, debug.Stack())
		}
	}()
	operations := NewTypeSystemOperations(library.TypeSystem().(TypeSystemImpl), options.StrictCasts())
	context := NewLibraryResolutionContext()
	for i, unit := range units {
		fragment := fragments[i].(LibraryFragmentImpl)
		resolveUnit(library, fragment, unit, context, inheritance, operations, options)
	}
	return nil
}

func resolveUnit(library LibraryElementImpl, fragment LibraryFragmentImpl, unit *ast.CompilationUnit, context LibraryResolutionContext, inheritance InheritanceManager3, operations TypeSystemOperations, options AnalysisOptions) {
	unit.SetDeclaredFragment(fragment)
	unit.Accept(NewElementBindingVisitor_forAnalysis(fragment, NewElementWalker_forCompilationUnit(fragment, nil, nil)))
	unit.Accept(NewResolutionVisitor(nil, DiagnosticListener_nullListener, nil, fragment, fragment.Scope(), options.StrictCasts(), options.StrictInference()))
	featureSet := library.FeatureSet()
	typeAnalyzerOptions := ComputeTypeAnalyzerOptions(featureSet)
	flow := NewFlowAnalysisHelper(false, typeAnalyzerOptions, operations)
	resolver := NewResolverVisitor(inheritance, library, context, fragment.Source(), library.TypeProvider(), DiagnosticListener_nullListener, options, featureSet, flow, fragment, typeAnalyzerOptions)
	unit.Accept(resolver)
}
