// Checks the oracle against the expectations the upstream tests assert, fixture by fixture.
//
//   dart run bin/upstream.dart <fixtures dir> --sdk=<dart sdk> [--suite=<name>] [--report=<file>]
//
// elements: the fixture's own ElementTextConfiguration through the vendored getLibraryText must
//   print exactly the text the test expects.
// diagnostics: getErrors for each file the test checked, as a set of (offset, length, code,
//   message), must equal the test's expected diagnostics. Lint expectations match on offset
//   and length of any lint diagnostic.
// Report lines: OK|DIFF|ERR <tab> suite/name <tab> detail.
import 'dart:convert';
import 'dart:io';

import 'package:analyzer/error/error.dart';
import 'package:analyzer/dart/analysis/results.dart';
import 'package:dartgo_oracle/analysis_common.dart';
import 'package:dartgo_oracle/vendor/element_text.dart';
import 'package:path/path.dart' as p;

Set<String> _set(Object? v) => {for (final x in (v as List? ?? const [])) x as String};

void _flag(ElementTextConfiguration c, String name, bool v) {
  switch (name) {
    case 'withAllSupertypes':
      c.withAllSupertypes = v;
    case 'withCodeRanges':
      c.withCodeRanges = v;
    case 'withConstantInitializers':
      c.withConstantInitializers = v;
    case 'withConstructors':
      c.withConstructors = v;
    case 'withDefaultType':
      c.withDefaultType = v;
    case 'withDisplayName':
      c.withDisplayName = v;
    case 'withExportScope':
      c.withExportScope = v;
    case 'withFunctionTypeParameters':
      c.withFunctionTypeParameters = v;
    case 'withImports':
      c.withImports = v;
    case 'withLibraryAugmentations':
      c.withLibraryAugmentations = v;
    case 'withLibraryFragments':
      c.withLibraryFragments = v;
    case 'withMetadata':
      c.withMetadata = v;
    case 'withNonSynthetic':
      c.withNonSynthetic = v;
    case 'withRedirectedConstructors':
      c.withRedirectedConstructors = v;
    case 'withReferences':
      c.withReferences = v;
    case 'withReturnType':
      c.withReturnType = v;
    case 'withSyntheticDartCoreImport':
      c.withSyntheticDartCoreImport = v;
    case 'withSyntheticGetters':
      c.withSyntheticGetters = v;
    default:
      throw 'unknown configuration flag $name';
  }
}

ElementTextConfiguration _configuration(Map<String, Object?> e) {
  final c = ElementTextConfiguration();
  final flags = (e['flags'] as Map).cast<String, Object?>();
  final calls = (e['calls'] as List).cast<Map<String, Object?>>();
  for (final call in calls) {
    final args = (call['args'] as Map).cast<String, Object?>();
    switch (call['name']) {
      case 'forSinceSdkVersion':
        c.withConstantInitializers = false;
        c.withConstructors = false;
        c.withImports = false;
        c.withMetadata = false;
      case 'forPromotableFields':
        c.forPromotableFields(
          classNames: _set(args['classNames']),
          enumNames: _set(args['enumNames']),
          extensionTypeNames: _set(args['extensionTypeNames']),
          mixinNames: _set(args['mixinNames']),
          fieldNames: _set(args['fieldNames']),
        );
      case 'forClassConstructors':
        c.forClassConstructors(classNames: _set(args['classNames']));
      default:
        throw 'unknown configuration call ${call['name']}';
    }
  }
  for (final f in flags.entries) {
    _flag(c, f.key, f.value as bool);
  }
  return c;
}

String _firstDiff(String want, String got) {
  final w = want.split('\n');
  final g = got.split('\n');
  for (var i = 0; i < w.length || i < g.length; i++) {
    final a = i < w.length ? w[i] : '<end>';
    final b = i < g.length ? g[i] : '<end>';
    if (a != b) return 'line ${i + 1}: want ${jsonEncode(a)} got ${jsonEncode(b)}';
  }
  return 'same lines';
}

class Item {
  final int offset;
  final int length;
  final String code;
  final String? message;
  final bool isError;
  Item(this.offset, this.length, this.code, this.message, [this.isError = false]);
  String get key => '$offset:$length:$code';
  @override
  String toString() => '$offset+$length $code${message == null ? '' : ' ${jsonEncode(message)}'}';
}

Map<String, String> _codeTable(String path) {
  final out = <String, String>{};
  for (final l in File(path).readAsLinesSync()) {
    final f = l.split('\t');
    if (f[0] == 'code') out['diag.${f[1]}'] = f[2];
  }
  return out;
}

Future<void> main(List<String> args) async {
  final pos = args.where((a) => !a.startsWith('--')).toList();
  String? sdk = Platform.environment['DARTGO_SDK'];
  String? suiteOnly;
  String? reportPath;
  String? filter;
  for (final a in args) {
    if (a.startsWith('--filter=')) filter = a.substring(9);
    if (a.startsWith('--sdk=')) sdk = a.substring(6);
    if (a.startsWith('--suite=')) suiteOnly = a.substring(8);
    if (a.startsWith('--report=')) reportPath = a.substring(9);
  }
  if (pos.length != 1 || sdk == null) {
    stderr.writeln('usage: upstream.dart <fixtures dir> --sdk=<dart sdk> [--suite=<name>] [--report=<file>]');
    exit(64);
  }
  final fixtures = p.normalize(Directory(pos[0]).absolute.path);
  final table = _codeTable(p.join(fixtures, 'diagnostic_codes.txt'));
  var seen = 0;
  final report = StringBuffer();
  final counts = <String, Map<String, int>>{};
  void note(String suite, String kind, String status) {
    final m = counts.putIfAbsent('$suite/$kind', () => {});
    m[status] = (m[status] ?? 0) + 1;
  }

  final suites = Directory(fixtures)
      .listSync()
      .whereType<Directory>()
      .where((d) => !p.basename(d.path).startsWith('_'))
      .map((d) => d.path)
      .toList()
    ..sort();
  for (final suiteDir in suites) {
    final suite = p.basename(suiteDir);
    if (suiteOnly != null && suite != suiteOnly) continue;
    final dirs = Directory(suiteDir).listSync().whereType<Directory>().map((d) => d.path).toList()..sort();
    for (final dir in dirs) {
      final name = '$suite/${p.basename(dir)}';
      if (filter != null && !name.contains(filter)) continue;
      final metaFile = File(p.join(dir, 'fixture.json'));
      if (!metaFile.existsSync()) continue;
      final meta = jsonDecode(metaFile.readAsStringSync()) as Map<String, Object?>;
      final elements = meta['elements'] as Map<String, Object?>?;
      final diags = meta['diagnostics'] as Map<String, Object?>?;
      if (elements == null && diags == null) continue;
      if (++seen % 500 == 0) resetByteStore();
      Project? project;
      try {
        project = Project.open(dir, sdk);
        if (elements != null) {
          final file = p.join(dir, 'lib/test.dart');
          final ctx = project.contexts.single;
          final lib = await project.libraryOf(ctx, file);
          if (lib == null) throw 'no library';
          final got = getLibraryText(library: lib, configuration: _configuration(elements));
          final want = elements['expected'] as String;
          if (got == want) {
            note(suite, 'elements', 'OK');
            report.writeln('OK\t$name\t');
          } else {
            note(suite, 'elements', 'DIFF');
            report.writeln('DIFF\t$name\t${_firstDiff(want, got)}');
          }
        }
        if (diags != null) {
          final expectedByFile = (diags['expected'] as Map).cast<String, Object?>();
          var ok = true;
          final detail = <String>[];
          for (final rel in (diags['checkedFiles'] as List).cast<String>()) {
            final path = p.join(dir, rel);
            final ctx = project.contexts.single;
            final result = await ctx.currentSession.getErrors(path);
            final actual = <Item>[];
            if (result is ErrorsResult) {
              for (final d in result.diagnostics) {
                final lint = d.diagnosticCode.type == DiagnosticType.LINT;
                actual.add(Item(d.offset, d.length, lint ? 'lint' : d.diagnosticCode.lowerCaseUniqueName, d.problemMessage.messageText(includeUrl: false).replaceAll(dir, '/home/test').trimRight(), d.diagnosticCode.severity == DiagnosticSeverity.ERROR));
              }
            }
            final expected = <Item>[];
            for (final e in ((expectedByFile[rel] as List?) ?? const []).cast<Map<String, Object?>>()) {
              final code = e['code'] as String;
              final unique = code.startsWith('lint.') ? 'lint' : table[code];
              if (unique == null) throw 'unknown code $code';
              expected.add(Item(e['offset'] as int, e['length'] as int, unique.toLowerCase(), (e['message'] as String?)?.replaceAll(r'\n', '\n').trimRight()));
            }
            if ((diags['scope'] as String).startsWith('rule:')) {
              final listed = {for (final e in expected) e.code};
              actual.removeWhere((a) => !a.isError && a.code != 'lint' && !listed.contains(a.code));
            }
            int cmp(Item a, Item b) {
              var c = a.offset.compareTo(b.offset);
              if (c != 0) return c;
              c = a.length.compareTo(b.length);
              return c != 0 ? c : a.code.compareTo(b.code);
            }

            actual.sort(cmp);
            expected.sort(cmp);
            final aKeys = actual.map((i) => i.key).toList();
            final eKeys = expected.map((i) => i.key).toList();
            var fileOk = aKeys.length == eKeys.length;
            for (var i = 0; fileOk && i < aKeys.length; i++) {
              if (aKeys[i] != eKeys[i]) fileOk = false;
              final em = expected[i].message;
              if (fileOk && em != null && em.isNotEmpty && em != actual[i].message) {
                fileOk = false;
                detail.add('$rel message: want ${jsonEncode(em)} got ${jsonEncode(actual[i].message)}');
              }
            }
            if (!fileOk) {
              ok = false;
              if (detail.isEmpty || !detail.last.startsWith('$rel message')) {
                detail.add('$rel want [${expected.join('; ')}] got [${actual.join('; ')}]');
              }
            }
          }
          note(suite, 'diagnostics', ok ? 'OK' : 'DIFF');
          report.writeln('${ok ? 'OK' : 'DIFF'}\t$name\t${detail.join(' | ')}');
        }
      } catch (e) {
        note(suite, elements != null ? 'elements' : 'diagnostics', 'ERR');
        report.writeln('ERR\t$name\t${e.toString().split('\n').first}');
      } finally {
        await project?.dispose();
      }
    }
  }
  final summary = StringBuffer();
  for (final e in counts.entries) {
    final total = e.value.values.fold<int>(0, (a, b) => a + b);
    final ok = e.value['OK'] ?? 0;
    summary.writeln('${e.key}: $ok/$total OK (${(100 * ok / total).toStringAsFixed(1)}%) ${e.value}');
  }
  if (reportPath != null) File(reportPath).writeAsStringSync(report.toString());
  stdout.write(summary);
}
