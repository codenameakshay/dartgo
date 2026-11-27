import 'dart:io';
import 'package:analyzer/dart/analysis/analysis_context_collection.dart';
import 'package:analyzer/dart/analysis/results.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/dart/element/type.dart';

const root = '/tmp/fe104';
final files = [
  for (final f in Directory('$root/lib/src/parser').listSync())
    if (f is File && f.path.endsWith('.dart')) f.path,
  '$root/lib/src/messages/codes.dart',
  '$root/lib/src/messages/diagnostic.g.dart',
  '$root/lib/src/messages/diagnostic.dart',
  '$root/lib/src/messages/conversions.dart',
  '$root/lib/src/util/link.dart',
  '$root/lib/src/util/link_implementation.dart',
  '$root/lib/src/testlistener/parser_test_listener.dart',
  '$root/lib/src/experiments/flags.dart',
]..sort();

class V extends RecursiveAstVisitor<void> {
  final types = <String, int>{};
  void t(DartType? ty) {
    if (ty == null) return;
    final s = ty.getDisplayString();
    types[s] = (types[s] ?? 0) + 1;
  }
  @override void visitVariableDeclaration(VariableDeclaration n) { t(n.declaredFragment?.element.type); super.visitVariableDeclaration(n); }
  @override void visitRegularFormalParameter(RegularFormalParameter n) { t(n.declaredFragment?.element.type); super.visitRegularFormalParameter(n); }
  @override void visitFieldFormalParameter(FieldFormalParameter n) { t(n.declaredFragment?.element.type); super.visitFieldFormalParameter(n); }
  @override void visitMethodDeclaration(MethodDeclaration n) { t(n.declaredFragment?.element.returnType); super.visitMethodDeclaration(n); }
  @override void visitFunctionDeclaration(FunctionDeclaration n) { t(n.declaredFragment?.element.returnType); super.visitFunctionDeclaration(n); }
}

Future<void> main() async {
  final coll = AnalysisContextCollection(includedPaths: [root]);
  final v = V();
  final nodeKinds = <String, int>{};
  for (final f in files) {
    final ctx = coll.contextFor(f);
    final r = await ctx.currentSession.getResolvedUnit(f);
    if (r is! ResolvedUnitResult) { print('FAIL $f'); continue; }
    for (final e in r.errors) { if (e.diagnosticCode.severity.name == 'ERROR') print('ERR ${f.split('/').last} ${e.message}'); }
    for (final d in r.unit.declarations) {
      if (d is ClassDeclaration) {
        final ms = (d.body as BlockClassBody).members;
        print('${f.split('/').last}: ${d.abstractKeyword != null ? "abstract " : ""}class ${d.namePart.typeName.lexeme} ${d.extendsClause?.superclass} ${d.implementsClause?.interfaces} ${d.withClause?.mixinTypes} members=${ms.length}');
      } else if (d is EnumDeclaration) {
        print('${f.split('/').last}: enum ${d.namePart.typeName.lexeme}');
      } else if (d is MixinDeclaration) { print('${f.split('/').last}: mixin ${d.name.lexeme}'); }
      else if (d is ExtensionDeclaration) { print('${f.split('/').last}: extension ${d.name?.lexeme}'); }
    }
    r.unit.accept(v);
    r.unit.accept(_K(nodeKinds));
  }
  final ts = v.types.entries.toList()..sort((a, b) => b.value.compareTo(a.value));
  print('--- types');
  for (final e in ts) print('${e.value}\t${e.key}');
  print('--- nodes');
  final ns = nodeKinds.entries.toList()..sort((a, b) => b.value.compareTo(a.value));
  for (final e in ns) print('${e.value}\t${e.key}');
}
class _K extends GeneralizingAstVisitor<void> {
  final Map<String,int> m; _K(this.m);
  @override void visitNode(AstNode n) { m[n.runtimeType.toString()] = (m[n.runtimeType.toString()] ?? 0) + 1; super.visitNode(n); }
}
