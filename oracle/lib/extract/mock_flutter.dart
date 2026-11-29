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
  final units = <String, String>{};
  final paths = git([
    'ls-tree', '-r', '--name-only', 'HEAD', '--',
    '$root/flutter', '$root/flutter_localizations', '$root/ui',
  ]).trim().split('\n');
  for (final path in paths) {
    final local = File(p.join(sdk, path));
    final source = local.existsSync() ? local.readAsStringSync() : git(['show', 'HEAD:$path']);
    for (final decl in parseString(content: source).unit.declarations
        .whereType<TopLevelVariableDeclaration>()) {
      for (final variable in decl.variables.variables) {
        final init = variable.initializer;
        final args = switch (init) {
          MethodInvocation(methodName: SimpleIdentifier(name: 'MockLibraryUnit')) =>
            init.argumentList.arguments,
          InstanceCreationExpression(constructorName: ConstructorName(type: NamedType(name: var name)))
              when name.lexeme == 'MockLibraryUnit' => init.argumentList.arguments,
          _ => null,
        };
        if (args == null) continue;
        final name = (args[0] as StringLiteral).stringValue!;
        final content = (args[1] as StringLiteral).stringValue!;
        // The SDK's mock embedder contains absolute SDK paths. Keep the same
        // UI declarations in the shared fixture package so it is relocatable.
        if (path.startsWith('$root/ui/')) {
          units['lib/src/mock_dart_ui.dart'] = content;
        } else {
          units[name] = content.replaceAll(
            "'dart:ui'", "'package:flutter/src/mock_dart_ui.dart'",
          );
        }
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
