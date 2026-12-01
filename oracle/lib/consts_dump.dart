// Reference constant evaluation: computeConstantValue() of every const variable, annotation
// and formal parameter default value, printed with the analyzer's DartObjectPrinter.
//
//   dart run bin/consts.dart hash <root> [--sdk=<dart sdk>]
//   dart run bin/consts.dart dump <file-or-dir> [--sdk=<dart sdk>]
//
// One block per constant, in source order:
//   variable <name> [<offset>, <end>)
//   annotation <source text> [<offset>, <end>)
//   default <parameter name> [<offset>, <end>)
// followed by the value, indented by two spaces (`<null>` when it has none).
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/dart/constant/value.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/src/dart/analysis/driver_based_analysis_context.dart';
import 'package:analyzer/src/dart/constant/value.dart';
import 'package:dartgo_oracle/analysis_common.dart';
import 'package:dartgo_oracle/vendor/dart_object_printer.dart';
import 'package:dartgo_oracle/vendor/element_printer.dart';
import 'package:dartgo_oracle/vendor/tree_string_sink.dart';

class _ConstCollector extends RecursiveAstVisitor<void> {
  final StringBuffer out = StringBuffer();

  void _emit(String label, AstNode node, DartObject? value) {
    out.writeln('$label [${node.offset}, ${node.end})');
    final buffer = StringBuffer();
    final sink = TreeStringSink(sink: buffer, indent: '  ');
    sink.writeIndent();
    final printer = DartObjectPrinter(
      configuration: DartObjectPrinterConfiguration(),
      sink: sink,
      elementPrinter: ElementPrinter(
        sink: sink,
        configuration: ElementPrinterConfiguration(),
      ),
    );
    if (value == null) {
      sink.writeln('<null>');
    } else {
      printer.write(value as DartObjectImpl);
    }
    out.write(buffer);
  }

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    final element = node.declaredFragment?.element;
    if (element is VariableElement && element.isConst) {
      _emit('variable ${node.name.lexeme}', node, element.computeConstantValue());
    }
    super.visitVariableDeclaration(node);
  }

  @override
  void visitAnnotation(Annotation node) {
    _emit('annotation ${node.toSource()}', node,
        node.elementAnnotation?.computeConstantValue());
    super.visitAnnotation(node);
  }

  @override
  void visitFormalParameterDefaultClause(FormalParameterDefaultClause node) {
    final parameter = node.parent;
    if (parameter is FormalParameter) {
      _emit('default ${parameter.name?.lexeme ?? ''}', node,
          parameter.declaredFragment?.element.computeConstantValue());
    }
    super.visitFormalParameterDefaultClause(node);
  }
}

Future<String> dumpConsts(
  Project project,
  DriverBasedAnalysisContext context,
  String path,
) async {
  final result = await project.resolvedUnit(context, path);
  if (result == null) return '// no resolved unit\n';
  final collector = _ConstCollector();
  // RecursiveAstVisitor and accept intentionally walk the V1 projection.
  result.unit.accept(collector);
  return project.scrub.text(collector.out.toString());
}

Future<void> runConsts(List<String> args) =>
    runOracle('consts', args, dumpConsts);
