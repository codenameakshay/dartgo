// The diagnostic API the translated analyzer code uses.
//
// The table. diagnostic_g.go has every code of the analyzer's diagnostic.g.dart
// (tool/astgen/bin/diaggen.dart generates it; tool/astgen/regen-diag.sh reruns it),
// under the Dart name capitalized: diag.unusedImport is diagnostic.UnusedImport.
// Codes lists them in diagnosticCodeValues order. A code without arguments is a
// *Code; a code with arguments is a *CodeWithArguments[F]. Both carry Name,
// UniqueName (Unique() falls back to Name), Problem, Correction, Type
// (Severity()), NumParameters, HasPublishedDocs and IsUnresolvedIdentifier.
//
// Applying arguments. Dart's
//
//	diag.xyz.withArguments(b: y, a: x)
//
// is Go's
//
//	diagnostic.Xyz.WithArguments()(x, y)
//
// with the named parameters in name order (as tool/portgen passes named
// arguments; a parameter named like a Go keyword gets a trailing _). Parameters
// typed String or Uri are string, int is int, and DartType, Element and Object
// are any: the reporter turns types and elements into display strings
// (ConvertTypeNames, which internal/model installs) and everything else with
// ArgString, as the analyzer's convertTypeNames and formatList do.
//
// LocatableDiagnostic. WithArguments returns a LocatableDiagnostic; a *Code is
// one too. It places as Dart's does:
//
//	l.At(nodeOrToken)          // any AST node, *scanner.Token, or value with Offset/Length or Offset/End
//	l.AtOffset(length, offset) // named parameters in name order: length first
//	l.AtSourceRange(r)
//	l.WithContextMessages(msgs) // returns a new LocatableDiagnostic
//
// and the result is a *Located. NewLocatable(code, args, msgs) is
// LocatableDiagnosticImpl.
//
// Reporting. A *Reporter is the analyzer's DiagnosticReporter writing to a
// RecordingDiagnosticListener (internal/model calls it DiagnosticReporter):
//
//	reporter.Report(located)                          // LiterateDiagnosticReporter.report
//	reporter.AtNode(node, code, args, contextMessages) // atNode; also AtToken, AtEntity, AtOffset, AtSourceRange
//
// Each returns the *Diagnostic. The reporter formats the message and correction,
// appends the type-name context messages, and records the diagnostic unless its
// lock level is above zero or an equal one (same code, offset, length and
// message) is recorded already; Diagnostics keeps report order. A nil *Reporter
// drops everything. NewSourceReporter(source) reports against a source
// (FullName and Uri), which DiagnosticFactory-style code reads with Source().
package diagnostic
