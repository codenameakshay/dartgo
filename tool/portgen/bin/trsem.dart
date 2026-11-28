// Translates a unit of the analyzer's semantic code to Go.
//
//   dart run bin/trsem.dart <repo root> <unit spec.json> [--dry]
//
// The unit spec lists the source files (relative to the SDK mirror made by
// mirror.sh), the Go package and the Dart-to-Go type map. See units/*.json.
import "dart:io";

import 'package:path/path.dart' as p;
import 'package:analyzer/dart/analysis/analysis_context_collection.dart';
import 'package:analyzer/dart/analysis/results.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/dart/element/element.dart';

import '../lib/sem/alias.dart';
import '../lib/sem/decl.dart';
import '../lib/sem/order.dart';
import '../lib/sem/sem.dart';
import '../lib/sem/unit.dart';

//   dart run bin/trsem.dart <repo root> --file <input.dart> <output.go.txt>
// translates one standalone file (the regression tests use this).
Future<void> main(List<String> argv) async {
  final repo = argv[0];
  final single = argv[1] == '--file';
  final spec = single
      ? UnitSpec('fixture', 'fixture', '', [SrcFile(p.absolute(argv[2]), null, null)], {}, {}, {}, null, '', null, {}, false)
      : UnitSpec.load(argv[1]);
  final dry = argv.contains('--dry') || spec.dry;
  final mirror = '$repo/out/portsrc';
  final coll = AnalysisContextCollection(includedPaths: [single ? p.dirname(p.absolute(argv[2])) : mirror]);
  final units = <SrcFile, CompilationUnit>{};
  for (final f in spec.files) {
    final path = single ? f.path : p.normalize(f.path.startsWith('@') ? '$mirror/${f.path.substring(1)}' : '$mirror/${spec.root}${f.path}');
    final r = await coll.contextFor(path).currentSession.getResolvedUnit(path);
    if (r is! ResolvedUnitResult) throw 'cannot resolve $path';
    units[f] = r.unit;
  }
  final sem = Sem(spec);

  // Everything declared in the unit's files is ours (a file's `only` list narrows what is emitted, not what is known).
  for (final e in units.entries) {
    final only = e.key.only;
    for (final d in e.value.declarations) {
      final el = d.declaredFragment?.element;
      if (d is TopLevelVariableDeclaration) {
        for (final v in d.variables.variables) {
          if (only != null && !only.contains(v.name.lexeme)) continue;
          final ve = v.declaredFragment!.element;
          sem.oursKeys.add(sem.keyOf(ve));
        }
      } else if (el != null) {
        if (only != null && !only.contains(el.name ?? '')) continue;
        if (spec.skip.contains(el.name)) continue;
        sem.oursKeys.add(sem.keyOf(el));
        sem.oursEls[sem.keyOf(el)] = el;
        sem.usedTop.add(sem.typeName(el.name ?? ''));
      }
    }
    e.value.accept(_Defaults(sem));
    e.value.accept(_LazyOwners(sem));
  }
  for (final e in units.entries) {
    final only = e.key.only;
    for (final d in e.value.declarations) {
      if (d is TopLevelVariableDeclaration) {
        for (final v in d.variables.variables) {
          if (only != null && !only.contains(v.name.lexeme)) continue;
          final ve = v.declaredFragment!.element;
          sem.topNames.putIfAbsent(sem.keyOf(ve), () => sem.topNameFor(ve));
        }
      } else if (d is FunctionDeclaration) {
        if (only != null && !only.contains(d.name.lexeme)) continue;
        final el = d.declaredFragment!.element;
        sem.topNames.putIfAbsent(sem.keyOf(el), () => sem.topNameFor(el));
      }
    }
  }

  final scan = AliasScan(sem.mutatedParams, sem.aliasSites);
  for (final e in units.entries) {
    e.value.accept(scan);
  }
  scan.classify();
  scan.closeForwards();
  sem.reassignedParams.addAll(scan.reassignedParams);
  sem.aliasFields.addAll(scan.aliasFields);
  sem.computeWide();
  sem.computeHashed();
  final order = OrderScan(sem);
  for (final u in units.values) {
    u.accept(order);
  }
  order.classify();
  final byFile = <SrcFile, List<Chunk>>{};
  for (final e in units.entries) {
    final f = e.key;
    final chunks = byFile.putIfAbsent(f, () => []);
    sem.curFile = f.path.split('/').last.replaceAll('.dart', '');
    sem.curIsTest = (f.out ?? '').endsWith('_test');
    bool want(String n) => f.only == null || f.only!.contains(n);
    for (final d in e.value.declarations) {
      try {
        if (d is ClassDeclaration) {
          final el = d.declaredFragment!.element;
          if (!want(el.name!) || spec.skip.contains(el.name)) continue;
          chunks.addAll(sem.emitClass(d, el));
        } else if (d is MixinDeclaration) {
          final el = d.declaredFragment!.element;
          if (!want(el.name!) || spec.skip.contains(el.name)) continue;
          chunks.addAll(sem.emitClass(d, el));
        } else if (d is EnumDeclaration) {
          final el = d.declaredFragment!.element;
          if (!want(el.name!) || spec.skip.contains(el.name)) continue;
          chunks.addAll(sem.emitEnum(d, el));
        } else if (d is ExtensionDeclaration) {
          final el = d.declaredFragment!.element;
          if (!want(el.name ?? '') || spec.skip.contains(el.name)) continue;
          chunks.addAll(sem.emitExtension(d, el));
        } else if (d is ExtensionTypeDeclaration) {
          final el = d.declaredFragment!.element;
          if (!want(el.name!) || spec.skip.contains(el.name)) continue;
          chunks.addAll(sem.emitExtensionType(d, el));
        } else if (d is FunctionDeclaration) {
          if (!want(d.name.lexeme)) continue;
          final c = sem.emitFunction(d);
          if (c != null) chunks.add(c);
        } else if (d is TopLevelVariableDeclaration) {
          if (!d.variables.variables.any((v) => want(v.name.lexeme))) continue;
          chunks.addAll(sem.emitTopVar(d));
        } else if (d is GenericTypeAlias || d is FunctionTypeAlias) {
          // aliases are expanded in every resolved type, so none is written
        } else {
          sem.todo('decl', d.runtimeType.toString());
        }
      } catch (err, st) {
        stderr.writeln('error emitting ${d.runtimeType} ${(d as dynamic).declaredFragment?.element?.name}: $err\n$st');
        sem.todo('crash', '$err');
      }
    }
  }

  if (single) {
    final b = StringBuffer('// Code generated by tool/portgen from ${p.basename(argv[2])}; DO NOT EDIT.\n\n');
    for (final c in byFile.values.expand((x) => x)) {
      b.write(c.text);
    }
    for (final r in sem.recordDecls.values) {
      b.write('\n$r');
    }
    writeUnit(p.dirname(argv[3]), p.basename(argv[3]), spec, sem, b.toString().split('\n').skip(2).join('\n'), p.basename(argv[2]));
    for (final n in sem.notes.toSet()) {
      stderr.writeln('note $n');
    }
    return;
  }
  final outDir = dry ? '$repo/out/portgen/${spec.name}' : '$repo/${spec.outDir}';
  final ext = dry ? '.go.txt' : '.go';
  Directory(outDir).createSync(recursive: true);
  for (final f in Directory(outDir).listSync().whereType<File>()) {
    if ((f.path.endsWith('.go') || f.path.endsWith('.go.txt')) && f.readAsStringSync().startsWith('// Code generated by tool/portgen')) f.deleteSync();
  }
  var total = 0, clean = 0;
  final stats = StringBuffer();
  for (final e in byFile.entries) {
    final chunks = e.value;
    if (chunks.isEmpty) continue;
    final base = e.key.out ?? e.key.path.split('/').last.replaceAll('.dart', '');
    final text = StringBuffer();
    for (final c in chunks) {
      text.write(c.text);
      total++;
      if (c.clean) clean++;
      if (!c.clean) stats.writeln('unclean ${e.key.path}: ${c.kind} ${c.name}');
    }
    writeUnit(outDir, '$base$ext', spec, sem, text.toString(), e.key.path);
  }
  final rec = StringBuffer(), recTest = StringBuffer();
  for (final r in sem.recordDecls.entries) {
    (sem.testRecords.contains(r.key) ? recTest : rec).write('${r.value}\n');
  }
  if (rec.isNotEmpty) writeUnit(outDir, 'records_gen$ext', spec, sem, rec.toString(), 'record shapes');
  if (recTest.isNotEmpty) writeUnit(outDir, 'records_gen_test$ext', spec, sem, recTest.toString(), 'record shapes of the tests');
  final rt = File('${Directory.fromUri(Platform.script).parent.parent.path}/runtime/portrt.go.txt');
  writeUnit(outDir, 'portrt$ext', spec, sem, rt.readAsStringSync().replaceFirst(RegExp(r'^package .*\n', multiLine: true), ''), 'runtime helpers', raw: true);

  final seen = <String>{};
  final notes = StringBuffer();
  for (final n in sem.notes) {
    if (seen.add(n)) notes.writeln(n);
  }
  File('$outDir/translation-notes.txt').writeAsStringSync(notes.toString() + stats.toString());
  File('$outDir/alias-sites.txt').writeAsStringSync(([for (final a in sem.aliasSites) a.toString()]..sort()).join('\n') + '\n');
  final miss = sem.missing.entries.map((e) => '${e.key}\t${e.value.replaceFirst('file://$repo/out/portsrc/', 'portsrc:')}').toList()..sort();
  File('$outDir/missing-types.txt').writeAsStringSync('${miss.join('\n')}\n');
  stderr.writeln('${spec.name}: $total declarations, $clean without translation notes, ${sem.missing.length} untranslated types');
  final sites = <String, int>{};
  for (final k in sem.tableSites.values) {
    sites[k] = (sites[k] ?? 0) + 1;
  }
  stderr.writeln('  map and set creations: ${sites['ordered'] ?? 0} ordered, ${sites['hashed'] ?? 0} hashed, ${sites['plain'] ?? 0} plain, ${sites['unordered'] ?? 0} HashMap or HashSet; ${order.variables} variables, ${sem.plainVars.length} plain');
  final cats = sem.stats.entries.toList()..sort((a, b) => b.value.compareTo(a.value));
  for (final c in cats) {
    stderr.writeln('  note ${c.key}: ${c.value}');
  }
}

void writeUnit(String dir, String name, UnitSpec spec, Sem sem, String body, String from, {bool raw = false}) {
  final imps = <String>{...sem.imports};
  for (final std in ['strconv', 'strings', 'fmt', 'math', 'regexp', 'sync']) {
    if (RegExp('\\b$std\\.').hasMatch(body)) imps.add(std);
  }
  if (RegExp(r'\batomic\.').hasMatch(body)) imps.add('sync/atomic');
  if (raw) {
    for (final std in ['cmp', 'sort', 'strings', 'fmt', 'math', 'strconv', 'hash/maphash', 'reflect', 'sync', 'sync/atomic', 'unicode/utf8']) {
      if (RegExp('\\b${std.split('/').last}\\.').hasMatch(body)) imps.add(std);
    }
  }
  final b = StringBuffer('// Code generated by tool/portgen from $from; DO NOT EDIT.\n\npackage ${spec.package}\n\n');
  final lines = <String>[];
  for (final i in imps.toList()..sort()) {
    final path = spec.imports[i] ?? i;
    final used = RegExp('\\b${i.split('/').last}\\.').hasMatch(body) || spec.imports.containsKey(i) && RegExp('\\b$i\\.').hasMatch(body);
    if (used) lines.add('\t"$path"');
  }
  if (lines.isNotEmpty) b.write('import (\n${lines.join('\n')}\n)\n\n');
  b.write(body);
  File('$dir/$name').writeAsStringSync(b.toString());
}

class _Defaults extends RecursiveAstVisitor<void> {
  final Sem sem;
  _Defaults(this.sem);

  @override
  void visitFormalParameterList(FormalParameterList node) {
    for (final p in node.parameters) {
      final d = p.defaultClause;
      final el = p.declaredFragment?.element;
      if (d != null && el != null) sem.defaults[el] = d.value;
    }
    super.visitFormalParameterList(node);
  }
}

class _LazyOwners extends RecursiveAstVisitor<void> {
  final Sem sem;
  _LazyOwners(this.sem);

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    if (node.operator.lexeme == '??=') {
      final w = node.writeElement;
      final v = w is PropertyAccessorElement ? w.variable : w;
      final o = v?.enclosingElement;
      if (v is FieldElement && !v.isStatic && o is InterfaceElement) {
        sem.lazyOwners.add(sem.keyOf(o));
        sem.lazyFields.add('${sem.keyOf(o)}.${v.name}');
      }
    }
    super.visitAssignmentExpression(node);
  }
}
