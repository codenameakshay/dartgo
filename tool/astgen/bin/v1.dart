import 'dart:io';

import 'package:analyzer/dart/analysis/utilities.dart';
// The SDK stores both AST APIs in ast.dart. Read the compatibility API, not
// the resolver's V2 storage or the lazy projection implementation.
import 'package:analyzer/dart/ast/ast.dart';

bool isV2(ClassDeclaration node) =>
    node.metadata.any((a) => a.toSource().contains('api: AstNodeApi.v2')) ||
    (node.body as BlockClassBody).members.any(
      (m) =>
          m is MethodDeclaration &&
          m.name.lexeme == '_astNodeApi' &&
          m.body.toSource().contains('AstNodeApi.v2'),
    );

bool v1Member(ClassMember member) {
  if (member is MethodDeclaration) {
    return !member.name.lexeme.endsWith('2');
  }
  if (member is FieldDeclaration) {
    return !member.fields.variables.any(
      (v) =>
          v.name.lexeme.endsWith('2') ||
          v.name.lexeme.startsWith('_v1') ||
          v.name.lexeme == 'mayCompleteNormally',
    );
  }
  return true;
}

String v1Name(String name) => switch (name) {
  'sections' => 'cascadeSections',
  'allFormalParameters' => 'parameters',
  _ => name.endsWith('2') ? name.substring(0, name.length - 1) : name,
};

final _storage = {
  for (final c in parseString(
    content: File.fromUri(Platform.script.resolve('v1_storage.txt'))
        .readAsStringSync(),
    throwIfDiagnostics: false,
  ).unit.declarations.whereType<ClassDeclaration>())
    c.namePart.typeName.lexeme: (c.body as BlockClassBody).members,
};

List<ClassMember> v1Members(ClassDeclaration node) {
  final members = (node.body as BlockClassBody).members;
  final storage = _storage[node.namePart.typeName.lexeme];
  if (storage == null) return members.where(v1Member).toList();
  return [
    ...members.where(
      (m) =>
          v1Member(m) &&
          m is! FieldDeclaration &&
          m is! ConstructorDeclaration &&
          !(m is MethodDeclaration && m.name.lexeme == '_childEntities'),
    ),
    ...storage,
  ];
}
