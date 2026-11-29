import 'dart:io';

import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:path/path.dart' as p;

/// Export the MockLibraryUnit strings used by MockPackagesMixin.addFlutter.
/// Read the Git tree because the analyzer_testing package can be sparse.
void vendorMockFlutter(String sdk, String destination) {
  if (Directory(destination).existsSync()) return;
  String git(List<String> args) {
    final result = Process.runSync('git', ['-C', sdk, ...args]);
    if (result.exitCode != 0) throw StateError(result.stderr.toString());
    return result.stdout as String;
  }

  const root = 'pkg/analyzer_testing/lib/src/mock_packages';
  const packagePrefix = 'package:analyzer_testing/src/mock_packages/';
  final parsed = <String, CompilationUnit>{};
  CompilationUnit readUnit(String path) => parsed.putIfAbsent(path, () {
    final local = File(p.join(sdk, root, path));
    final source = local.existsSync()
        ? local.readAsStringSync()
        : git(['show', 'HEAD:$root/$path']);
    return parseString(content: source).unit;
  });

  // These are the component lists in MockPackagesMixin.addFlutter and
  // addSkyEngine. Some mock source files are intentionally not in those lists.
  const components = [
    'flutter/animation.dart',
    'flutter/cupertino.dart',
    'flutter/foundation.dart',
    'flutter_localizations/flutter_localizations.dart',
    'flutter/material.dart',
    'flutter/painting.dart',
    'flutter/rendering.dart',
    'flutter/widget_previews.dart',
    'flutter/widgets.dart',
    'ui/ui.dart',
  ];
  final units = <String, String>{};
  for (final path in components) {
    final unit = readUnit(path);
    final declarations = {
      for (final d in _mockVariables(unit)) d.name.lexeme: d.initializer,
    };
    final selected = declarations.remove('units') as ListLiteral;
    for (final directive in unit.directives.whereType<ImportDirective>()) {
      final uri = directive.uri.stringValue!;
      final source = uri.startsWith(packagePrefix)
          ? uri.substring(packagePrefix.length)
          : p.posix.normalize(p.posix.join(p.posix.dirname(path), uri));
      for (final d in _mockVariables(readUnit(source))) {
        declarations[d.name.lexeme] = d.initializer;
      }
    }
    for (final ref in selected.elements.cast<SimpleIdentifier>()) {
      final args = switch (declarations[ref.name]) {
        MethodInvocation(:var argumentList) => argumentList.arguments,
        InstanceCreationExpression(:var argumentList) => argumentList.arguments,
        _ => throw StateError('Missing SDK mock unit ${ref.name} in $path'),
      };
      final name = (args[0] as StringLiteral).stringValue!;
      final content = (args[1] as StringLiteral).stringValue!;
      // The SDK's mock embedder contains absolute SDK paths. Keep the same
      // UI declarations in the shared fixture package so it is relocatable.
      if (path == 'ui/ui.dart') {
        units['lib/src/mock_dart_ui.dart'] = content;
      } else {
        units[name] = content.replaceAll(
          "'dart:ui'",
          "'package:flutter/src/mock_dart_ui.dart'",
        );
      }
    }
  }
  if (!units.containsKey('lib/widgets.dart') ||
      !units.containsKey('lib/src/mock_dart_ui.dart')) {
    throw StateError('Missing SDK mock Flutter sources');
  }
  units['pubspec.yaml'] = 'name: flutter\n';
  final license = File(p.join(sdk, 'pkg', 'analyzer_testing', 'LICENSE'));
  units['LICENSE'] = license.existsSync()
      ? license.readAsStringSync()
      : git(['show', 'HEAD:pkg/analyzer_testing/LICENSE']);
  for (final entry in units.entries) {
    final file = File(p.join(destination, entry.key));
    file.parent.createSync(recursive: true);
    file.writeAsStringSync(entry.value);
  }
}

Iterable<VariableDeclaration> _mockVariables(CompilationUnit unit) => unit
    .declarations
    .whereType<TopLevelVariableDeclaration>()
    .expand((d) => d.variables.variables);
