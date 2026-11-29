import 'package:analyzer/dart/analysis/analysis_options.dart';
import 'package:analyzer/diagnostic/diagnostic.dart';
import 'package:analyzer/file_system/physical_file_system.dart';
import 'package:analyzer/source/file_source.dart';
import 'package:analyzer/source/line_info.dart';
import 'package:analyzer/src/analysis_options/analysis_options_parser.dart';
import 'package:analyzer/src/pubspec/pubspec_validator.dart';
import 'package:analyzer/src/workspace/pub.dart';
import 'package:dartgo_oracle/analysis_common.dart';
import 'package:dartgo_oracle/diags_dump.dart';
import 'package:path/path.dart' as p;
import 'package:yaml/yaml.dart';

Future<void> main(List<String> args) => runFinal(
  ['final', ...args],
  diagnostics: _yamlDiagnostics,
  usage: 'yamldiags.dart <root>',
);

Stream<(String, LineInfo, AnalysisOptions, List<Diagnostic>)> _yamlDiagnostics(
  Project project,
) async* {
  final provider = PhysicalResourceProvider.INSTANCE;
  final session = AnalysisOptionsParseSession();
  for (final context in project.contexts) {
    final root = context.contextRoot;
    final driver = context.driver;
    for (final path in root.analyzedFiles()) {
      try {
        switch (p.basename(path)) {
          case 'analysis_options.yaml':
            final file = provider.getFile(path);
            final package = root.workspace.findPackageFor(path);
            final result = session.parse(
              sourceFactory: driver.sourceFactory,
              contextRoot: root.root,
              file: file,
              sdkVersionConstraint: package is PubPackage
                  ? package.sdkVersionConstraint
                  : null,
            );
            if (result.content case final content?) {
              yield (
                path,
                content.lineInfo,
                result.analysisOptions,
                result.diagnostics,
              );
            }
          case 'pubspec.yaml':
            final file = provider.getFile(path);
            final content = file.readAsStringSync();
            final node = loadYamlNode(content, sourceUrl: file.toUri());
            final options = driver.getAnalysisOptionsForFile(file);
            final errors = validatePubspec(
              contents: node is YamlMap ? node : YamlMap(),
              source: FileSource(file),
              provider: provider,
              analysisOptions: options,
            );
            yield (path, LineInfo.fromContent(content), options, errors);
        }
      } catch (_) {
        // The server clears diagnostics when the file cannot be analyzed.
      }
    }
  }
}
