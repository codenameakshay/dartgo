// Reference project model and library graph from the official analyzer.
//
//   dart run bin/project.dart dump <dir> [--sdk=<dart sdk>] [--define=name=value]...
//   dart run bin/project.dart rules      the registered lint rule names
//   go generate ./internal/project      update the Go lint rule list
//
// The dump is a deterministic text: context roots, analysis options, analyzed
// files, every file reachable from them with its directives and the library cycles.
// Absolute paths under the package directory, the SDK or the home directory are
// printed as $ROOT, $SDK and $HOME. The Go port must print the same bytes.
import 'dart:io' hide File;
import 'dart:io' as io show File;

import 'package:analyzer/dart/analysis/declared_variables.dart';
import 'package:analyzer/file_system/file_system.dart';
import 'package:analyzer/source/error_processor.dart';
import 'package:analyzer/src/analysis_options/analysis_options.dart';
import 'package:analyzer/src/analysis_options/analysis_options_parser.dart';
import 'package:analyzer/src/dart/analysis/analysis_context_collection.dart';
import 'package:analyzer/src/dart/analysis/context_root.dart';
import 'package:analyzer/src/dart/analysis/driver.dart';
import 'package:analyzer/src/dart/analysis/driver_based_analysis_context.dart';
import 'package:analyzer/src/dart/analysis/experiments.dart';
import 'package:analyzer/src/dart/analysis/file_state.dart';
import 'package:analyzer/src/dart/analysis/library_graph.dart';
import 'package:analyzer/src/dart/analysis/performance_logger.dart';
import 'package:analyzer/src/dart/analysis/unlinked_data.dart';
import 'package:analyzer/src/dart/sdk/sdk.dart';
import 'package:analyzer/src/lint/registry.dart';
import 'package:analyzer/src/util/file_paths.dart' as file_paths;
import 'package:analyzer/src/utilities/uri_cache.dart';
import 'package:analyzer/src/util/performance/operation_performance.dart';
import 'package:analyzer/src/workspace/basic.dart';
import 'package:analyzer/src/workspace/pub.dart';
import 'package:analyzer/src/workspace/workspace.dart';
import 'package:linter/src/rules.dart' show registerLintRules;
import 'package:path/path.dart' as p;

late String _root;
late String _sdk;
late String _home;

String pp(String path) {
  for (final (prefix, name) in [
    (_root, r'$ROOT'),
    (_sdk, r'$SDK'),
    (_home, r'$HOME'),
  ]) {
    if (path == prefix) return name;
    if (path.startsWith('$prefix/'))
      return '$name${path.substring(prefix.length)}';
  }
  return path;
}

String ppText(String s) {
  for (final (prefix, name) in [
    (_root, r'$ROOT'),
    (_sdk, r'$SDK'),
    (_home, r'$HOME'),
  ]) {
    s = s.replaceAll(prefix, name);
  }
  return s;
}

String fileUri(Uri uri) =>
    uri.isScheme('file') ? 'file:${pp(uri.toFilePath())}' : uri.toString();

String q(String s) =>
    '"${s.replaceAll(r'\', r'\\').replaceAll('"', r'\"').replaceAll('\n', r'\n').replaceAll('\r', r'\r').replaceAll('\t', r'\t')}"';

String ver(Object? v) =>
    v == null ? '-' : '${(v as dynamic).major}.${(v as dynamic).minor}';

void runProject(List<String> args) {
  if (args.isNotEmpty && (args[0] == 'rules' || args[0] == 'rules-go')) {
    registerLintRules();
    final rules = Registry.ruleRegistry.rules.toList()
      ..sort((a, b) => a.name.compareTo(b.name));
    final names = rules.map((r) => r.name);
    if (args[0] == 'rules') {
      stdout.write('${names.join('\n')}\n');
    } else if (args.length == 2) {
      final out = StringBuffer(
        "// Code generated from the analyzer's lint rule registry "
        '(oracle/bin/project.dart rules); DO NOT EDIT.\n\n'
        'package project\n\n'
        'import "sync"\n\n'
        '// LintRuleNames is the sorted list of registered lint rule names.\n'
        'var LintRuleNames = []string{\n',
      );
      for (final name in names) {
        out.writeln('\t${q(name)},');
      }
      out.writeln('}');
      // The maps are built on first use: package-level maps cost every dartgo command at startup.
      out.writeln(
        '\nvar lintDiagnostics = sync.OnceValue(func() map[string]lintDiagnostic {\n'
        'return map[string]lintDiagnostic{',
      );
      for (final rule in rules) {
        final state = rule.state;
        final incompatible = rule.incompatibleRules;
        if (!state.isRemoved && !state.isDeprecated && incompatible.isEmpty) {
          continue;
        }
        out.write('\t${q(rule.name)}: {');
        if (state.isRemoved || state.isDeprecated) {
          out.write(
            'state: ${q(state.label)}, since: ${q(state.since?.toString() ?? '')}, '
            'replacement: ${q(state.replacedBy ?? '')},',
          );
        }
        if (incompatible.isNotEmpty) {
          out.write(
            'incompatible: []string{${incompatible.map(q).join(', ')}},',
          );
        }
        out.writeln('},');
      }
      out.writeln('}\n})');
      out.writeln(
        '\nvar expiredExperiments = sync.OnceValue(func() map[string]bool {\n'
        'return map[string]bool{',
      );
      for (final f in ExperimentStatus.knownFeatures.values) {
        if (f.isExpired) {
          out.writeln('\t${q(f.enableString)}: ${f.isEnabledByDefault},');
        }
      }
      out.writeln('}\n})');
      io.File(args[1]).writeAsStringSync(out.toString());
    } else {
      stderr.writeln('usage: project.dart rules-go <output>');
      exit(64);
    }
    return;
  }
  if (args.length < 2 || args[0] != 'dump') {
    stderr.writeln(
      'usage: project.dart dump <dir> [--sdk=<path>] [--define=name=value]... | rules',
    );
    exit(64);
  }
  var sdk = Platform.environment['DARTGO_SDK'];
  final defines = <String, String>{};
  for (final a in args.skip(2)) {
    if (a.startsWith('--sdk=')) sdk = a.substring(6);
    if (a.startsWith('--define=')) {
      final kv = a.substring(9);
      final i = kv.indexOf('=');
      if (i <= 0) {
        stderr.writeln('project.dart: --define requires name=value');
        exit(64);
      }
      defines[kv.substring(0, i)] = kv.substring(i + 1);
    }
  }
  if (sdk == null) {
    stderr.writeln('project.dart: set DARTGO_SDK or pass --sdk');
    exit(64);
  }
  _sdk = p.normalize(sdk);
  _root = p.normalize(Directory(args[1]).absolute.path);
  _home = Platform.environment['HOME'] ?? '/nonexistent';
  stdout.write(dumpProject(defines));
}

String dumpProject(Map<String, String> defines) {
  registerLintRules();
  final scheduler = AnalysisDriverScheduler(PerformanceLog(null));
  final collection = AnalysisContextCollectionImpl(
    includedPaths: [_root],
    sdkPath: _sdk,
    scheduler: scheduler,
    declaredVariables: defines,
  );
  final out = StringBuffer();
  out.write('root $_root\nsdk $_sdk\n');
  final contexts = collection.contexts.toList()
    ..sort(
      (a, b) => a.contextRoot.root.path.compareTo(b.contextRoot.root.path),
    );
  out.write('contexts ${contexts.length}\n');
  for (final c
      in defines.entries.toList()..sort((a, b) => a.key.compareTo(b.key))) {
    out.write('define ${c.key}=${c.value}\n');
  }
  for (var i = 0; i < contexts.length; i++) {
    _dumpContext(out, i, contexts[i]);
  }
  return out.toString();
}

void _dumpContext(
  StringBuffer out,
  int index,
  DriverBasedAnalysisContext context,
) {
  final root = context.contextRoot as ContextRootImpl;
  final driver = context.driver;
  final ws = root.workspace;
  out.write('\ncontext $index ${pp(root.root.path)}\n');
  out.write('  workspace ${ws.runtimeType} ${pp(ws.root)}');
  if (ws is PackageConfigWorkspace)
    out.write(' pub-workspace=${ws.isPubWorkspace}');
  out.write('\n');
  out.write(
    '  options-file ${root.optionsFile == null ? '-' : pp(root.optionsFile!.path)}\n',
  );
  out.write(
    '  packages-file ${root.packagesFile == null ? '-' : pp(root.packagesFile!.path)}\n',
  );
  for (final path in root.includedPaths.map(pp).toList()..sort()) {
    out.write('  included $path\n');
  }
  for (final path in root.excludedPaths.map(pp).toList()..sort()) {
    out.write('  excluded $path\n');
  }
  final globs = [
    for (final g in root.excludedGlobs)
      '${pp(g.parent.path)} ${q(g.glob.pattern)}',
  ]..sort();
  for (final g in globs) {
    out.write('  exclude-glob $g\n');
  }

  final sdk = driver.sourceFactory.dartSdk!;
  out.write(
    '  sdk ${sdk is EmbedderSdk ? 'embedder' : 'folder'} language-version=${ver(sdk.languageVersion)}\n',
  );
  final libs = sdk.sdkLibraries.toList()
    ..sort((a, b) => a.shortName.compareTo(b.shortName));
  for (final lib in libs) {
    out.write('  dartlib ${lib.shortName} ${pp(lib.path)}\n');
  }

  final packages = ws.packages.packages.toList()
    ..sort((a, b) => a.name.compareTo(b.name));
  out.write('  packages ${packages.length}\n');
  for (final pkg in packages) {
    out.write(
      '  package ${pkg.name} root=${pp(pkg.rootFolder.path)} lib=${pp(pkg.libFolder.path)} language=${ver(pkg.languageVersion)}\n',
    );
  }

  final optionFiles = root.optionsFileMap.keys.toList()
    ..sort((a, b) => a.path.compareTo(b.path));
  final session = AnalysisOptionsParseSession();
  for (final file in optionFiles) {
    final folders = root.optionsFileMap[file]!.map((f) => pp(f.path)).toList()
      ..sort();
    out.write('  options ${pp(file.path)} folders=${folders.join(',')}\n');
    final options = session
        .parse(
          sourceFactory: driver.sourceFactory,
          contextRoot: root.root,
          file: file,
        )
        .analysisOptions;
    _dumpOptions(out, options);
  }

  final fs = driver.fsState;
  final analyzedPaths =
      root.analyzedFiles().where((f) => f.endsWith('.dart')).toList()..sort();
  final analyzedDart = <String>[];
  final noUri = <String>[];
  for (final path in analyzedPaths) {
    (fs.hasUri(path) ? analyzedDart : noUri).add(path);
  }
  final excludedDart = <String>[];
  final seen = <String>{};
  void walk(Folder folder) {
    List<Resource> children;
    try {
      if (!seen.add(folder.resolveSymbolicLinksSync().path)) return;
      children = folder.getChildren();
    } on FileSystemException {
      return;
    }
    for (final child in children) {
      if (child is Folder) {
        if (!child.shortName.startsWith('.')) walk(child);
      } else if (child.path.endsWith('.dart') && !root.isAnalyzed(child.path)) {
        excludedDart.add(child.path);
      }
    }
  }

  for (final r in root.included) {
    if (r is Folder) walk(r);
  }
  excludedDart.sort();
  out.write('  analyzed-files ${analyzedDart.length}\n');
  out.write('  excluded-files ${excludedDart.length}\n');
  out.write('  analyzed-without-uri ${noUri.length}\n');
  for (final path in excludedDart) {
    out.write(
      '  excluded-file ${pp(path)} generated=${file_paths.isGenerated(path)}\n',
    );
  }
  for (final path in noUri) {
    out.write('  no-uri ${pp(path)}\n');
  }

  for (final path in analyzedDart) {
    final file = fs.getFileForPath(path);
    final unit = file.parse(performance: OperationPerformanceImpl('<root>'));
    final override = unit.languageVersion?.override;
    final pkgName = _packageName(file.workspacePackage);
    final pkg = _findPackage(ws, file);
    String from;
    if (override != null) {
      from = 'dart-comment';
    } else if (pkg == null) {
      from = 'default';
    } else if (pkg.languageVersion != null) {
      from = 'package-config';
    } else {
      from = 'sdk';
    }
    final experiments = [
      for (final f in ExperimentStatus.knownFeatures.values)
        if (f.releaseVersion == null && file.featureSet.isEnabled(f))
          f.enableString,
    ]..sort();
    final lang = override ?? file.packageLanguageVersion;
    out.write(
      '  analyzed ${fileUri(file.uri)} path=${pp(path)} package=$pkgName '
      'package-root=${file.workspacePackage == null ? '-' : pp(file.workspacePackage!.root.path)} '
      'language=${ver(lang)} from=$from experiments=[${experiments.join(',')}] '
      'generated=${file_paths.isGenerated(path)} test=${file.isInTestDirectory}\n',
    );
  }

  _dumpGraph(out, driver, analyzedDart);
}

String _packageName(WorkspacePackageImpl? package) {
  if (package is PubPackage) return package.pubspec?.name?.value.text ?? '-';
  if (package is BasicWorkspacePackage) return '(basic)';
  return '-';
}

dynamic _findPackage(Workspace ws, FileState file) {
  final uri = file.uri;
  if (uri.isScheme('package')) {
    final segments = uri.pathSegments;
    if (segments.isNotEmpty) {
      final pkg = ws.packages[segments.first];
      if (pkg != null) return pkg;
    }
  } else if (uri.isScheme('file')) {
    final pkg = ws.packages.packageForPath(p.normalize(uri.toFilePath()));
    if (pkg != null) return pkg;
  }
  return ws.packages.packageForPath(file.path);
}

void _dumpOptions(StringBuffer out, AnalysisOptionsImpl o) {
  out.write('    lint ${o.lint}\n');
  for (final name in o.lintRules.map((r) => r.name).toList()..sort()) {
    out.write('    lint-rule $name\n');
  }
  final processors = o.errorProcessors.toList()
    ..sort((a, b) => a.code.compareTo(b.code));
  for (final ErrorProcessor e in processors) {
    out.write('    error ${e.code} ${e.severity?.name ?? 'ignore'}\n');
  }
  for (final e in o.excludePatterns) {
    out.write('    exclude ${q(e)}\n');
  }
  out.write(
    '    strict-casts ${o.strictCasts}\n    strict-inference ${o.strictInference}\n    strict-raw-types ${o.strictRawTypes}\n',
  );
  out.write(
    '    chrome-os-manifest-checks ${o.chromeOsManifestChecks}\n    propagate-linter-exceptions ${o.propagateLinterExceptions}\n',
  );
  out.write('    code-style-format ${o.codeStyleOptions.useFormatter}\n');
  for (final name in o.enabledLegacyPluginNames) {
    out.write('    legacy-plugin $name\n');
  }
  final plugins = o.pluginConfigurations.toList()
    ..sort((a, b) => a.name.compareTo(b.name));
  for (final c in plugins) {
    out.write(
      '    plugin ${c.name} ${q(ppText(c.source.toYaml(name: c.name).replaceAll('\n', '|')))}\n',
    );
    for (final d
        in c.diagnosticConfigs.entries.toList()
          ..sort((a, b) => a.key.compareTo(b.key))) {
      out.write(
        '    plugin-diagnostic ${c.name} ${d.key} ${d.value.severity.name}\n',
      );
    }
  }
  final overrides = o.pluginsOptions.dependencyOverrides;
  if (overrides != null) {
    for (final e
        in overrides.entries.toList()..sort((a, b) => a.key.compareTo(b.key))) {
      out.write(
        '    plugin-override ${e.key} ${q(ppText(e.value.toYaml(name: e.key).replaceAll('\n', '|')))}\n',
      );
    }
  }
  out.write(
    '    formatter page_width=${o.formatterOptions.pageWidth ?? '-'} trailing_commas=${o.formatterOptions.trailingCommas?.name ?? '-'}\n',
  );
  final experiments = [
    for (final f in ExperimentStatus.knownFeatures.values)
      if (f.releaseVersion == null && o.contextFeatures.isEnabled(f))
        f.enableString,
  ]..sort();
  out.write('    experiments [${experiments.join(',')}]\n');
}

String _res(FileState from, DirectiveUri uri) {
  switch (uri) {
    case DirectiveUriWithFile(:final file):
      return '${fileUri(file.uri)}${file.exists ? '' : ' missing'}';
    case DirectiveUriWithInSummarySource():
      return 'summary';
    case DirectiveUriWithUri(:final relativeUri):
      final abs = uriCache.resolveRelative(from.uri, relativeUri);
      if (abs.isScheme('dart')) return 'unresolved unknown-dart-library';
      if (abs.isScheme('package')) {
        final segs = abs.pathSegments;
        if (segs.length < 2) return 'unresolved invalid-package-uri';
        return 'unresolved unknown-package';
      }
      return 'unresolved unsupported-scheme';
    case DirectiveUriWithString():
      return 'invalid-uri';
    case DirectiveUriWithoutString():
      return 'no-string';
  }
}

String _kindLine(FileState file) {
  final kind = file.kind;
  String lib() =>
      kind.library == null ? 'none' : fileUri(kind.library!.file.uri);
  switch (kind) {
    case LibraryFileKind():
      return 'library name=${kind.name == null ? '-' : q(kind.name!)}';
    case PartOfNameFileKind():
      return 'part-of-name name=${q(kind.unlinked.name)} library=${lib()}';
    case PartOfUriKnownFileKind():
      return 'part-of-uri ${q(kind.unlinked.uri ?? '')} target=${fileUri(kind.uriFile.uri)} library=${lib()}';
    case PartOfUriUnknownFileKind():
      return 'part-of-uri ${q(kind.unlinked.uri ?? '')} target=unresolved library=${lib()}';
    default:
      return 'unknown';
  }
}

int _selected(
  DirectiveUris uris,
  UnlinkedConfigurableUriDirective directive,
  DeclaredVariables defines,
) {
  if (uris.selected is DirectiveUriWithoutString) {
    // The analyzer uses the same constant for every URI without a string.
    return directive.configurations.indexWhere(
      (c) => defines.get(c.name) == c.valueOrTrue,
    );
  }
  return uris.configurations.indexWhere((c) => identical(c, uris.selected));
}

void _directive(
  StringBuffer out,
  FileState file,
  String keyword,
  String? written,
  DirectiveUris uris,
  List<(String, String, String?)> configs,
  String extra,
  int selected,
) {
  out.write('    $keyword ${written == null ? 'null' : q(written)}');
  if (configs.isNotEmpty) {
    out.write(' selected=${selected < 0 ? 'primary' : selected}');
  }
  out.write(' -> ${_res(file, uris.selected)}$extra\n');
  for (var i = 0; i < configs.length; i++) {
    final (name, value, uri) = configs[i];
    out.write(
      '      config $i ${q(name)}=${q(value.isEmpty ? 'true' : value)} ${uri == null ? 'null' : q(uri)} -> ${_res(file, uris.configurations[i])}\n',
    );
  }
}

String _importCheck(DirectiveUri uri) {
  if (uri is DirectiveUriWithFile &&
      uri.file.exists &&
      uri.file.kind is! LibraryFileKind)
    return ' [not-a-library]';
  return '';
}

void _dumpFile(StringBuffer out, FileState file, DeclaredVariables defines) {
  out.write(
    'file ${fileUri(file.uri)} exists=${file.exists} ${_kindLine(file)}\n',
  );
  final kind = file.kind;
  final entries = <(int, String Function())>[];
  for (final d in kind.libraryImports) {
    if (d.isSyntheticDartCore) continue;
    entries.add((
      d.unlinked.importKeywordOffset,
      () {
        final b = StringBuffer();
        _directive(b, file, 'import', d.unlinked.uri, d.uris, [
          for (final c in d.unlinked.configurations) (c.name, c.value, c.uri),
        ], _importCheck(d.selectedUri), _selected(d.uris, d.unlinked, defines));
        return b.toString();
      },
    ));
  }
  for (final d in kind.libraryExports) {
    entries.add((
      d.unlinked.exportKeywordOffset,
      () {
        final b = StringBuffer();
        _directive(b, file, 'export', d.unlinked.uri, d.uris, [
          for (final c in d.unlinked.configurations) (c.name, c.value, c.uri),
        ], _importCheck(d.selectedUri), _selected(d.uris, d.unlinked, defines));
        return b.toString();
      },
    ));
  }
  for (final d in kind.partIncludes) {
    entries.add((
      d.unlinked.partKeywordOffset,
      () {
        var extra = '';
        final sel = d.selectedUri;
        if (sel is DirectiveUriWithFile && sel.file.exists) {
          final fk = sel.file.kind;
          if (fk is! PartFileKind) {
            extra = ' [not-a-part]';
          } else if (!fk.isPartOf(kind)) {
            extra = ' [part-of-mismatch]';
          }
        }
        final b = StringBuffer();
        _directive(b, file, 'part', d.unlinked.uri, d.uris, const [], extra, -1);
        return b.toString();
      },
    ));
  }
  entries.sort((a, b) => a.$1.compareTo(b.$1));
  for (final e in entries) {
    out.write(e.$2());
  }
  if (kind is LibraryFileKind) {
    for (final d in kind.libraryImports) {
      if (d.isSyntheticDartCore)
        out.write(
          '    import "dart:core" implicit -> ${_res(file, d.selectedUri)}\n',
        );
    }
  }
  for (final d in kind.docLibraryImports) {
    final b = StringBuffer();
    _directive(b, file, 'doc-import', d.unlinked.uri, d.uris, [
      for (final c in d.unlinked.configurations) (c.name, c.value, c.uri),
    ], '', _selected(d.uris, d.unlinked, defines));
    out.write(b);
  }
}

void _dumpGraph(
  StringBuffer out,
  AnalysisDriver driver,
  List<String> analyzed,
) {
  final fs = driver.fsState;
  for (final path in analyzed) {
    fs.getFileForPath(path);
  }
  final core = fs.getFileForUri(uriCache.parse('dart:core'));
  if (core is UriResolutionFile) core.file.kind.discoverReferencedFiles();
  while (true) {
    fs.discoverReferencedFiles();
    final parts =
        fs.knownFiles.where((f) => f.kind is PartOfNameFileKind).toList()
          ..sort((a, b) => a.path.compareTo(b.path));
    var grew = false;
    for (final f in parts) {
      final kind = f.kind as PartOfNameFileKind;
      if (kind.libraries.isEmpty) {
        final before = fs.knownFiles.length;
        kind.discoverLibraries();
        if (fs.knownFiles.length != before) {
          grew = true;
          break;
        }
      }
    }
    if (!grew) break;
  }

  final files = fs.knownFiles.toList()
    ..sort((a, b) {
      final label = fileUri(a.uri).compareTo(fileUri(b.uri));
      return label != 0 ? label : a.path.compareTo(b.path);
    });
  out.write('\n  files ${files.length}\n');
  for (final file in files) {
    _dumpFile(out, file, driver.declaredVariables);
  }

  final roots = <LibraryFileKind>{};
  for (final path in analyzed) {
    final library = fs.getFileForPath(path).kind.library;
    if (library != null) roots.add(library);
  }
  final sortedRoots = roots.toList()
    ..sort((a, b) => a.file.path.compareTo(b.file.path));
  final cycles = <LibraryCycle>{};
  void collect(LibraryCycle c) {
    if (cycles.add(c)) {
      c.directDependencies.forEach(collect);
    }
  }

  for (final r in sortedRoots) {
    collect(r.libraryCycle);
  }
  final ordered = cycles.toList()..sort((a, b) => a.id.compareTo(b.id));
  final index = {for (var i = 0; i < ordered.length; i++) ordered[i]: i};
  out.write('\n  cycles ${ordered.length}\n');
  var libraries = 0;
  final sizes = <int>[];
  for (var i = 0; i < ordered.length; i++) {
    final c = ordered[i];
    final uris = c.libraries.map((l) => fileUri(l.file.uri)).toList()..sort();
    final deps = c.directDependencies.map((d) => index[d]!).toList()..sort();
    libraries += uris.length;
    sizes.add(uris.length);
    out.write(
      '  cycle $i size=${uris.length} libraries=[${uris.join(', ')}] deps=[${deps.join(',')}]\n',
    );
  }
  sizes.sort((a, b) => b.compareTo(a));
  var parts = 0;
  var partsOfName = 0;
  var partsOfUri = 0;
  var orphans = 0;
  for (final f in files) {
    final k = f.kind;
    if (k is PartFileKind) {
      parts++;
      if (k is PartOfNameFileKind)
        partsOfName++;
      else
        partsOfUri++;
      if (k.library == null) orphans++;
    }
  }
  out.write(
    '  totals files=${files.length} libraries=$libraries cycles=${ordered.length} roots=${sortedRoots.length} '
    'parts=$parts part-of-name=$partsOfName part-of-uri=$partsOfUri orphan-parts=$orphans '
    'largest-cycles=[${sizes.take(5).join(',')}]\n',
  );

  final analysisRoots = <LibraryFileKind>{};
  for (final path in analyzed) {
    final kind = fs.getFileForPath(path).kind;
    analysisRoots.add(kind.library ?? kind.asLibrary);
  }
  if (analysisRoots.length != roots.length) {
    // Recompute from the full root set, without the legacy traversal order.
    for (final cycle in ordered) {
      for (final library in cycle.libraries) {
        library.internal_setLibraryCycle(null);
      }
    }
    cycles.clear();
    final sorted = analysisRoots.toList()
      ..sort((a, b) => a.file.path.compareTo(b.file.path));
    for (final root in sorted) {
      collect(root.libraryCycle);
    }
    ordered
      ..clear()
      ..addAll(cycles)
      ..sort((a, b) => a.id.compareTo(b.id));
  }
  _dumpSchedule(out, ordered);
  _dumpDirectiveDetails(out, files, driver.declaredVariables);
}

void _dumpSchedule(StringBuffer out, List<LibraryCycle> cycles) {
  final index = {for (var i = 0; i < cycles.length; i++) cycles[i]: i};
  out.write('\n  schedule ${cycles.length}\n');
  for (var i = 0; i < cycles.length; i++) {
    final cycle = cycles[i];
    final deps = cycle.directDependencies.map((d) => index[d]!).join(',');
    out.write('  step $i deps=[$deps]\n');
    for (final library in cycle.libraries) {
      final uri = fileUri(library.file.uri);
      final recovered = library.recoveredFrom != null;
      final units = library.files.map((f) => q(fileUri(f.uri))).join(',');
      out.write('    link $uri recovered=$recovered units=[$units]\n');
    }
  }
}

String _uriDetail(FileState file, DirectiveUri uri) {
  return switch (uri) {
    DirectiveUriWithUri(:final relativeUri) => _resolvedUriDetail(
      file,
      relativeUri,
      switch (uri) {
        DirectiveUriWithFile() => 'file',
        DirectiveUriWithInSummarySource() => 'summary',
        _ => 'unresolved',
      },
    ),
    DirectiveUriWithString() => 'not-a-uri',
    DirectiveUriWithoutString() => 'no-string',
  };
}

String _resolvedUriDetail(FileState file, Uri relativeUri, String status) {
  final absolute = uriCache.resolveRelative(file.uri, relativeUri);
  return '$status(${q(ppText(relativeUri.toString()))},${q(ppText(absolute.toString()))})';
}

String _sdkAccess(FileState owner, DirectiveUri uri, bool isExport) {
  if (uri is! DirectiveUriWithFile || uri.file.kind is! LibraryFileKind) {
    return '-';
  }
  final target = uri.file.uriStr;
  if (!target.startsWith('dart:_')) return '-';
  if (owner.uri.isScheme('dart')) return 'allowed';
  if (!isExport && (target == 'dart:_wasm' || target == 'dart:_js_interop_wasm')) {
    final source = owner.uriStr;
    if (source == 'package:js/js.dart' || source.startsWith('package:ui/')) {
      return 'allowed';
    }
  }
  return 'internal';
}

void _dumpDirectiveDetails(
  StringBuffer out,
  List<FileState> files,
  DeclaredVariables defines,
) {
  out.write('\n  directive-details\n');
  for (final file in files) {
    final kind = file.kind;
    final owner = kind.library?.file ?? file;
    if (kind is PartOfUriFileKind) {
      final written = kind.unlinked.uri;
      final relative = written == null ? null : uriCache.tryParse(written);
      final resolution = relative != null
          ? _resolvedUriDetail(file, relative,
              kind is PartOfUriKnownFileKind ? 'file' : 'unresolved')
          : (written == null ? 'no-string' : 'not-a-uri');
      out.write('    detail ${q(fileUri(file.uri))} part-of uri=$resolution\n');
    }
    void detail(
      String keyword,
      int i,
      DirectiveUris uris,
      UnlinkedConfigurableUriDirective unlinked,
    ) {
      final prefix = unlinked is UnlinkedLibraryImportDirective
          ? unlinked.prefix
          : null;
      final name = prefix?.name?.name;
      final prefixName = prefix == null ? '-' : (name == null ? 'synthetic' : q(name));
      final access = keyword == 'import' || keyword == 'export'
          ? _sdkAccess(owner, uris.selected, keyword == 'export')
          : '-';
      final combinators = unlinked is UnlinkedNamespaceDirective
          ? unlinked.combinators.map((c) =>
              '${c.isShow ? 'show' : 'hide'}(${c.names.map(q).join(',')})').join(',')
          : '';
      final resolutions = [uris.primary, ...uris.configurations]
          .map((u) => _uriDetail(file, u)).join(',');
      out.write(
        '    detail ${q(fileUri(file.uri))} $keyword $i prefix=$prefixName '
        'deferred=${prefix?.deferredOffset != null} access=$access '
        'combinators=[$combinators] selected=${_selected(uris, unlinked, defines)} '
        'uris=[$resolutions]\n',
      );
    }

    var i = 0;
    for (final d in kind.libraryImports) {
      if (!d.isSyntheticDartCore) detail('import', i++, d.uris, d.unlinked);
    }
    i = 0;
    for (final d in kind.libraryExports) {
      detail('export', i++, d.uris, d.unlinked);
    }
    i = 0;
    for (final d in kind.partIncludes) {
      detail('part', i++, d.uris, d.unlinked);
    }
    i = 0;
    for (final d in kind.docLibraryImports) {
      detail('doc-import', i++, d.uris, d.unlinked);
    }
  }
}
