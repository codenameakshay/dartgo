// Reference resolved syntax trees: the analyzer's own ResolvedAstPrinter, per file.
//
//   dart run bin/resolved.dart hash <root> [--sdk=<dart sdk>]
//   dart run bin/resolved.dart dump <file-or-dir> [--sdk=<dart sdk>]
//
// getResolvedUnit(path), printed with offsets on, followed by the unit's invalid nodes as
// `invalidNodes` (the same trailer the analyzer's tests print).
import 'package:analyzer/src/dart/analysis/driver_based_analysis_context.dart';
import 'package:analyzer/src/dart/ast/ast.dart';
import 'package:dartgo_oracle/analysis_common.dart';
import 'package:dartgo_oracle/vendor/element_printer.dart';
import 'package:dartgo_oracle/vendor/resolved_ast_printer.dart';
import 'package:dartgo_oracle/vendor/tree_string_sink.dart';

String resolvedNodeText(
  CompilationUnitImpl unit, {
  bool withOffsets = true,
  ResolvedNodeTextConfiguration? configuration,
}) {
  final config = configuration ?? ResolvedNodeTextConfiguration();
  final buffer = StringBuffer();
  final sink = TreeStringSink(sink: buffer, indent: '');
  final elementPrinter = ElementPrinter(
    sink: sink,
    configuration: ElementPrinterConfiguration()
      ..withInterfaceTypeElements = config.withInterfaceTypeElements
      ..withRedirectedConstructors = config.withRedirectedConstructors
      ..withSuperConstructors = config.withSuperConstructors,
  );
  // accept (not accept2) traverses the compatibility AST used by dartgo.
  unit.accept(
    ResolvedAstPrinter(
      sink: sink,
      elementPrinter: elementPrinter,
      configuration: config,
      withOffsets: withOffsets,
    ),
  );
  sink.writeElements('invalidNodes', unit.invalidNodes, (node) {
    sink.writelnWithIndent('${node.runtimeType} [${node.offset}, ${node.end})');
  });
  return buffer.toString();
}

Future<String> dumpResolved(
  Project project,
  DriverBasedAnalysisContext context,
  String path,
) async {
  final result = await project.resolvedUnit(context, path);
  if (result == null) return '// no resolved unit\n';
  return project.scrub.text(resolvedNodeText(result.unit as CompilationUnitImpl));
}

Future<void> runResolved(List<String> args) =>
    runOracle('resolved', args, dumpResolved);
