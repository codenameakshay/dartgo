// Reference element model: the analyzer's own getLibraryText printer, per library.
//
//   dart run bin/elements.dart hash <root> [--sdk=<dart sdk>]
//   dart run bin/elements.dart dump <file-or-dir> [--sdk=<dart sdk>]
//
// A library file prints getLibraryText with code ranges, export scope and all supertypes
// on. A part file prints `// part of <library uri>`. A directory dump lists libraries in
// the analyzer's cycle order (dependencies first, ties by path), then the part files.
import 'package:analyzer/src/dart/analysis/driver_based_analysis_context.dart';
import 'package:dartgo_oracle/analysis_common.dart';
import 'package:dartgo_oracle/vendor/element_text.dart';

ElementTextConfiguration oracleElementConfiguration() =>
    ElementTextConfiguration()
      ..withCodeRanges = true
      ..withExportScope = true
      ..withAllSupertypes = true;

Future<String> dumpElements(
  Project project,
  DriverBasedAnalysisContext context,
  String path,
) async {
  final lib = await project.libraryOf(context, path);
  if (lib == null) {
    final kind = context.driver.fsState.getFileForPath(path).kind;
    final owner = kind.library;
    return owner == null
        ? '// no library\n'
        : '// part of ${owner.file.uriStr}\n';
  }
  return project.scrub.text(
    getLibraryText(library: lib, configuration: oracleElementConfiguration()),
  );
}

Future<void> runElements(List<String> args) =>
    runOracle('elements', args, dumpElements, cycleOrder: true);
