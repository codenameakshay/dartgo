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
// docImportLibraries are the libraries of the library file's @docImports.
func ResolveLibrary(library LibraryElementImpl, units []*ast.CompilationUnit, docImportLibraries []LibraryElement, inheritance InheritanceManager3, options AnalysisOptions) (err error) {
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
		resolveDirectives(library, fragment, unit, i == 0)
		resolveUnit(library, fragment, unit, docImportLibraries, context, inheritance, operations, options)
	}
	return nil
}

func resolveUnit(library LibraryElementImpl, fragment LibraryFragmentImpl, unit *ast.CompilationUnit, docImportLibraries []LibraryElement, context LibraryResolutionContext, inheritance InheritanceManager3, operations TypeSystemOperations, options AnalysisOptions) {
	unit.SetDeclaredFragment(fragment)
	unit.Accept(NewElementBindingVisitor_forAnalysis(fragment, NewElementWalker_forCompilationUnit(fragment, nil, nil)))
	unit.Accept(NewResolutionVisitor(nil, DiagnosticListener_nullListener, docImportLibraries, fragment, fragment.Scope(), options.StrictCasts(), options.StrictInference()))
	featureSet := library.FeatureSet()
	typeAnalyzerOptions := ComputeTypeAnalyzerOptions(featureSet)
	flow := NewFlowAnalysisHelper(false, typeAnalyzerOptions, operations)
	resolver := NewResolverVisitor(inheritance, library, context, fragment.Source(), library.TypeProvider(), DiagnosticListener_nullListener, options, featureSet, flow, fragment, typeAnalyzerOptions)
	unit.Accept(resolver)
}

// resolveDirectives is the element binding of LibraryAnalyzer._resolveDirectives;
// its diagnostics are not reported yet.
// ponytail: Configuration.resolvedUri needs libgraph's configuration URIs here.
func resolveDirectives(library LibraryElementImpl, fragment LibraryFragmentImpl, unit *ast.CompilationUnit, isLibrary bool) {
	exports, imports, parts := fragment.LibraryExports(), fragment.LibraryImports(), fragment.Parts()
	var exportIndex, importIndex, partIndex int
	for _, directive := range unit.Directives().Slice() {
		switch d := directive.(type) {
		case *ast.ExportDirective:
			if exportIndex < len(exports) {
				d.SetLibraryExport(exports[exportIndex].(LibraryExportImpl))
			}
			exportIndex++
		case *ast.ImportDirective:
			if importIndex < len(imports) {
				element := imports[importIndex].(LibraryImportImpl)
				d.SetLibraryImport(element)
				if p := d.Prefix(); p != nil {
					if prefix, ok := element.Prefix().(PrefixFragmentImpl); ok && prefix != nil {
						p.SetElement(prefix.Element())
					} else {
						p.SetElement(nil)
					}
				}
			}
			importIndex++
		case *ast.LibraryDirective:
			if isLibrary {
				d.SetElement(library)
			}
		case *ast.PartDirective:
			if partIndex < len(parts) {
				d.SetPartInclude(parts[partIndex])
			}
			partIndex++
		}
	}
}
