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
// UnitURIs are the configuration URIs of a unit's imports and exports, in
// directive order: one list of the configurations' URIs per directive.
type UnitURIs struct {
	Imports, Exports [][]DirectiveUri
	DocImports       []LibraryElement
}

// docImportLibraries are the libraries of the library file's @docImports; uris,
// when not nil, has one entry per unit.
func ResolveLibrary(library LibraryElementImpl, units []*ast.CompilationUnit, uris []UnitURIs, docImportLibraries []LibraryElement, inheritance InheritanceManager3, options AnalysisOptions) (err error) {
	return ResolveLibraryDiagnostics(library, units, uris, docImportLibraries, inheritance, options, nil)
}

// ResolveLibraryDiagnostics is ResolveLibrary that records each unit's resolution
// diagnostics into listeners[i] (nil drops them).
func ResolveLibraryDiagnostics(library LibraryElementImpl, units []*ast.CompilationUnit, uris []UnitURIs, docImportLibraries []LibraryElement, inheritance InheritanceManager3, options AnalysisOptions, listeners []DiagnosticListener) (err error) {
	fragments := unitFragments(library.Fragments())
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
	docScopes := map[Fragment]DocImportScope{}
	for i, unit := range units {
		fragment := fragments[i].(LibraryFragmentImpl)
		var unitURIs UnitURIs
		if i < len(uris) {
			unitURIs = uris[i]
		}
		var listener DiagnosticListener
		if i < len(listeners) {
			listener = listeners[i]
		}
		resolveDirectives(library, fragment, unit, i == 0, unitURIs)
		libraries := docImportLibraries
		if unitURIs.DocImports != nil {
			libraries = unitURIs.DocImports
		}
		docImports := bindDocImports(unit, fragment, libraries, docScopes[fragment.EnclosingFragment()])
		scope := docScopes[fragment.EnclosingFragment()]
		if len(docImports) != 0 {
			scope = NewDocImportScope(docImports, fragment, scope)
		}
		docScopes[fragment] = scope
		resolveUnit(library, fragment, unit, scope, context, inheritance, operations, options, listener)
	}
	return nil
}

func resolveUnit(library LibraryElementImpl, fragment LibraryFragmentImpl, unit *ast.CompilationUnit, docScope DocImportScope, context LibraryResolutionContext, inheritance InheritanceManager3, operations TypeSystemOperations, options AnalysisOptions, listener DiagnosticListener) {
	unit.SetDeclaredFragment(fragment)
	unit.Accept(NewElementBindingVisitor_forAnalysis(fragment, NewElementWalker_forCompilationUnit(fragment, nil, nil)))
	resolution := NewResolutionVisitor(nil, listener, nil, fragment, fragment.Scope(), options.StrictCasts(), options.StrictInference())
	resolution._scopeContext().(*scopeContextObj).f__docImportScope = docScope
	unit.Accept(resolution)
	featureSet := library.FeatureSet()
	typeAnalyzerOptions := ComputeTypeAnalyzerOptions(featureSet)
	flow := NewFlowAnalysisHelper(false, typeAnalyzerOptions, operations)
	resolver := NewResolverVisitor(inheritance, library, context, fragment.Source(), library.TypeProvider(), listener, options, featureSet, flow, fragment, typeAnalyzerOptions)
	unit.Accept(resolver)
}

// resolveDirectives is the element binding of LibraryAnalyzer._resolveDirectives;
// its diagnostics are not reported yet.
func resolveDirectives(library LibraryElementImpl, fragment LibraryFragmentImpl, unit *ast.CompilationUnit, isLibrary bool, uris UnitURIs) {
	configure := func(nodes *ast.NodeList[*ast.Configuration], all [][]DirectiveUri, index int) {
		if index >= len(all) {
			return
		}
		for i, node := range nodes.Slice() {
			if i < len(all[index]) {
				node.SetResolvedUri(all[index][i])
			}
		}
	}
	exports, imports, parts := fragment.LibraryExports(), fragment.LibraryImports(), fragment.Parts()
	var exportIndex, importIndex, partIndex int
	for _, directive := range unit.Directives().Slice() {
		switch d := directive.(type) {
		case *ast.ExportDirective:
			configure(d.Configurations(), uris.Exports, exportIndex)
			if exportIndex < len(exports) {
				d.SetLibraryExport(exports[exportIndex].(LibraryExportImpl))
			}
			exportIndex++
		case *ast.ImportDirective:
			configure(d.Configurations(), uris.Imports, importIndex)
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

// unitFragments are the library's fragments with one per file: a part included
// twice has a fragment for each include, but one parsed unit, resolved with the
// first.
func unitFragments(fragments []Fragment) []Fragment {
	seen := map[string]bool{}
	var out []Fragment
	for _, f := range fragments {
		name := f.(LibraryFragmentImpl).Source().FullName()
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, f)
	}
	return out
}
