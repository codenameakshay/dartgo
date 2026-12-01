// Turns analyzer and linter test methods into fixture packages.
//
// A test method is read statement by statement with a small interpreter that knows the test
// helpers (newFile, buildLibrary, resolveTestCodeWithDiagnostics, assertDiagnostics, ...).
// Anything it cannot read makes the test a skip with a reason.
import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/features.dart';
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/src/dart/analysis/experiments.dart';
import 'package:path/path.dart' as p;

import 'markup.dart';

class Skip implements Exception {
  final String reason;
  Skip(this.reason);
  @override
  String toString() => reason;
}

class FileRef {
  final String path;
  FileRef(this.path);
}

class Raw {
  final String source;
  Raw(this.source);
}

class CodeRef {
  final String name;
  CodeRef(this.name);
}

class LibraryRef {}

class NodeExpectation {
  final String kind;
  final String query;
  final String expected;
  NodeExpectation(this.kind, this.query, this.expected);
  Map<String, Object?> toJson() => {
    'kind': kind,
    'query': query,
    'expected': expected,
  };
}

const packageRoot = '/home/test';

const defaultExperiments = <String>['augmentations', 'enhanced-parts', 'static-extensions', 'variance'];

final String latestLanguageVersion =
    '${ExperimentStatus.currentVersion.major}.${ExperimentStatus.currentVersion.minor}';

final Map<String, String> _experimentByIdent = {
  for (final k in ExperimentStatus.knownFeatures.keys) _ident(k): k,
};

String _ident(String flag) => flag.replaceAll('-', '_').toLowerCase();

String _camelToSnake(String s) => s.replaceAllMapped(
  RegExp(r'[A-Z]'),
  (m) => '_${m.group(0)!.toLowerCase()}',
);

String? experimentFlag(String field) =>
    _experimentByIdent[_camelToSnake(field)] ?? _experimentByIdent[field.toLowerCase()];

const languageMixins = {
  'WithLanguage219Mixin': '2.19',
  'WithoutConstructorTearoffsMixin': '2.14',
  'WithoutEnhancedEnumsMixin': '2.16',
  'WithoutPrivateNamedParametersMixin': '3.9',
  'LanguageVersion219Mixin': '2.19',
  'BeforeConstructorTearoffsMixin': '2.14',
  'BeforeEnhancedEnumsMixin': '2.16',
  'BeforePatternsMixin': '2.19',
  'BeforePrivateNamedParametersMixin': '3.9',
};

const neutralMixins = {'WithStrictCastsMixin'};

class ClassInfo {
  final String name;
  String? language;
  List<String>? experiments;
  String? lintRule;
  bool addMeta = false;
  bool addFlutter = false;
  List<Statement> setUp = [];
  final Map<String, Object?> constants = {};
  MethodDeclaration? testVersion;
  bool strictCasts = false;
  ClassInfo(this.name);
}

class Fixture {
  final String suite;
  final String sourceFile;
  final String className;
  final String testName;
  final Map<String, String> files = {};
  final Set<String> checkedFiles = {};
  String? language;
  List<String> experiments = [];
  String? analysisOptions;
  String? pubspec;
  bool meta = false;
  bool flutter = false;
  final Map<String, Map<String, String>> packages = {};
  bool resolved = false;
  String? lintRule;

  Map<String, Object?> elementFlags = {};
  List<Map<String, Object?>> elementCalls = [];
  String? expectedElements;

  final List<Expected> expectedDiagnostics = [];
  String diagnosticScope = 'all';
  bool diagnosticsAsserted = false;
  final List<NodeExpectation> nodes = [];
  final Map<String, Object?> printerConfig = {};
  int ignoredAsserts = 0;

  Fixture(this.suite, this.sourceFile, this.className, this.testName);

  String get key => '${p.basenameWithoutExtension(sourceFile).replaceAll(RegExp(r'_test$'), '')}__$testName';
}

class Interpreter {
  final Fixture fx;
  final ClassInfo cls;
  final String mode;
  final Map<String, Object?> env = {};
  final Map<int, ExpectedContext> contexts = {};

  Interpreter(this.fx, this.cls, this.mode) {
    env.addAll(cls.constants);
  }

  static String normalize(String path) => p.posix.normalize(path);

  String relative(String path) {
    path = normalize(path);
    if (path == packageRoot) return '.';
    if (!path.startsWith('$packageRoot/')) {
      throw Skip('file outside the test package: $path');
    }
    return path.substring(packageRoot.length + 1);
  }

  Object? eval(Object node) {
    final e = node is Argument ? node.argumentExpression : node as Expression;
    if (e is ParenthesizedExpression) return eval(e.expression);
    if (e is SimpleStringLiteral) return e.value;
    if (e is AdjacentStrings) {
      return e.strings.map((s) => eval(s) as String).join();
    }
    if (e is StringInterpolation) {
      final b = StringBuffer();
      for (final el in e.elements) {
        if (el is InterpolationString) {
          b.write(el.value);
        } else if (el is InterpolationExpression) {
          final v = eval(el.expression);
          b.write(v is FileRef ? v.path : v);
        }
      }
      return b.toString();
    }
    if (e is IntegerLiteral) return e.value;
    if (e is BooleanLiteral) return e.value;
    if (e is NullLiteral) return null;
    if (e is BinaryExpression && e.operator.lexeme == '+') {
      final l = eval(e.leftOperand);
      final r = eval(e.rightOperand);
      if (l is String && r is String) return l + r;
    }
    if (e is ListLiteral) {
      final out = <Object?>[];
      for (final el in e.elements) {
        if (el is SpreadElement) {
          final inner = el.expression;
          if (inner is PropertyAccess &&
              inner.target is SuperExpression &&
              inner.propertyName.name == 'experiments') {
            out.addAll(fx.experiments);
          } else {
            final v = eval(inner);
            if (v is List) {
              out.addAll(v);
            } else {
              throw Skip('spread of unknown value');
            }
          }
        } else if (el is Expression) {
          out.add(eval(el));
        } else {
          throw Skip('collection element');
        }
      }
      return out;
    }
    if (e is SetOrMapLiteral) {
      if (e.isSet) {
        return [for (final el in e.elements) eval(el as Expression)];
      }
      final m = <Object?, Object?>{};
      for (final el in e.elements) {
        if (el is MapLiteralEntry) {
          m[eval(el.key)] = eval(el.value);
        } else {
          throw Skip('map element');
        }
      }
      return m;
    }
    if (e is SimpleIdentifier) {
      final name = e.name;
      if (env.containsKey(name)) return env[name];
      switch (name) {
        case 'testPackageRootPath':
          return packageRoot;
        case 'testPackageLibPath':
          return '$packageRoot/lib';
        case 'testPackagePubspecPath':
          if (mode == 'lint') return '$packageRoot/pubspec.yaml';
        case 'workspaceRootPath':
          return '/home';
        case 'testFile':
          return FileRef('$packageRoot/lib/test.dart');
        case 'experiments':
          return fx.experiments;
        case 'testPackageTestPath':
          return '$packageRoot/test';
      }
      throw Skip('unknown identifier $name');
    }
    if (e is PrefixedIdentifier) {
      final prefix = e.prefix.name;
      final name = e.identifier.name;
      if (prefix == 'diag') return CodeRef(name);
      if (prefix == 'LintNames') return name;
      if (prefix == 'Feature' || prefix == 'ExperimentalFeatures') {
        return Raw('$prefix.$name');
      }
      if (name == 'ruleName') return _camelToSnake(prefix).replaceFirst('_', '');
      final target = env[prefix];
      if (target is FileRef && name == 'path') return target.path;
      if (target is FileRef && name == 'parent') {
        return FileRef(p.posix.dirname(target.path));
      }
      throw Skip('unknown property $prefix.$name');
    }
    if (e is PropertyAccess) {
      final t = e.target;
      if (t is PrefixedIdentifier &&
          (t.prefix.name == 'Feature' || t.prefix.name == 'ExperimentalFeatures') &&
          e.propertyName.name == 'enableString') {
        final flag = experimentFlag(t.identifier.name);
        if (flag == null) throw Skip('unknown experiment ${t.identifier.name}');
        return flag;
      }
      if (t is PrefixedIdentifier && t.prefix.name == 'diag') {
        throw Skip('property of a diagnostic code');
      }
      final tv = t == null ? null : eval(t);
      if (tv is FileRef && e.propertyName.name == 'path') return tv.path;
      throw Skip('unknown property access ${e.toSource()}');
    }
    if (e is MethodInvocation) {
      final name = e.methodName.name;
      final args = e.argumentList.arguments;
      switch (name) {
        case 'getFile':
        case 'getFolder':
        case 'convertPath':
          final v = eval(args.first);
          return name == 'convertPath' ? v : FileRef(v as String);
        case 'newFile':
          return _newFile(args);
        case 'analysisOptionsContent':
          return _optionsContent(e);
        case 'join':
          break;
      }
    }
    throw Skip('unsupported expression ${e.runtimeType}');
  }

  String _optionsContent(MethodInvocation e) {
    var experiments = <String>[];
    final rules = <String>[];
    final unignorable = <String>[];
    final language = <String>[];
    for (final a in e.argumentList.arguments) {
      if (a is! NamedArgument) throw Skip('positional options argument');
      final n = a.name.lexeme;
      final v = eval(a.argumentExpression);
      switch (n) {
        case 'experiments':
          experiments = [for (final x in v as List) x as String];
        case 'rules':
          rules.addAll([for (final x in v as List) x as String]);
        case 'unignorableNames':
          unignorable.addAll([for (final x in v as List) x as String]);
        case 'strictCasts':
          if (v == true) language.add('    strict-casts: true');
        case 'strictInference':
          if (v == true) language.add('    strict-inference: true');
        case 'strictRawTypes':
          if (v == true) language.add('    strict-raw-types: true');
        default:
          throw Skip('options argument $n');
      }
    }
    final b = StringBuffer();
    if (experiments.isNotEmpty || language.isNotEmpty || unignorable.isNotEmpty) {
      b.writeln('analyzer:');
      if (experiments.isNotEmpty) {
        b.writeln('  enable-experiment:');
        for (final x in experiments) {
          b.writeln('    - $x');
        }
      }
      if (language.isNotEmpty) {
        b.writeln('  language:');
        language.forEach(b.writeln);
      }
      if (unignorable.isNotEmpty) {
        b.writeln('  cannot-ignore:');
        for (final x in unignorable) {
          b.writeln('    - $x');
        }
      }
    }
    if (rules.isNotEmpty) {
      b.writeln('linter:');
      b.writeln('  rules:');
      for (final x in rules) {
        b.writeln('    - $x');
      }
    }
    return b.toString();
  }

  FileRef _newFile(List<Argument> args) {
    final path = _path(eval(args[0]));
    final content = eval(args[1]);
    if (content is! String) throw Skip('file content is not a string');
    fx.files[relative(path)] = content;
    return FileRef(path);
  }

  String _path(Object? v) {
    if (v is FileRef) return v.path;
    if (v is String) return v;
    throw Skip('path is not a string');
  }

  String _code(Object? v) {
    if (v is! String) throw Skip('code is not a string');
    return v;
  }

  void run(FunctionBody body) {
    if (body is! BlockFunctionBody) throw Skip('expression-bodied test');
    for (final s in cls.setUp) {
      exec(s);
    }
    for (final s in body.block.statements) {
      exec(s);
    }
  }

  void exec(Statement s) {
    if (s is ExpressionStatement) {
      var e = s.expression;
      if (e is AwaitExpression) e = e.expression;
      if (e is MethodInvocation) {
        action(e);
        return;
      }
      if (e is AssignmentExpression) {
        assign(e);
        return;
      }
      throw Skip('statement ${e.runtimeType}');
    }
    if (s is VariableDeclarationStatement) {
      for (final v in s.variables.variables) {
        final init = v.initializer;
        if (init == null) continue;
        var ie = init;
        if (ie is AwaitExpression) ie = ie.expression;
        if (ie is MethodInvocation && _isAction(ie.methodName.name)) {
          env[v.name.lexeme] = action(ie);
          continue;
        }
        try {
          env[v.name.lexeme] = eval(ie);
        } on Skip {
          env[v.name.lexeme] = Raw(ie.toSource());
        }
      }
      return;
    }
    if (s is EmptyStatement) return;
    throw Skip('statement ${s.runtimeType}');
  }

  static const _actions = {
    'buildLibrary',
    'resolveTestCodeWithDiagnostics',
    'resolveFileWithDiagnostics',
    'resolveFilesWithDiagnostics',
    'resolveTestCode',
    'resolveTestFile',
    'resolveFile',
    'resolveCode',
    'assertErrorsInCode',
    'assertNoErrorsInCode',
    'newFile',
    'addTestFile',
  };

  bool _isAction(String n) => _actions.contains(n);

  void assign(AssignmentExpression e) {
    final l = e.leftHandSide;
    final value = e.rightHandSide;
    if (l is PrefixedIdentifier) {
      final target = l.prefix.name;
      final prop = l.identifier.name;
      final v = eval(value);
      if (target == 'configuration' && mode == 'elements') {
        fx.elementFlags[prop] = v;
        return;
      }
      if (target == 'nodeTextConfiguration' ||
          target == 'dartObjectPrinterConfiguration') {
        fx.printerConfig['$target.$prop'] = v;
        return;
      }
    }
    throw Skip('assignment ${e.leftHandSide.toSource()}');
  }

  void ignorable(MethodInvocation e) => fx.ignoredAsserts++;

  Object? action(MethodInvocation e) {
    final name = e.methodName.name;
    final target = e.target;
    final args = e.argumentList.arguments;
    if (target is MethodInvocation &&
        target.methodName.name == 'newPackage' &&
        name == 'addFile') {
      final pkg = eval(target.argumentList.arguments.first) as String;
      final rel = eval(args[0]) as String;
      (fx.packages[pkg] ??= {})[rel] = _code(eval(args[1]));
      return null;
    }
    if (target != null &&
        !(target is SimpleIdentifier && target.name == 'configuration') &&
        !(target is ThisExpression)) {
      if (name.startsWith('assert') || name.startsWith('_assert') || name == 'expect') {
        ignorable(e);
        return null;
      }
      final src = target.toSource();
      if (src == 'configuration' || src == 'super') return null;
      // Each extracted web-lint test has a separate package root. The
      // SDK test's setup only prevents cache sharing across reused roots.
      if (fx.lintRule == 'avoid_web_libraries_in_flutter' &&
          src == 'AvoidWebLibrariesInFlutter' &&
          name == 'clearCache' &&
          args.isEmpty) {
        return null;
      }
      throw Skip('call on $src.$name');
    }
    if (target is SimpleIdentifier && target.name == 'configuration') {
      if (mode != 'elements') throw Skip('configuration call');
      fx.elementCalls.add({
        'name': name,
        'args': {
          for (final a in args)
            if (a is NamedArgument)
              a.name.lexeme: eval(a.argumentExpression),
        },
      });
      return null;
    }
    switch (name) {
      case 'testVersion':
        final helper = cls.testVersion;
        if (helper == null || helper.body is! BlockFunctionBody) {
          throw Skip('unsupported call testVersion');
        }
        final version = eval(args.first);
        final problem = eval(args.last);
        env['version'] = version;
        env['isProblem'] = problem;
        for (final statement in (helper.body as BlockFunctionBody).block.statements) {
          exec(statement);
        }
        return null;
      case 'newFile':
        return _newFile(args);
      case 'addTestFile':
        fx.files['lib/test.dart'] = _code(eval(args[0]));
        return null;
      case 'buildLibrary':
        if (fx.resolved) throw Skip('more than one buildLibrary');
        fx.resolved = true;
        fx.files['lib/test.dart'] = _code(eval(args[0]));
        return LibraryRef();
      case 'checkElementText':
        fx.expectedElements = _code(eval(args[1]));
        return null;
      case 'writeTestPackageConfigWithMeta':
        fx.meta = true;
        return null;
      case 'writeTestPackageConfig':
        for (final a in args) {
          if (a is NamedArgument) {
            final n = a.name.lexeme;
            final v = eval(a.argumentExpression);
            if (n == 'languageVersion') {
              fx.language = v as String?;
            } else if (n == 'meta' && v == true) {
              fx.meta = true;
            } else if (n == 'flutter' && v == true && mode == 'lint') {
              fx.flutter = true;
              fx.meta = true;
            } else if (v == false) {
              continue;
            } else {
              throw Skip('package config option $n');
            }
          } else if (a.toSource() != 'PackageConfigFileBuilder()') {
            throw Skip('package config builder');
          }
        }
        return null;
      case 'writeTestPackagePubspecYamlFile':
        fx.pubspec = _code(eval(args[0]));
        return null;
      case 'newPubspecYamlFile':
        if (relative(_path(eval(args[0]))) != '.') {
          throw Skip('pubspec outside the test package');
        }
        fx.pubspec = _code(eval(args[1]));
        return null;
      case 'writeTestPackageAnalysisOptionsFile':
        fx.analysisOptions = _code(eval(args[0]));
        return null;
      case 'newAnalysisOptionsYamlFile':
        if (relative(_path(eval(args[0]))) != '.') {
          throw Skip('analysis options outside the test package');
        }
        fx.analysisOptions = _code(eval(args[1]));
        return null;
      case 'resolveTestCodeWithDiagnostics':
        _resolveWithMarkup('lib/test.dart', _code(eval(args[0])));
        return null;
      case 'resolveFileWithDiagnostics':
        _resolveWithMarkup(
          relative(_path(eval(args[0]))),
          _code(eval(args[1])),
        );
        return null;
      case 'resolveFilesWithDiagnostics':
        final m = eval(args[0]);
        if (m is! Map) throw Skip('resolveFilesWithDiagnostics argument');
        for (final entry in m.entries) {
          _resolveWithMarkup(relative(_path(entry.key)), _code(entry.value));
        }
        return null;
      case 'resolveTestCode':
      case 'resolveCode':
        fx.resolved = true;
        fx.files['lib/test.dart'] = _code(eval(args[0]));
        return null;
      case 'resolveTestFile':
      case 'resolveFile':
        fx.resolved = true;
        return null;
      case 'assertErrorsInCode':
        fx.resolved = true;
        fx.files['lib/test.dart'] = _code(eval(args[0]));
        fx.checkedFiles.add('lib/test.dart');
        fx.diagnosticsAsserted = true;
        _errorList(args[1], 'lib/test.dart');
        return null;
      case 'assertNoErrorsInCode':
        fx.resolved = true;
        fx.files['lib/test.dart'] = _code(eval(args[0]));
        fx.checkedFiles.add('lib/test.dart');
        fx.diagnosticsAsserted = true;
        return null;
      case 'assertResolvedNodeText':
        fx.nodes.add(NodeExpectation('resolved', _source(args[0]), _code(eval(args[1]))));
        return null;
      case 'assertDartObjectText':
        fx.nodes.add(NodeExpectation('dartObject', _source(args[0]), _code(eval(args[1]))));
        return null;
      case 'assertNoDiagnostics':
        _lint('lib/test.dart', _code(eval(args[0])), const []);
        return null;
      case 'assertDiagnosticsFromMarkup':
        _lintMarkup('lib/test.dart', _code(eval(args[0])));
        return null;
      case 'assertDiagnostics':
        _lint('lib/test.dart', _code(eval(args[0])), _expectedList(args[1], 'lib/test.dart'));
        return null;
      case 'assertNoPubspecDiagnostics':
      case 'assertPubspecDiagnostics':
        const manifest = 'pubspec.yaml';
        _lint(manifest, _code(eval(args[0])), name == 'assertNoPubspecDiagnostics'
            ? const [] : _expectedList(args[1], manifest));
        return null;
      case 'assertDiagnosticsInBinFromMarkup':
        _lintMarkup('bin/bin.dart', _code(eval(args[0])));
        return null;
      case 'assertDiagnosticsInTestDirFromMarkup':
        _lintMarkup('test/test.dart', _code(eval(args[0])));
        return null;
      case 'assertDiagnosticsInFileNameFromMarkup':
        _lintMarkup('lib/${eval(args[0])}', _code(eval(args[1])));
        return null;
      case 'assertDiagnosticsInHookFromMarkup':
        _lintMarkup('hook/${eval(args[0])}', _code(eval(args[1])));
        return null;
      case 'assertNoDiagnosticsInTestDir':
        _lint('test/test.dart', _code(eval(args[0])), const []);
        return null;
      case 'assertNoDiagnosticsInFileName':
        _lint('lib/${eval(args[0])}', _code(eval(args[1])), const []);
        return null;
      case 'assertNoDiagnosticsInHook':
        _lint('hook/${eval(args[0])}', _code(eval(args[1])), const []);
        return null;
      case 'assertNoDiagnosticsInFile':
        {
          final rel = relative(_path(eval(args[0])));
          if (!fx.files.containsKey(rel)) throw Skip('file asserted before it exists');
          _expectLint(rel, const []);
          return null;
        }
      case 'assertDiagnosticsInFile':
        {
          final rel = relative(_path(eval(args[0])));
          if (!fx.files.containsKey(rel)) throw Skip('file asserted before it exists');
          _expectLint(rel, _expectedList(args[1], rel));
          return null;
        }
      case 'assertTestCodeWithStrictCastsDiagnostics':
        throw Skip('strict casts run twice');
      case 'disposeAnalysisContextCollection':
        throw Skip('re-analysis after a configuration change');
    }
    if (name.startsWith('assert') ||
        name.startsWith('_assert') ||
        name == 'expect' ||
        name == 'printPrettyDiff' ||
        name == 'fail') {
      ignorable(e);
      return null;
    }
    throw Skip('unsupported call $name');
  }

  String _source(Object node) {
    final e = node is Argument ? node.argumentExpression : node as Expression;
    if (e is SimpleIdentifier && env[e.name] is Raw) {
      return (env[e.name] as Raw).source;
    }
    return e.toSource();
  }

  void _resolveWithMarkup(String rel, String text) {
    fx.resolved = true;
    final m = parseDiagnosticMarkup(rel, text);
    fx.files[rel] = m.code;
    fx.checkedFiles.add(rel);
    fx.diagnosticsAsserted = true;
    fx.expectedDiagnostics.addAll(m.expected);
  }

  void _lint(String rel, String code, List<Expected> expected) {
    fx.files[rel] = code;
    _expectLint(rel, expected);
  }

  void _lintMarkup(String rel, String marked) {
    final r = parseRanges(marked);
    fx.files[rel] = r.code;
    _expectLint(rel, [
      for (final (o, l) in r.ranges)
        Expected(file: rel, offset: o, length: l, code: 'lint.${fx.lintRule}'),
    ]);
  }

  void _expectLint(String rel, List<Expected> expected) {
    if (fx.lintRule == null) throw Skip('no lint rule');
    fx.resolved = true;
    fx.checkedFiles.add(rel);
    fx.diagnosticsAsserted = true;
    fx.diagnosticScope = 'rule:${fx.lintRule}';
    fx.expectedDiagnostics.addAll(expected);
  }

  List<Expected> _expectedList(Object node, String rel) {
    final e = node is Argument ? node.argumentExpression : node as Expression;
    if (e is! ListLiteral) throw Skip('expected diagnostics are not a list literal');
    final out = <Expected>[];
    for (var el in e.elements) {
      if (el is IfElement) {
        final selected = eval(el.expression) == true ? el.thenElement : el.elseElement;
        if (selected == null) continue;
        el = selected;
      }
      if (el is! MethodInvocation) throw Skip('expected diagnostic element');
      final n = el.methodName.name;
      final args = el.argumentList.arguments;
      if (n == 'lint') {
        var code = 'lint.${fx.lintRule}';
        for (final a in args) {
          if (a is NamedArgument && a.name.lexeme == 'name') {
            code = 'lint.${a.argumentExpression.toSource()}';
          }
        }
        final pos = args.where((a) => a is! NamedArgument).toList();
        out.add(Expected(
          file: rel,
          offset: eval(pos[0]) as int,
          length: eval(pos[1]) as int,
          code: code,
        ));
      } else if (n == 'error') {
        final pos = args.where((a) => a is! NamedArgument).toList();
        final c = pos[0];
        String code;
        if (c is PrefixedIdentifier && c.prefix.name == 'diag') {
          code = 'diag.${c.identifier.name}';
        } else {
          code = 'old.${c.toSource()}';
        }
        out.add(Expected(
          file: rel,
          offset: eval(pos[1]) as int,
          length: eval(pos[2]) as int,
          code: code,
        ));
      } else {
        throw Skip('expected diagnostic helper $n');
      }
    }
    return out;
  }

  void _errorList(Object e, String rel) {
    fx.expectedDiagnostics.addAll(_expectedList(e, rel));
  }
}

String packageConfigJson(Fixture fx) {
  final packages = <Map<String, Object?>>[
    {
      'name': 'test',
      'rootUri': '../',
      'packageUri': 'lib/',
      'languageVersion': fx.language ?? latestLanguageVersion,
    },
    for (final name in (fx.packages.keys.toList()..sort()))
      {
        'name': name,
        'rootUri': '../deps/$name',
        'packageUri': 'lib/',
        'languageVersion': latestLanguageVersion,
      },
    if (fx.meta)
      {
        'name': 'meta',
        'rootUri': '../../../_packages/meta',
        'packageUri': 'lib/',
        'languageVersion': '2.12',
      },
    if (fx.flutter)
      {
        'name': 'flutter',
        'rootUri': '../../../_packages/flutter',
        'packageUri': 'lib/',
        'languageVersion': latestLanguageVersion,
      },
  ];
  return '${jsonEncode({'configVersion': 2, 'packages': packages})}\n';
}

String analysisOptionsFor(Fixture fx) {
  final s = _analysisOptionsFor(fx);
  if (fx.packages.isEmpty) return s;
  if (s.contains('\nanalyzer:') || s.startsWith('analyzer:')) {
    return s.replaceFirst('analyzer:\n', 'analyzer:\n  exclude:\n    - deps/**\n');
  }
  return 'analyzer:\n  exclude:\n    - deps/**\n$s';
}

String _analysisOptionsFor(Fixture fx) {
  if (fx.analysisOptions != null) {
    var s = fx.analysisOptions!;
    if (fx.lintRule != null && !s.contains(fx.lintRule!)) {
      s = _withLint(s, fx.lintRule!);
    }
    return s;
  }
  final b = StringBuffer();
  if (fx.experiments.isNotEmpty) {
    b.writeln('analyzer:');
    b.writeln('  enable-experiment:');
    for (final x in fx.experiments) {
      b.writeln('    - $x');
    }
  }
  if (fx.lintRule != null) {
    b.writeln('linter:');
    b.writeln('  rules:');
    b.writeln('    - ${fx.lintRule}');
  }
  return b.toString();
}

String _withLint(String yaml, String rule) {
  if (yaml.contains('\nlinter:') || yaml.startsWith('linter:')) {
    return yaml.replaceFirst('rules:\n', 'rules:\n    - $rule\n');
  }
  return '$yaml${yaml.isEmpty || yaml.endsWith('\n') ? '' : '\n'}linter:\n  rules:\n    - $rule\n';
}

void writeFixture(Directory dir, Fixture fx, Map<String, Object?> meta) {
  void put(String rel, String content) {
    final f = File(p.join(dir.path, rel));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync(content);
  }

  put('pubspec.yaml', fx.pubspec ?? 'name: test\n');
  put('analysis_options.yaml', analysisOptionsFor(fx));
  put('.dart_tool/package_config.json', packageConfigJson(fx));
  for (final e in fx.files.entries) {
    put(e.key, e.value);
  }
  for (final pkg in fx.packages.entries) {
    put('deps/${pkg.key}/pubspec.yaml', 'name: ${pkg.key}\n');
    for (final e in pkg.value.entries) {
      put('deps/${pkg.key}/${e.key}', e.value);
    }
  }
  put('fixture.json', '${const JsonEncoder.withIndent(' ').convert(meta)}\n');
}

ClassInfo readClass(ClassDeclaration c, String suite) {
  final info = ClassInfo(c.namePart.typeName.lexeme);
  final withClause = c.withClause;
  if (withClause != null) {
    for (final t in withClause.mixinTypes) {
      final n = t.name.lexeme;
      if (languageMixins.containsKey(n)) {
        info.language = languageMixins[n];
      } else if (n == 'WithStrictCastsMixin') {
        info.strictCasts = true;
      } else {
        throw Skip('class mixin $n');
      }
    }
  }
  return info;
}
