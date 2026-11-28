// Patterns: a matched value becomes a Go condition plus the bindings it declares.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/nullability_suffix.dart';
import 'package:analyzer/dart/element/type.dart';
import 'package:analyzer/src/dart/element/type.dart' show TypeImpl;

import '../names.dart';
import 'all.dart';

class PatBind {
  final Element el;
  final String name;
  final String expr;
  final DartType? type;
  PatBind(this.el, this.name, this.expr, this.type);
}

class PatRes {
  final List<String> conds = [];
  final List<PatBind> binds = [];
  String get cond => conds.isEmpty ? 'true' : conds.join(' && ');
}

extension SemPattern on Sem {
  /// The value [v] of Dart type [vt] matched against [p].
  PatRes compilePattern(DartPattern p, String v, DartType? vt, {bool skipTest = false}) {
    final r = PatRes();
    pat(p, v, vt, r, skipTest);
    return r;
  }

  String bindDecls(PatRes r) {
    final sb = StringBuffer();
    for (final b in r.binds) {
      declared[identityHashCode(b.el)] = b.el;
      sb.write('var ${b.name} ${goType(b.type)} = ${b.expr}\n\u0001${identityHashCode(b.el)}:${b.name}\u0002');
    }
    return sb.toString();
  }

  /// Runs [f] with the bound variables replaced by the expressions that read them.
  String withBinds(PatRes r, String Function() f) {
    final before = {...usedLocals};
    for (final b in r.binds) {
      renames[b.el] = b.expr;
    }
    final s = f();
    for (final b in r.binds) {
      renames.remove(b.el);
    }
    usedLocals = before;
    return s;
  }

  /// Casts [v] of Dart type [from] to [to] when their Go types differ.
  String view(String v, DartType? from, DartType? to) {
    if (to == null || from == null) return v;
    if (goType(from) == goType(to)) return v;
    if (ptrRepr(from) && !ptrRepr(to) && !isNullable(to)) return '(*$v)';
    return castTo(v, from, to);
  }

  void pat(DartPattern p, String v, DartType? vt, PatRes r, bool skipTest) {
    if (p is ParenthesizedPattern) return pat(p.pattern, v, vt, r, skipTest);
    if (p is WildcardPattern) {
      final t = p.type?.type;
      if (t != null && !skipTest && !subsumes(t, vt)) r.conds.add(typeTest(v, vt, t));
      return;
    }
    if (p is DeclaredVariablePattern) {
      final el = p.declaredFragment!.element;
      final t = p.type?.type;
      if (t != null && !skipTest && !subsumes(t, vt)) r.conds.add(typeTest(v, vt, t));
      final cast = t != null ? view(v, vt, t) : v;
      r.binds.add(PatBind(el, local(p.name.lexeme), adaptBind(cast, t ?? vt, el.type), el.type));
      return;
    }
    if (p is AssignedVariablePattern) {
      todo('pattern', 'assigned variable');
      return;
    }
    if (p is ConstantPattern) {
      final x = unparenE(p.expression);
      if (x is NullLiteral) {
        r.conds.add('${vt is TypeParameterType ? 'any($v)' : v} == nil');
        return;
      }
      final ct = p.expression.staticType;
      if (vt != null && ptrRepr(vt)) {
        r.conds.add('rtPtrEq(${exprAs(p.expression, ct)}, $v)'.replaceFirst('rtPtrEq(', 'rtPtrEq('));
        return;
      }
      if (hasCustomEquality(vt)) {
        r.conds.add('rtEquals($v, ${expr(p.expression)})');
        return;
      }
      r.conds.add('$v == ${exprAs(p.expression, vt is DynamicType ? ct : vt)}');
      return;
    }
    if (p is RelationalPattern) {
      r.conds.add('$v ${p.operator.lexeme} ${expr(p.operand)}');
      return;
    }
    if (p is LogicalOrPattern) {
      final a = PatRes(), b = PatRes();
      pat(p.leftOperand, v, vt, a, skipTest);
      pat(p.rightOperand, v, vt, b, skipTest);
      if (a.binds.isNotEmpty || b.binds.isNotEmpty) {
        // Both branches bind the same names: the binding reads from whichever branch matched.
        if (a.binds.length == b.binds.length) {
          for (var i = 0; i < a.binds.length; i++) {
            final x = a.binds[i], y = b.binds[i];
            if (x.expr == y.expr) {
              r.binds.add(x);
            } else {
              r.binds.add(PatBind(x.el, x.name, 'func() ${goType(x.type)} { if ${a.cond} { return ${x.expr} }; return ${y.expr} }()', x.type));
            }
          }
        } else {
          todo('pattern', 'or-pattern with bindings');
        }
      }
      r.conds.add('(${a.cond} || ${b.cond})');
      return;
    }
    if (p is LogicalAndPattern) {
      pat(p.leftOperand, v, vt, r, skipTest);
      pat(p.rightOperand, v, vt, r, skipTest);
      return;
    }
    if (p is NullCheckPattern) {
      final nv = vt;
      r.conds.add('${nv is TypeParameterType ? 'any($v)' : v} != nil');
      final inner = ptrRepr(vt) ? '(*$v)' : v;
      pat(p.pattern, inner, vt == null ? null : strip(vt), r, skipTest);
      return;
    }
    if (p is NullAssertPattern) {
      final inner = ptrRepr(vt) ? '(*$v)' : v;
      pat(p.pattern, inner, vt == null ? null : strip(vt), r, skipTest);
      return;
    }
    if (p is CastPattern) {
      final t = p.type.type;
      pat(p.pattern, view(v, vt, t), t, r, true);
      return;
    }
    if (p is ObjectPattern) return objectPattern(p, v, vt, r, skipTest);
    if (p is RecordPattern) return recordPattern(p, v, vt, r);
    if (p is ListPattern) return listPattern(p, v, vt, r);
    if (p is MapPattern) return mapPattern(p, v, vt, r);
    todo('pattern', p.runtimeType.toString());
  }

  DartType strip(DartType t) => t is TypeImpl ? t.withNullability(NullabilitySuffix.none) : t;

  bool subsumes(DartType t, DartType? vt) {
    if (vt == null) return false;
    if (isNullable(vt) && !isNullable(t)) return false;
    return goType(t) == goType(vt) && t is! DynamicType;
  }

  String adaptBind(String v, DartType? from, DartType? to) {
    if (from == null || to == null) return v;
    if (ptrRepr(to) && !ptrRepr(from)) return 'rtPtr($v)';
    if (!ptrRepr(to) && ptrRepr(from) && !isNullable(to)) return v.startsWith('(*') ? v : '(*$v)';
    return v;
  }

  void objectPattern(ObjectPattern p, String v, DartType? vt, PatRes r, bool skipTest) {
    final t = p.type.type;
    if (t != null && !skipTest && !subsumes(t, vt)) r.conds.add(typeTest(v, vt, t));
    final cv = t == null ? v : view(v, vt, t);
    for (final f in p.fields) {
      final eff = f.effectiveName;
      final el = f.element;
      final ft = el is PropertyAccessorElement ? el.returnType : el is MethodElement ? el.returnType : null;
      final access = fieldAccessPattern(cv, t, el, eff, ft);
      pat(f.pattern, access, ft, r, false);
    }
  }

  String fieldAccessPattern(String cv, DartType? t, Element? el, String? name, [DartType? actual]) {
    if (el == null) {
      todo('pattern', 'unresolved field $name');
      return '$cv.${member(name ?? '_')}()';
    }
    return memberRead(cv, el, name ?? el.name!, t, actual: actual);
  }

  void recordPattern(RecordPattern p, String v, DartType? vt, PatRes r) {
    var i = 0;
    for (final f in p.fields) {
      final n = f.name;
      String access;
      DartType? ft;
      if (n != null) {
        final nm = f.effectiveName ?? '';
        access = '$v.${capitalize(nm)}';
        if (vt is RecordType) ft = vt.namedFields.where((x) => x.name == nm).firstOrNull?.type;
      } else {
        access = '$v.F$i';
        if (vt is RecordType && i < vt.positionalFields.length) ft = vt.positionalFields[i].type;
        i++;
      }
      pat(f.pattern, access, ft, r, false);
    }
  }

  void listPattern(ListPattern p, String v, DartType? vt, PatRes r) {
    final et = vt is InterfaceType && vt.typeArguments.isNotEmpty ? vt.typeArguments.first : null;
    final elems = p.elements;
    final restAt = elems.indexWhere((e) => e is RestPatternElement);
    final fixed = elems.where((e) => e is! RestPatternElement).length;
    r.conds.add(restAt < 0 ? 'len($v) == $fixed' : 'len($v) >= $fixed');
    for (var i = 0; i < elems.length; i++) {
      final e = elems[i];
      if (e is RestPatternElement) {
        final sub = e.pattern;
        if (sub != null) {
          final after = elems.length - i - 1;
          pat(sub, '$v[$i:len($v)-$after]', vt, r, false);
        }
        continue;
      }
      final idx = restAt >= 0 && i > restAt ? 'len($v)-${elems.length - i}' : '$i';
      pat(e as DartPattern, '$v[$idx]', et, r, false);
    }
  }

  void mapPattern(MapPattern p, String v, DartType? vt, PatRes r) {
    final kt = vt is InterfaceType && vt.typeArguments.length > 1 ? vt.typeArguments[0] : null;
    final vv = vt is InterfaceType && vt.typeArguments.length > 1 ? vt.typeArguments[1] : null;
    for (final e in p.elements) {
      if (e is MapPatternEntry) {
        final k = exprAs(e.key, kt);
        r.conds.add('rtHasKey($v, $k)');
        pat(e.value, '$v[$k]', vv, r, false);
      }
    }
  }

  /// `var (a, b) = e;` and `final Foo(:x) = e;`.
  String patternDecl(PatternVariableDeclaration d) {
    final tv = fresh('_d');
    final e = d.expression;
    final r = compilePattern(d.pattern, tv, e.staticType);
    return '$tv := ${expr(e)}\n_ = $tv\n${bindDecls(r)}';
  }
}
