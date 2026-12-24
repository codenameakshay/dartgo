// Identifiers, member reads, assignments and calls.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/nullability_suffix.dart';
import 'package:analyzer/dart/element/type.dart';
import 'package:analyzer/src/dart/element/type.dart' show TypeImpl;

import '../names.dart';
import 'all.dart';

class Place {
  final String read;
  final String Function(String) write;
  final DartType? type;
  final bool simple;
  final String? global;
  final String? lockOwner;

  /// For an index place whose target or index has side effects: the same place over
  /// temporaries, and the statements that bind them, so a read-modify-write
  /// evaluates the target and index once, as Dart does.
  final Place? hoisted;
  final String prelude;
  Place(this.read, this.write, this.type, {this.simple = false, this.global, this.lockOwner, this.hoisted, this.prelude = ''});
}

bool _pureOperand(Expression x) {
  while (x is ParenthesizedExpression) {
    x = x.expression;
  }
  if (x is SimpleIdentifier || x is Literal || x is ThisExpression || x is PrefixedIdentifier) return true;
  if (x is PropertyAccess) return !x.isNullAware && _pureOperand(x.realTarget);
  if (x is BinaryExpression) return _pureOperand(x.leftOperand) && _pureOperand(x.rightOperand);
  return false;
}

extension SemAccess on Sem {
  bool _static(Element el) => (el as dynamic).isStatic as bool;

  Element? variableOf(Element? el) => el is PropertyAccessorElement ? el.variable : el;

  /// A promoted read: the Go value of a variable declared as [declared] used as [actual].
  String promote(String s, DartType? declared, DartType? actual) {
    if (declared == null || actual == null) return s;
    if (declared is TypeParameterType || actual is TypeParameterType) {
      if (ptrRepr(declared) && !isNullable(actual)) return '(*$s)';
      return s;
    }
    if (ptrRepr(declared) && !ptrRepr(actual) && !isNullable(actual)) return '(*$s)';
    final gd = goType(declared), ga = goType(actual);
    if (gd != ga && ga != 'any' && !ga.startsWith('func') && !isNullType(actual)) {
      if (actual is DynamicType || actual is InvalidType) return s;
      if (declared is InterfaceType && actual is InterfaceType && isCore(declared.element) && isCore(actual.element)) {
        final dn = declared.element.name, an = actual.element.name;
        if ((dn == 'List' || dn == 'Iterable') && (an == 'List' || an == 'Iterable') && declared.typeArguments.isNotEmpty && actual.typeArguments.isNotEmpty) {
          return 'rtConvSlice[${goType(actual.typeArguments[0])}, ${goType(declared.typeArguments[0])}]($s)';
        }
        if (dn == 'Map' && an == 'Map' && declared.typeArguments.length > 1 && actual.typeArguments.length > 1) {
          final conv = hashKey(actual.typeArguments[0]) ? 'rtConvHashMap' : 'rtConvOrderedMap';
          if (!hashKey(actual.typeArguments[0]) && goType(actual.typeArguments[0]) != goType(declared.typeArguments[0])) {
            return 'rtConvOrderedMapKV[${goType(actual.typeArguments[0])}, ${goType(actual.typeArguments[1])}, ${goType(declared.typeArguments[0])}, ${goType(declared.typeArguments[1])}]($s)';
          }
          return '$conv[${goType(actual.typeArguments[0])}, ${goType(actual.typeArguments[1])}, ${goType(declared.typeArguments[1])}]($s)';
        }
        return s;
      }
      if (isNullable(actual)) return 'rtAsNil[$ga]($s)';
      return castTo(s, declared, actual);
    }
    return s;
  }

  // ------------------------------------------------------------ identifiers

  String identifier(SimpleIdentifier n) {
    final el = n.element;
    if (el == null) {
      todo('unresolved', n.name);
      return local(n.name);
    }
    if (el is LocalVariableElement || el is FormalParameterElement) {
      usedLocals.add(el);
      final base = renames[el] ?? local(el.name!);
      final dt = (el as dynamic).type as DartType;
      return promote(base, dt, n.staticType);
    }
    if (el is LocalFunctionElement) return local(el.name!);
    if (el is TopLevelFunctionElement) return topName(el);
    if (el is TopLevelVariableElement) return promote(topName(el), el.type, n.staticType);
    if (el is PropertyAccessorElement && el.enclosingElement is LibraryElement) {
      final s = topName(el);
      if (el.isOriginVariable) return promote(s, el.variable.type, n.staticType);
      return '$s()';
    }
    if (el is PropertyAccessorElement || el is FieldElement || el is MethodElement) {
      return implicitMember(n, el);
    }
    if (el is InterfaceElement || el is TypeAliasElement) return 'rtTypeName(${quote(el.name!)})';
    if (el is TypeParameterElement) return 'rtTypeName(${quote(el.name!)})';
    todo('identifier', '${el.runtimeType} ${n.name}');
    return local(n.name);
  }

  bool embeds(InterfaceElement from, Element owner) {
    final k = keyOf(owner);
    if (keyOf(from) == k) return true;
    final st = from.supertype;
    if (st != null && !isCoreNamed(st, 'Object') && embeds(st.element, owner)) return true;
    for (final m in from.mixins) {
      if (embeds(m.element, owner)) return true;
    }
    return false;
  }

  /// A static final RegExp is compiled on first use: package-level regexes cost every dartgo command at startup.
  bool lazyStatic(Element v) => v is FieldElement && v.isStatic && v.isFinal && isCoreNamed(v.type, 'RegExp');

  /// Reads the static [v], whose Go name is [name].
  String staticRead(String name, Element v) => lazyStatic(v) ? '$name()' : name;

  /// Member reached through the implicit `this`.
  String implicitMember(SimpleIdentifier n, Element el) {
    final owner = el.enclosingElement;
    final name = variableOf(el)!.name!;
    if (_static(el) && owner is ExtensionElement) return staticRead(extFn(owner, name), variableOf(el)!);
    if (_static(el)) {
      final o = owner as InterfaceElement;
      if (el is MethodElement) return staticName(o, name);
      if (el is GetterElement && !el.isOriginVariable) return '${staticName(o, name)}()';
      return promote(staticRead(staticName(o, name), variableOf(el)!), (variableOf(el) as dynamic).type as DartType?, n.staticType);
    }
    if (el is MethodElement && owner is ExtensionElement) return '${extFn(owner, name)}(${thisRef()})';
    return memberRead(curExt != null ? thisName : thisRef(), el, n.name, curExt?.extendedType ?? curClass?.thisType, implicitThis: true, actual: n.staticType);
  }

  String prefixed(PrefixedIdentifier n) {
    final el = n.identifier.element;
    final pre = n.prefix.element;
    if (pre is PrefixElement) return identifier(n.identifier);
    if ((pre is InterfaceElement || pre is TypeAliasElement) && el != null) {
      return staticMember(el, n.identifier, n.staticType);
    }
    return memberRead(expr(n.prefix), el, n.identifier.name, n.prefix.staticType, actual: n.staticType, node: n.prefix);
  }

  String staticMember(Element el, SimpleIdentifier id, DartType? actual) {
    final owner = el.enclosingElement;
    final v = variableOf(el)!;
    if (owner is EnumElement && isOurs(owner)) {
      if (v.name == 'values') return '${staticName(owner, 'values')}';
      return staticName(owner, v.name!);
    }
    if (owner is InterfaceElement && isCore(owner)) return coreStatic(owner, v.name!, id);
    if (owner is InterfaceElement) {
      if (isOurs(owner)) {
        if (el is MethodElement) return staticName(owner, v.name!);
        if (el is GetterElement && !el.isOriginVariable) return '${staticName(owner, v.name!)}()';
        return promote(staticRead(staticName(owner, v.name!), v), (v as dynamic).type as DartType?, actual);
      }
      final m = mapped(owner.thisType);
      if (m != null) return '${mappedQual(m)}${_clean2(owner.name!)}_${v.name}';
      missing.putIfAbsent(owner.name!, () => owner.library.uri.toString());
      return staticName(owner, v.name!);
    }
    if (owner is ExtensionElement) return staticRead(extFn(owner, v.name!), v);
    todo('static-member', '${owner?.name}.${v.name}');
    return staticName(owner as InterfaceElement, v.name!);
  }

  String _clean2(String s) => s.replaceAll(r'$', '_S');

  String mappedQual(MappedType m) {
    if (m.import != null) imports.add(m.import!);
    final g = m.go.replaceAll('*', '');
    final i = g.lastIndexOf('.');
    return i < 0 ? '' : g.substring(0, i + 1);
  }

  String propertyAccess(PropertyAccess e) {
    final tgt = e.realTarget;
    final el = e.propertyName.element;
    if (tgt is SuperExpression) return superMember(el, e.propertyName, isCall: false);
    final tt = tgt.staticType;
    if (tgt is SimpleIdentifier || tgt is PrefixedIdentifier) {
      final te = tgt is SimpleIdentifier ? tgt.element : (tgt as PrefixedIdentifier).identifier.element;
      if ((te is InterfaceElement || te is TypeAliasElement) && el != null && (tgt is SimpleIdentifier || (tgt as PrefixedIdentifier).prefix.element is PrefixElement)) {
        return staticMember(el, e.propertyName, e.staticType);
      }
    }
    if (e.isNullAware || shortCircuits(tgt)) {
      final t = fresh('_t');
      final ty = goType(e.staticType);
      final decl = el is PropertyAccessorElement ? apiOf(el).returnType : el is FieldElement ? el.type : null;
      var act = e.staticType;
      if (act is TypeImpl && decl != null && !isNullable(decl)) act = act.withNullability(NullabilitySuffix.none);
      final inner = nullSafeResult(memberRead(ptrRepr(tt) ? '(*$t)' : t, el, e.propertyName.name, _nn(tt), actual: act), e.staticType, el);
      return 'func() $ty { if $t := ${expr(tgt)}; ${tgtNilTest(t, tt)} { return $inner }; return ${zeroOf(e.staticType)} }()';
    }
    return memberRead(expr(tgt), el, e.propertyName.name, tt, actual: e.staticType, node: tgt);
  }

  DartType? _nn(DartType? t) => t;

  /// True when [x] is part of a `?.` chain, so that a null receiver anywhere before it skips the rest of the chain.
  bool shortCircuits(Expression? x) {
    while (x != null) {
      if (x is PropertyAccess) {
        if (x.isNullAware) return true;
        x = x.target;
      } else if (x is MethodInvocation) {
        if (x.isNullAware) return true;
        x = x.target;
      } else if (x is IndexExpression) {
        if (x.isNullAware) return true;
        x = x.target;
      } else {
        return false;
      }
    }
    return false;
  }

  String tgtNilTest(String t, DartType? tt) => tt is TypeParameterType ? 'any($t) != nil' : '$t != nil';

  /// The result of a null-aware access, wrapped when the access type is a non-null value.
  String nullSafeResult(String s, DartType? resultType, Element? el, {DartType? declaredOverride}) {
    if (ptrRepr(resultType)) {
      final v = variableOf(el);
      DartType? declared = declaredOverride;
      if (v is FieldElement) declared = v.type;
      if (el is MethodElement) declared = el.returnType;
      if (el is GetterElement) declared = el.returnType;
      if (declared != null && !ptrRepr(declared)) return 'rtPtr($s)';
    }
    return s;
  }

  String superMember(Element? el, SimpleIdentifier id, {required bool isCall}) {
    final c = curClass;
    if (c == null || el == null) return todoExpr('super member ${id.name}', id.staticType);
    final owner = el.enclosingElement;
    final name = variableOf(el)!.name!;
    String? embedded;
    for (final m in c.mixins) {
      if (owner is InterfaceElement && keyOf(m.element) == keyOf(owner)) embedded = '$thisName.${objName(m.element.name!)}';
    }
    final st = c.supertype;
    if (embedded == null && st != null && isOurs(st.element)) embedded = '$thisName.${objName(st.element.name!)}';
    if (embedded == null) {
      todo('super-core', name);
      return rtSuperCore(name, c);
    }
    if (el is MethodElement) return '$embedded.${member(name)}';
    final v = variableOf(el);
    if (v is FieldElement && !isExplicitAccessor(el)) return fieldRead(v, '$embedded.${field(name)}');
    return adapt('$embedded.${member(name)}()', sigOf(el as ExecutableElement).returnType, el.returnType);
  }

  String rtSuperCore(String name, InterfaceElement c) {
    switch (name) {
      case 'toString':
        return 'rtObjectString';
      case 'hashCode':
        return '0';
    }
    return 'nil';
  }

  bool isExplicitAccessor(Element el) => el is PropertyAccessorElement && !el.isOriginVariable;

  bool atomicField(Element? f) => f is FieldElement && spec.atomicFields.contains('${f.enclosingElement.name}.${f.name}');
  String fieldRead(Element? f, String place) => atomicField(f) ? '$place.Load()' : place;
  String fieldWrite(Element? f, String place, String value) => atomicField(f) ? '$place.Store($value)' : '$place = $value';

  /// A read of an instance member: field, getter or method tear-off.
  String memberRead(String target, Element? el, String idName, DartType? targetType, {DartType? actual, bool implicitThis = false, Expression? node}) {
    if (targetType is RecordType && (el == null || el.enclosingElement == null)) {
      if (RegExp(r'^\$\d+$').hasMatch(idName)) return '$target.F${int.parse(idName.substring(1)) - 1}';
      return '$target.${capitalize(idName)}';
    }
    if (el == null) {
      todo('dynamic-member', idName);
      return '$target.${member(idName)}()';
    }
    final v = variableOf(el)!;
    final name = v.name!;
    final owner = el.enclosingElement;
    final isMethod = el is MethodElement;
    if (owner is ExtensionElement && isCore(owner)) return coreProperty(target, targetType, name, el, actual, node: node);
    if (owner is ExtensionElement) return '${extFn(owner, name)}($target)';
    if (targetType is RecordType) {
      if (name.startsWith(r'$')) return '$target.F${int.parse(name.substring(1)) - 1}';
      return '$target.${capitalize(name)}';
    }
    if (owner is InterfaceElement && isCore(owner) || targetType is InterfaceType && isCore(targetType.element) && owner is! InterfaceElement) {
      return coreProperty(target, targetType, name, el, actual, node: node);
    }
    if (owner is InterfaceElement && isCore(owner)) return coreProperty(target, targetType, name, el, actual, node: node);
    if (owner is EnumElement && isOurs(owner) || owner is EnumElement && targetType is InterfaceType && targetType.element is EnumElement) {
      if (name == 'name') return '$target.Name()';
      if (name == 'index') return '$target.Index()';
      if (isMethod) return '$target.${member(name)}';
      return '$target.${member(name)}()';
    }
    if (owner is ExtensionTypeElement && isOurs(owner)) {
      if (owner.representation.name == name) return extRepr(owner, target);
      if (isMethod) return '$target.${member(name)}';
      return '$target.${member(name)}()';
    }
    if (owner is InterfaceElement) {
      final mt = mapped(owner.thisType);
      if (mt != null) {
        if (mt.import != null) imports.add(mt.import!);
        if (isMethod) return '$target.${member(name)}';
        if (mt.fields.contains(member(name)) || mt.fields.contains(name)) return '$target.${member(name)}';
        return '$target.${member(name)}()';
      }
      if (!isOurs(owner)) {
        missing.putIfAbsent(owner.name!, () => owner.library.uri.toString());
      }
      if (isMethod) return '$target.${member(name)}';
      final sg = el is PropertyAccessorElement ? apiOf(el).returnType : null;
      final direct = implicitThis && curClass != null && target == thisRef() && v is FieldElement && !isExplicitAccessor(el) && !(v.isAbstract) && embeds(curClass!, owner);
      if (direct) return promote(fieldRead(v, '$thisName.${field(name)}'), v.type, actual);
      if (el is GetterElement && isTyped(el)) return promote('$target.${member(name)}Typed()', el.returnType, actual);
      var s = '$target.${member(name)}()';
      if (el is PropertyAccessorElement) return promote(s, sg, actual);
      return s;
    }
    todo('member', '${owner?.name}.$name');
    return '$target.${member(name)}()';
  }

  String extRepr(ExtensionTypeElement el, String target) {
    final r = goType(el.representation.type);
    return extNeedsStruct(el) ? '$target.${field(el.representation.name!)}' : '$r($target)';
  }

  // ---------------------------------------------------------------- assigns

  String assignmentExpr(AssignmentExpression e) {
    final g = nullAwareTarget(e);
    if (g != null) {
      final t = fresh('_na');
      final ty = goType(e.staticType);
      final inner = assignmentExprWith(e, t, g.staticType);
      return 'func() $ty { if $t := ${expr(g)}; ${tgtNilTest(t, g.staticType)} { return $inner }; return ${zeroOf(e.staticType)} }()';
    }
    return assignmentExprWith(e, null, null);
  }

  String assignmentExprWith(AssignmentExpression e, String? targetOverride, DartType? targetTypeOverride) {
    final lhs = strip(e.leftHandSide);
    final captureIndex = targetOverride != null && e.operator.lexeme == '=' && lhs is IndexExpression;
    final ix = captureIndex ? fresh('_ix') : null;
    final p = placeOf(e.leftHandSide, writeEl: e.writeElement, wt: e.writeType, targetOverride: targetOverride, targetTypeOverride: targetTypeOverride, indexOverride: ix);
    if (e.operator.lexeme == '=' && e.staticType != null) {
      final v = fresh('_v');
      final wt = e.writeType ?? p.type;
      final prelude = captureIndex ? '$ix := ${exprAs(lhs.index, _indexKeyType(targetTypeOverride))}; ' : p.hoisted != null ? '${p.prelude}\n' : '';
      return 'func() ${goType(e.staticType)} { $prelude$v := ${exprAs(e.rightHandSide, e.staticType)}; ${(p.hoisted ?? p).write(adapt(v, e.staticType, wt))}; return $v }()';
    }
    final ty = goType(e.writeType);
    if (p.hoisted != null) {
      final hp = p.hoisted!;
      return 'func() $ty {\n${p.prelude}\n${assignStmt(e, hp)}\nreturn ${hp.read} }()';
    }
    final stmt = assignStmt(e, p);
    if (e.operator.lexeme == '??=' && isFieldPlace(p)) {
      final lk = lazyLock(p);
      final done = lazyDone(p);
      return 'func() $ty { $stmt\nif $done.Load() {\nreturn ${p.read}\n}\n$lk.RLock()\ndefer $lk.RUnlock()\nreturn ${p.read} }()';
    }
    return 'func() $ty { $stmt; return ${p.read} }()';
  }

  String assignmentStmt(AssignmentExpression e) {
    final g = nullAwareTarget(e);
    if (g == null) return assignWith(e, lhs: e.leftHandSide);
    final t = fresh('_na');
    return 'if $t := ${expr(g)}; ${tgtNilTest(t, g.staticType)} {\n${assignWith(e, lhs: e.leftHandSide, targetOverride: t, targetTypeOverride: g.staticType)}\n}';
  }

  /// The receiver of `a?.b = c` (or `a?.b.c = d`): the assignment is skipped when it is null.
  Expression? nullAwareTarget(AssignmentExpression e) {
    var l = e.leftHandSide;
    while (l is ParenthesizedExpression) {
      l = l.expression;
    }
    if (l is PropertyAccess && l.realTarget is! ThisExpression && l.realTarget is! SuperExpression) {
      return l.isNullAware || shortCircuits(l.realTarget) ? l.realTarget : null;
    }
    if (l is IndexExpression && !l.isCascaded) {
      return l.isNullAware || shortCircuits(l.realTarget) ? l.realTarget : null;
    }
    return null;
  }

  String assignWith(AssignmentExpression e, {String? targetOverride, DartType? targetTypeOverride, required Expression lhs}) {
    final p = placeOf(lhs, writeEl: e.writeElement, wt: e.writeType, targetOverride: targetOverride, targetTypeOverride: targetTypeOverride);
    return assignStmt(e, p);
  }

  String assignStmt(AssignmentExpression e, Place p) {
    final op = e.operator.lexeme;
    if (op != '=' && p.hoisted != null) return '{\n${p.prelude}\n${assignStmt(e, p.hoisted!)}\n}';
    final wt = e.writeType ?? p.type;
    if (op == '=') return p.write(exprAs(e.rightHandSide, wt));
    if (op == '??=') {
      final nilTest = wt is TypeParameterType ? 'any(${p.read}) == nil' : '${p.read} == nil';
      if (isFieldPlace(p)) {
        final v = fresh('_n');
        final lk = lazyLock(p);
        final done = lazyDone(p);
        return '{\nif !$done.Load() {\n$lk.RLock()\n$v := $nilTest\n$lk.RUnlock()\nif $v {\n_lz := ${exprAs(e.rightHandSide, wt)}\n$lk.Lock()\nif $nilTest {\n${p.write('_lz')}\n}\nif !($nilTest) {\n$done.Store(true)\n}\n$lk.Unlock()\n} else {\n$done.Store(true)\n}\n}\n}';
      }
      return 'if $nilTest { ${p.write(exprAs(e.rightHandSide, wt))} }';
    }
    final bop = op.substring(0, op.length - 1);
    final rt = e.rightHandSide.staticType;
    var r = expr(e.rightHandSide);
    final wg = goType(wt), rg = goType(rt);
    if (wg == 'float64' && rg == 'int') r = 'float64($r)';
    final rd = ptrRepr(wt) ? '(*${p.read})' : p.read;
    String nv;
    switch (bop) {
      case '~/':
        nv = wg == 'float64' ? 'int($rd / $r)' : '$rd / $r';
      case '%':
        nv = wg == 'float64' ? 'math.Mod($rd, $r)' : 'rtMod($rd, $r)';
        if (wg == 'float64') imports.add('math');
      case '|':
      case '&':
      case '^':
        nv = wg == 'bool' ? '${const {'|': 'rtOr', '&': 'rtAnd', '^': 'rtXor'}[bop]}($rd, $r)' : '$rd $bop $r';
      case '>>>':
        nv = 'int(uint($rd) >> $r)';
      default:
        nv = '$rd $bop ${rt is InterfaceType && !isPrim(rt) ? r : '($r)'}';
    }
    return p.write(ptrRepr(wt) ? 'rtPtr($nv)' : nv);
  }

  /// A plain Go field of an object (`this.f_x`): the lazily filled caches of the model.
  /// The lock of the object that owns the lazily filled field: one per object, so unrelated objects never wait for each other.
  String lazyLock(Place p) {
    final o = p.lockOwner;
    if (o == null) throw 'lazy field without an owning class: ${p.read}';
    return '${p.read.substring(0, p.read.lastIndexOf('.f_'))}.lz_$o';
  }

  /// The flag that says the lazily filled field of [p] is published.
  String lazyDone(Place p) {
    final i = p.read.lastIndexOf('.f_');
    return '${p.read.substring(0, i)}.lzd_${p.read.substring(i + 3)}';
  }

  bool isFieldPlace(Place p) => p.lockOwner != null && p.simple && RegExp(r'^[\w.]+\.f_\w+$').hasMatch(p.read);

  String incDec(Place p, String op) {
    if (p.hoisted != null) return '{\n${p.prelude}\n${incDec(p.hoisted!, op)}\n}';
    if (p.global != null && goType(p.type) == 'int') return 'rtAddInt(&${p.global}, ${op == '++' ? 1 : -1})';
    if (p.simple && !ptrRepr(p.type)) return '${p.read}$op';
    final one = goType(p.type) == 'float64' ? '1.0' : '1';
    final cur = ptrRepr(p.type) ? '(*${p.read})' : p.read;
    final nv = '$cur ${op == '++' ? '+' : '-'} $one';
    return p.write(ptrRepr(p.type) ? 'rtPtr($nv)' : nv);
  }

  DartType? _indexKeyType(DartType? tt) {
    if (tt is InterfaceType && isCore(tt.element) && tt.element.name == 'Map') return tt.typeArguments.first;
    return null;
  }

  Place placeOf(Expression lhs0, {Element? writeEl, DartType? wt, String? targetOverride, DartType? targetTypeOverride, String? indexOverride}) {
    var lhs = lhs0;
    while (lhs is ParenthesizedExpression) {
      lhs = lhs.expression;
    }
    final w = writeEl;
    if (lhs is SimpleIdentifier) {
      final el = w ?? lhs.element;
      return placeForElement(el, null, lhs, wt, implicitThis: true);
    }
    if (lhs is PrefixedIdentifier) {
      final el = w ?? lhs.identifier.element;
      final pre = lhs.prefix.element;
      if (pre is PrefixElement) return placeForElement(el, null, lhs.identifier, wt);
      if (pre is InterfaceElement) return placeForElement(el, null, lhs.identifier, wt);
      return placeForElement(el, expr(lhs.prefix), lhs.identifier, wt, targetType: lhs.prefix.staticType);
    }
    if (lhs is PropertyAccess) {
      final el = w ?? lhs.propertyName.element;
      final t = lhs.realTarget;
      if (targetOverride != null) return placeForElement(el, targetOverride, lhs.propertyName, wt, targetType: targetTypeOverride);
      if (t is ThisExpression) return placeForElement(el, null, lhs.propertyName, wt, implicitThis: true);
      return placeForElement(el, expr(t), lhs.propertyName, wt, targetType: t.staticType);
    }
    if (lhs is IndexExpression) {
      final t = lhs.realTarget;
      final tt = t.staticType;
      if (targetOverride == null && !(_pureOperand(t) && _pureOperand(lhs.index))) {
        final tv = fresh('_ixt'), iv = fresh('_ix');
        final plain = placeOf(lhs, writeEl: writeEl, wt: wt, targetOverride: tv, targetTypeOverride: targetTypeOverride, indexOverride: iv);
        final direct = placeOf(lhs, writeEl: writeEl, wt: wt, targetOverride: expr(t), targetTypeOverride: targetTypeOverride);
        return Place(direct.read, direct.write, direct.type, hoisted: plain, prelude: '$tv := ${expr(t)}\n$iv := ${exprAs(lhs.index, _indexKeyType(tt))}');
      }
      final tgt = targetOverride ?? expr(t);
      final idx = indexOverride ?? expr(lhs.index);
      if (tt is InterfaceType && isCore(tt.element) && tt.element.name == 'Map') {
        final k = tt.typeArguments.first;
        final ix = indexOverride ?? exprAs(lhs.index, k);
        final plain = plainRecv(t);
        final read = plain ? '$tgt[$ix]' : '$tgt.Get($ix)';
        return Place(read, (v) => plain ? '$tgt[$ix] = $v' : '$tgt.Put($ix, $v)', wt);
      }
      if (tt is InterfaceType && isCore(tt.element) && tt.element.name == 'Expando') return Place('$tgt.Get($idx)', (v) => '$tgt.Set($idx, $v)', wt);
      if (tt is InterfaceType && isCore(tt.element)) return Place('$tgt[$idx]', (v) => '$tgt[$idx] = $v', wt);
      return Place('$tgt.OpIndex($idx)', (v) => '$tgt.OpIndexSet($idx, $v)', wt);
    }
    todo('assign', '${lhs.runtimeType}');
    return Place(expr(lhs), (v) => '${expr(lhs)} = $v', wt);
  }

  Place placeForElement(Element? el, String? target, SimpleIdentifier id, DartType? wt, {bool implicitThis = false, DartType? targetType}) {
    if (el is LocalVariableElement || el is FormalParameterElement) {
      usedLocals.add(el!);
      final n = renames[el] ?? local(el.name!);
      return Place(n, (v) => '$n = $v', wt, simple: true);
    }
    final v = variableOf(el);
    if (v is TopLevelVariableElement) {
      final n = topName(v);
      return Place(n, (x) => '$n = $x', wt, simple: true, global: n);
    }
    if (el == null || v == null) {
      todo('assign-target', id.name);
      return Place(local(id.name), (x) => '${local(id.name)} = $x', wt);
    }
    final owner = el.enclosingElement;
    final name = v.name!;
    if (_static(el)) {
      final n = staticName(owner as InterfaceElement, name);
      if (el is SetterElement && !el.isOriginVariable) return Place('$n()', (x) => '${n}_set($x)', wt);
      return Place(n, (x) => '$n = $x', wt, simple: true, global: n);
    }
    final explicit = el is PropertyAccessorElement && !el.isOriginVariable;
    if (owner is ExtensionElement) {
      final t = target ?? thisName;
      return Place('${extFn(owner, name)}($t)', (x) => '${extFn(owner, '$name=')}($t, $x)', wt);
    }
    final isField = v is FieldElement && !explicit;
    if (implicitThis && target == null) {
      final c = curClass;
      if (c != null && isField && owner is InterfaceElement && embeds(c, owner) && !v.isAbstract && c is! EnumElement) {
        final n = '$thisName.${field(name)}';
        if (atomicField(v)) return Place(fieldRead(v, n), (x) => fieldWrite(v, n, x), wt, simple: true);
        final lazy = lazyFields.contains('${keyOf(owner)}.$name');
        final done = '$thisName.lzd_${field(name).substring(2)}';
        return Place(n, (x) => lazy ? '$done.Store(false)\n$n = ${storeList(v, x)}' : '$n = ${storeList(v, x)}', wt, simple: true, lockOwner: typeName(owner.name!));
      }
      final t = curExt != null ? thisName : thisRef();
      return Place('$t.${member(name)}()', (x) => '$t.${setter(name)}($x)', wt);
    }
    final t = target ?? thisRef();
    if (owner is InterfaceElement && !isOurs(owner) && mapped(owner.thisType) != null) {
      final mt = mapped(owner.thisType)!;
      if (mt.fields.contains(member(name)) || mt.fields.contains(name)) return Place('$t.${member(name)}', (x) => '$t.${member(name)} = $x', wt);
    }
    return Place('$t.${member(name)}()', (x) => '$t.${setter(name)}($x)', wt);
  }

  // ------------------------------------------------------------------ calls

  String functionInvocation(FunctionExpressionInvocation e) {
    final fn = e.function;
    final ft = fn.staticType;
    final params = ft is FunctionType ? ft.formalParameters : <FormalParameterElement>[];
    var f = expr(fn);
    if (fn is! SimpleIdentifier && fn is! PropertyAccess && fn is! PrefixedIdentifier && fn is! FunctionExpression) f = '($f)';
    if (fn is FunctionExpression) f = '($f)';
    return '$f(${args(e.argumentList, params)})';
  }

  List<FormalParameterElement> paramsOf(Element? el, DartType? ftype) {
    if (el is MethodElement && !el.isStatic && el.enclosingElement is InterfaceElement) return apiOf(el).formalParameters;
    if (el is ExecutableElement) return el.formalParameters;
    if (ftype is FunctionType) return ftype.formalParameters;
    return <FormalParameterElement>[];
  }

  String targsOf(MethodInvocation e, Element? el) {
    final ta = e.typeArgumentTypes ?? const <DartType>[];
    if (ta.isEmpty) return '';
    if (el is MethodElement && !el.isStatic) return '';
    if (el is ExecutableElement && el.typeParameters.isNotEmpty) return typeArgs(ta);
    return '';
  }

  String methodInvocation(MethodInvocation e) {
    final tgt = e.realTarget;
    final el = e.methodName.element;
    final name = e.methodName.name;
    if (spec.inline.contains(name) && e.argumentList.arguments.length == 1) return '(${expr(e.argumentList.arguments.first as Expression)})()';
    if (spec.noop.contains(name) || tgt is SimpleIdentifier && spec.noop.contains(tgt.name)) return stmtMark;
    if (tgt == null) return implicitCall(e);
    if (tgt is SuperExpression) {
      final a = args(e.argumentList, paramsOf(el, e.methodName.staticType));
      if (el is MethodElement) {
        final s = superMember(el, e.methodName, isCall: true);
        return '$s($a)';
      }
      return '${superMember(el, e.methodName, isCall: true)}($a)';
    }
    final tel = tgt is SimpleIdentifier ? tgt.element : (tgt is PrefixedIdentifier ? tgt.identifier.element : null);
    final isTypeTarget = (tgt is SimpleIdentifier || tgt is PrefixedIdentifier && tgt.prefix.element is PrefixElement) && (tel is InterfaceElement || tel is TypeAliasElement || tel is ExtensionElement);
    if (tgt is SimpleIdentifier && tgt.element is PrefixElement || tgt is PrefixedIdentifier && tgt.prefix.element is PrefixElement && tel is! InterfaceElement && tel is! PropertyAccessorElement && tel is! TopLevelVariableElement) {
      return implicitCall(e);
    }
    if (isTypeTarget) return staticCall(tel!, e);
    if (tgt is PrefixedIdentifier && tgt.prefix.element is PrefixElement && tel is InterfaceElement) return staticCall(tel, e);
    final tt = tgt.staticType;
    if (e.isNullAware || shortCircuits(tgt)) {
      final t = fresh('_t');
      final inner = methodCall(ptrRepr(tt) ? '(*$t)' : t, tt, e, targetNode: tgt);
      final ty = goType(e.staticType);
      final rs = retStr(e.staticType);
      if (rs.isEmpty || e.staticType is VoidType) return 'func() { if $t := ${expr(tgt)}; ${tgtNilTest(t, tt)} { ${stripStmt(inner)} } }()';
      final wrapped = nullSafeResult(inner, e.staticType, el, declaredOverride: tt is FunctionType && name == 'call' ? tt.returnType : null);
      return 'func() $ty { if $t := ${expr(tgt)}; ${tgtNilTest(t, tt)} { return $wrapped }; return ${zeroOf(e.staticType)} }()';
    }
    return methodCall(expr(tgt), tt, e, targetNode: tgt);
  }

  String staticCall(Element owner, MethodInvocation e) {
    final el = e.methodName.element;
    final name = e.methodName.name;
    if (owner is InterfaceElement && isCore(owner)) return coreStaticCall(owner, e, '');
    final a = args(e.argumentList, paramsOf(el, e.methodName.staticType), inst: instOf(e, el));
    if (owner is ExtensionElement) return '${extFn(owner, name)}($a)';
    owner as InterfaceElement;
    final m = mapped(owner.thisType);
    if (m != null) return '${mappedQual(m)}${_clean2(owner.name!)}_$name($a)';
    if (!isOurs(owner)) missing.putIfAbsent(owner.name!, () => owner.library.uri.toString());
    return '${staticName(owner, name)}${targsOf(e, el)}($a)';
  }

  /// A call without a target: this-method, top-level function, local function or closure.
  String implicitCall(MethodInvocation e) {
    final el = e.methodName.element;
    final name = e.methodName.name;
    if (el is TopLevelFunctionElement && isCore(el)) return coreFunction(name, e, '');
    final a = args(e.argumentList, paramsOf(el, e.methodName.staticType), inst: instOf(e, el));
    if (el is MethodElement) {
      final owner = el.enclosingElement;
      if (el.isStatic) {
        if (owner is InterfaceElement) return '${staticName(owner, name)}${targsOf(e, el)}($a)';
        if (owner is ExtensionElement) return '${extFn(owner, name)}($a)';
      }
      if (owner is ExtensionElement) return '${extFn(owner, name)}(${curExt != null ? thisName : thisRef()}${a.isEmpty ? '' : ', $a'})';
      if (curExt != null && owner is InterfaceElement && isCore(owner)) return coreCall(thisName, curExt!.extendedType, e);
      final t = curExt != null ? thisName : thisRef();
      return retAdjust('${implicitTargetFor(el, t)}.${member(name)}($a)', el, e);
    }
    if (el is TopLevelFunctionElement) {
      if (isCore(el)) return coreFunction(name, e, a);
      return '${topName(el)}${targsOf(e, el)}($a)';
    }
    if (el is LocalFunctionElement || el is LocalVariableElement || el is FormalParameterElement) {
      if (el is LocalVariableElement) usedLocals.add(el);
      if (el is FormalParameterElement) usedLocals.add(el);
      if (el is LocalFunctionElement) usedLocals.add(el);
      return '${renames[el] ?? local(name)}($a)';
    }
    if (el is GetterElement || el is FieldElement) {
      return '${identifier(e.methodName)}($a)';
    }
    todo('implicit-call', '${el.runtimeType} $name');
    return '${local(name)}($a)';
  }

  bool isCoreExtension(ExtensionElement owner) {
    final u = owner.library.uri;
    return u.scheme == 'package' && (u.path.startsWith('collection/') || u.path == 'analyzer/src/utilities/extensions/collection.dart' || u.path == 'analyzer/src/utilities/extensions/object.dart');
  }

  String implicitTargetFor(MethodElement el, String t) => t;

  /// A call on an already translated target of static type [tt].
  String methodCall(String target, DartType? tt, MethodInvocation e, {Expression? targetNode}) {
    final el = e.methodName.element;
    final name = e.methodName.name;
    final params = paramsOf(el, e.methodName.staticType);
    final owner = el?.enclosingElement;
    if (el is MethodElement && owner is ExtensionElement && isCoreExtension(owner)) {
      if (name == 'tryCast') {
        final type = goType(e.typeArgumentTypes!.first);
        final result = goType(e.staticType);
        return result.startsWith('*')
            ? 'rtTryBox[${result.substring(1)}]($target)'
            : 'rtTryCast[$type]($target)';
      }
      return coreCall(target, tt, e, targetNode: targetNode);
    }
    if (el is MethodElement && owner is ExtensionElement && !isCore(owner)) {
      final a = args(e.argumentList, params);
      return '${extFn(owner, name)}($target${a.isEmpty ? '' : ', $a'})';
    }
    if (tt is InterfaceType && isCore(tt.element) || (owner is InterfaceElement && isCore(owner) && tt is! InterfaceType)) {
      return coreCall(target, tt, e, targetNode: targetNode);
    }
    if (tt is InterfaceType && owner is InterfaceElement && isCore(owner) && !isOurs(tt.element) && el is MethodElement) {
      return coreCall(target, tt, e, targetNode: targetNode);
    }
    final a = args(e.argumentList, params);
    if (tt is FunctionType && name == 'call') return '$target($a)';
    if (el is MethodElement) {
      if (owner is EnumElement && isOurs(owner)) return '$target.${member(name)}($a)';
      if (owner is InterfaceElement && !isOurs(owner)) {
        final mt = mapped(owner.thisType);
        if (mt == null) missing.putIfAbsent(owner.name!, () => owner.library.uri.toString());
        if (mt?.import != null) imports.add(mt!.import!);
      }
      return retAdjust('$target.${member(name)}($a)', el, e);
    }
    if (el is GetterElement || el is FieldElement || el == null) {
      final v = variableOf(el);
      if (el == null) todo('dynamic-call', name);
      if (v is FieldElement && owner == curClass && target == thisRef() && !isExplicitAccessor(el!)) return '$thisName.${field(name)}($a)';
      return '$target.${member(name)}()($a)';
    }
    todo('method-call', '${el.runtimeType} $name');
    return '$target.${member(name)}($a)';
  }

  /// Casts the erased result of a call to a generic method back to the type at the call site.
  String retAdjust(String call, MethodElement el, MethodInvocation e) {
    final owner = el.enclosingElement;
    final declared = owner is InterfaceElement && !el.isStatic ? apiOf(el).returnType : el.returnType;
    if (handWritten(owner)) call = fromHand(call, declared, el.name);
    var actual = e.staticType;
    if (e.isNullAware && actual is TypeImpl && !isNullable(declared)) actual = actual.withNullability(NullabilitySuffix.none);
    if (actual == null || actual is VoidType) return call;
    if (!mentionsMethodTypeParam(declared) && goType(declared) == goType(actual)) return call;
    final g = goType(actual);
    if (g == 'any') return call;
    if (mentionsMethodTypeParam(declared)) return isNullable(actual) ? 'rtAsNil[$g]($call)' : '$call.($g)';
    return promote(call, declared, actual);
  }

  bool mentionsMethodTypeParam(DartType? t) {
    if (t is TypeParameterType) return isMethodTypeParam(t.element);
    if (t is InterfaceType) return t.typeArguments.any(mentionsMethodTypeParam);
    if (t is FunctionType) return mentionsMethodTypeParam(t.returnType) || t.formalParameters.any((p) => mentionsMethodTypeParam(p.type));
    if (t is RecordType) {
      return t.positionalFields.any((f) => mentionsMethodTypeParam(f.type)) || t.namedFields.any((f) => mentionsMethodTypeParam(f.type));
    }
    return false;
  }

  // --------------------------------------------------------------- arguments

  /// Arguments in the parameter order of the Go signature, with defaults filled in.
  /// The instantiated function type of a call to a generic static or top-level function, whose parameter types replace the declared ones.
  FunctionType? instOf(MethodInvocation e, Element? el) {
    final t = e.staticInvokeType;
    if (t is FunctionType && el is ExecutableElement && el.typeParameters.isNotEmpty && (el.isStatic || el is TopLevelFunctionElement)) return t;
    return null;
  }

  DartType? instType(FormalParameterElement p, FunctionType? inst) {
    if (inst == null) return p.type;
    for (final q in inst.formalParameters) {
      if (q.name == p.name && q.isNamed == p.isNamed) return q.type;
    }
    return p.type;
  }

  String args(ArgumentList list, List<FormalParameterElement> params, {FunctionType? inst}) {
    final positional = <Expression>[];
    final named = <String, Expression>{};
    for (final a in list.arguments) {
      if (a is NamedArgument) {
        named[a.name.lexeme] = a.argumentExpression;
      } else {
        positional.add(a as Expression);
      }
    }
    if (params.isEmpty) {
      return [...positional.map(expr), ...(named.keys.toList()..sort()).map((k) => expr(named[k]!))].join(', ');
    }
    final out = <String>[];
    var pi = 0;
    for (final p in canonEl(params)) {
      if (p.isPositional) {
        if (pi < positional.length) {
          out.add(byRef(p) ? refArg(positional[pi++], instType(p, inst)) : plainForHand(p, exprAs(positional[pi++], instType(p, inst))));
        } else {
          out.add(defaultOf(p));
        }
      } else {
        final v = named[p.name];
        out.add(v != null ? (byRef(p) ? refArg(v, instType(p, inst)) : plainForHand(p, exprAs(v, instType(p, inst)))) : (byRef(p) ? 'nil' : defaultOf(p)));
      }
    }
    return out.join(', ');
  }

  /// A class of the hand-written shared packages (flow, typeinfer), whose Go signatures use Go maps.
  bool handWritten(Element? o) => o is InterfaceElement && !isOurs(o) && !isCore(o);

  /// A map or set returned by one of those: its order was lost there, so the ordered table takes the entries in Go's order.
  String fromHand(String call, DartType? t, String? method) {
    final k = kindOf(t);
    if ((k != 'map' && k != 'set') || t is! InterfaceType || t.typeArguments.isEmpty || hashKey(t.typeArguments.first)) return call;
    if (k == 'map' && method == 'computeConstraints') return 'rtMapFromOrdered($call)';
    return '${k == 'map' ? 'rtMapFromGo' : 'rtSetFromGo'}($call)';
  }

  /// A map or set passed to a function of the hand-written shared packages (flow, typeinfer): their signatures take Go maps.
  String plainForHand(FormalParameterElement p, String s) {
    final t = p.type;
    final k = kindOf(t);
    if ((k != 'map' && k != 'set') || t is! InterfaceType || t.typeArguments.isEmpty || hashKey(t.typeArguments.first)) return s;
    if (!handWritten(p.enclosingElement?.enclosingElement)) return s;
    return '$s.${k == 'map' ? 'ToMap' : 'ToSet'}()';
  }

  /// A list parameter that the function grows or shrinks is passed as a pointer to the caller's slice.
  bool byRef(FormalParameterElement p) => mutatedParams.contains(AliasScan.paramKey(p));

  String refArg(Expression e, DartType? t) {
    final x = strip(e);
    if (x is NullLiteral) return 'nil';
    final lv = lvalueTextOrNull(x);
    if (lv != null) return '&$lv';
    return 'rtPtr(${exprAs(e, t)})';
  }

  String argExpr(Expression e, FormalParameterElement p) => exprAs(e, p.type);

  String defaultOf(FormalParameterElement p) {
    final node = defaults[p] ?? defaults[p.baseElement];
    if (node != null) return exprAs(node, p.type);
    final d = p.defaultValueCode;
    if (d == null || d == 'null') return zeroOf(p.type);
    if (d == 'true' || d == 'false') return d;
    if (RegExp(r'^-?\d+$').hasMatch(d)) return isCoreNamed(p.type, 'double') || isCoreNamed(p.type, 'num') ? '$d.0' : d;
    if (RegExp(r'^-?\d+\.\d+$').hasMatch(d)) return d;
    if (d.startsWith("'") || d.startsWith('"')) return quote(d.substring(1, d.length - 1));
    if (d == 'const []') return 'nil';
    if (d == 'const {}') return 'nil';
    final m = RegExp(r'^(\w+)\.(\w+)$').firstMatch(d);
    if (m != null) return '${m[1]}_${m[2]}';
    todo('default-value', d);
    return 'rtTodo[${goType(p.type)}](${quote(d)})';
  }

  // ----------------------------------------------------------- constructors

  String newName(InterfaceElement cls, ConstructorElement c, [InterfaceType? t]) {
    final targs = t == null || cls.typeParameters.isEmpty ? '' : typeArgs(t.typeArguments);
    return '${newBase(cls, c.name)}$targs';
  }

  String initFnName(InterfaceElement cls, String? ctor) {
    final b = typeName(cls.name!);
    final nm = ctor == null || ctor == 'new' || ctor.isEmpty ? '' : '_${ctor.replaceAll(RegExp(r'^_'), '')}';
    return 'init_$b$nm';
  }

  String creation(InstanceCreationExpression e) {
    final c = e.constructorName.element;
    final ty = e.staticType;
    final owner = c?.enclosingElement;
    if (c == null || owner == null || ty is! InterfaceType) return todoExpr('creation ${e.constructorName}', ty);
    if (isCore(owner)) return coreCreation(owner, c, e, '');
    final a = args(e.argumentList, c.formalParameters);
    if (owner is ExtensionTypeElement && isOurs(owner)) {
      final first = e.argumentList.arguments.first;
      final r = exprAs(first is NamedArgument ? first.argumentExpression : first as Expression, owner.representation.type);
      return extNeedsStruct(owner) ? '${goType(ty)}{${field(owner.representation.name!)}: $r}' : '${goType(ty)}($r)';
    }
    if (isOurs(owner)) return '${newName(owner as InterfaceElement, c, ty)}($a)';
    final m = mapped(ty);
    if (m != null) {
      final q = mappedQual(m);
      final base = _clean2(owner.name!);
      final n = c.name == null || c.name == 'new' ? '' : '_${c.name}';
      return '${q}New$base$n($a)';
    }
    missing.putIfAbsent(owner.name!, () => owner.library.uri.toString());
    final n = c.name == null || c.name == 'new' ? '' : '_${c.name}';
    return 'New${_clean2(owner.name!)}$n($a)';
  }

  // ---------------------------------------------------------------- closures

  String functionExpression(FunctionExpression e) {
    final ft = e.staticType;
    final fps = e.parameters?.parameters ?? <FormalParameter>[];
    final params = canonParams<FormalParameter>(fps, (p) => p.isNamed, (p) => p.name?.lexeme ?? '');
    final ps = [for (final p in params) '${paramName(p.declaredFragment!.element)} ${goType(p.declaredFragment?.element.type)}'];
    final rt = ft is FunctionType ? ft.returnType : null;
    final saved = _saveCtx();
    retType = rt;
    final body = funcBody(e.body, rt, e.declaredFragment?.element.formalParameters ?? const []);
    _restoreCtx(saved);
    return 'func(${ps.join(', ')}) ${retStr(rt)} {\n$body}'.replaceAll(RegExp(r'\) +\{\n'), ') {\n');
  }

  String paramName(FormalParameterElement p) {
    if (p.name == null || p.name == '_' || p.name!.isEmpty) return '_';
    return renames[p] ?? local(p.name!);
  }

  List<Object?> _saveCtx() => [retType, generator, generatorVar];
  void _restoreCtx(List<Object?> s) {
    retType = s[0] as DartType?;
    generator = s[1] as bool;
    generatorVar = s[2] as String;
  }
}
