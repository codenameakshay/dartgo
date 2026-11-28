// Which maps and sets can stay plain Go maps. Dart's Map and Set keep insertion order, so a Go map is only safe for a
// local that is looked up and never iterated, converted, compared, printed, passed on or returned: its order cannot be seen.
// Every other map and set becomes an insertion-ordered table (rtOrderedMap, rtOrderedSet; the hash tables for keys with
// their own equality are ordered already). When in doubt a variable stays ordered.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

import 'all.dart';

/// Uses of a plain candidate that do not expose its order.
const _plainMethods = {'containsKey', 'remove', 'putIfAbsent', 'clear', 'add', 'contains'};
const _plainGetters = {'length', 'isEmpty', 'isNotEmpty'};

class OrderScan extends RecursiveAstVisitor<void> {
  final Sem sem;
  final Map<Element, Expression> candidates = {};
  final Set<Element> rejected = {};

  /// Every map and set variable seen: the denominator of the report.
  int variables = 0;

  OrderScan(this.sem);

  void classify() {
    for (final c in candidates.entries) {
      if (rejected.contains(c.key)) continue;
      sem.plainVars.add(c.key);
      sem.plainNodes.add(c.value);
    }
  }

  bool _isTable(DartType? t) => t is InterfaceType && sem.isCore(t.element) && const {'Map', 'Set', 'HashMap', 'HashSet', 'LinkedHashMap', 'LinkedHashSet'}.contains(t.element.name);

  /// A fresh empty table or a literal of plain entries: nothing else can alias it.
  bool _plainInit(DartType t, Expression init) {
    if (t is! InterfaceType || t.typeArguments.isEmpty || sem.hashKey(t.typeArguments.first) || sem.isNullable(t)) return false;
    if (init is SetOrMapLiteral) return init.elements.every((x) => x is Expression || x is MapLiteralEntry);
    if (init is InstanceCreationExpression) {
      final c = init.constructorName.name?.name;
      return init.argumentList.arguments.isEmpty && (c == null || c == 'identity');
    }
    return false;
  }

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    final el = node.declaredFragment?.element;
    if (el != null && _isTable(el.type)) {
      variables++;
      final init = node.initializer;
      final local = el is LocalVariableElement && node.parent is VariableDeclarationList && node.parent!.parent is VariableDeclarationStatement;
      if (local && init != null && _plainInit(el.type, init)) candidates[el] = init;
    }
    super.visitVariableDeclaration(node);
  }

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    final el = node.element;
    final v = el is PropertyAccessorElement ? el.variable : el;
    if (v != null && candidates.containsKey(v) && !_lookup(node)) rejected.add(v);
    super.visitSimpleIdentifier(node);
  }

  bool _lookup(SimpleIdentifier n) {
    final p = n.parent;
    if (p is IndexExpression) return identical(p.target, n);
    if (p is MethodInvocation) return identical(p.target, n) && !p.isNullAware && _plainMethods.contains(p.methodName.name);
    if (p is PrefixedIdentifier) return identical(p.prefix, n) && _plainGetters.contains(p.identifier.name);
    if (p is PropertyAccess) return identical(p.target, n) && !p.isNullAware && _plainGetters.contains(p.propertyName.name);
    return false;
  }
}
