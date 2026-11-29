// Reference diagnostics: AnalysisSession.getErrors(path), per file.
//
//   dart run bin/diags.dart hash <root> [--sdk=<dart sdk>] [--only=<lint rule>]
//   dart run bin/diags.dart dump <file-or-dir> [--sdk=<dart sdk>] [--only=<lint rule>]
//   dart run bin/diags.dart final <root> [--sdk=<dart sdk>]
//
// hash and dump print the diagnostics as getErrors returns them: `// ignore` comments are
// already applied, `errors:` severity overrides are not. One line per diagnostic, tab
// separated, sorted by offset, length, unique name and message:
//   path  offset  length  unique name  severity  "message"  "correction" or -  context...
// each context is `path:offset:length:"message"`. --only keeps one lint rule.
//
// final prints what `flutter analyze` prints for the same project (flutter_tools'
// AnalysisError.toString and compareTo): the analysis options' `errors:` severity
// overrides and ignores applied, TODOs dropped, lines sorted by path, line, column,
// severity and message, then a count line without the run time.
import 'dart:io';

import 'package:analyzer/dart/analysis/results.dart';
import 'package:analyzer/diagnostic/diagnostic.dart';
import 'package:analyzer/error/error.dart';
import 'package:analyzer/file_system/physical_file_system.dart';
import 'package:analyzer/source/error_processor.dart';
import 'package:analyzer/source/file_source.dart';
import 'package:analyzer/source/line_info.dart';
import 'package:analyzer/dart/analysis/analysis_options.dart';
import 'package:analyzer/src/dart/analysis/driver_based_analysis_context.dart';
import 'package:analyzer/src/pubspec/pubspec_validator.dart';
import 'package:dartgo_oracle/analysis_common.dart';
import 'package:path/path.dart' as p;
import 'package:yaml/yaml.dart';

String quote(String s) =>
    '"${s.replaceAll(r'\', r'\\').replaceAll('"', r'\"').replaceAll('\n', r'\n').replaceAll('\r', r'\r').replaceAll('\t', r'\t')}"';

Future<List<Diagnostic>> diagnosticsOf(
  DriverBasedAnalysisContext context,
  String path,
) async {
  final result = await context.currentSession.getErrors(path);
  return result is ErrorsResult ? result.diagnostics : const [];
}

int compareDiagnostics(Diagnostic a, Diagnostic b) {
  var c = a.offset.compareTo(b.offset);
  if (c != 0) return c;
  c = a.length.compareTo(b.length);
  if (c != 0) return c;
  c = a.diagnosticCode.uniqueName.compareTo(b.diagnosticCode.uniqueName);
  if (c != 0) return c;
  return a.message.compareTo(b.message);
}

String diagnosticLine(Scrub scrub, Diagnostic d) {
  final b = StringBuffer()
    ..write(scrub.text(d.source.fullName))
    ..write('\t${d.offset}\t${d.length}')
    ..write('\t${d.diagnosticCode.uniqueName}')
    ..write('\t${d.diagnosticCode.severity.name}')
    ..write(
      '\t${quote(scrub.text(d.problemMessage.messageText(includeUrl: false)))}',
    )
    ..write(
      '\t${d.correctionMessage == null ? '-' : quote(scrub.text(d.correctionMessage!))}',
    );
  for (final m in d.contextMessages) {
    b.write(
      '\t${scrub.text(m.filePath)}:${m.offset}:${m.length}:${quote(scrub.text(m.messageText(includeUrl: false)))}',
    );
  }
  return b.toString();
}

bool _isOnlyRule(Diagnostic d, String only) =>
    d.diagnosticCode is LintCode && d.diagnosticCode.lowerCaseName == only;

Future<String> _dumpDiags(
  Project project,
  DriverBasedAnalysisContext context,
  String path,
  String? only,
) async {
  var list = await diagnosticsOf(context, path);
  if (only != null) list = list.where((d) => _isOnlyRule(d, only)).toList();
  list = [...list]..sort(compareDiagnostics);
  final b = StringBuffer();
  for (final d in list) {
    b.writeln(diagnosticLine(project.scrub, d));
  }
  return b.toString();
}

class _Final {
  final String file;
  final int line;
  final int column;
  final DiagnosticSeverity severity;
  final String message;
  final String code;
  _Final(
    this.file,
    this.line,
    this.column,
    this.severity,
    this.message,
    this.code,
  );

  static int _level(DiagnosticSeverity s) => switch (s) {
    DiagnosticSeverity.ERROR => 0,
    DiagnosticSeverity.WARNING => 1,
    _ => 2,
  };

  int compareTo(_Final o) {
    if (file != o.file) return file.compareTo(o.file);
    if (line != o.line) return line - o.line;
    if (column != o.column) return column - o.column;
    final diff = _level(o.severity) - _level(severity);
    if (diff != 0) return diff;
    return message.compareTo(o.message);
  }

  @override
  String toString() {
    final name = switch (severity) {
      DiagnosticSeverity.ERROR => 'error',
      DiagnosticSeverity.WARNING => 'warning',
      _ => 'info',
    };
    final padding = ' ' * (7 - name.length).clamp(0, 7);
    final clean = message.replaceAll('\n', ' ');
    final fragment = clean.endsWith('.')
        ? clean.substring(0, clean.length - 1)
        : clean;
    return '$padding$name • $fragment • $file:$line:$column • $code';
  }
}

typedef FinalDiagnostics =
    Stream<(String, LineInfo, AnalysisOptions, List<Diagnostic>)> Function(
      Project,
    );

Stream<(String, LineInfo, AnalysisOptions, List<Diagnostic>)> _dartDiagnostics(
  Project project,
) async* {
  for (final (c, path) in project.analyzedFiles()) {
    final result = await c.currentSession.getErrors(path);
    if (result is ErrorsResult) {
      yield (
        path,
        result.lineInfo,
        c.getAnalysisOptionsForFile(result.file),
        result.diagnostics,
      );
    }
  }
}

Future<void> runFinal(
  List<String> args, {
  FinalDiagnostics diagnostics = _dartDiagnostics,
  String usage = 'diags.dart final <root>',
}) async {
  final positional = args.where((a) => !a.startsWith('--')).toList();
  if (positional.length != 2) {
    stderr.writeln('usage: $usage [--sdk=<dart sdk>]');
    exit(64);
  }
  var sdk = Platform.environment['DARTGO_SDK'];
  for (final a in args) {
    if (a.startsWith('--sdk=')) sdk = a.substring(6);
  }
  if (sdk == null) {
    stderr.writeln('set DARTGO_SDK or pass --sdk=<dart sdk>');
    exit(64);
  }
  final root = p.normalize(Directory(positional[1]).absolute.path);
  final project = Project.open(root, p.normalize(sdk));
  try {
    final items = <_Final>[];
    await for (final (path, lineInfo, options, errors) in diagnostics(
      project,
    )) {
      for (final d in errors) {
        if (d.diagnosticCode.type == DiagnosticType.TODO) continue;
        var severity = d.diagnosticCode.severity;
        final processor = ErrorProcessor.getProcessor(options, d);
        if (processor != null) {
          final s = processor.severity;
          if (s == null) continue;
          severity = s;
        }
        final loc = lineInfo.getLocation(d.offset);
        items.add(
          _Final(
            project.rel(path),
            loc.lineNumber,
            loc.columnNumber,
            severity,
            // The analysis server's LSP message: the message, then the correction on its own line.
            d.correctionMessage == null
                ? d.message
                : '${d.message}\n${d.correctionMessage}',
            d.diagnosticCode.lowerCaseName,
          ),
        );
      }
    }
    items.sort((a, b) => a.compareTo(b));
    final out = StringBuffer();
    for (final e in items) {
      out.writeln(e);
    }
    if (items.isNotEmpty) out.writeln();
    out.writeln(
      items.isEmpty
          ? 'No issues found!'
          : '${items.length} ${items.length == 1 ? 'issue' : 'issues'} found.',
    );
    stdout.write(out);
  } finally {
    await project.dispose();
  }
}

Future<void> runDiags(List<String> args, {StringSink? output}) {
  String? only;
  for (final a in args) {
    if (a.startsWith('--only=')) only = a.substring(7);
  }
  const pubspecRules = {'package_names', 'secure_pubspec_urls', 'sort_pub_dependencies'};
  if (args.firstOrNull == 'dump' && pubspecRules.contains(only)) {
    return _dumpPubspecLint(args, only!, output ?? stdout);
  }
  return runOracle(
    'diags',
    args,
    (project, context, path) => _dumpDiags(project, context, path, only),
    output: output,
    extra: (a) async {
      if (a.first == 'final') return runFinal(a);
      stderr.writeln(
        'usage: diags.dart hash <root> | dump <file-or-dir> | final <root>',
      );
      exit(64);
    },
  );
}

Future<void> _dumpPubspecLint(
  List<String> args,
  String rule,
  StringSink output,
) async {
  final positional = args.where((a) => !a.startsWith('--')).toList();
  if (positional.length != 2) exit(64);
  final path = p.normalize(p.absolute(positional[1]));
  final isFile = FileSystemEntity.isFileSync(path);
  final root = isFile ? p.dirname(path) : path;
  var sdk = Platform.environment['DARTGO_SDK'];
  for (final arg in args) {
    if (arg.startsWith('--sdk=')) sdk = arg.substring(6);
  }
  if (sdk == null) exit(64);
  final project = Project.open(root, p.normalize(sdk));
  final provider = PhysicalResourceProvider.INSTANCE;
  try {
    for (final context in project.contexts) {
      final manifests = context.contextRoot.analyzedFiles()
          .where((f) => p.basename(f) == 'pubspec.yaml' && (!isFile || f == path))
          .toList()..sort();
      for (final manifest in manifests) {
        if (!isFile) output.writeln('// file: ${project.rel(manifest)}');
        final file = provider.getFile(manifest);
        YamlNode node;
        try {
          node = loadYamlNode(file.readAsStringSync(), sourceUrl: file.toUri());
        } on YamlException {
          continue;
        }
        final diagnostics = validatePubspec(
          contents: node is YamlMap ? node : YamlMap(),
          source: FileSource(file),
          provider: provider,
          analysisOptions: context.driver.getAnalysisOptionsForFile(file),
        ).where((d) => _isOnlyRule(d, rule)).toList()..sort(compareDiagnostics);
        for (final d in diagnostics) {
          output.writeln(diagnosticLine(project.scrub, d));
        }
      }
    }
  } finally {
    await project.dispose();
  }
}
