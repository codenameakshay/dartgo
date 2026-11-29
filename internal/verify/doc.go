// Package verify holds the analyzer's error and warning verifiers
// (analyzer/lib/src/generated/error_verifier.dart, ffi_verifier.dart and
// analyzer/lib/src/error/*.dart), translated by tool/portgen (unit verify) with
// the fixups in this directory.
//
// Regenerate: tool/portgen/regen.sh verify && internal/verify/build.sh gen.
// build.sh gen runs postgen.py (imports, names, the shared runtime tables),
// gendiag.py (diag_g.go: the internal/diagnostic codes), genvisit.py (visit_g.go:
// VisitNode of each visitor), fixups.py (single-site and per-file fixes) and
// fixerrs.py (fixes driven by compile errors). Hand files: *_hand.go, hand*.go,
// register.go.
//
// Entry points. register.go registers every verifier with
// libanalyzer.Register, in LibraryAnalyzer._computeDiagnostics order; importing
// the package is enough. The steps call:
//
//	NewInheritanceOverrideVerifier(typeSystem, inheritance, reportersByFragment).VerifyUnit(unit, reporter)
//	unit.Accept(NewErrorVerifier(reporter, library, fragment, typeProvider, inheritance, libraryContext, options, operations))
//	unit.Accept(NewFfiVerifier(typeSystem, reporter, strictCasts))
//	MemberDuplicateDefinitionVerifier_checkLibrary(files, inheritance, library, libraryContext)
//	libraryContext.ConstructorFieldsVerifier().Report()
//	NewGatherUsedLocalElementsVisitor(library) (per file), NewUsedLocalElements_merge(parts)
//	NewUnicodeTextVerifier(reporter).Verify(unit, content)
//	unit.Accept(NewDeadCodeVerifier(reporter, library))
//	unit.Accept(NewBestPracticesVerifier(reporter, typeProvider, library, options, inTestDirectory, typeSystem, workspacePackage))
//	unit.Accept(NewOverrideVerifier(reporter))
//	unit.Accept(NewRedeclareVerifier(reporter))
//	NewTodoFinder(reporter).FindIn(unit)
//	NewLanguageVersionOverrideVerifier(reporter).Verify(unit)
//	NewImportsVerifier(fileAnalysis): AddImports, then the Generate*Warnings/Hints
//	unit.Accept(NewUnusedLocalElementsVerifier(reporter, usedElements, library))
//
// The ConstantVerifier (internal/constant) runs before InheritanceOverrideVerifier;
// internal/constant sets ComputeConstantValue and CanBeConst. Not ported:
// SdkConstraintVerifier and the analysis-options diagnostics of DiagnosticFactory.
package verify
