// Expressions: literals, identifiers, member access, operators, conversions.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

import '../names.dart';
import 'all.dart';

const stmtMark = '\u0004';

extension SemExpr on Sem {
  // ------------------------------------------------------------ conversions

  bool nilableGo(DartType? t) {
    if (t == null) return true;
    if (t is VoidType) return false;
    if (t is TypeParameterType) return false;
    if (isPrim(t)) return false;
    if (t is RecordType) return false;
    if (t is InterfaceType) {
      final el = t.element;
      if (el is EnumElement || el is ExtensionTypeElement) return false;
      final m = mapped(t);
      if (m != null) return !m.value;
    }
    return true;
  }

  /// Converts the Go text [s] of a value of Dart type [from] for use as [to].
  String adapt(String s, DartType? from, DartType? to, {Expression? node}) {
    if (to == null) return s;
    var n = node;
    while (n is ParenthesizedExpression) {
      n = n.expression;
    }
    if (n is NullLiteral || (from != null && isNullType(from))) {
      if (to is TypeParameterType) return 'rtZero[${goType(to)}]()';
      return 'nil';
    }
    if (from == null) return s;
    final toPtr = ptrRepr(to), fromPtr = ptrRepr(from);
    if (toPtr && !fromPtr) {
      if (from is DynamicType || isCoreNamed(from, 'Object')) return '$s.(${goType(to)})';
      return 'rtPtr(${adaptValue(s, from, to)})';
    }
    if (!toPtr && fromPtr && !isNullable(to) && !isObjectish(to)) return '(*$s)';
    if (toPtr && fromPtr && goType(from) != goType(to)) return s;
    final v = adaptValue(s, from, to);
    return v;
  }

  String adaptValue(String s, DartType from, DartType to) {
    final gf = goType(from), gt = goType(to);
    if (gf == gt) return s;
    if (gt == 'float64' && gf == 'int') return 'float64($s)';
    if (gt == '*float64' && gf == 'int') return 'float64($s)';
    if (gt == 'any') return s;
    if (from is RecordType && to is RecordType && !isNullable(from) && !isNullable(to)) return 'rtConvRec[$gt, $gf]($s)';
    if (gf == 'any') {
      if (to is TypeParameterType) return '$s.($gt)';
      return '$s.($gt)';
    }
    if (from is InterfaceType && to is InterfaceType && isCore(from.element) && isCore(to.element)) {
      final fn = from.element.name, tn = to.element.name;
      if ((fn == 'List' || fn == 'Iterable') && (tn == 'List' || tn == 'Iterable') && from.typeArguments.isNotEmpty && to.typeArguments.isNotEmpty) {
        return 'rtConvSlice[${goType(to.typeArguments[0])}, ${goType(from.typeArguments[0])}]($s)';
      }
      if (fn == 'HashSet' && tn == 'Set' && from.typeArguments.isNotEmpty && unorderedType(from)) return 'rtSetFromGo($s)';
      if (fn == 'Set' && tn == 'HashSet' && to.typeArguments.isNotEmpty && unorderedType(to)) return '$s.ToSet()';
      if (fn == 'HashMap' && tn == 'Map' && from.typeArguments.length > 1 && unorderedType(from)) return 'rtMapFromGo($s)';
      if (fn == 'Map' && tn == 'HashMap' && to.typeArguments.length > 1 && unorderedType(to)) return '$s.ToMap()';
      if (fn == 'Set' && tn == 'Set' && from.typeArguments.isNotEmpty && to.typeArguments.isNotEmpty) {
        final f = goType(from.typeArguments[0]), t = goType(to.typeArguments[0]);
        if (f == t) return s;
        return hashKey(to.typeArguments[0]) ? 'rtConvHashSet[$t, $f]($s)' : 'rtConvOrderedSet[$t, $f]($s)';
      }
      if (fn == 'Map' && tn == 'Map' && from.typeArguments.length > 1 && to.typeArguments.length > 1) {
        final conv = hashKey(to.typeArguments[0]) ? 'rtConvHashMap' : 'rtConvOrderedMap';
        if (!hashKey(to.typeArguments[0]) && goType(to.typeArguments[0]) != goType(from.typeArguments[0])) {
          return 'rtConvOrderedMapKV[${goType(to.typeArguments[0])}, ${goType(to.typeArguments[1])}, ${goType(from.typeArguments[0])}, ${goType(from.typeArguments[1])}]($s)';
        }
        return '$conv[${goType(to.typeArguments[0])}, ${goType(to.typeArguments[1])}, ${goType(from.typeArguments[1])}]($s)';
      }
    }
    if (from is FunctionType && to is FunctionType && from.typeParameters.isEmpty && to.typeParameters.isEmpty) {
      final fp = canonEl(from.formalParameters), tp = canonEl(to.formalParameters);
      if (fp.length == tp.length && goType(from) != goType(to)) {
        final names = [for (var i = 0; i < tp.length; i++) '_a$i'];
        final ps = [for (var i = 0; i < tp.length; i++) '${names[i]} ${goType(tp[i].type)}'];
        final call = '_f(${[for (var i = 0; i < tp.length; i++) adapt(names[i], tp[i].type, fp[i].type)].join(', ')})';
        final rs = retStr(to.returnType);
        final body = rs.isEmpty ? call : 'return ${adapt(call, from.returnType, to.returnType)}';
        return 'func() $gt { _f := $s; return func(${ps.join(', ')}) $rs { $body } }()';
      }
    }
    if (from is InterfaceType && to is InterfaceType && !isCore(from.element) && !isCore(to.element) && from.element != to.element && !isSubclass(from, to)) {
      return isNullable(to) && !ptrRepr(to) ? 'rtAsNil[$gt]($s)' : '$s.($gt)';
    }
    return s;
  }

  bool isSubclass(InterfaceType from, InterfaceType to) => from.element.allSupertypes.any((s) => s.element == to.element);

  String exprAs(Expression e, DartType? target) {
    var x = e;
    while (x is ParenthesizedExpression) {
      x = x.expression;
    }
    if (x is RecordLiteral && target is RecordType) {
      final lit = recordLiteral(x, target);
      return ptrRepr(target) ? 'rtPtr($lit)' : lit;
    }
    return adapt(expr(e), e.staticType, target, node: e);
  }

  /// Value of [e] for a context of Dart type [target], with literals typed by the context.
  String value(Expression e, DartType? target) => exprAs(e, target);

  // ------------------------------------------------------------ expressions

  String expr(Expression e) {
    if (e is ParenthesizedExpression) return '(${expr(e.expression)})';
    if (e is IntegerLiteral) {
      if (isCoreNamed(e.staticType, 'double')) return '${e.value ?? e.literal.lexeme}.0';
      return '${e.value ?? e.literal.lexeme}';
    }
    if (e is DoubleLiteral) return e.literal.lexeme;
    if (e is BooleanLiteral) return e.value ? 'true' : 'false';
    if (e is NullLiteral) return 'nil';
    if (e is SimpleStringLiteral) return quote(e.value);
    if (e is AdjacentStrings) return e.strings.map(expr).join(' + ');
    if (e is StringInterpolation) return interpolation(e);
    if (e is SimpleIdentifier) return identifier(e);
    if (e is PrefixedIdentifier) return prefixed(e);
    if (e is PropertyAccess) return propertyAccess(e);
    if (e is MethodInvocation) return methodInvocation(e);
    if (e is FunctionExpressionInvocation) return functionInvocation(e);
    if (e is InstanceCreationExpression) return creation(e);
    if (e is BinaryExpression) return binary(e);
    if (e is PrefixExpression) return prefix(e);
    if (e is PostfixExpression) return postfix(e);
    if (e is AssignmentExpression) return assignmentExpr(e);
    if (e is ConditionalExpression) return conditional(e);
    if (e is PatternAssignment) return 'func() { ${patternAssignment(e)} }()';
    if (e is ThisExpression) return thisRef();
    if (e is IndexExpression) return index(e);
    if (e is ListLiteral) return listLiteral(e);
    if (e is SetOrMapLiteral) return setOrMap(e);
    if (e is IsExpression) return isExpr(e);
    if (e is AsExpression) return asExpr(e);
    if (e is CascadeExpression) return cascade(e);
    if (e is ThrowExpression) return 'func() ${retStr(e.staticType).isEmpty ? 'any' : goType(e.staticType)} { panic(${throwValue(e.expression)}) }()';
    if (e is RethrowExpression) return 'func() any { panic(${caughtErrors.last}) }()';
    if (e is FunctionExpression) return functionExpression(e);
    if (e is SwitchExpression) return switchExpression(e);
    if (e is RecordLiteral) return recordLiteral(e);
    if (e is SuperExpression) return thisRef();
    if (e is ConstructorReference) return constructorReference(e);
    if (e is FunctionReference) return functionReference(e);
    if (e is TypeLiteral) return 'rtTypeName(${quote(e.type.toSource())})';
    if (e is AwaitExpression) {
      todo('async', 'await');
      return expr(e.expression);
    }
    return todoExpr('expr ${e.runtimeType}', e.staticType);
  }

  String throwValue(Expression v) {
    if (v is InstanceCreationExpression) {
      final t = v.staticType;
      if (t is InterfaceType && isCore(t.element)) {
        final a = v.argumentList.arguments;
        return a.isEmpty ? quote(t.element.name!) : stringOf(a.first is NamedArgument ? (a.first as NamedArgument).argumentExpression : a.first as Expression);
      }
    }
    return expr(v);
  }

  String thisRef() {
    if (curExt != null) return thisName;
    final c = curClass;
    if (c == null || c is EnumElement || c is ExtensionTypeElement) return thisName;
    return '$thisName.self';
  }

  String interpolation(StringInterpolation e) {
    final parts = <String>[];
    for (final el in e.elements) {
      if (el is InterpolationString) {
        if (el.value.isNotEmpty) parts.add(quote(el.value));
      } else if (el is InterpolationExpression) {
        parts.add(stringOf(el.expression));
      }
    }
    if (parts.isEmpty) return '""';
    return parts.join(' + ');
  }

  String stringOf(Expression e) {
    final ty = e.staticType;
    final s = expr(e);
    if (ty is InterfaceType && isCore(ty.element)) {
      final n = ty.element.name;
      if (!isNullable(ty)) {
        if (n == 'String') return s;
        if (n == 'int') {
          imports.add('strconv');
          return 'strconv.Itoa($s)';
        }
        if (n == 'bool') {
          imports.add('strconv');
          return 'strconv.FormatBool($s)';
        }
      }
    }
    return 'rtStr($s)';
  }

  String recordLiteral(RecordLiteral e, [DartType? expected]) {
    final t = expected is RecordType ? expected : e.staticType;
    if (t is! RecordType) return todoExpr('record literal', t);
    final fs = <String>[];
    var i = 0;
    for (final f in e.fields) {
      if (f is RecordLiteralNamedField) {
        final ft = t.namedFields.firstWhere((x) => x.name == f.name.lexeme).type;
        fs.add('${capitalize(f.name.lexeme)}: ${exprAs(f.fieldExpression, ft)}');
      } else {
        fs.add('F$i: ${exprAs(f as Expression, t.positionalFields[i].type)}');
        i++;
      }
    }
    var ty = goType(t);
    if (ty.startsWith('*')) ty = ty.substring(1);
    return '$ty{${fs.join(', ')}}';
  }

  String constructorReference(ConstructorReference e) {
    final c = e.constructorName.element;
    final ty = e.constructorName.type.type;
    if (c != null && ty is InterfaceType && isOurs(ty.element)) {
      return newName(ty.element, c, ty);
    }
    return todoExpr('constructor tear-off $e', e.staticType);
  }

  String functionReference(FunctionReference e) {
    final f = e.function;
    final s = expr(f);
    final targs = e.typeArgumentTypes ?? [];
    if (targs.isEmpty || f is! SimpleIdentifier) return s;
    final el = f.element;
    if (el is TopLevelFunctionElement) return '$s${typeArgs(targs)}';
    return s;
  }

  // ------------------------------------------------------------ collections

  String listLiteral(ListLiteral e) {
    final ty = e.staticType;
    final elT = ty is InterfaceType && ty.typeArguments.isNotEmpty ? ty.typeArguments.first : null;
    final et = goType(elT);
    if (!e.elements.any((x) => x is! Expression)) {
      return '[]$et{${e.elements.map((x) => exprAs(x as Expression, elT)).join(', ')}}';
    }
    final r = fresh('_l');
    final b = StringBuffer('func() []$et { var $r []$et\n');
    for (final x in e.elements) {
      b.write(collectionElement(x, (v) => '$r = append($r, $v)', (s, nullAware) => '$r = append($r, $s...)', elT, null));
    }
    b.write('return $r }()');
    return b.toString();
  }

  /// A collection element as statements: [add] stores one value, [addAll] spreads a slice.
  String collectionElement(CollectionElement x, String Function(String) add, String Function(String, bool) addAll, DartType? elT, DartType? valT,
      {String Function(String, String)? addPair}) {
    if (x is Expression) return '${add(exprAs(x, elT))}\n';
    if (x is MapLiteralEntry) {
      return '${addPair!(exprAs(x.key, elT), exprAs(x.value, valT))}\n';
    }
    if (x is SpreadElement) {
      final et = x.expression.staticType;
      var s = spreadSource(x.expression);
      if (et is InterfaceType && isCore(et.element) && et.element.name == 'Map' && addPair != null) {
        final e = fresh('_e');
        final nul = x.isNullAware ? 'if $s != nil ' : '';
        return '$nul{\nfor _, $e := range $s.Entries() {\n${addPair('$e.Key', '$e.Value')}\n}\n}\n';
      }
      if (et is InterfaceType && et.typeArguments.length == 1 && elT != null && goType(et.typeArguments.first) != goType(elT)) {
        s = 'rtConvSlice[${goType(elT)}, ${goType(et.typeArguments.first)}]($s)';
      }
      if (x.isNullAware) return 'if $s != nil {\n${addAll(s, true)}\n}\n';
      return '${addAll(s, false)}\n';
    }
    if (x is IfElement) {
      final b = StringBuffer();
      final cc = x.caseClause;
      if (cc != null) {
        b.write(ifCaseHead(x.expression, cc));
        b.write(collectionElement(x.thenElement, add, addAll, elT, valT, addPair: addPair));
        b.write('}');
        if (x.elseElement != null) {
          b.write(' else {\n${collectionElement(x.elseElement!, add, addAll, elT, valT, addPair: addPair)}}');
        }
        b.write('\n}\n');
        return b.toString();
      }
      b.write('if ${expr(x.expression)} {\n${collectionElement(x.thenElement, add, addAll, elT, valT, addPair: addPair)}}');
      if (x.elseElement != null) {
        b.write(' else {\n${collectionElement(x.elseElement!, add, addAll, elT, valT, addPair: addPair)}}');
      }
      b.write('\n');
      return b.toString();
    }
    if (x is ForElement) {
      return forHead(x.forLoopParts, collectionElement(x.body, add, addAll, elT, valT, addPair: addPair));
    }
    if (x is NullAwareElement && spec.nullAwareElements) {
      if (strip(x.value) is NullLiteral) return '';
      final valueType = x.value.staticType;
      if (valueType != null && !isNullable(valueType) && !isNullType(valueType) &&
          valueType is! DynamicType && valueType is! TypeParameterType && valueType is! InvalidType) {
        return '${add(exprAs(x.value, elT))}\n';
      }
      final t = fresh('_n');
      final gv = goType(valueType);
      final ge = goType(elT);
      return 'if $t := ${expr(x.value)}; ${nilCheckable(t, valueType)} != nil {\n${add(gv == '*$ge' ? '*$t' : t)}\n}\n';
    }
    todo('collection', '${x.runtimeType}');
    return '/*${x.runtimeType}*/\n';
  }

  String spreadSource(Expression e) {
    final t = e.staticType;
    final s = expr(e);
    if (t is InterfaceType && isCore(t.element) && t.element.name == 'Set') return '$s.Items()';
    return s;
  }

  String setOrMap(SetOrMapLiteral e) {
    final ty = e.staticType;
    if (ty is! InterfaceType) return todoExpr('set or map literal', ty);
    final k0 = ty.typeArguments.isNotEmpty ? ty.typeArguments[0] : null;
    final plain = plainNodes.contains(e);
    tableSites[e] = plain ? 'plain' : (k0 != null && hashKey(k0) ? 'hashed' : 'ordered');
    final tn = plain ? plainType(_nonNullI(ty)) : goType(_nonNullI(ty));
    final isMap = e.isMap;
    final k = ty.typeArguments.isNotEmpty ? ty.typeArguments[0] : null;
    final v = ty.typeArguments.length > 1 ? ty.typeArguments[1] : null;
    final hashed = k != null && hashKey(k);
    final simple = !e.elements.any((x) => x is! Expression && x is! MapLiteralEntry);
    if (!plain) {
      final ctor = hashed ? (isMap ? 'rtNewHashMap' : 'rtNewHashSet') : (isMap ? 'rtNewOrderedMap' : 'rtNewOrderedSet');
      if (e.elements.isEmpty) return '$ctor[${goType(k)}${isMap ? ', ${goType(v)}' : ''}]()';
      final r = fresh('_m');
      final b = StringBuffer('func() $tn { $r := $ctor[${goType(k)}${isMap ? ', ${goType(v)}' : ''}]()\n');
      for (final x in e.elements) {
        b.write(collectionElement(x, (a) => '$r.Add($a)', (s, n) => 'for _, _x := range $s { $r.Add(_x) }', k, v, addPair: (a, c) => '$r.Put($a, $c)'));
      }
      b.write('return $r }()');
      return b.toString();
    }
    if (simple) {
      final els = <String>[];
      for (final x in e.elements) {
        if (x is MapLiteralEntry) {
          els.add('${exprAs(x.key, k)}: ${exprAs(x.value, v)}');
        } else {
          els.add('${exprAs(x as Expression, k)}: {}');
        }
      }
      return '$tn{${els.join(', ')}}';
    }
    final r = fresh('_m');
    final b = StringBuffer('func() $tn { $r := $tn{}\n');
    for (final x in e.elements) {
      b.write(collectionElement(x, (a) => '$r[$a] = struct{}{}', (s, n) => 'for _, _x := range $s { $r[_x] = struct{}{} }', k, v,
          addPair: (a, c) => '$r[$a] = $c'));
    }
    b.write('return $r }()');
    return b.toString();
  }

  DartType _nonNullI(InterfaceType t) => t;

  // ----------------------------------------------------------------- tests

  String isExpr(IsExpression e) {
    final target = e.type.type;
    final v = expr(e.expression);
    final neg = e.notOperator != null;
    final test = typeTest(v, e.expression.staticType, target);
    return neg ? '!($test)' : test;
  }

  String typeTest(String v, DartType? from, DartType? target) {
    if (target == null) return 'false';
    if (isNullType(target)) return '${nilCheckable(v, from)} == nil';
    if (target is InterfaceType && isCore(target.element) && target.typeArguments.isEmpty) {
      final n = target.element.name;
      if (n == 'Object') return isNullable(target) ? 'true' : '${nilCheckable(v, from)} != nil';
    }
    if (target is DynamicType || target is VoidType) return 'true';
    if (target is InterfaceType && isNullable(target) && !ptrRepr(target)) {
      return '(${nilCheckable(v, from)} == nil || rtIs[${goType(target)}]($v))';
    }
    final g = goType(target);
    if (from != null && goType(from) == g && !isNullable(from)) return 'true';
    if (ptrRepr(from) && !ptrRepr(target)) return '($v != nil && rtIs[$g](*$v))';
    return 'rtIs[$g](${anyOf(v, from)})';
  }

  String anyOf(String v, DartType? from) => v;

  String nilCheckable(String v, DartType? t) {
    if (t is TypeParameterType) return 'any($v)';
    return v;
  }

  String asExpr(AsExpression e) {
    final target = e.type.type;
    final v = expr(e.expression);
    final from = e.expression.staticType;
    if (target == null) return v;
    final gt = goType(target), gf = goType(from);
    if (gt == gf) return v;
    if (isNullable(target) && !ptrRepr(target)) return 'rtAsNil[$gt]($v)';
    return castTo(v, from, target);
  }

  String castTo(String v, DartType? from, DartType target) {
    final gt = goType(target), gf = goType(from);
    if (gt == gf) return v;
    if (gt == 'any') return v;
    if (from is TypeParameterType || gf.startsWith('*') && !gf.startsWith('*rt')) return 'any($v).($gt)';
    if (from is InterfaceType && !isCore(from.element) && mapped(from) != null && mapped(from)!.go.startsWith('*')) return 'any($v).($gt)';
    if (from is InterfaceType && target is InterfaceType && !isCore(from.element) && !isCore(target.element) && !isSubclass(target, from)) return 'any($v).($gt)';
    return '$v.($gt)';
  }

  // ----------------------------------------------------------- conditionals

  String conditional(ConditionalExpression e) {
    final t = e.staticType;
    final ty = goType(t);
    return 'func() $ty { if ${expr(e.condition)} { return ${exprAs(e.thenExpression, t)} }; return ${exprAs(e.elseExpression, t)} }()';
  }

  // ---------------------------------------------------------------- cascade

  String cascade(CascadeExpression e) {
    final t = e.staticType;
    final ty = goType(t);
    final c = fresh('_c');
    final b = StringBuffer('func() $ty { $c := ${expr(e.target)}\n');
    if (e.isNullAware) b.write('if ${tgtNilTest(c, e.target.staticType)} {\n');
    for (final s in e.cascadeSections) {
      b.write('${cascadeSection(s, c, e.target.staticType)}\n');
    }
    if (e.isNullAware) b.write('}\n');
    b.write('return $c }()');
    return b.toString();
  }

  String cascadeSection(Expression s, String target, DartType? targetType) {
    if (s is AssignmentExpression) {
      final lhs = s.leftHandSide;
      return assignWith(s, targetOverride: target, targetTypeOverride: targetType, lhs: lhs);
    }
    if (s is MethodInvocation) return stripStmt(methodCall(target, targetType, s));
    if (s is PropertyAccess) return '_ = ${memberRead(target, s.propertyName.element, s.propertyName.name, targetType)}';
    if (s is IndexExpression) return kindOf(targetType) == 'map' ? '_ = $target.Get(${expr(s.index)})' : '_ = $target[${expr(s.index)}]';
    todo('cascade', '${s.runtimeType}');
    return '/*cascade*/';
  }

  String stripStmt(String s) => s.startsWith(stmtMark) ? s.substring(1) : s;

  // ------------------------------------------------------------------ index

  String index(IndexExpression e) {
    final t = e.realTarget;
    final tt = t.staticType;
    final guarded = e.isNullAware || shortCircuits(t);
    final target = expr(t);
    final tgt = guarded ? fresh('_t') : target;
    final el = e.element;
    String r;
    if (el is MethodElement && el.enclosingElement is ExtensionElement) {
      r = '${extFn(el.enclosingElement as ExtensionElement, '[]')}($tgt, ${expr(e.index)})';
    } else if (tt is InterfaceType && isCore(tt.element)) {
      r = coreIndex(tgt, tt, e);
    } else if (tt is InterfaceType || tt is RecordType) {
      r = '$tgt.OpIndex(${expr(e.index)})';
    } else {
      r = '$tgt[${expr(e.index)}]';
    }
    if (guarded) {
      if (!isCoreNamed(tt, 'Map')) r = nullSafeResult(r, e.staticType, el);
      return 'func() ${goType(e.staticType)} { if $tgt := $target; ${tgtNilTest(tgt, tt)} { return $r }; return ${zeroOf(e.staticType)} }()';
    }
    return r;
  }

  String coreIndex(String tgt, InterfaceType tt, IndexExpression e) {
    final n = tt.element.name;
    if (n == 'Expando') return '$tgt.Get(${expr(e.index)})';
    final idx = n == 'Map' ? exprAs(e.index, tt.typeArguments.first) : expr(e.index);
    if (n == 'String') return 'string($tgt[$idx])';
    if (n == 'Map') {
      final vt = tt.typeArguments.length > 1 ? tt.typeArguments[1] : null;
      final ptr = vt != null && vt is! TypeParameterType && isNullable(e.staticType) && (ptrRepr(e.staticType) || !nilableGo(vt));
      if (!plainRecv(e.realTarget)) return ptr ? '$tgt.GetPtr($idx)' : '$tgt.Get($idx)';
      return ptr ? 'rtGetPtr($tgt, $idx)' : '$tgt[$idx]';
    }
    return '$tgt[$idx]';
  }

  // -------------------------------------------------------------- operators

  static const goPrec = {
    '||': 1, '&&': 2, '==': 3, '!=': 3, '<': 3, '<=': 3, '>': 3, '>=': 3,
    '+': 4, '-': 4, '|': 4, '^': 4, '*': 5, '/': 5, '%': 5, '<<': 5, '>>': 5, '&': 5, '~/': 5, '&^': 5,
  };

  String operand(Expression x, String parentOp, {required bool left}) {
    final s = expr(x);
    var inner = x;
    while (inner is ParenthesizedExpression) {
      inner = inner.expression;
    }
    if (x is ParenthesizedExpression) return s;
    if (inner is BinaryExpression) {
      final op = inner.operator.lexeme;
      if (op == '??') return s;
      final cp = goPrec[op] ?? 0, pp = goPrec[parentOp] ?? 0;
      if (cp > pp || (cp == pp && left)) return s;
      return '($s)';
    }
    if (inner is ConditionalExpression || inner is AssignmentExpression) return '($s)';
    return s;
  }

  String numOperand(Expression x, String parentOp, bool left, bool wantFloat) {
    final s = operand(x, parentOp, left: left);
    if (wantFloat && goType(x.staticType) == 'int') return 'float64($s)';
    return s;
  }

  String binary(BinaryExpression e) {
    final op = e.operator.lexeme;
    final l = e.leftOperand, r = e.rightOperand;
    final el = e.element;
    if (el is MethodElement && el.enclosingElement is ExtensionElement) {
      return '${extFn(el.enclosingElement as ExtensionElement, op)}(${expr(l)}, ${expr(r)})';
    }
    switch (op) {
      case '??':
        return coalesce(e);
      case '==':
      case '!=':
        return eqExpr(l, r, op);
      case '&&':
      case '||':
        return '${operand(l, op, left: true)} $op ${operand(r, op, left: false)}';
    }
    final lt = l.staticType, rt = r.staticType;
    final lg = goType(lt), rg = goType(rt);
    if (lt is InterfaceType && !isCore(lt.element) && el is MethodElement) {
      return '${expr(l)}.${member(op)}(${exprAs(r, el.formalParameters.first.type)})';
    }
    if (op == '>>>') return 'int(uint(${expr(l)}) >> ${expr(r)})';
    if (op == '~/') {
      if (lg == 'float64' || rg == 'float64') return 'int(${numOperand(l, '/', true, true)} / ${numOperand(r, '/', false, true)})';
      return '${operand(l, '/', left: true)} / ${operand(r, '/', left: false)}';
    }
    if (lt is InterfaceType && isCoreNamed(lt, 'bool') && (op == '|' || op == '&' || op == '^')) {
      return '${const {'|': 'rtOr', '&': 'rtAnd', '^': 'rtXor'}[op]}(${expr(l)}, ${expr(r)})';
    }
    if (op == '*' && lt is InterfaceType && isCoreNamed(lt, 'String')) {
      imports.add('strings');
      return 'strings.Repeat(${expr(l)}, ${expr(r)})';
    }
    final isCmp = const {'<', '<=', '>', '>='}.contains(op);
    final wantFloat = (lg == 'float64' || rg == 'float64') && (lg != rg || isCmp || true);
    if (wantFloat && (lg == 'int' || rg == 'int')) {
      return '${numOperand(l, op, true, true)} $op ${numOperand(r, op, false, true)}';
    }
    if (op == '%' && lg == 'float64') return 'math.Mod(${expr(l)}, ${expr(r)})'.also(() => imports.add('math'));
    if (op == '%') return 'rtMod(${expr(l)}, ${expr(r)})';
    if (op == '+' && el is MethodElement && isCoreNamed(lt, 'String') == false && lt is InterfaceType && isCore(lt.element) && lt.element.name == 'List') {
      return 'rtConcat(${expr(l)}, ${expr(r)})';
    }
    return '${operand(l, op, left: true)} $op ${operand(r, op, left: false)}';
  }

  String coalesce(BinaryExpression e) {
    final l = e.leftOperand, r = e.rightOperand;
    final t = e.staticType;
    final lt = l.staticType;
    final ty = goType(t);
    final v = fresh('_v');
    final deref = ptrRepr(lt) && !ptrRepr(t);
    final guard = lt is TypeParameterType ? 'any($v) != nil' : '$v != nil';
    return 'func() $ty { if $v := ${expr(l)}; $guard { return ${deref ? '*$v' : (ptrRepr(lt) == ptrRepr(t) ? v : adapt(v, lt, t))} }; return ${exprAs(r, t)} }()';
  }

  String eqExpr(Expression l, Expression r, String op) {
    final neg = op == '!=';
    final lt = l.staticType, rt = r.staticType;
    final ln = _isNullLit(l), rn = _isNullLit(r);
    if (ln && rn) return neg ? 'false' : 'true';
    if (rn || ln) {
      final x = rn ? l : r;
      final xt = x.staticType;
      final s = expr(x);
      return '${xt is TypeParameterType ? 'any($s)' : s} $op nil';
    }
    bool foreign(DartType? t) => spec.foreignEquality && t is InterfaceType && !isCore(t.element) && !isOurs(t.element);
    if (hasCustomEquality(lt) || hasCustomEquality(rt) || foreign(lt) && foreign(rt)) {
      return '${neg ? '!' : ''}rtEquals(${expr(l)}, ${expr(r)})';
    }
    if (ptrRepr(lt) != ptrRepr(rt) && (ptrRepr(lt) || ptrRepr(rt))) {
      final lp = ptrRepr(lt);
      final f = neg ? '!rtPtrEq' : 'rtPtrEq';
      return lp ? '$f(${expr(l)}, ${expr(r)})' : '$f(${expr(r)}, ${expr(l)})';
    }
    if (ptrRepr(lt) && ptrRepr(rt)) {
      return '${neg ? '!' : ''}rtPtrEqP(${expr(l)}, ${expr(r)})';
    }
    final lg = goType(lt), rg = goType(rt);
    if (lg.startsWith('[]') && rg.startsWith('[]')) return '${neg ? '!' : ''}rtSameSlice(${expr(l)}, ${expr(r)})';
    if ((lg == 'int' && rg == 'float64') || (lg == 'float64' && rg == 'int')) {
      return '${numOperand(l, op, true, true)} $op ${numOperand(r, op, false, true)}';
    }
    if (lg == 'any' && rg != 'any' || lg != 'any' && rg == 'any') {
      return '${operand(l, op, left: true)} $op ${operand(r, op, left: false)}';
    }
    if (lt is TypeParameterType || rt is TypeParameterType) {
      return '${neg ? '!' : ''}rtEquals(${expr(l)}, ${expr(r)})';
    }
    return '${operand(l, op, left: true)} $op ${operand(r, op, left: false)}';
  }

  bool _isNullLit(Expression e) {
    var x = e;
    while (x is ParenthesizedExpression) {
      x = x.expression;
    }
    return x is NullLiteral;
  }

  String prefix(PrefixExpression e) {
    final op = e.operator.lexeme;
    final o = e.operand;
    if (op == '++' || op == '--') {
      final p0 = placeOf(o, writeEl: e.writeElement, wt: e.writeType);
      final p = p0.hoisted ?? p0;
      final pre = p0.prelude.isEmpty ? '' : '${p0.prelude}\n';
      if (pre.isEmpty) return 'func() ${goType(e.staticType)} { ${incDec(p, op)}; return ${p.read} }()';
      return 'func() ${goType(e.staticType)} {\n$pre${incDec(p, op)}\nreturn ${p.read} }()';
    }
    if (e.element is MethodElement && (e.element as MethodElement).enclosingElement is ExtensionElement) {
      return '${extFn((e.element as MethodElement).enclosingElement as ExtensionElement, op == '-' ? 'unary-' : op)}(${expr(o)})';
    }
    if (op == '~') return '^${operand(o, '*', left: false)}';
    if (op == '-' || op == '!') return '$op${operand(o, '*', left: false)}';
    return '$op${expr(o)}';
  }

  String postfix(PostfixExpression e) {
    final op = e.operator.lexeme;
    if (op == '!') {
      final ot = e.operand.staticType;
      final s = expr(e.operand);
      if (ptrRepr(ot)) return '(*$s)';
      return s;
    }
    final p0 = placeOf(e.operand, writeEl: e.writeElement, wt: e.writeType);
    final p = p0.hoisted ?? p0;
    final pre = p0.prelude.isEmpty ? '' : '${p0.prelude}\n';
    if (p.global != null && goType(p.type) == 'int') return '(rtAddInt(&${p.global}, ${op == '++' ? 1 : -1}) ${op == '++' ? '-' : '+'} 1)';
    if (pre.isEmpty) return 'func() ${goType(e.staticType)} { _p := ${p.read}; ${incDec(p, op)}; return _p }()';
    return 'func() ${goType(e.staticType)} {\n${pre}_p := ${p.read}\n${incDec(p, op)}\nreturn _p }()';
  }

  // ------------------------------------------------------------- zero values

  String zeroOf(DartType? t) {
    if (t == null) return 'nil';
    final g = goType(t);
    if (g == 'int' || g == 'float64') return '0';
    if (g == 'bool') return 'false';
    if (g == 'string') return '""';
    if (t is TypeParameterType) return 'rtZero[$g]()';
    if (g.startsWith('*') || g.startsWith('[]') || g.startsWith('map[') || g == 'any' || g.startsWith('func(')) return 'nil';
    if (t is InterfaceType && !isNullable(t) && (t.element is EnumElement || t.element is ExtensionTypeElement) && isOurs(t.element)) return '$g(0)';
    if (t is InterfaceType && mapped(t) != null && mapped(t)!.value) return '$g{}';
    if (t is InterfaceType && isOurs(t.element)) return 'nil';
    if (t is RecordType) return '$g{}';
    return 'nil';
  }
}

extension _Also on String {
  String also(void Function() f) {
    f();
    return this;
  }
}
