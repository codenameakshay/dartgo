// Shared plumbing for the analysis oracles (elements, resolved, consts, diags).
//
//   <oracle> hash <root> [--sdk=<dart sdk>]          one line per analyzed .dart file:
//                                                    path, line count, sha256 of its dump
//   <oracle> dump <file-or-dir> [--sdk=<dart sdk>]   the dump of one file, or of every
//                                                    analyzed file under a directory, each
//                                                    after a `// file: <path>` line
//
// The SDK comes from --sdk or DARTGO_SDK. Declared variables are empty. Absolute paths under
// the root, the SDK or the home directory are printed as $ROOT, $SDK and $HOME.
import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/results.dart';
import 'package:analyzer/src/dart/analysis/analysis_context_collection.dart';
import 'package:analyzer/src/dart/analysis/byte_store.dart';
import 'package:analyzer/src/dart/analysis/driver_based_analysis_context.dart';
import 'package:analyzer/src/dart/analysis/file_state.dart';
import 'package:analyzer/src/dart/analysis/library_graph.dart';
import 'package:analyzer/src/dart/element/element.dart';
import 'package:crypto/crypto.dart' show sha256;
import 'package:linter/src/rules.dart' show registerLintRules;
import 'package:path/path.dart' as p;

MemoryByteStore sharedByteStore = MemoryByteStore();

void resetByteStore() => sharedByteStore = MemoryByteStore();

class Scrub {
  final String root;
  final String sdk;
  final String home;
  Scrub(this.root, this.sdk)
    : home = Platform.environment['HOME'] ?? '/nonexistent';

  String text(String s) {
    for (final (prefix, name) in [
      (root, r'$ROOT'),
      (sdk, r'$SDK'),
      (home, r'$HOME'),
    ]) {
      s = s.replaceAll(prefix, name);
    }
    return s;
  }
}

class Project {
  final String root;
  final String sdk;
  final Scrub scrub;
  final AnalysisContextCollectionImpl collection;

  Project._(this.root, this.sdk, this.scrub, this.collection);

  static Project open(String root, String sdk, {List<String>? include}) {
    registerLintRules();
    final collection = AnalysisContextCollectionImpl(
      includedPaths: include ?? [root],
      sdkPath: sdk,
      declaredVariables: const {},
      byteStore: sharedByteStore,
      drainStreams: false,
    );
    return Project._(root, sdk, Scrub(root, sdk), collection);
  }

  Future<void> dispose() => collection.dispose();

  List<DriverBasedAnalysisContext> get contexts =>
      collection.contexts.toList()..sort(
        (a, b) => a.contextRoot.root.path.compareTo(b.contextRoot.root.path),
      );

  List<(DriverBasedAnalysisContext, String)> analyzedFiles() {
    final out = <(DriverBasedAnalysisContext, String)>[];
    for (final c in contexts) {
      final fs = c.driver.fsState;
      final paths =
          c.contextRoot
              .analyzedFiles()
              .where((f) => f.endsWith('.dart') && fs.hasUri(f))
              .toList()
            ..sort();
      for (final path in paths) {
        out.add((c, path));
      }
    }
    return out;
  }

  String rel(String path) =>
      path.startsWith('$root/') ? path.substring(root.length + 1) : scrub.text(path);

  Future<List<(DriverBasedAnalysisContext, String)>> orderedLibraries() async {
    final files = analyzedFiles();
    final byPath = {for (final (c, f) in files) f: c};
    final result = <(DriverBasedAnalysisContext, String)>[];
    final seen = <LibraryCycle>{};
    void visit(LibraryCycle cycle) {
      if (!seen.add(cycle)) return;
      final deps = cycle.directDependencies.toList()
        ..sort((a, b) => _cycleKey(a).compareTo(_cycleKey(b)));
      deps.forEach(visit);
      final libs = cycle.libraries.map((l) => l.file.path).toList()..sort();
      for (final path in libs) {
        final ctx = byPath[path];
        if (ctx != null) result.add((ctx, path));
      }
    }

    for (final (c, path) in files) {
      final kind = c.driver.fsState.getFileForPath(path).kind;
      final lib = kind.library;
      if (lib == null) continue;
      visit(lib.libraryCycle);
    }
    return result;
  }

  static String _cycleKey(LibraryCycle c) =>
      (c.libraries.map((l) => l.file.path).toList()..sort()).first;

  Future<LibraryElementImpl?> libraryOf(
    DriverBasedAnalysisContext c,
    String path,
  ) async {
    final kind = c.driver.fsState.getFileForPath(path).kind;
    if (kind is! LibraryFileKind) return null;
    final r = await c.currentSession.getLibraryByUri(kind.file.uriStr);
    if (r is LibraryElementResult) return r.element as LibraryElementImpl;
    return null;
  }

  Future<ResolvedUnitResult?> resolvedUnit(
    DriverBasedAnalysisContext c,
    String path,
  ) async {
    final r = await c.currentSession.getResolvedUnit(path);
    return r is ResolvedUnitResult ? r : null;
  }
}

typedef FileDump = Future<String> Function(
  Project project,
  DriverBasedAnalysisContext context,
  String path,
);

String _sdkFrom(List<String> args) {
  var sdk = Platform.environment['DARTGO_SDK'];
  for (final a in args) {
    if (a.startsWith('--sdk=')) sdk = a.substring(6);
  }
  if (sdk == null) {
    stderr.writeln('set DARTGO_SDK or pass --sdk=<dart sdk>');
    exit(64);
  }
  return p.normalize(sdk);
}

String _rootFor(String arg) {
  var path = p.normalize(Directory(arg).absolute.path);
  if (FileSystemEntity.isFileSync(arg)) {
    path = p.normalize(File(arg).absolute.path);
    var dir = p.dirname(path);
    for (var d = dir; ; d = p.dirname(d)) {
      if (File(p.join(d, 'pubspec.yaml')).existsSync()) return d;
      if (p.dirname(d) == d) return dir;
    }
  }
  return path;
}

Future<void> runOracle(
  String name,
  List<String> args,
  FileDump dump, {
  bool cycleOrder = false,
  Future<void> Function(List<String> args)? extra,
  StringSink? output,
}) async {
  final positional = args.where((a) => !a.startsWith('--')).toList();
  if (extra != null && positional.isNotEmpty && await _tryExtra(extra, args)) {
    return;
  }
  if (positional.length != 2 || !const {'hash', 'dump'}.contains(positional[0])) {
    stderr.writeln(
      'usage: $name.dart hash <root> | dump <file-or-dir> [--sdk=<dart sdk>]',
    );
    exit(64);
  }
  final mode = positional[0];
  final target = positional[1];
  final sdk = _sdkFrom(args);
  final root = _rootFor(target);
  final isFile = FileSystemEntity.isFileSync(target);
  final project = Project.open(root, sdk, include: [
    if (isFile) p.normalize(File(target).absolute.path) else root,
  ]);
  try {
    final out = StringBuffer();
    final only = isFile ? p.normalize(File(target).absolute.path) : null;
    final under = !isFile && mode == 'dump' ? root : null;
    var files = project.analyzedFiles();
    if (cycleOrder && mode == 'dump') {
      final libs = await project.orderedLibraries();
      final seen = {for (final (_, f) in libs) f};
      files = [
        ...libs,
        for (final e in files)
          if (!seen.contains(e.$2)) e,
      ];
    }
    for (final (c, path) in files) {
      if (only != null && path != only) continue;
      if (under != null && !path.startsWith(under)) continue;
      final text = await dump(project, c, path);
      if (mode == 'hash') {
        out.write(
          '${project.rel(path)}\t${'\n'.allMatches(text).length}\t${sha256.convert(utf8.encode(text))}\n',
        );
      } else {
        if (!isFile) out.write('// file: ${project.rel(path)}\n');
        out.write(text);
      }
    }
    (output ?? stdout).write(out);
  } finally {
    await project.dispose();
  }
}

Future<bool> _tryExtra(
  Future<void> Function(List<String> args) extra,
  List<String> args,
) async {
  const modes = {'hash', 'dump'};
  if (modes.contains(args.first)) return false;
  await extra(args);
  return true;
}
