// Translates the analyzer's AST builder sources to Go (internal/astbuilder).
//
//   dart run bin/trbuilder.dart <repo root> <out dir> [stack_listener|ast_builder|doc_comment_builder...]
//
// The sources are read from the mirror tool/portgen/mirror.sh made under
// <repo root>/out/portsrc.
import 'dart:io';

import 'package:analyzer/dart/analysis/analysis_context_collection.dart';
import 'package:analyzer/dart/analysis/results.dart';
import 'package:analyzer/dart/ast/ast.dart';

import '../lib/decl.dart';
import '../lib/emit.dart';
import '../lib/goapi.dart';
import '../lib/model.dart';
import '../lib/names.dart';
import '../lib/scanner_api.dart';

const sources = {
  'stack_listener': '_fe_analyzer_shared/lib/src/parser/stack_listener.dart',
  'ast_builder': 'analyzer/lib/src/fasta/ast_builder.dart',
  'doc_comment_builder': 'analyzer/lib/src/fasta/doc_comment_builder.dart',
};

// doc_comment_builder.go is a hand-written stand-in (tokens only, no references,
// code blocks, imports or directives) until the translation of the real one builds;
// translate it only when named.
const optIn = {'doc_comment_builder'};

// Hand-written in internal/astbuilder.
const skipClasses = {'Stack', 'StackImpl', 'DebugStack', 'FixedNullableList', 'GrowableList', 'ParserRecovery'};
const skipMembers = {'StackListener.checkValue', 'StackListener.checkState', 'StackListener.logEvent'};

// Text replaced in the generated file, for the few places a rule would be longer than the fix.
const overrides = <String, List<List<String>>>{
  'stack_listener': [
    ['func() Stack { if StackListenerDebugStack { return NewDebugStack() }; return NewStackImpl() }()', 'NewStackImpl()'],
  ],
};

Future<void> main(List<String> argv) async {
  final repo = argv[0];
  final out = argv[1];
  final only = argv.skip(2).toSet();
  final mirror = '$repo/out/portsrc';
  final api = ScannerApi('$repo/internal/scanner');
  final coll = AnalysisContextCollection(includedPaths: [mirror]);
  final units = <String, CompilationUnit>{};
  for (final e in sources.entries) {
    final path = '$mirror/${e.value}';
    final r = await coll.contextFor(path).currentSession.getResolvedUnit(path);
    if (r is! ResolvedUnitResult) throw 'cannot resolve $path';
    units[e.key] = r.unit;
    if (only.contains('-errors')) {
      for (final d in r.diagnostics.where((d) => d.diagnosticCode.type.severity.name == 'ERROR').take(8)) {
        stderr.writeln('${e.key}: ${d.message}');
      }
    }
  }
  final model = Model();
  for (final u in units.values) {
    for (final d in u.declarations) {
      if (d is ClassDeclaration) model.add(d.declaredFragment!.element);
    }
  }
  model.link();
  final em = Emitter(api, model, {});
  em.goApi = GoApi(repo);
  em.currentPkg = 'astbuilder';
  em.skipMembers.addAll(skipMembers);
  for (final e in units.entries) {
    if (only.isEmpty ? optIn.contains(e.key) : !only.contains(e.key)) continue;
    final unit = e.value;
    em.imports.clear();
    em.templateInits.clear();
    final b = StringBuffer();
    for (final d in unit.declarations) {
      if (d is ClassDeclaration) {
        if (skipClasses.contains(d.namePart.typeName.lexeme)) continue;
        for (final c in em.emitClass(d)) {
          b.write(c.text);
        }
      } else if (d is EnumDeclaration) {
        for (final c in em.emitEnum(d)) {
          b.write(c.text);
        }
      } else if (d is FunctionDeclaration) {
        final t = em.topFunction(d);
        if (t != null) b.write(t);
      } else if (d is TopLevelVariableDeclaration) {
        b.write(em.topVariable(d));
      } else {
        Todo.notes.add('skipped ${d.runtimeType} in ${e.key}');
      }
    }
    final imps = <String>[
      for (final i in em.imports.toList()..sort()) ...[
        if (i == 'scanner') '"github.com/codenameakshay/dartgo/internal/scanner"',
        if (i == 'parser') '"github.com/codenameakshay/dartgo/internal/parser"',
        if (i == 'diag') '"github.com/codenameakshay/dartgo/internal/parser/diag"',
        if (i == 'ast') '"github.com/codenameakshay/dartgo/internal/ast"',
        if (i == 'diagnostic') '"github.com/codenameakshay/dartgo/internal/diagnostic"',
        if (i == 'features') '"github.com/codenameakshay/dartgo/internal/features"',
        if (['strconv', 'strings', 'fmt'].contains(i)) '"$i"',
      ],
    ];
    final h = StringBuffer('// Port of ${sources[e.key]!.split('/').last}.\n\npackage astbuilder\n\n');
    if (imps.isNotEmpty) h.write('import (\n${imps.map((i) => '\t$i\n').join()})\n\n');
    var text = h.toString() + b.toString();
    for (final o in overrides[e.key] ?? const <List<String>>[]) {
      if (!text.contains(o[0])) stderr.writeln('override not applied in ${e.key}: ${o[0]}');
      text = text.replaceAll(o[0], o[1]);
    }
    writeFile('$out/${e.key}.go', text);
  }
  final seen = <String>{};
  for (final n in Todo.notes) {
    if (seen.add(n)) stderr.writeln('TODO $n');
  }
}
