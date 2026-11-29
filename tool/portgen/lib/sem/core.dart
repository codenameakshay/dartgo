// The Dart core library as Go: properties, methods, constructors and statics.
// Lists, iterables and sets are Go slices and maps; helpers are in runtime/portrt.go.txt.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

import '../names.dart';
import 'all.dart';

extension SemCore on Sem {
  String kindOf(DartType? t) {
    if (t is! InterfaceType) return '';
    final n = t.element.name!;
    switch (n) {
      case 'List':
      case 'Iterable':
      case 'Queue':
      case 'ListQueue':
      case 'Uint8List':
      case 'Uint16List':
      case 'Uint32List':
      case 'Int8List':
      case 'Int16List':
      case 'Int32List':
      case 'Int64List':
      case 'Uint64List':
        return 'seq';
      case 'Set':
      case 'LinkedHashSet':
      case 'HashSet':
        return 'set';
      case 'Map':
      case 'LinkedHashMap':
      case 'HashMap':
        return 'map';
    }
    return n;
  }

  String mapKV(DartType? t) {
    final a = (t as InterfaceType).typeArguments;
    return '${goType(a[0])}, ${goType(a[1])}';
  }

  String rtConvTo(String to, DartType? from, String s) {
    if (from is InterfaceType && from.typeArguments.length == 1) {
      final f = goType(from.typeArguments.first);
      if (f != to) return 'rtConvSlice[$to, $f]($s)';
    }
    return s;
  }

  /// A function argument for an iterable method over elements of type [elem]: parameters declared as supertypes are wrapped.
  String fnAs(Expression arg, DartType? elem) {
    final s = expr(arg);
    final ft = arg.staticType;
    if (arg is FunctionExpression || elem == null || ft is! FunctionType || ft.formalParameters.isEmpty) return s;
    final pt = ft.formalParameters.first.type;
    if (goType(pt) == goType(elem) || goType(pt) == 'any') return s;
    final fr = retStr(ft.returnType);
    final cast = '(${goType(elem)})';
    return 'func(_x ${goType(elem)}) $fr { ${fr.isEmpty ? '' : 'return '}$s(_x) }'.replaceAll(cast, cast);
  }

  bool hashedSet(DartType? t) => t is InterfaceType && t.typeArguments.isNotEmpty && hashKey(t.typeArguments[0]);

  /// The Go type of a plain map or set (see order.dart): Go's own map, for a local that only looks things up.
  String plainType(DartType t) {
    final a = (t as InterfaceType).typeArguments;
    return kindOf(t) == 'set' ? 'map[${goType(a[0])}]struct{}' : 'map[${goType(a[0])}]${goType(a[1])}';
  }

  /// HashMap and HashSet (Dart leaves their order unspecified) with plain keys: Go maps, as before.
  bool unorderedType(DartType? t) =>
      t is InterfaceType && isCore(t.element) && (t.element.name == 'HashSet' || t.element.name == 'HashMap') && t.typeArguments.isNotEmpty && !hashKey(t.typeArguments.first);

  /// Whether a receiver of static type [tt] read from [n] is a plain Go map or set: a HashMap or HashSet, or a local that only looks things up.
  /// Every other map and set is a pointer to an ordered or hashed table with methods.
  bool plainOf(Expression? n, DartType? tt) => unorderedType(tt) || plainRecv(n);

  bool plainRecv(Expression? n) {
    while (n is ParenthesizedExpression) {
      n = n.expression;
    }
    if (unorderedType(n?.staticType)) return true;
    if (n is! SimpleIdentifier) return false;
    final el = n.element;
    return plainVars.contains(el is PropertyAccessorElement ? el.variable : el);
  }

  /// The elements of an iterable receiver as a Go slice.
  String seqOf(String t, DartType? tt) {
    final k = kindOf(tt);
    if (k == 'set') return unorderedType(tt) ? 'rtSetKeys($t)' : '$t.Items()';
    if (k == 'map') return unorderedType(tt) ? 'rtEntries($t)' : '$t.Entries()';
    return t;
  }

  DartType? elemOf(DartType? tt) {
    if (tt is! InterfaceType) return null;
    final k = kindOf(tt);
    if (k == 'seq' || k == 'set') return tt.typeArguments.isEmpty ? null : tt.typeArguments.first;
    return null;
  }

  // -------------------------------------------------------------- properties

  String coreProperty(String t, DartType? tt, String name, Element el, DartType? actual, {Expression? node}) {
    final k = kindOf(tt);
    final plain = (k == 'map' || k == 'set') && plainOf(node, tt);
    final table = (k == 'map' || k == 'set') && !plain;
    final owner = el.enclosingElement?.name;
    final isStr = k == 'String';
    if (k == 'StringBuffer' && name == 'length') return '$t.Len()';
    if (k == 'StringBuffer' && name == 'isEmpty') return '($t.Len() == 0)';
    if (k == 'StringBuffer' && name == 'isNotEmpty') return '($t.Len() > 0)';
    switch (name) {
      case 'length':
        if (table) return '$t.Len()';
        return 'len($t)';
      case 'isEmpty':
        if (table) return '($t.Len() == 0)';
        return '(len($t) == 0)';
      case 'isNotEmpty':
        if (table) return '($t.Len() > 0)';
        return '(len($t) > 0)';
      case 'first':
        return 'rtFirst(${seqOf(t, tt)})';
      case 'last':
        return 'rtLast(${seqOf(t, tt)})';
      case 'single':
        return 'rtSingle(${seqOf(t, tt)})';
      case 'firstOrNull':
        return nullableElem('rtFirstOrNull(${seqOf(t, tt)})', elemOf(tt), actual);
      case 'lastOrNull':
        return nullableElem('rtLastOrNull(${seqOf(t, tt)})', elemOf(tt), actual);
      case 'singleOrNull':
        return nullableElem('rtSingleOrNull(${seqOf(t, tt)})', elemOf(tt), actual);
      case 'reversed':
        return 'rtReversed($t)';
      case 'keys':
        if (k == 'map') return plain ? 'rtKeys($t)' : '$t.Keys()';
      case 'values':
        if (k == 'map') return plain ? 'rtValues($t)' : '$t.Values()';
      case 'entries':
        if (k == 'map') return plain ? 'rtEntries($t)' : '$t.Entries()';
      case 'key':
        if (k == 'MapEntry') return '$t.Key';
      case 'value':
        if (k == 'MapEntry') return '$t.Value';
      case 'name':
        if (owner == 'Enum' || owner == 'EnumName' || k == 'Enum') return '$t.Name()';
      case 'index':
        if (owner == 'Enum' || k == 'Enum') return '$t.Index()';
      case 'containsKey':
        if (k == 'map') return plain ? 'func(_k ${goType((tt as InterfaceType).typeArguments.first)}) bool { return rtHasKey[${mapKV(tt)}]($t, _k) }' : '$t.Has';
      case 'hashCode':
        return 'rtHash($t)';
      case 'runtimeType':
        return 'rtTypeOf($t)';
      case 'isEven':
        return '($t%2 == 0)';
      case 'isOdd':
        return '($t%2 != 0)';
      case 'isNaN':
        imports.add('math');
        return 'math.IsNaN($t)';
      case 'isNegative':
        return '($t < 0)';
      case 'codeUnits':
        return 'rtCodeUnits($t)';
      case 'nonNulls':
        final ne = elemOf(tt);
        return ne != null && isNullable(ne) && nilableGo(ne) ? 'rtNonNil($t)' : 'rtNonNulls($t)';
      case 'flattened':
      case 'flattenedToList':
        return 'rtFlatten($t)';
      case 'iterator':
        return 'rtIterOf($t)';
      case 'isScheme':
        break;
      case 'path':
      case 'scheme':
      case 'pathSegments':
        break;
      case 'sign':
        return 'rtSign($t)';
    }
    if (isStr && name == 'length') return 'len($t)';
    todo('core-property', '${tt?.element?.name}.$name');
    return todoExpr('core property ${tt?.element?.name}.$name', actual);
  }

  String nullableElem(String s, DartType? elem, DartType? actual) {
    if (elem != null && !nilableGo(elem) && !isNullable(elem) && elem is! TypeParameterType) return s.replaceFirst('(', 'Ptr(');
    return s;
  }

  // ---------------------------------------------------------------- statics

  String coreStatic(InterfaceElement owner, String name, SimpleIdentifier id) {
    final n = '${owner.name}.$name';
    switch (n) {
      case 'StackTrace.current':
        return 'any(nil)';
      case 'double.infinity':
        imports.add('math');
        return 'math.Inf(1)';
      case 'double.negativeInfinity':
        imports.add('math');
        return 'math.Inf(-1)';
      case 'double.nan':
        imports.add('math');
        return 'math.NaN()';
      case 'double.maxFinite':
        imports.add('math');
        return 'math.MaxFloat64';
      case 'double.minPositive':
        return '5e-324';
      case 'int.maxFinite':
        break;
    }
    todo('core-static', n);
    return todoExpr('core static $n', id.staticType);
  }

  String coreStaticCall(InterfaceElement owner, MethodInvocation e, String a) {
    final n = '${owner.name}.${e.methodName.name}';
    final xs = _argNodes(e.argumentList);
    switch (n) {
      case 'String.fromCharCodes':
        return 'rtFromCharCodes(${seqOf(expr(xs[0]), xs[0].staticType)})';
      case 'int.parse':
        imports.add('strconv');
        return 'rtParseInt(${expr(xs[0])})';
      case 'int.tryParse':
        return 'rtTryParseInt(${expr(xs[0])})';
      case 'double.parse':
        return 'rtParseDouble(${expr(xs[0])})';
      case 'Uri.parse':
        return expr(xs[0]);
      case 'List.generate':
        final et = (e.staticType as InterfaceType).typeArguments.first;
        return 'rtGenerate[${goType(et)}](${expr(xs[0])}, ${expr(xs[1])})';
      case 'List.filled':
        final et = (e.staticType as InterfaceType).typeArguments.first;
        return 'rtFilled[${goType(et)}](${expr(xs[0])}, ${exprAs(xs[1], et)})';
      case 'List.of':
      case 'List.from':
        return 'rtCopy(${seqOf(expr(xs[0]), xs[0].staticType)})';
      case 'Set.of':
      case 'Set.from':
        return setFromIterable(e, xs[0]);
      case 'Map.of':
      case 'Map.from':
        return hashKey((e.staticType as InterfaceType).typeArguments.first) ? 'rtHashMapCopy(${expr(xs[0])})' : 'rtCopyOrderedMap(${expr(xs[0])})';
      case 'Object.hash':
        return 'rtHashAll(${xs.map(expr).join(', ')})';
      case 'Object.hashAll':
        return 'rtHashAllOf(${seqOf(expr(xs[0]), xs[0].staticType)})';
      case 'List.unmodifiable':
        return rtConvTo(goType((e.staticType as InterfaceType).typeArguments.first), xs[0].staticType, seqOf(expr(xs[0]), xs[0].staticType));
    }
    todo('core-static-call', n);
    return todoExpr('core static call $n', e.staticType);
  }

  String setFromIterable(MethodInvocation e, Expression src) {
    final t = e.staticType as InterfaceType;
    final et = t.typeArguments.first;
    if (hashKey(et)) return 'rtHashSetOf[${goType(et)}](${seqOf(expr(src), src.staticType)}...)';
    return 'rtOrderedSetOf[${goType(et)}](${seqOf(expr(src), src.staticType)}...)';
  }

  List<Expression> _argNodes(ArgumentList l) => [for (final a in l.arguments) a is NamedArgument ? a.argumentExpression : a as Expression];

  String coreCreation(InterfaceElement owner, ConstructorElement c, InstanceCreationExpression e, String a) {
    final n = owner.name;
    final cn = c.name;
    final ty = e.staticType as InterfaceType;
    final xs = _argNodes(e.argumentList);
    final tn = goType(ty);
    switch (n) {
      case 'StringBuffer':
        imports.add('strings');
        return '&strings.Builder{}';
      case 'Expando':
        return 'rtNewExpando[${goType(ty.typeArguments.first)}]()';
      case 'RegExp':
        imports.add('regexp');
        return 'regexp.MustCompile(${expr(xs[0])})';
      case 'String':
        if (cn == 'fromCharCodes') return 'rtFromCharCodes(${seqOf(expr(xs[0]), xs[0].staticType)})';
      case 'List':
        if (cn == 'filled') return 'rtFilled[${goType(ty.typeArguments.first)}](${expr(xs[0])}, ${exprAs(xs[1], ty.typeArguments.first)})';
        if (cn == 'generate') return 'rtGenerate[${goType(ty.typeArguments.first)}](${expr(xs[0])}, ${expr(xs[1])})';
        if (cn == 'of' || cn == 'from' || cn == 'unmodifiable') return 'rtCopy(${rtConvTo(goType(ty.typeArguments.first), xs[0].staticType, seqOf(expr(xs[0]), xs[0].staticType))})';
        if (cn == 'empty') return '[]${goType(ty.typeArguments.first)}{}';
        return '[]${goType(ty.typeArguments.first)}{}';
      case 'Map':
      case 'HashMap':
      case 'LinkedHashMap':
        final hk = hashKey(ty.typeArguments.first);
        final kv = '${goType(ty.typeArguments[0])}, ${goType(ty.typeArguments[1])}';
        final unordered = (n == 'HashMap') && !hk;
        if (unordered && cn == 'fromIterables') return 'rtMapFromIterables(${seqOf(expr(xs[0]), xs[0].staticType)}, ${seqOf(expr(xs[1]), xs[1].staticType)})'.also(() => tableSites[e] = 'unordered');
        if (unordered && (cn == 'of' || cn == 'from' || cn == 'unmodifiable')) return 'rtCopyMap(${expr(xs[0])})'.also(() => tableSites[e] = 'unordered');
        if (unordered && (cn == null || cn == 'new' || cn == 'identity')) return 'make($tn)'.also(() => tableSites[e] = 'unordered');
        if (cn == 'fromIterables') return hk ? 'rtHashMapFromIterables[$kv](${seqOf(expr(xs[0]), xs[0].staticType)}, ${seqOf(expr(xs[1]), xs[1].staticType)})' : 'rtOrderedMapFromIterables(${seqOf(expr(xs[0]), xs[0].staticType)}, ${seqOf(expr(xs[1]), xs[1].staticType)})';
        if (cn == 'of' || cn == 'from' || cn == 'unmodifiable') return hk ? 'rtHashMapCopy(${expr(xs[0])})' : 'rtCopyOrderedMap(${expr(xs[0])})';
        if (cn != null && cn != 'new' && cn != 'identity') return todoExpr('core creation $n.$cn', ty);
        if (hk) return 'rtNewHashMap[$kv]()'.also(() => tableSites[e] = 'hashed');
        if (plainNodes.contains(e)) return 'make(${plainType(ty)})'.also(() => tableSites[e] = 'plain');
        return 'rtNewOrderedMap[$kv]()'.also(() => tableSites[e] = 'ordered');
      case 'Set':
      case 'HashSet':
      case 'LinkedHashSet':
        if (n == 'HashSet' && !hashKey(ty.typeArguments.first)) {
          tableSites[e] = 'unordered';
          if (cn == 'of' || cn == 'from') return 'rtSetOf[${goType(ty.typeArguments.first)}](${seqOf(expr(xs[0]), xs[0].staticType)}...)';
          return 'make($tn)';
        }
        if (cn == 'of' || cn == 'from') {
          return hashKey(ty.typeArguments.first)
              ? 'rtHashSetOf[${goType(ty.typeArguments.first)}](${seqOf(expr(xs[0]), xs[0].staticType)}...)'
              : 'rtOrderedSetOf[${goType(ty.typeArguments.first)}](${seqOf(expr(xs[0]), xs[0].staticType)}...)';
        }
        if (hashKey(ty.typeArguments.first)) return 'rtNewHashSet[${goType(ty.typeArguments.first)}]()'.also(() => tableSites[e] = 'hashed');
        if (plainNodes.contains(e)) return 'make(${plainType(ty)})'.also(() => tableSites[e] = 'plain');
        return 'rtNewOrderedSet[${goType(ty.typeArguments.first)}]()'.also(() => tableSites[e] = 'ordered');
      case 'MapEntry':
        return '$tn{Key: ${expr(xs[0])}, Value: ${expr(xs[1])}}';
      case 'Object':
        return 'struct{}{}';
      case 'StateError':
      case 'ArgumentError':
      case 'UnsupportedError':
      case 'UnimplementedError':
      case 'Exception':
      case 'FormatException':
      case 'AssertionError':
        return xs.isEmpty ? quote(n!) : stringOf(xs.first);
      case 'Uri':
        return xs.isEmpty ? '""' : expr(xs.first);
      case 'Stopwatch':
        return 'nil';
      case 'Uint8List':
      case 'Uint16List':
      case 'Uint32List':
      case 'Int8List':
      case 'Int16List':
      case 'Int32List':
      case 'Int64List':
      case 'Uint64List':
        return 'make([]int, ${expr(xs[0])})';
    }
    todo('core-creation', '$n.$cn');
    return todoExpr('core creation $n.$cn', ty);
  }

  String coreFunction(String name, MethodInvocation e, String a) {
    final xs = _argNodes(e.argumentList);
    switch (name) {
      case 'identical':
        if (goType(xs[0].staticType).startsWith('[]') || goType(xs[1].staticType).startsWith('[]')) return 'rtSameSlice(${expr(xs[0])}, ${expr(xs[1])})';
        return '(${expr(xs[0])} == ${expr(xs[1])})';
      case 'print':
        imports.add('fmt');
        return 'fmt.Println(${stringOf(xs[0])})';
      case 'min':
      case 'max':
        return '$name(${xs.map((x) => adaptNum(x, e.staticType)).join(', ')})';
      case 'identityHashCode':
        return 'rtHash(${expr(xs[0])})';
    }
    todo('core-function', name);
    return todoExpr('core function $name', e.staticType);
  }

  String adaptNum(Expression x, DartType? target) {
    final s = expr(x);
    if (goType(target) == 'float64' && goType(x.staticType) == 'int') return 'float64($s)';
    return s;
  }

  // ------------------------------------------------------------------ calls

  /// Assigns [value] back to the list or string that [node] reads.
  String assignBack(Expression node, String target, String value) {
    var n = node;
    while (n is ParenthesizedExpression) {
      n = n.expression;
    }
    Element? el;
    String? owner;
    DartType? ownerType;
    if (n is SimpleIdentifier) {
      el = n.element;
      if (el is LocalVariableElement || el is FormalParameterElement) {
        usedLocals.add(el!);
        if (el is FormalParameterElement && !byRef(el) && !reassignedParams.contains(AliasScan.paramKey(el))) todo('list-param-mutation', '${el.name}: the caller does not see the change');
        return '${renames[el] ?? local(el.name!)} = $value';
      }
      owner = null;
    } else if (n is PrefixedIdentifier) {
      el = n.identifier.element;
      owner = expr(n.prefix);
      ownerType = n.prefix.staticType;
    } else if (n is PropertyAccess) {
      el = n.propertyName.element;
      final t = n.realTarget;
      owner = t is ThisExpression ? null : expr(t);
      ownerType = t.staticType;
    } else if (n is IndexExpression) {
      return placeOf(n).write(value);
    } else if (n is AssignmentExpression) {
      return placeOf(n.leftHandSide, writeEl: n.writeElement, wt: n.writeType).write(value);
    } else if (n is PostfixExpression && n.operator.lexeme == '!') {
      return assignBack(n.operand, target, value);
    } else if (n.toString() == '_c') {
      return '$target = $value';
    }
    final v = el is PropertyAccessorElement ? el.variable : el;
    if (v is TopLevelVariableElement) return '${topName(v)} = $value';
    if (v is FieldElement && v.isStatic) return '${staticName(v.enclosingElement as InterfaceElement, v.name!)} = $value';
    if (v is FieldElement) {
      final c = curClass;
      if (owner == null) {
        if (c != null && embeds(c, v.enclosingElement!) && c is! EnumElement) return '$thisName.${field(v.name!)} = $value';
        return '${thisRef()}.${setter(v.name!)}($value)';
      }
      return '$owner.${setter(v.name!)}($value)';
    }
    if (target.startsWith('_t') || target.startsWith('_c')) return '$target = $value';
    todo('list-mutation', '${n.runtimeType}');
    return '_ = $value';
  }

  String coreCall(String t, DartType? tt, MethodInvocation e, {Expression? targetNode}) {
    final name = e.methodName.name;
    final el = e.methodName.element;
    var k = kindOf(tt);
    if (k.isEmpty && el != null) {
      final o = el.enclosingElement;
      if (o is InterfaceElement) k = kindOf(o.thisType);
    }
    // An AST NodeList read through Iterable methods is the slice of its nodes.
    final isNodeList = tt is InterfaceType && (tt.element.name == 'NodeList' || tt.element.name == 'NodeListImpl') && !isOurs(tt.element);
    if (isNodeList) {
      k = 'seq';
      t = '$t.Slice()';
    }
    final params = el is ExecutableElement ? canonEl(el.formalParameters) : <FormalParameterElement>[];
    final nodes = <Expression>[];
    final named = <String, Expression>{};
    for (final a in e.argumentList.arguments) {
      if (a is NamedArgument) {
        named[a.name.lexeme] = a.argumentExpression;
      } else {
        nodes.add(a as Expression);
      }
    }
    String x(int i) => i < nodes.length ? (i < params.length ? exprAs(nodes[i], params[i].type) : expr(nodes[i])) : 'nil';
    String raw(int i) => expr(nodes[i]);
    final et = isNodeList ? (tt as InterfaceType).typeArguments.first : elemOf(tt);
    final s = seqOf(t, tt);
    final plain = (k == 'map' || k == 'set') && plainOf(targetNode, tt);
    String ordSet(String s, DartType? st) => unorderedType(st) ? 'rtSetFromGo($s)' : s;
    final ret = e.staticType;
    String stmt(String code) => '$stmtMark$code';
    String back(String v) => targetNode == null ? '$t = $v' : assignBack(targetNode, t, v);
    String appendTo(String value) {
      final call = targetNode == null ? null : strip(targetNode);
      if (call is AssignmentExpression && call.operator.lexeme == '??=' &&
          strip(call.leftHandSide) is IndexExpression && nullAwareTarget(call) == null) {
        final place = placeOf(call.leftHandSide, writeEl: call.writeElement, wt: call.writeType);
        final captured = place.hoisted;
        if (captured != null) {
          return stmt('func() {\n${place.prelude}\n${assignStmt(call, captured)}\n${captured.write('append(${captured.read}, $value)')}\n}()');
        }
      }
      final slot = call is SimpleIdentifier ? _mapSlotInit(call) : null;
      if (slot != null) {
        final place = placeOf(slot.leftHandSide, writeEl: slot.writeElement, wt: slot.writeType);
        return stmt('{\n${back('append($t, $value)')}\n${place.write(t)}\n}');
      }
      if (call is MethodInvocation && call.methodName.name == 'putIfAbsent' &&
          isCore(call.methodName.element) && !call.isNullAware) {
        final table = call.realTarget;
        final type = table?.staticType;
        if (table != null && type is InterfaceType && kindOf(type) == 'map' && !shortCircuits(table)) {
          final args = _argNodes(call.argumentList);
          final m = fresh('_m'), key = fresh('_k'), list = fresh('_l');
          final plainTable = plainOf(table, type);
          final initializer = expr(args[1]);
          final get = plainTable
              ? 'rtPutIfAbsent[${mapKV(type)}]($m, $key, $initializer)'
              : '$m.PutIfAbsent($key, $initializer)';
          final appended = 'append($list, $value)';
          final put = plainTable ? '$m[$key] = $appended' : '$m.Put($key, $appended)';
          return stmt('func() { $m := ${expr(table)}; $key := ${exprAs(args[0], type.typeArguments.first)}; $list := $get; $put }()');
        }
      }
      return stmt(back('append($t, $value)'));
    }

    // Object methods on any receiver.
    switch (name) {
      case 'toString':
        if (k == 'String') return t;
        return 'rtStr($t)';
      case 'hashCode':
        return 'rtHash($t)';
      case '==':
        return 'rtEquals($t, ${raw(0)})';
      case 'compareTo':
        return 'rtCompare($t, ${raw(0)})';
      case 'noSuchMethod':
        break;
    }

    if (k == 'String') {
      switch (name) {
        case 'startsWith':
          imports.add('strings');
          return 'strings.HasPrefix($t, ${raw(0)})';
        case 'endsWith':
          imports.add('strings');
          return 'strings.HasSuffix($t, ${raw(0)})';
        case 'contains':
          imports.add('strings');
          return 'strings.Contains($t, ${raw(0)})';
        case 'substring':
          return nodes.length == 1 ? '$t[${raw(0)}:]' : '$t[${raw(0)}:${raw(1)}]';
        case 'codeUnitAt':
          return 'int($t[${raw(0)}])';
        case 'indexOf':
          imports.add('strings');
          return 'strings.Index($t, ${raw(0)})';
        case 'lastIndexOf':
          imports.add('strings');
          return 'strings.LastIndex($t, ${raw(0)})';
        case 'toLowerCase':
          imports.add('strings');
          return 'strings.ToLower($t)';
        case 'toUpperCase':
          imports.add('strings');
          return 'strings.ToUpper($t)';
        case 'trim':
          imports.add('strings');
          return 'strings.TrimSpace($t)';
        case 'split':
          imports.add('strings');
          return 'strings.Split($t, ${raw(0)})';
        case 'replaceAll':
          imports.add('strings');
          return 'strings.ReplaceAll($t, ${raw(0)}, ${raw(1)})';
        case 'padLeft':
          return 'rtPadLeft($t, ${raw(0)}, ${nodes.length > 1 ? raw(1) : '" "'})';
        case 'padRight':
          return 'rtPadRight($t, ${raw(0)}, ${nodes.length > 1 ? raw(1) : '" "'})';
        case 'compareTo':
          return 'strings.Compare($t, ${raw(0)})'.also(() => imports.add('strings'));
        case 'isEmpty':
          return '(len($t) == 0)';
      }
    }
    if (k == 'int' || k == 'double' || k == 'num') {
      switch (name) {
        case 'toInt':
        case 'round':
        case 'floor':
        case 'truncate':
        case 'ceil':
          return k == 'int' ? t : 'int(${name == 'floor' ? 'math.Floor($t)' : name == 'ceil' ? 'math.Ceil($t)' : name == 'round' ? 'math.Round($t)' : t})'.also(() => imports.add('math'));
        case 'toDouble':
          return 'float64($t)';
        case 'abs':
          return k == 'int' ? 'rtAbs($t)' : 'math.Abs($t)'.also(() => imports.add('math'));
        case 'clamp':
          return 'rtClamp($t, ${raw(0)}, ${raw(1)})';
        case 'remainder':
          return '$t % ${raw(0)}';
        case 'toStringAsFixed':
          imports.add('strconv');
          return 'strconv.FormatFloat(float64($t), \'f\', ${raw(0)}, 64)';
        case 'isNaN':
          imports.add('math');
          return 'math.IsNaN($t)';
        case 'compareTo':
          return 'rtCompare($t, ${raw(0)})';
      }
    }
    if (k == 'bool') {
      if (name == 'toString') return 'rtStr($t)';
    }
    if (k == 'RegExp') {
      if (name == 'hasMatch') return '$t.MatchString(${raw(0)})';
    }
    if (k == 'StringBuffer') {
      switch (name) {
        case 'write':
          return '$t.WriteString(${stringOf(nodes[0])})';
        case 'writeln':
          return nodes.isEmpty ? '$t.WriteString("\\n")' : '$t.WriteString(${stringOf(nodes[0])} + "\\n")';
        case 'writeCharCode':
          return '$t.WriteRune(rune(${raw(0)}))';
        case 'writeAll':
          return 'rtWriteAll($t, ${raw(0)}, ${nodes.length > 1 ? raw(1) : '""'})';
        case 'clear':
          return '$t.Reset()';
        case 'toString':
          return '$t.String()';
      }
    }
    if (k == 'MapEntry') {
      // fields only
    }
    if (k == 'map') {
      final kt = (tt as InterfaceType).typeArguments.first;
      String kx(int i) => exprAs(nodes[i], kt);
      switch (name) {
        case 'containsKey':
          return plain ? 'rtHasKey[${mapKV(tt)}]($t, ${kx(0)})' : '$t.Has(${kx(0)})';
        case 'containsValue':
          return plain ? 'rtContainsValue($t, ${raw(0)})' : '$t.ContainsValue(${raw(0)})';
        case 'remove':
          return plain ? 'rtMapRemove[${mapKV(tt)}]($t, ${kx(0)})' : '$t.Remove(${kx(0)})';
        case 'putIfAbsent':
          return plain ? 'rtPutIfAbsent[${mapKV(tt)}]($t, ${kx(0)}, ${raw(1)})' : '$t.PutIfAbsent(${kx(0)}, ${raw(1)})';
        case 'addAll':
          return stmt(plain ? 'rtAddAllMap($t, ${raw(0)})' : '$t.AddAll(${raw(0)})');
        case 'clear':
          return stmt(plain ? 'clear($t)' : '$t.Clear()');
        case 'forEach':
          return stmt(plain ? 'rtForEachMap($t, ${raw(0)})' : '$t.ForEach(${raw(0)})');
        case 'update':
          final absent = named['ifAbsent'];
          final args = '${kx(0)}, ${raw(1)}${absent == null ? '' : ', ${expr(absent)}'}';
          return plain ? 'rtUpdate($t, $args)' : '$t.Update($args)';
        case 'map':
          return 'rtOrderedMapMap(${plain ? 'rtMapFromGo($t)' : t}, ${raw(0)})';
        case 'mapValue':
          final rv = ret is InterfaceType && ret.typeArguments.length > 1 ? goType(ret.typeArguments[1]) : 'any';
          final vv = (tt as InterfaceType).typeArguments[1];
          return hashKey(kt) ? 'rtHashMapMapValue[${goType(kt)}, ${goType(vv)}, $rv]($t, ${raw(0)})' : 'rtOrderedMapMapValue[${goType(kt)}, ${goType(vv)}, $rv](${plain ? 'rtMapFromGo($t)' : t}, ${raw(0)})';
        case 'addEntries':
          return stmt(plain ? 'rtAddEntries($t, ${raw(0)})' : '$t.AddEntries(${raw(0)})');
        case 'removeWhere':
          return stmt(plain ? 'rtRemoveWhereMap($t, ${raw(0)})' : '$t.RemoveWhere(${raw(0)})');
      }
    }
    if (k == 'set') {
      final xt = et;
      String ex(int i) => exprAs(nodes[i], xt);
      switch (name) {
        case 'add':
          return plain ? 'rtSetAdd[${goType(xt)}]($t, ${ex(0)})' : '$t.Add(${ex(0)})';
        case 'addAll':
          return stmt(plain ? 'rtSetAddAll[${goType(xt)}]($t, ${seqOf(raw(0), nodes[0].staticType)})' : '$t.AddAll(${seqOf(raw(0), nodes[0].staticType)})');
        case 'contains':
          return plain ? 'rtSetHas[${goType(xt)}]($t, ${ex(0)})' : '$t.Has(${ex(0)})';
        case 'remove':
          return plain ? 'rtSetRemove[${goType(xt)}]($t, ${ex(0)})' : '$t.Remove(${ex(0)})';
        case 'clear':
          return stmt(plain ? 'clear($t)' : '$t.Clear()');
        case 'union':
          return hashedSet(tt) ? 'rtHashUnion[${goType(xt)}]($t, ${raw(0)})' : '${ordSet(t, tt)}.Union(${ordSet(raw(0), nodes[0].staticType)})';
        case 'intersection':
          return hashedSet(tt) ? 'rtHashIntersection[${goType(xt)}]($t, ${raw(0)})' : '${ordSet(t, tt)}.Intersection(${ordSet(raw(0), nodes[0].staticType)})';
        case 'difference':
          return hashedSet(tt) ? 'rtHashDifference[${goType(xt)}]($t, ${raw(0)})' : '${ordSet(t, tt)}.Difference(${ordSet(raw(0), nodes[0].staticType)})';
        case 'removeAll':
          return stmt('${plain ? 'rtSetRemoveAll[${goType(xt)}]($t, ' : '$t.RemoveAll('}${rtConvTo(goType(xt), nodes[0].staticType, seqOf(raw(0), nodes[0].staticType))})');
        case 'lookup':
          return plain ? 'rtLookup[${goType(xt)}]($t, ${ex(0)})' : '$t.Lookup(${ex(0)})';
        case 'toSet':
          return hashedSet(tt) ? 'rtHashSetOf[${goType(xt)}]($t.Items()...)' : '${ordSet(t, tt)}.Copy()';
      }
    }
    if (k == 'seq' || k == 'set') {
      String list(String v) => v;
      switch (name) {
        case 'add':
          return appendTo(x(0));
        case 'addAll':
          return appendTo('${seqOf(raw(0), nodes[0].staticType)}...');
        case 'insert':
          return stmt(back('rtInsert($t, ${raw(0)}, ${x(1)})'));
        case 'insertAll':
          return stmt(back('rtInsertAll($t, ${raw(0)}, ${seqOf(raw(1), nodes[1].staticType)})'));
        case 'removeLast':
          return removeOp('rtRemoveLast', targetNode, t, '', ret);
        case 'removeAt':
          return removeOp('rtRemoveAt', targetNode, t, ', ${raw(0)}', ret);
        case 'remove':
          return removeOp('rtRemove', targetNode, t, ', ${x(0)}', ret);
        case 'removeWhere':
          return stmt(back('rtRemoveWhere($t, ${raw(0)})'));
        case 'retainWhere':
          return stmt(back('rtRetainWhere($t, ${raw(0)})'));
        case 'clear':
          return stmt(back('$t[:0]'));
        case 'sort':
          return stmt('rtSort($t, ${nodes.isEmpty ? 'nil' : raw(0)})');
        case 'setAll':
        case 'setRange':
          return stmt('rtSetRange($t, ${raw(0)}, ${nodes.length > 2 ? '${raw(1)}, ${seqOf(raw(2), nodes[2].staticType)}' : '0, ${seqOf(raw(1), nodes[1].staticType)}'})');
        case 'fillRange':
          return stmt('rtFillRange($t, ${raw(0)}, ${raw(1)}, ${x(2)})');
        case 'sublist':
          return nodes.length == 1 ? '$t[${raw(0)}:]' : '$t[${raw(0)}:${raw(1)}]';
        case 'getRange':
          return '$t[${raw(0)}:${raw(1)}]';
        case 'toList':
          return 'rtCopy($s)';
        case 'toSet':
          return hashKey(et) ? 'rtHashSetOf[${goType(et)}]($s...)' : 'rtOrderedSetOf[${goType(et)}]($s...)';
        case 'contains':
          return hashKey(et) || et is TypeParameterType || hasCustomEquality(et) ? 'rtContainsEq($s, ${x(0)})' : 'rtContains($s, ${x(0)})';
        case 'indexOf':
          return 'rtIndexOf($s, ${x(0)})';
        case 'lastIndexOf':
          return 'rtLastIndexOf($s, ${x(0)})';
        case 'indexWhere':
          return 'rtIndexWhere($s, ${raw(0)})';
        case 'join':
          return 'rtJoin($s, ${nodes.isEmpty ? '""' : raw(0)})';
        case 'where':
          return 'rtWhere($s, ${fnAs(nodes[0], et)})';
        case 'whereType':
          return 'rtWhereType[${goType((ret as InterfaceType).typeArguments.first)}]($s)';
        case 'map':
          return 'rtMapSeq($s, ${fnAs(nodes[0], et)})';
        case 'expand':
          return 'rtExpand($s, ${fnAs(nodes[0], et)})';
        case 'any':
          return 'rtAny($s, ${fnAs(nodes[0], et)})';
        case 'every':
          return 'rtEvery($s, ${fnAs(nodes[0], et)})';
        case 'none':
          return '!rtAny($s, ${fnAs(nodes[0], et)})';
        case 'fold':
          return 'rtFold($s, ${x(0)}, ${raw(1)})';
        case 'reduce':
          return 'rtReduce($s, ${raw(0)})';
        case 'forEach':
          return stmt('rtForEach($s, ${fnAs(nodes[0], et)})');
        case 'skip':
          return 'rtSkip($s, ${raw(0)})';
        case 'take':
          return 'rtTake($s, ${raw(0)})';
        case 'skipWhile':
          return 'rtSkipWhile($s, ${raw(0)})';
        case 'takeWhile':
          return 'rtTakeWhile($s, ${raw(0)})';
        case 'followedBy':
          return 'rtConcat($s, ${seqOf(raw(0), nodes[0].staticType)})';
        case 'firstWhere':
          return 'rtFirstWhere($s, ${raw(0)}, ${named['orElse'] != null ? expr(named['orElse']!) : 'nil'})';
        case 'lastWhere':
          return 'rtLastWhere($s, ${raw(0)}, ${named['orElse'] != null ? expr(named['orElse']!) : 'nil'})';
        case 'singleWhere':
          return 'rtSingleWhere($s, ${raw(0)}, ${named['orElse'] != null ? expr(named['orElse']!) : 'nil'})';
        case 'elementAt':
          return '$s[${raw(0)}]';
        case 'cast':
        case 'toList_':
          return 'rtCast[${goType((ret as InterfaceType).typeArguments.first)}]($s)';
        case 'asMap':
          return 'rtAsOrderedMap($s)';
        case 'reversed':
          return 'rtReversed($s)';
        case 'iterator':
          return 'rtIterOf($s)';
        case 'shuffle':
          break;
        case 'replaceRange':
          return stmt(back('rtReplaceRange($t, ${raw(0)}, ${raw(1)}, ${seqOf(raw(2), nodes[2].staticType)})'));
        case 'removeRange':
          return stmt(back('rtRemoveRange($t, ${raw(0)}, ${raw(1)})'));
        case 'addFirst':
          return stmt(back('rtInsert($t, 0, ${x(0)})'));
        case 'addLast':
          return stmt(back('append($t, ${x(0)})'));
        case 'removeFirst':
          return removeOp('rtRemoveAt', targetNode, t, ', 0', ret);
        case 'containsAll':
          return 'rtContainsAll($s, ${seqOf(raw(0), nodes[0].staticType)})';
        case 'firstWhereOrNull':
          return nullableElem('rtFirstWhereOrNull($s, ${fnAs(nodes[0], et)})', et, ret);
        case 'elementAtOrNull':
          return nullableElem('rtElementAtOrNull($s, ${raw(0)})', et, ret);
        case 'whereNot':
          return 'rtWhere($s, func(_x ${goType(et)}) bool { return !${raw(0)}(_x) })';
        case 'sorted':
          return 'rtSorted($s, ${nodes.isEmpty ? 'nil' : raw(0)})';
        case 'sortedBy':
          return 'rtSortedBy($s, ${raw(0)})';
        case 'toFixedList':
          return 'rtCopy($s)';
      }
      list('');
    }
    if (k == 'Iterator') {
      switch (name) {
        case 'moveNext':
          return '$t.MoveNext()';
      }
    }
    if (k == 'Uri' && name == 'isScheme') return 'rtUriIsScheme($t, ${raw(0)})';
    if (k == 'Enum' || k == 'Object' || k == 'Comparable') {
      if (name == 'compareTo') return 'rtCompare($t, ${raw(0)})';
    }
    todo('core-method', '$k.$name');
    return todoExpr('core method ${tt?.element?.name}.$name', ret);
  }

  /// A mutating list call: on a map entry (`m[k].removeAt(0)`), which Go cannot take the address of, the list is copied out and stored back.
  String removeOp(String fn, Expression? node, String t, String extra, DartType? ret) {
    var n = node;
    while (n is ParenthesizedExpression || n is PostfixExpression && n.operator.lexeme == '!') {
      n = n is ParenthesizedExpression ? n.expression : (n as PostfixExpression).operand;
    }
    if (n is IndexExpression && n.target?.staticType is InterfaceType && kindOf(n.target!.staticType) == 'map') {
      final m = expr(n.target!);
      final k = expr(n.index);
      final rs = retStr(ret);
      final plain = plainRecv(n.target);
      return 'func() $rs { _k := $k; _l := ${plain ? '$m[_k]' : '$m.Get(_k)'}; _r := $fn(&_l$extra); ${plain ? '$m[_k] = _l' : '$m.Put(_k, _l)'}; return _r }()';
    }
    return '$fn(&${lvalueFor(node, t)}$extra)';
  }

  String lvalueFor(Expression? node, String t) {
    if (node == null) return t;
    final p = lvalueTextOrNull(node);
    if (p != null) return p;
    todo('list-mutation', 'no lvalue ${node.runtimeType}');
    return t;
  }

  String? lvalueTextOrNull(Expression lhs) {
    var x = lhs;
    while (x is ParenthesizedExpression) {
      x = x.expression;
    }
    if (x is SimpleIdentifier) {
      final el = x.element;
      if (el is LocalVariableElement || el is FormalParameterElement) {
        usedLocals.add(el!);
        return renames[el] ?? local(el.name!);
      }
      final f = el is PropertyAccessorElement ? el.variable : el;
      if (f is FieldElement && !f.isStatic && curClass != null && embeds(curClass!, f.enclosingElement!)) return '$thisName.${field(f.name!)}';
      if (f is TopLevelVariableElement) return topName(f);
      if (f is FieldElement && f.isStatic) return staticName(f.enclosingElement as InterfaceElement, f.name!);
    }
    if (x is PropertyAccess && x.realTarget is ThisExpression) {
      final el = x.propertyName.element;
      final f = el is PropertyAccessorElement ? el.variable : el;
      if (f is FieldElement) return '$thisName.${field(f.name!)}';
    }
    return null;
  }
}

extension _Also2 on String {
  String also(void Function() f) {
    f();
    return this;
  }
}


bool _stableOperand(Expression e) {
  final x = strip(e);
  if (x is SimpleIdentifier || x is ThisExpression || x is Literal) return true;
  if (x is PrefixedIdentifier) return true;
  if (x is PropertyAccess) return _stableOperand(x.realTarget);
  return false;
}

class _LocalInit extends RecursiveAstVisitor<void> {
  final Element local;
  AssignmentExpression? found;
  _LocalInit(this.local);

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    final init = node.initializer == null ? null : strip(node.initializer!);
    if (node.declaredFragment?.element == local && init is AssignmentExpression && init.operator.lexeme == '??=') found = init;
    super.visitVariableDeclaration(node);
  }
}

/// A local list that was taken from `table[key] ??= []`: Go slices do not share growth, so appends must be stored back.
AssignmentExpression? _mapSlotInit(SimpleIdentifier id) {
  final el = id.element;
  if (el is! LocalVariableElement) return null;
  AstNode? body = id;
  while (body != null && body is! FunctionBody) {
    body = body.parent;
  }
  if (body == null) return null;
  final v = _LocalInit(el);
  body.accept(v);
  final init = v.found;
  if (init == null) return null;
  final lhs = strip(init.leftHandSide);
  if (lhs is! IndexExpression || lhs.realTarget == null) return null;
  if (!_stableOperand(lhs.realTarget!) || !_stableOperand(lhs.index)) return null;
  return init;
}
