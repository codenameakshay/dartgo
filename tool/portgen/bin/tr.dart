import 'dart:io';
import 'package:analyzer/dart/analysis/analysis_context_collection.dart';
import 'package:analyzer/dart/analysis/results.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/element/element.dart';

import '../lib/decl.dart';
import '../lib/emit.dart';
import '../lib/model.dart';
import '../lib/names.dart';
import '../lib/scanner_api.dart';

const skipTop = {'stripSeparators', 'intFromToken', 'doubleFromToken', 'boolFromToken', '_separatorStripBuffer'};
// Paths come from the environment so the translator runs from any checkout:
// DARTGO_REPO is the repository, the sources are read from the mirror
// tool/portgen/mirror.sh makes, and the output goes to out/gen.
final repo = Platform.environment['DARTGO_REPO'] ?? Directory.current.parent.parent.path;
final mirror = '$repo/out/portsrc';
final root = '$mirror/_fe_analyzer_shared/lib/src';
final out = '$repo/out/gen';

const parserFiles = [
  'assert', 'async_modifier', 'block_kind', 'constructor_reference_context', 'declaration_kind',
  'directive_context', 'formal_parameter_kind', 'forwarding_listener', 'identifier_context',
  'identifier_context_impl', 'listener', 'literal_entry_info', 'literal_entry_info_impl', 'loop_state',
  'member_kind', 'modifier_context', 'parser_impl', 'recovery_listeners',
  'token_stream_rewriter', 'type_info', 'type_info_impl', 'util',
];

String areaOf(String name) {
  final n = name;
  bool m(String re) => RegExp(re, caseSensitive: false).hasMatch(n);
  if (m('pattern')) return 'patterns';
  if (m(r'^(ensure|report|recover|skip|insert|rewriter|reset|expect|optional|isNext|isLast|looksLike|find|check|consume)') || m('recover|unexpected|synthetic|stackoverflow')) return 'recovery';
  if (m('TypeArgument|TypeVariable|TypeParam|TypeList|TypeNotVoid|^parseType|computeType|TypeOrVoid|isValid|Typed')) return 'types';
  if (m(r'Statement|Block|Label|Switch|Case|Loop|^parse(For|While|Do|If|Return|Break|Continue|Try|Yield|Assert|Throw)|Variables|^parseVar|Catch|Finally')) return 'statements';
  if (m('Expression|Literal|Primary|Cascade|Selector|Argument|Send|Unary|Precedence|Await|Identifier|Symbol|Assignable|Conditional|Spread|MapEntry|Record|Parenthesized')) return 'expressions';
  if (m('Member|Field|Method|Constructor|Factory|FormalParameter|Initializer|Getter|Setter|Operator|FunctionBody|AsyncModifier|Redirect|NativeClause|Modifier')) return 'members';
  return 'declarations';
}

Future<void> main(List<String> argv) async {
  final only = argv.isEmpty ? null : argv.toSet();
  final api = ScannerApi('$repo/internal/scanner');
  final coll = AnalysisContextCollection(includedPaths: [mirror]);
  final units = <String, CompilationUnit>{};
  final paths = {
    for (final f in parserFiles) 'parser/$f': '$root/parser/$f.dart',
    'diag/diagnostic_g': '$root/messages/diagnostic.g.dart',
    'testlistener/parser_test_listener': '$root/testlistener/parser_test_listener.dart',
  };
  for (final e in paths.entries) {
    final r = await coll.contextFor(e.value).currentSession.getResolvedUnit(e.value);
    if (r is! ResolvedUnitResult) throw 'cannot resolve ${e.value}';
    units[e.key] = r.unit;
  }
  final model = Model();
  for (final u in units.values) {
    for (final d in u.declarations) {
      if (d is ClassDeclaration) {
        model.add(d.declaredFragment!.element);
      }
    }
  }
  model.link();
  final em = Emitter(api, model, {});
  const structOverride = {'Listener': 'NopListener'};
  for (final e in units.entries) {
    if (only != null && !only.any((o) => e.key.contains(o))) continue;
    final unit = e.value;
    em.imports.clear();
    em.templateInits.clear();
    em.currentPkg = e.key.startsWith('diag/') ? 'diag' : 'parser';
    final base = e.key;
    final byFile = <String, List<String>>{base: []};
    void add(String text, [String? area]) {
      byFile.putIfAbsent(area == null ? base : '${base.substring(0, base.lastIndexOf('/') + 1)}parser_$area', () => []).add(text);
    }
    for (final d in unit.declarations) {
      if (d is ClassDeclaration) {
        final chunks = em.emitClass(d, structOverride: structOverride);
        final split = base == 'parser/parser_impl' && d.namePart.typeName.lexeme == 'Parser';
        for (final c in chunks) {
          add(c.text, split && !c.name.contains('.') ? areaOf(c.name) : null);
        }
      } else if (d is EnumDeclaration) {
        for (final c in em.emitEnum(d)) {
          add(c.text);
        }
      } else if (d is FunctionDeclaration && skipTop.contains(d.name.lexeme)) {
      } else if (d is TopLevelVariableDeclaration && d.variables.variables.any((v) => skipTop.contains(v.name.lexeme))) {
      } else if (d is FunctionDeclaration) {
        final t = em.topFunction(d);
        if (t != null) add(t);
      } else if (d is TopLevelVariableDeclaration) {
        add(em.topVariable(d));
      } else if (d is ExtensionDeclaration || d is GenericTypeAlias || d is FunctionTypeAlias) {
        Todo.notes.add('skipped ${d.runtimeType} in ${e.key}');
      } else {
        Todo.notes.add('decl ${d.runtimeType} in ${e.key}');
      }
    }
    if (em.templateInits.isNotEmpty) byFile[base]!.add('func init() {\n${em.templateInits.join('\n')}\n}\n');
    final pkg = e.key.startsWith('diag/') ? 'diag' : (e.key.startsWith('testlistener/') ? 'testlistener' : 'parser');
    for (final f in byFile.entries) {
      var text = f.value.join();
      if (pkg == 'diag') text = text.replaceAll('diag.', '');
      final imps = <String>[];
      if (text.contains('scanner.')) imps.add('"github.com/codenameakshay/dartgo/internal/scanner"');
      if (pkg != 'diag' && text.contains('diag.')) imps.add('"github.com/codenameakshay/dartgo/internal/parser/diag"');
      for (final std in ['strconv', 'strings', 'fmt']) {
        if (text.contains('$std.')) imps.add('"$std"');
      }
      if (pkg == 'testlistener') imps.add('. "github.com/codenameakshay/dartgo/internal/parser"');
      final area = f.key == base ? '' : ' (${f.key.split('parser_').last})';
      final b = StringBuffer('// Port of ${base.split('/').last}.dart$area.\n\npackage $pkg\n\n');
      if (imps.isNotEmpty) b.write('import (\n${imps.map((i) => '\t$i\n').join()})\n\n');
      b.write(text);
      writeFile('$out/${f.key}.go', b.toString());
    }
  }
  final seen = <String>{};
  for (final n in Todo.notes) {
    if (seen.add(n)) stderr.writeln('TODO $n');
  }
}
