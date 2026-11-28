// The complete diagnostic code table, for a Go generator.
//
//   dart run bin/codes.dart [<output>] [--analyzer=<pkg/analyzer dir>]
//
// Writes (or prints) a deterministic text, one tab-separated line per code:
//   code  identifier  unique name  type  severity  parameters  published-docs  unresolved-identifier  "problem template"  "correction template" or -
//   lint  rule name   unique name  type  severity  parameters  published-docs  unresolved-identifier  "problem template"  "correction template" or -
// `code` lines come from diagnosticCodeValues in diagnostic_code_values.g.dart, in its order,
// with the `diag.<identifier>` name read from that file. `lint` lines come from the lint rule
// registry, sorted by rule name then unique name; the identifier column is the rule name.
// Quick fixes live in the analysis server, which is not part of these packages, so the table has
// no has-fix column.
import 'dart:io';

import 'package:analyzer/error/error.dart';
import 'package:analyzer/src/lint/registry.dart';
import 'package:linter/src/rules.dart' show registerLintRules;

String _q(String s) =>
    '"${s.replaceAll(r'\', r'\\').replaceAll('"', r'\"').replaceAll('\n', r'\n').replaceAll('\r', r'\r').replaceAll('\t', r'\t')}"';

String _line(String kind, String ident, DiagnosticCode c) {
  final correction = c.correctionMessage;
  return [
    kind,
    ident,
    c.uniqueName,
    c.type.name,
    c.severity.name,
    '${c.numParameters}',
    '${c.hasPublishedDocs}',
    '${c.isUnresolvedIdentifier}',
    _q(c.problemMessage),
    correction == null ? '-' : _q(correction),
  ].join('\t');
}

String codesTable(String analyzerDir) {
  final src = File(
    '$analyzerDir/lib/src/diagnostic/diagnostic_code_values.g.dart',
  ).readAsLinesSync();
  final end = src.indexOf('];');
  final idents = [
    for (final l in src.take(end))
      if (RegExp(r'^  diag\.[A-Za-z0-9_]+,$').hasMatch(l))
        l.trim().substring(5, l.trim().length - 1),
  ];
  if (idents.length != diagnosticCodeValues.length) {
    throw StateError(
      '${idents.length} identifiers in the source, ${diagnosticCodeValues.length} codes',
    );
  }
  final out = StringBuffer();
  for (var i = 0; i < idents.length; i++) {
    out.writeln(_line('code', idents[i], diagnosticCodeValues[i]));
  }
  registerLintRules();
  final rules = Registry.ruleRegistry.rules.toList()
    ..sort((a, b) => a.name.compareTo(b.name));
  for (final rule in rules) {
    final codes = rule.diagnosticCodes.toList()
      ..sort((a, b) => a.uniqueName.compareTo(b.uniqueName));
    for (final c in codes) {
      out.writeln(_line('lint', rule.name, c));
    }
  }
  return out.toString();
}

void runCodes(List<String> args) {
  var analyzer =
      '${Platform.environment['HOME']}/.cache/dartgo/sdk/pkg/analyzer';
  String? output;
  for (final a in args) {
    if (a.startsWith('--analyzer=')) {
      analyzer = a.substring(11);
    } else {
      output = a;
    }
  }
  final text = codesTable(analyzer);
  if (output == null) {
    stdout.write(text);
  } else {
    File(output).writeAsStringSync(text);
  }
}
