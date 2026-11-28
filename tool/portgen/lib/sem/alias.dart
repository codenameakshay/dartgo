// Dart lists are shared mutable objects; the translation uses Go slices, whose growth is not seen through another copy of the slice header.
// This pass finds the list parameters that a function grows or shrinks, so they are passed by reference, and reports every other
// place where a list is mutated while another reference to it may exist.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';
import 'all.dart';

const listMutators = {
  'add', 'addAll', 'insert', 'insertAll', 'removeLast', 'removeAt', 'remove', 'removeWhere', 'retainWhere', 'clear', 'removeRange',
  'replaceRange', 'addFirst', 'addLast', 'removeFirst',
};

Expression strip(Expression e) {
  var x = e;
  while (true) {
    if (x is ParenthesizedExpression) {
      x = x.expression;
    } else if (x is PostfixExpression && x.operator.lexeme == '!') {
      x = x.operand;
    } else {
      return x;
    }
  }
}

bool _isList(DartType? t) => t is InterfaceType && const {'List', 'Queue', 'ListQueue'}.contains(t.element.name) && (t.element.library.uri.scheme == 'dart' || t.element.library.uri.toString().startsWith('package:collection/'));

/// An expression that makes a new list: nothing else can hold it.
bool isFreshList(Expression? e) {
  if (e == null) return true;
  final x = strip(e);
  if (x is ListLiteral || x is NullLiteral) return true;
  if (x is SetOrMapLiteral) return true;
  if (x is InstanceCreationExpression) return true;
  if (x is MethodInvocation) return const {'toList', 'toFixedList', 'sublist', 'toSet', 'whereType', 'cast'}.contains(x.methodName.name) && x.methodName.name != 'cast';
  if (x is ConditionalExpression) return isFreshList(x.thenExpression) && isFreshList(x.elseExpression);
  if (x is AssignmentExpression && x.operator.lexeme == '??=') return isFreshList(x.rightHandSide);
  if (x is BinaryExpression && x.operator.lexeme == '??') return isFreshList(x.leftOperand) && isFreshList(x.rightOperand);
  return false;
}

class AliasSite {
  final String kind;
  final String where;
  final String what;
  AliasSite(this.kind, this.where, this.what);
  @override
  String toString() => '$kind $where: $what';
}

class AliasScan extends RecursiveAstVisitor<void> {
  final Set<String> mutatedParams;
  final Set<String> reassignedParams = {};
  final Set<String> aliasFields = {};
  final List<AliasSite> sites;
  final Map<Element, List<Expression?>> assigned = {};
  final List<MethodInvocation> mutations = [];
  final List<(String, String)> forwards = [];
  AliasScan(this.mutatedParams, this.sites);

  static String fieldKey(FieldElement f) => '${f.enclosingElement.name}.${f.name}';

  static String paramKey(FormalParameterElement p) {
    final o = p.baseElement.enclosingElement;
    if (o is! ExecutableElement) return '?.${p.name}';
    return '${o.enclosingElement?.name ?? ''}.${(o.name ?? '').replaceAll(RegExp(r'=$'), '')}.${p.name}';
  }

  void _forward(ArgumentList list, Element? callee) {
    if (callee is! ExecutableElement) return;
    final params = callee.formalParameters;
    var pos = 0;
    for (final a in list.arguments) {
      final FormalParameterElement? to;
      final Expression e;
      if (a is NamedArgument) {
        e = a.argumentExpression;
        to = params.where((p) => p.isNamed && p.name == a.name.lexeme).firstOrNull;
      } else {
        e = a as Expression;
        final positional = params.where((p) => p.isPositional).toList();
        to = pos < positional.length ? positional[pos] : null;
        pos++;
      }
      final x = strip(e);
      final from = x is SimpleIdentifier ? x.element : null;
      if (from is FormalParameterElement && to != null && _isList(from.type)) forwards.add((paramKey(from), paramKey(to)));
    }
  }

  @override
  void visitInstanceCreationExpression(InstanceCreationExpression node) {
    _forward(node.argumentList, node.constructorName.element);
    super.visitInstanceCreationExpression(node);
  }

  @override
  void visitMethodInvocation(MethodInvocation node) {
    _forward(node.argumentList, node.methodName.element);
    final t = node.realTarget;
    if (t != null && listMutators.contains(node.methodName.name) && _isList(t.staticType)) mutations.add(node);
    super.visitMethodInvocation(node);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    final w = node.writeElement;
    final v = w is PropertyAccessorElement ? w.variable : w;
    if (v != null) assigned.putIfAbsent(v, () => []).add(node.operator.lexeme == '=' || node.operator.lexeme == '??=' ? node.rightHandSide : null);
    super.visitAssignmentExpression(node);
  }

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    final e = node.declaredFragment?.element;
    if (e != null) assigned.putIfAbsent(e, () => []).add(node.initializer);
    super.visitVariableDeclaration(node);
  }

  @override
  void visitFieldFormalParameter(FieldFormalParameter node) {
    final f = (node.declaredFragment?.element as FieldFormalParameterElement?)?.field;
    if (f != null && _isList(f.type)) assigned.putIfAbsent(f, () => []).add(null);
    super.visitFieldFormalParameter(node);
  }

  @override
  void visitConstructorFieldInitializer(ConstructorFieldInitializer node) {
    final f = node.fieldName.element;
    if (f != null) assigned.putIfAbsent(f, () => []).add(node.expression);
    super.visitConstructorFieldInitializer(node);
  }

  /// A parameter that is only passed on to a by-reference parameter is by reference too.
  void closeForwards() {
    var changed = true;
    while (changed) {
      changed = false;
      for (final (from, to) in forwards) {
        if (mutatedParams.contains(to) && !reassignedParams.contains(from) && mutatedParams.add(from)) {
          changed = true;
          sites.add(AliasSite('param', from, 'forwards to $to'));
        }
      }
    }
  }

  void classify() {
    for (final m in mutations) {
      final t = strip(m.realTarget!);
      final fn = _enclosingName(m);
      final what = '$fn ${t.toString().replaceAll('\n', ' ')}.${m.methodName.name}';
      Element? el;
      if (t is SimpleIdentifier) {
        el = t.element;
      } else if (t is PropertyAccess) {
        el = t.propertyName.element;
      } else if (t is PrefixedIdentifier) {
        el = t.identifier.element;
      }
      final v = el is PropertyAccessorElement ? el.variable : el;
      if (v is FormalParameterElement && !assigned.containsKey(v)) {
        mutatedParams.add(paramKey(v));
        sites.add(AliasSite('param', fn, what));
      } else if (v is LocalVariableElement || v is FormalParameterElement) {
        if (v is FormalParameterElement) reassignedParams.add(paramKey(v));
        final srcs = assigned[v] ?? const [];
        if (srcs.any((s) => !isFreshList(s))) sites.add(AliasSite('local', fn, what));
      } else if (v is FieldElement || v is TopLevelVariableElement) {
        final srcs = assigned[v] ?? const [];
        if (v is FieldElement) aliasFields.add(fieldKey(v));
        if (srcs.isEmpty || srcs.any((s) => !isFreshList(s))) sites.add(AliasSite('field', fn, what));
      } else {
        sites.add(AliasSite('other', fn, what));
      }
    }
  }

  String _enclosingName(AstNode n) {
    AstNode? q = n;
    while (q != null && q is! MethodDeclaration && q is! FunctionDeclaration && q is! ConstructorDeclaration) {
      q = q.parent;
    }
    AstNode? d = q;
    while (d != null && d is! ClassDeclaration && d is! MixinDeclaration && d is! EnumDeclaration && d is! ExtensionDeclaration && d is! ExtensionTypeDeclaration) {
      d = d.parent;
    }
    final c = d == null ? '' : (d as dynamic).declaredFragment?.element?.name ?? '';
    final nm = q is MethodDeclaration ? q.name.lexeme : q is FunctionDeclaration ? q.name.lexeme : 'new';
    return '$c.$nm';
  }
}
