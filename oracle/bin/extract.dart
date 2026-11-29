// Pulls test snippets out of the analyzer and linter test suites into fixture packages.
//
//   dart run bin/extract.dart <sdk checkout> <fixtures dir> [--suite=<name>] [--limit=<n>]
//   Use --suite=linter-rules with --add-flutter or --add-pubspec to add missing fixtures.
//
// Suites: summary-elements, diagnostics, resolution, linter-rules. Each extracted test becomes
// <fixtures>/<suite>/<file>__<test>/ with pubspec.yaml, analysis_options.yaml,
// .dart_tool/package_config.json, the test's files and fixture.json (the expectations the test
// asserts). Writes <fixtures>/extraction_summary.txt and <fixtures>/skipped.tsv.
import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/features.dart';
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:dartgo_oracle/extract/extractor.dart';
import 'package:dartgo_oracle/extract/mock_flutter.dart';
import 'package:path/path.dart' as p;

class Suite {
  final String name;
  final String dir;
  final String mode;
  final String base;
  final bool recursive;
  const Suite(this.name, this.dir, this.mode, this.base, {this.recursive = false});
}

const suites = [
  Suite('summary-elements', 'pkg/analyzer/test/src/summary/elements', 'elements', 'ElementsBaseTest'),
  Suite('diagnostics', 'pkg/analyzer/test/src/diagnostics', 'diagnostics', 'PubPackageResolutionTest'),
  Suite('resolution', 'pkg/analyzer/test/src/dart/resolution', 'resolution', 'PubPackageResolutionTest', recursive: true),
  Suite('linter-rules', 'pkg/linter/test/rules', 'lint', 'LintRuleTest'),
];

const semanticGetters = {
  'testFile',
  'testPackageRootPath',
  'testPackageLibPath',
  'workspaceRootPath',
  'collectionIncludedPaths',
  'packagesRootPath',
  'sdkRoot',
  'additionalMockSdkLibraries',
};

const pubspecLintRules = {
  'depend_on_referenced_packages',
  'package_names',
  'remove_deprecations_in_breaking_versions',
  'secure_pubspec_urls',
  'sort_pub_dependencies',
};

Future<void> main(List<String> args) async {
  final pos = args.where((a) => !a.startsWith('--')).toList();
  if (pos.length != 2) {
    stderr.writeln('usage: extract.dart <sdk checkout> <fixtures dir> [--suite=<name>] [--limit=<n>]');
    exit(64);
  }
  final sdk = pos[0];
  final out = Directory(pos[1])..createSync(recursive: true);
  String? only;
  int? limit;
  for (final a in args) {
    if (a.startsWith('--suite=')) only = a.substring(8);
    if (a.startsWith('--limit=')) limit = int.parse(a.substring(8));
  }
  final addFlutter = args.contains('--add-flutter');
  final addPubspec = args.contains('--add-pubspec');
  final append = addFlutter || addPubspec;
  if (append && (only != 'linter-rules' || limit != null)) {
    stderr.writeln('incremental extraction requires --suite=linter-rules without --limit');
    exit(64);
  }
  final summaryFile = File(p.join(out.path, 'extraction_summary.txt'));
  final skippedFile = File(p.join(out.path, 'skipped.tsv'));
  final skippedLines = append
      ? skippedFile.readAsLinesSync()
          .where((line) => !line.startsWith('linter-rules\t')).toList()
      : <String>[];
  _vendorMeta(out.path);
  if (only == null || only == 'linter-rules') {
    vendorMockFlutter(sdk, p.join(out.path, '_packages', 'flutter'));
  }
  final summary = StringBuffer();
  for (final suite in suites) {
    if (only != null && suite.name != only) continue;
    final suiteDir = Directory(p.join(out.path, suite.name));
    if (!append && suiteDir.existsSync()) suiteDir.deleteSync(recursive: true);
    final files = Directory(p.join(sdk, suite.dir))
        .listSync(recursive: suite.recursive)
        .whereType<File>()
        .where((f) => f.path.endsWith('_test.dart'))
        .map((f) => f.path)
        .toList()
      ..sort();
    final fixtures = <Fixture>[];
    final reasons = <String, int>{};
    var total = 0;
    void skip(String file, String cls, String test, String reason) {
      total++;
      reasons[reason] = (reasons[reason] ?? 0) + 1;
      skippedLines.add('${suite.name}\t${p.relative(file, from: sdk)}\t$cls.$test\t$reason');
    }

    for (final path in files) {
      final rel = p.relative(path, from: sdk);
      if (rel.endsWith('test_all.dart')) continue;
      final unit = parseString(
        content: File(path).readAsStringSync(),
        featureSet: FeatureSet.latestLanguageVersion(),
        throwIfDiagnostics: false,
      ).unit;
      final classes = {
        for (final d in unit.declarations)
          if (d is ClassDeclaration) d.namePart.typeName.lexeme: d,
      };
      for (final decl in unit.declarations) {
        if (decl is! ClassDeclaration) continue;
        final tests = [
          for (final m in decl.body.members)
            if (m is MethodDeclaration && m.name.lexeme.startsWith('test_')) m,
        ];
        if (tests.isEmpty) continue;
        final cname = decl.namePart.typeName.lexeme;
        ClassInfo? info;
        String? classSkip;
        try {
          info = readClass(decl, suite.name);
          final chain = <ClassDeclaration>[];
          for (ClassDeclaration? c = decl; c != null;) {
            chain.insert(0, c);
            final parent = c.extendsClause?.superclass.name.lexeme;
            c = parent == null ? null : classes[parent];
            if (c != null && c.withClause != null) {
              for (final m in c.withClause!.mixinTypes) {
                final lang = languageMixins[m.name.lexeme];
                if (lang != null) info.language = lang;
              }
            }
          }
          for (final c in chain) {
            _readMembers(c, info, suite);
          }
        } on Skip catch (s) {
          classSkip = s.reason;
        }
        for (final t in tests) {
          final tname = t.name.lexeme;
          final annotations = t.metadata.map((a) => a.name.name.toLowerCase()).toSet();
          if (annotations.contains('failingtest')) {
            skip(path, cname, tname, 'marked failingTest');
            continue;
          }
          if (annotations.contains('skippedtest')) {
            skip(path, cname, tname, 'marked skippedTest');
            continue;
          }
          if (classSkip != null) {
            skip(path, cname, tname, classSkip);
            continue;
          }
          final fx = Fixture(suite.name, rel, cname, tname)
            ..language = info!.language
            ..experiments = [...?info.experiments ?? defaultExperiments]
            ..lintRule = suite.mode == 'lint' ? info.lintRule : null
            ..meta = info.addMeta
            ..flutter = suite.mode == 'lint' && info.addFlutter;
          try {
            if (info.addFlutter && suite.mode != 'lint') {
              throw Skip('needs the mock flutter package');
            }
            Interpreter(fx, info, suite.mode == 'elements' ? 'elements' : suite.mode).run(t.body);
            if (fx.files.isEmpty) throw Skip('no code written');
            if (suite.mode == 'elements' && fx.expectedElements == null) {
              throw Skip('no checkElementText');
            }
            if (suite.mode == 'lint' && !fx.diagnosticsAsserted) {
              throw Skip('no lint assertion');
            }
            if ((suite.mode == 'diagnostics') &&
                !fx.diagnosticsAsserted &&
                fx.nodes.isEmpty) {
              throw Skip('no diagnostic or node expectation');
            }
            total++;
            fixtures.add(fx);
          } on Skip catch (s) {
            skip(path, cname, tname, s.reason);
          } catch (e) {
            skip(path, cname, tname, 'extractor error: ${e.runtimeType}');
          }
        }
      }
    }
    final byKey = <String, int>{};
    for (final f in fixtures) {
      byKey[f.key.toLowerCase()] = (byKey[f.key.toLowerCase()] ?? 0) + 1;
    }
    final used = <String>{};
    final existing = <(String, String, String)>{};
    if (append) {
      for (final dir in suiteDir.listSync().whereType<Directory>()) {
        used.add(p.basename(dir.path).toLowerCase());
        final info = jsonDecode(File(p.join(dir.path, 'fixture.json')).readAsStringSync()) as Map;
        existing.add((info['source'] as String, info['class'] as String, info['test'] as String));
      }
    }
    var written = 0;
    for (final fx in fixtures) {
      if (limit != null && written >= limit) break;
      if (append &&
          (!(addFlutter && fx.flutter || addPubspec && pubspecLintRules.contains(fx.lintRule)) ||
          existing.contains((fx.sourceFile, fx.className, fx.testName)))) {
        continue;
      }
      var name = fx.key;
      if (byKey[name.toLowerCase()]! > 1) name = '${fx.key}__${fx.className}';
      for (var n = 2; !used.add(name.toLowerCase()); n++) {
        name = '${fx.key}__${fx.className}__$n';
      }
      final dir = Directory(p.join(suiteDir.path, name));
      writeFixture(dir, fx, _meta(fx, suite));
      written++;
    }
    if (append) stdout.writeln('Added $written fixtures');
    summary.writeln('${suite.name}: $total tests, ${fixtures.length} extracted, ${total - fixtures.length} skipped');
    final sorted = reasons.entries.toList()..sort((a, b) => b.value.compareTo(a.value));
    for (final e in sorted) {
      summary.writeln('  ${e.value}\t${e.key}');
    }
  }
  final previous = append ? summaryFile.readAsStringSync() : '';
  final start = previous.indexOf('linter-rules:');
  summaryFile.writeAsStringSync(
    '${start < 0 ? previous : previous.substring(0, start)}$summary',
  );
  skippedLines.sort();
  skippedFile.writeAsStringSync('${skippedLines.join('\n')}\n');
  stdout.write(summary);
}

void _readMembers(ClassDeclaration decl, ClassInfo info, Suite suite) {
  final scratch = Fixture(suite.name, '', info.name, '');
  for (final m in decl.body.members) {
    if (m is MethodDeclaration && m.isGetter) {
      final n = m.name.lexeme;
      final body = m.body;
      Expression? expr;
      if (body is ExpressionFunctionBody) {
        expr = body.expression;
      } else if (body is BlockFunctionBody &&
          body.block.statements.length == 1 &&
          body.block.statements.first is ReturnStatement) {
        expr = (body.block.statements.first as ReturnStatement).expression;
      }
      // The fixture package already keeps lib/test.dart outside the test
      // directory. This SDK override has no additional effect on the lint.
      if (suite.mode == 'lint' && n == 'testPackageRootPath' &&
          expr?.toSource() == r"'$workspaceRootPath/lib'") {
        continue;
      }
      if (semanticGetters.contains(n)) throw Skip('class overrides $n');
      if (expr == null) continue;
      final it = Interpreter(scratch, info, suite.mode);
      switch (n) {
        case 'testPackageLanguageVersion':
          info.language = it.eval(expr) as String?;
        case 'experiments':
          scratch.experiments = [];
          info.experiments = [for (final x in it.eval(expr) as List) x as String];
          scratch.experiments = info.experiments!;
        case 'lintRule':
          final v = it.eval(expr);
          info.lintRule = v is String ? v : null;
          if (info.lintRule == null) throw Skip('unreadable lintRule');
        case 'addMetaPackageDep':
          info.addMeta = it.eval(expr) == true;
        case 'addFixnumPackageDep':
        case 'addTestReflectiveLoaderPackageDep':
          if (it.eval(expr) == true) throw Skip('needs the mock ${n.substring(3, n.length - 10)} package');
        case 'addFlutterPackageDep':
          info.addFlutter = it.eval(expr) == true;
        case 'sourceReferencingMeta':
          if (info.lintRule == 'depend_on_referenced_packages') {
            info.constants[n] = it.eval(expr);
          }
      }
    } else if (m is MethodDeclaration && m.name.lexeme == 'setUp') {
      final body = m.body;
      if (body is! BlockFunctionBody) throw Skip('setUp is not a block');
      for (final s in body.block.statements) {
        if (s.toSource().startsWith('super.setUp')) continue;
        info.setUp.add(s);
      }
    } else if (m is MethodDeclaration && m.name.lexeme == 'testVersion' &&
        info.lintRule == 'remove_deprecations_in_breaking_versions') {
      info.testVersion = m;
    }
  }
}

Map<String, Object?> _meta(Fixture fx, Suite suite) {
  final byFile = <String, List<Map<String, Object?>>>{};
  for (final e in fx.expectedDiagnostics) {
    byFile.putIfAbsent(e.file, () => []).add(e.toJson());
  }
  return {
    'suite': fx.suite,
    'source': fx.sourceFile,
    'class': fx.className,
    'test': fx.testName,
    'language': fx.language,
    'experiments': fx.experiments,
    'meta': fx.meta,
    if (fx.flutter) 'flutter': true,
    if (fx.packages.isNotEmpty) 'packages': fx.packages.keys.toList()..sort(),
    'ignoredAsserts': fx.ignoredAsserts,
    if (fx.printerConfig.isNotEmpty) 'printerConfig': fx.printerConfig,
    if (fx.expectedElements != null)
      'elements': {
        'flags': fx.elementFlags,
        'calls': fx.elementCalls,
        'expected': fx.expectedElements,
      },
    if (fx.diagnosticsAsserted)
      'diagnostics': {
        'scope': fx.diagnosticScope,
        'checkedFiles': fx.checkedFiles.toList()..sort(),
        'expected': byFile,
      },
    if (fx.nodes.isNotEmpty) 'nodes': [for (final n in fx.nodes) n.toJson()],
  };
}

void _vendorMeta(String fixtures) {
  final dest = Directory(p.join(fixtures, '_packages', 'meta'));
  if (dest.existsSync()) return;
  final config = jsonDecode(File('.dart_tool/package_config.json').readAsStringSync()) as Map;
  final entry = (config['packages'] as List).cast<Map>().firstWhere((e) => e['name'] == 'meta');
  final root = Directory.fromUri(Uri.parse(entry['rootUri'] as String).isAbsolute
      ? Uri.parse(entry['rootUri'] as String)
      : File('.dart_tool/package_config.json').absolute.parent.uri.resolve(entry['rootUri'] as String));
  for (final f in Directory(p.join(root.path, 'lib')).listSync(recursive: true).whereType<File>()) {
    final target = File(p.join(dest.path, p.relative(f.path, from: root.path)));
    target.parent.createSync(recursive: true);
    f.copySync(target.path);
  }
  File(p.join(root.path, 'LICENSE')).copySync((File(p.join(dest.path, 'LICENSE'))..createSync(recursive: true)).path);
  File(p.join(dest.path, 'pubspec.yaml')).writeAsStringSync('name: meta\nenvironment:\n  sdk: ^3.0.0\n');
}
