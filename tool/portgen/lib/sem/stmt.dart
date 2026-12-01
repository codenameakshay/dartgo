// Statements, function bodies and the switch family.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

import '../names.dart';
import 'all.dart';

extension SemStmt on Sem {
  String blockInner(Block b) {
    final sb = StringBuffer();
    for (final s in b.statements) {
      sb.write(stmt(s));
    }
    return sb.toString();
  }

  String stmts(Statement s) => s is Block ? blockInner(s) : stmt(s);

  String stmt(Statement s) {
    if (s is Block) return '{\n${blockInner(s)}}\n';
    if (s is ExpressionStatement) return '${exprStatement(s.expression)}\n';
    if (s is VariableDeclarationStatement) return varDecls(s.variables);
    if (s is PatternVariableDeclarationStatement) return patternDecl(s.declaration);
    if (s is ReturnStatement) return returnStmt(s);
    if (s is IfStatement) return ifStmt(s);
    if (s is ForStatement) return forStmt(s);
    if (s is WhileStatement) return 'for ${expr(s.condition)} {\n${stmts(s.body)}}\n'.replaceFirst('for true {', 'for {');
    if (s is DoStatement) {
      final f = fresh('_first');
      return 'for $f := true; $f || ${expr(s.condition)}; $f = false {\n${stmts(s.body)}}\n';
    }
    if (s is BreakStatement) return s.label == null ? 'break\n' : 'break ${s.label!.name}\n';
    if (s is ContinueStatement) return s.label == null ? 'continue\n' : 'continue ${s.label!.name}\n';
    if (s is SwitchStatement) return switchStmt(s);
    if (s is LabeledStatement) {
      final labels = s.labels.map((l) => l.name.lexeme).join(': ');
      return '$labels:\n${stmt(s.statement)}';
    }
    if (s is AssertStatement || s is EmptyStatement) return '';
    if (s is FunctionDeclarationStatement) return localFunction(s.functionDeclaration);
    if (s is YieldStatement) return yieldStmt(s);
    if (s is TryStatement) return tryStmt(s);
    todo('stmt', s.runtimeType.toString());
    return '/*${s.runtimeType}*/\n';
  }

  String yieldStmt(YieldStatement s) {
    final r = generatorVar;
    if (s.star != null) return '$r = append($r, ${seqOf2(s.expression)}...)\n';
    final rt = generatorElem;
    return '$r = append($r, ${exprAs(s.expression, rt)})\n';
  }

  String seqOf2(Expression e) {
    final t = e.staticType;
    final s = expr(e);
    if (t is InterfaceType && isCore(t.element) && t.element.name == 'Set') return '$s.Items()';
    return s;
  }

  DartType? get generatorElem {
    final r = retType;
    return r is InterfaceType && r.typeArguments.isNotEmpty ? r.typeArguments.first : null;
  }

  String tryStmt(TryStatement s) {
    final rt = retType;
    final hasValue = rt != null && rt is! VoidType && !generator;
    final ctx = TryCtx(fresh('_tr'), hasValue ? goType(rt) : null);
    tryStack.add(ctx);
    final text = tryInner(s);
    tryStack.removeLast();
    final decl = StringBuffer();
    if (ctx.used) {
      if (ctx.type != null) decl.write('var ${ctx.name} ${ctx.type}\n');
      decl.write('var ${ctx.name}d bool\n');
    }
    final after = ctx.used ? 'if ${ctx.name}d {\n${returnText(ctx.type != null ? ctx.name : null)}}\n' : '';
    return '$decl$text$after';
  }

  /// A return of [value] (already converted) from the current context; inside a try closure it records the value.
  String returnText(String? value) {
    if (tryStack.isEmpty) return value == null ? 'return\n' : 'return $value\n';
    final c = tryStack.last;
    c.used = true;
    return '${c.type != null && value != null ? '${c.name} = $value\n' : ''}${c.name}d = true\nreturn\n';
  }

  String tryInner(TryStatement s) {
    final b = StringBuffer('func() {\n');
    if (s.finallyBlock != null) b.write('defer func() {\n${blockInner(s.finallyBlock!)}}()\n');
    if (s.catchClauses.isNotEmpty) {
      final r = fresh('_r');
      b.write('defer func() {\nif $r := recover(); $r != nil {\n');
      var first = true;
      for (final c in s.catchClauses) {
        final t = c.exceptionType?.type;
        final cond = t == null || isObjectish(t) ? 'true' : 'rtIs[${goType(t)}]($r)';
        b.write('${first ? '' : '} else '}if $cond {\n');
        first = false;
        final ex = c.exceptionParameter;
        if (ex != null) {
          final el = ex.declaredFragment!.element;
          declared[identityHashCode(el)] = el;
          final n = local(ex.name.lexeme);
          b.write('var $n any = $r\n\u0001${identityHashCode(el)}:$n\u0002');
        }
        final st = c.stackTraceParameter;
        if (st != null) {
          final el = st.declaredFragment!.element;
          declared[identityHashCode(el)] = el;
          final n = local(st.name.lexeme);
          b.write('var $n any = nil\n\u0001${identityHashCode(el)}:$n\u0002');
        }
        caughtErrors.add(r);
        b.write(blockInner(c.body));
        caughtErrors.removeLast();
      }
      b.write('} else {\npanic($r)\n}\n}\n}()\n');
    }
    b.write(blockInner(s.body));
    b.write('}()\n');
    return b.toString();
  }

  String exprStatement(Expression e) {
    if (e is ParenthesizedExpression) return exprStatement(e.expression);
    if (e is AssignmentExpression) return assignmentStmt(e);
    if (e is PostfixExpression) {
      final op = e.operator.lexeme;
      if (op == '++' || op == '--') return incDec(placeOf(e.operand, writeEl: e.writeElement, wt: e.writeType), op);
      if (op == '!') return exprStatement(e.operand);
    }
    if (e is PrefixExpression) {
      final op = e.operator.lexeme;
      if (op == '++' || op == '--') return incDec(placeOf(e.operand, writeEl: e.writeElement, wt: e.writeType), op);
    }
    if (e is PatternAssignment) return patternAssignment(e);
    if (e is ThrowExpression) return 'panic(${throwValue(e.expression)})';
    if (e is RethrowExpression) return 'panic(${caughtErrors.last})';
    if (e is CascadeExpression) {
      final c = fresh('_c');
      final b = StringBuffer('{\n$c := ${expr(e.target)}\n');
      if (e.isNullAware) b.write('if ${tgtNilTest(c, e.target.staticType)} {\n');
      for (final s in e.cascadeSections) {
        b.write('${cascadeSection(s, c, e.target.staticType)}\n');
      }
      if (e.isNullAware) b.write('}\n');
      b.write('_ = $c\n}');
      return b.toString();
    }
    if (e is AwaitExpression) return exprStatement(e.expression);
    final s = expr(e);
    if (s.startsWith(stmtMark)) return s.substring(1);
    if (e is MethodInvocation || e is FunctionExpressionInvocation) {
      final t = e.staticType;
      if (t == null || t is VoidType || s.startsWith('func()') && s.endsWith('}()')) return s;
      return s.startsWith('rt') || s.contains('(') && !s.startsWith('(') ? (isCallLike(s) ? s : '_ = $s') : '_ = $s';
    }
    return '_ = $s';
  }

  /// `(a, b) = f()` stores each field of the record into the assigned variables.
  String patternAssignment(PatternAssignment e) {
    final v = fresh('_p');
    final sb = StringBuffer('$v := ${expr(e.expression)}\n_ = $v\n');
    void assign(DartPattern p, String src) {
      var q = p;
      while (q is ParenthesizedPattern) {
        q = q.pattern;
      }
      if (q is AssignedVariablePattern) {
        final el = q.element;
        if (el is LocalVariableElement || el is FormalParameterElement) {
          usedLocals.add(el!);
          sb.write('${renames[el] ?? local(el.name!)} = $src\n');
        } else {
          todo('pattern-assign', 'target ${q.name.lexeme}');
        }
      } else if (q is RecordPattern) {
        var i = 0;
        for (final f in q.fields) {
          final n = f.name;
          if (n != null) {
            assign(f.pattern, '$src.${capitalize(f.effectiveName ?? '')}');
          } else {
            assign(f.pattern, '$src.F$i');
            i++;
          }
        }
      } else if (q is! WildcardPattern) {
        todo('pattern-assign', q.runtimeType.toString());
      }
    }

    assign(e.pattern, v);
    return sb.toString().trimRight();
  }

  bool isCallLike(String s) => RegExp(r'^[\w.\[\]]+(\[[^\]]*\])?\(').hasMatch(s) && s.endsWith(')') && !s.startsWith('len(') && !s.startsWith('cap(') && !s.startsWith('append(');

  String returnStmt(ReturnStatement s) {
    final e = s.expression;
    if (generator) return 'return $generatorVar\n';
    if (e == null) return returnText(null);
    if (e is ThrowExpression) return 'panic(${throwValue(e.expression)})\n';
    final rt = retType;
    if (rt == null || rt is VoidType) return '${exprStatement(e)}\n${returnText(null)}';
    return returnText(exprAs(e, rt));
  }

  String varDecls(VariableDeclarationList list) {
    final sb = StringBuffer();
    for (final v in list.variables) {
      final el = v.declaredFragment!.element;
      final ty = plainVars.contains(el) ? plainType(el.type) : goType(el.type);
      final name = local(v.name.lexeme);
      final init = v.initializer;
      if (init == null) {
        sb.write('var $name $ty\n');
      } else if (init is ThrowExpression) {
        sb.write('var $name $ty\npanic(${throwValue(init.expression)})\n');
      } else {
        sb.write('var $name $ty = ${exprAs(init, el.type)}\n');
      }
      sb.write('\u0001${identityHashCode(el)}:$name\u0002');
      declared[identityHashCode(el)] = el;
    }
    return sb.toString();
  }

  String resolveUnused(String body) {
    return body.replaceAllMapped(RegExp('\u0001(\\d+):([^\u0002]*)\u0002'), (m) {
      final el = declared[int.parse(m[1]!)];
      if (el != null && usedLocals.contains(el)) return '';
      return '_ = ${m[2]}\n';
    });
  }

  // ------------------------------------------------------------------ if

  String ifStmt(IfStatement s) {
    final cc = s.caseClause;
    if (cc != null) {
      final b = StringBuffer(ifCaseHead(s.expression, cc));
      b.write(stmts(s.thenStatement));
      b.write('}');
      if (s.elseStatement != null) b.write(' else {\n${stmts(s.elseStatement!)}}');
      b.write('\n}\n');
      return b.toString();
    }
    final b = StringBuffer('if ${expr(s.expression)} {\n');
    b.write(stmts(s.thenStatement));
    final el = s.elseStatement;
    if (el != null) {
      if (el is IfStatement && el.caseClause == null) {
        b.write('} else ${ifStmt(el)}');
        return b.toString();
      }
      b.write('} else {\n${stmts(el)}}\n');
    } else {
      b.write('}\n');
    }
    return b.toString();
  }

  /// `{ _s := value; if cond {` plus the binding declarations; the caller closes both blocks.
  String ifCaseHead(Expression value, CaseClause cc) {
    final sv = fresh('_s');
    final vt = value.staticType;
    final gp = cc.guardedPattern;
    final r = compilePattern(gp.pattern, sv, vt);
    var cond = r.cond;
    if (gp.whenClause != null) {
      final g = withBinds(r, () => expr(gp.whenClause!.expression));
      cond = r.conds.isEmpty ? g : '${r.cond} && ($g)';
    }
    return '{\n$sv := ${expr(value)}\n_ = $sv\nif $cond {\n${bindDecls(r)}';
  }

  // ------------------------------------------------------------------ for

  String forStmt(ForStatement s) => forHead(s.forLoopParts, stmts(s.body));

  String forHead(ForLoopParts parts, String body) {
    if (parts is ForPartsWithDeclarations) {
      final vars = parts.variables.variables;
      final names = vars.map((v) => local(v.name.lexeme)).join(', ');
      final inits = vars.map((v) => exprAs(v.initializer!, v.declaredFragment!.element.type)).join(', ');
      final c = parts.condition == null ? '' : expr(parts.condition!);
      final u = parts.updaters.map(exprStatement).join('; ');
      final marks = vars.map((v) => '\u0001${identityHashCode(v.declaredFragment!.element)}:${local(v.name.lexeme)}\u0002').join();
      for (final v in vars) {
        declared[identityHashCode(v.declaredFragment!.element)] = v.declaredFragment!.element;
      }
      return 'for $names := $inits; $c; $u {\n$marks$body}\n';
    }
    if (parts is ForPartsWithExpression) {
      final i = parts.initialization == null ? '' : exprStatement(parts.initialization!);
      final c = parts.condition == null ? '' : expr(parts.condition!);
      final u = parts.updaters.map(exprStatement).join('; ');
      return 'for $i; $c; $u {\n$body}\n';
    }
    if (parts is ForEachPartsWithDeclaration) {
      final el = parts.loopVariable.declaredFragment!.element;
      final n = local(parts.loopVariable.name.lexeme);
      declared[identityHashCode(el)] = el;
      final it = parts.iterable;
      final mark = '\u0001${identityHashCode(el)}:$n\u0002';
      return '${rangeOver(it, n, '_')}{\n$mark$body}\n';
    }
    if (parts is ForEachPartsWithPattern) {
      final it = parts.iterable;
      final tv = fresh('_e');
      final r = compilePattern(parts.pattern, tv, elemType(it.staticType));
      return '${rangeOver(it, tv, '_')}{\n${bindDecls(r)}$body}\n';
    }
    if (parts is ForEachPartsWithIdentifier) {
      final it = parts.iterable;
      final tv = fresh('_e');
      final place = placeForElement(parts.identifier.element, null, parts.identifier, parts.identifier.staticType, implicitThis: true);
      return '${rangeOver(it, tv, '_')}{\n${place.write(tv)}\n$body}\n';
    }
    todo('for', parts.runtimeType.toString());
    return '/*for*/\n';
  }

  DartType? elemType(DartType? t) {
    if (t is InterfaceType) {
      final k = t.element.name;
      if ((k == 'List' || k == 'Iterable' || k == 'Set') && t.typeArguments.isNotEmpty) return t.typeArguments.first;
    }
    return null;
  }

  String rangeOver(Expression it, String v, String idx) {
    final t = it.staticType;
    final s = expr(it);
    if (t is InterfaceType && isCore(t.element) && (t.element.name == 'Set' || t.element.name == 'LinkedHashSet' || t.element.name == 'HashSet')) {
      if (unorderedType(t)) return 'for $v := range $s ';
      return 'for _, $v := range $s.Items() ';
    }
    return 'for $idx, $v := range $s ';
  }

  // ---------------------------------------------------- local declarations

  String localFunction(FunctionDeclaration d) {
    final name = local(d.name.lexeme);
    final fe = d.functionExpression;
    final el = d.declaredFragment!.element;
    final fps = canonParams<FormalParameter>(fe.parameters?.parameters ?? <FormalParameter>[], (p) => p.isNamed, (p) => p.name?.lexeme ?? '');
    final ps = [for (final p in fps) '${paramName(p.declaredFragment!.element)} ${goType(p.declaredFragment?.element.type)}'];
    usedLocals.add(el);
    final saved = [retType, generator, generatorVar];
    retType = el.returnType;
    final body = funcBody(fe.body, el.returnType, el.formalParameters);
    retType = saved[0] as DartType?;
    generator = saved[1] as bool;
    generatorVar = saved[2] as String;
    final ret = retStr(el.returnType);
    return 'var $name func(${ps.join(', ')}) $ret\n$name = func(${ps.join(', ')}) $ret {\n$body}\n_ = $name\n'.replaceAll(RegExp(r'\) +\n'), ')\n');
  }

  /// Body of a function: statements plus a trailing panic when Go cannot see termination.
  String funcBody(FunctionBody body, DartType? returnType, List<FormalParameterElement> params) {
    final isGen = body.isGenerator && !body.isAsynchronous;
    if (body.isAsynchronous) todo('async', 'async body');
    var rt = returnType;
    if (body.isAsynchronous && !body.isGenerator && rt is InterfaceType && rt.typeArguments.isNotEmpty) rt = rt.typeArguments.first;
    final savedRet = retType, savedGen = generator, savedVar = generatorVar;
    final savedTry = tryStack;
    tryStack = [];
    retType = rt;
    generator = isGen;
    if (isGen) generatorVar = fresh('_r');
    final nonVoid = rt != null && rt is! VoidType;
    final sb = StringBuffer();
    if (isGen) sb.write('var $generatorVar ${goType(returnType)}\n');
    if (body is BlockFunctionBody) {
      sb.write(blockInner(body.block));
      if (isGen) {
        sb.write('return $generatorVar\n');
      } else if (nonVoid && !terminates(body.block)) {
        sb.write(goType(rt) == 'any' ? 'return nil\n' : 'panic("unreachable")\n');
      }
    } else if (body is ExpressionFunctionBody) {
      final e = body.expression;
      if (!nonVoid) {
        sb.write('${exprStatement(e)}\n');
      } else if (e is ThrowExpression) {
        sb.write('panic(${throwValue(e.expression)})\n');
      } else {
        sb.write('return ${exprAs(e, rt)}\n');
      }
    } else {
      todo('body', body.runtimeType.toString());
    }
    retType = savedRet;
    generator = savedGen;
    generatorVar = savedVar;
    tryStack = savedTry;
    return sb.toString();
  }

  /// Mirrors Go's terminating statement rule on the Dart statement.
  bool terminates(Statement s) {
    if (s is Block) return s.statements.isNotEmpty && terminates(s.statements.last);
    if (s is ReturnStatement) return true;
    if (s is ExpressionStatement && (s.expression is ThrowExpression || s.expression is RethrowExpression)) return true;
    if (s is IfStatement) {
      return s.elseStatement != null && terminates(s.thenStatement) && terminates(s.elseStatement!);
    }
    if (s is WhileStatement) {
      final c = s.condition;
      return c is BooleanLiteral && c.value && !hasBreak(s.body);
    }
    if (s is ForStatement) {
      final parts = s.forLoopParts;
      if (parts is ForParts && parts.condition == null) return !hasBreak(s.body);
      return false;
    }
    if (s is SwitchStatement) {
      var hasDefault = false;
      for (final m in s.members) {
        if (m is SwitchDefault || m is SwitchPatternCase && m.guardedPattern.pattern is WildcardPattern && (m.guardedPattern.pattern as WildcardPattern).type == null) hasDefault = true;
      }
      if (!hasDefault) return false;
      for (var i = 0; i < s.members.length; i++) {
        final m = s.members[i];
        if (m.statements.isEmpty) {
          if (i == s.members.length - 1) return false;
          continue;
        }
        if (!terminates(m.statements.last) || m.statements.any(hasBreak)) return false;
      }
      return true;
    }
    if (s is LabeledStatement) return terminates(s.statement);
    return false;
  }

  bool hasBreak(Statement s) {
    var found = false;
    s.accept(_BreakFinder(() => found = true));
    return found;
  }

  // ---------------------------------------------------------------- switch

  String switchStmt(SwitchStatement s) {
    final cases = <SwitchCase>[];
    var pendingPats = <GuardedPattern>[];
    var pendingDefault = false;
    for (final m in s.members) {
      if (m is SwitchPatternCase) {
        pendingPats.add(m.guardedPattern);
      } else if (m is SwitchDefault) {
        pendingDefault = true;
      }
      if (m.statements.isEmpty && !identical(m, s.members.last)) continue;
      cases.add(SwitchCase(pendingPats, pendingDefault, m.statements, null));
      pendingPats = [];
      pendingDefault = false;
    }
    return switchLike(s.expression, cases, isExpr: false, resultType: null);
  }

  String switchExpression(SwitchExpression e) {
    final cases = <SwitchCase>[];
    for (final c in e.cases) {
      final wild = c.guardedPattern.pattern is WildcardPattern && (c.guardedPattern.pattern as WildcardPattern).type == null && c.guardedPattern.whenClause == null;
      cases.add(SwitchCase(wild ? [] : [c.guardedPattern], wild, const [], c.expression));
    }
    final t = e.staticType;
    return switchLike(e.expression, cases, isExpr: true, resultType: t);
  }

  String switchLike(Expression scrut, List<SwitchCase> cases, {required bool isExpr, required DartType? resultType}) {
    final vt = scrut.staticType;
    final head = isExpr ? 'func() ${goType(resultType)} {\n' : '';
    final sv = fresh('_s');
    final b = StringBuffer();
    String body(SwitchCase c, String pre) {
      if (isExpr) return '${pre}return ${exprAs(c.expression!, resultType)}\n';
      final x = StringBuffer(pre);
      for (final st in c.stmts) {
        x.write(stmt(st));
      }
      return x.toString();
    }

    final onlyConst = cases.every((c) => c.pats.every((p) => isConstOnly(p.pattern) && p.whenClause == null));
    final simpleValue = vt != null && (isPrim(vt) && !isNullable(vt) || vt is InterfaceType && vt.element is EnumElement && !isNullable(vt));
    if (onlyConst && simpleValue && cases.any((c) => c.pats.isNotEmpty)) {
      b.write('switch ${expr(scrut)} {\n');
      for (final c in cases) {
        if (c.isDefault && c.pats.isEmpty) {
          b.write('default:\n${body(c, '')}');
          continue;
        }
        final vals = <String>[for (final p in c.pats) ...constValues(p.pattern, vt)];
        b.write('case ${vals.join(', ')}:\n${body(c, '')}');
        if (c.isDefault) b.write('default:\n');
      }
      b.write('}\n');
      return isExpr ? '$head$b${cases.any((c) => c.isDefault && c.pats.isEmpty) ? '' : 'panic("unreachable")\n'}}()' : b.toString();
    }
    if (typeSwitchOk(cases, vt)) {
      b.write('switch tsv := any(${expr(scrut)}).(type) {\n');
      for (final c in cases) {
        if (c.pats.isEmpty) {
          b.write('default:\n_ = tsv\n${body(c, '')}');
          continue;
        }
        final tys = <String>[];
        PatRes? r;
        for (final p in c.pats) {
          final pat = unparen(p.pattern);
          final t = patternType(pat);
          tys.add(t == null ? 'nil' : (isNullType(t) ? 'nil' : goType(t)));
          if (c.pats.length == 1 && t != null) r = compilePattern(pat, 'tsv', t, skipTest: true);
        }
        b.write('case ${tys.join(', ')}:\n_ = tsv\n');
        b.write(body(c, r == null ? '' : bindDecls(r)));
      }
      b.write('}\n');
      return isExpr ? '$head$b${cases.any((c) => c.pats.isEmpty) ? '' : 'panic("unreachable")\n'}}()' : b.toString();
    }
    b.write('$sv := ${expr(scrut)}\n_ = $sv\nswitch {\n');
    var hasDefault = false;
    for (final c in cases) {
      if (c.isDefault && c.pats.isEmpty) {
        hasDefault = true;
        b.write('default:\n${body(c, '')}');
        continue;
      }
      final conds = <String>[];
      PatRes? only;
      for (final p in c.pats) {
        final r = compilePattern(p.pattern, sv, vt);
        var cond = r.cond;
        if (p.whenClause != null) {
          final g = withBinds(r, () => expr(p.whenClause!.expression));
          cond = r.conds.isEmpty ? g : '${r.cond} && ($g)';
        }
        conds.add(c.pats.length > 1 ? '($cond)' : cond);
        if (c.pats.length == 1) only = r;
      }
      if (c.isDefault) {
        hasDefault = true;
      }
      b.write('case ${conds.join(' || ')}:\n${body(c, only == null ? '' : bindDecls(only))}');
      if (c.isDefault) b.write('default:\n');
    }
    b.write('}\n');
    if (isExpr) return '$head$sv := ${expr(scrut)}\n_ = $sv\n${b.toString().substring(b.toString().indexOf('switch {'))}${hasDefault ? '' : 'panic("unreachable")\n'}}()'.replaceFirst('$head$sv := ${expr(scrut)}\n_ = $sv\n', '$head$sv := ${expr(scrut)}\n_ = $sv\n');
    return '{\n$b}\n';
  }

  DartPattern unparen(DartPattern p) {
    var x = p;
    while (x is ParenthesizedPattern) {
      x = x.pattern;
    }
    return x;
  }

  bool isConstOnly(DartPattern p) {
    p = unparen(p);
    if (p is ConstantPattern) return true;
    if (p is LogicalOrPattern) return isConstOnly(p.leftOperand) && isConstOnly(p.rightOperand);
    return false;
  }

  List<String> constValues(DartPattern p, DartType? vt) {
    p = unparen(p);
    if (p is ConstantPattern) return [exprAs(p.expression, vt)];
    if (p is LogicalOrPattern) return [...constValues(p.leftOperand, vt), ...constValues(p.rightOperand, vt)];
    return ['/*pattern*/nil'];
  }

  DartType? patternType(DartPattern p) {
    if (p is ObjectPattern) return p.type.type;
    if (p is DeclaredVariablePattern) return p.type?.type ?? p.declaredFragment?.element.type;
    if (p is WildcardPattern) return p.type?.type;
    if (p is ConstantPattern && unparenE(p.expression) is NullLiteral) return null;
    return null;
  }

  Expression unparenE(Expression e) {
    var x = e;
    while (x is ParenthesizedExpression) {
      x = x.expression;
    }
    return x;
  }

  bool typeSwitchOk(List<SwitchCase> cases, DartType? vt) {
    if (vt == null || vt is! InterfaceType && vt is! DynamicType) return false;
    if (vt is InterfaceType && (isPrim(vt) || vt.element is EnumElement || mapped(vt)?.value == true)) return false;
    var any = false;
    for (final c in cases) {
      if (c.pats.isEmpty) continue;
      if (c.pats.length > 1 && !c.pats.every((p) => unparen(p.pattern) is ObjectPattern && (unparen(p.pattern) as ObjectPattern).fields.isEmpty)) return false;
      for (final p in c.pats) {
        if (p.whenClause != null) return false;
        final pat = unparen(p.pattern);
        if (pat is ObjectPattern) {
          final t = pat.type.type;
          if (t is! InterfaceType || ptrRepr(t) || isPrim(t) || t.element is EnumElement) return false;
          for (final f in pat.fields) {
            final fp = unparen(f.pattern);
            if (!(fp is DeclaredVariablePattern && fp.type == null || fp is WildcardPattern && fp.type == null)) return false;
          }
          any = true;
        } else if (pat is DeclaredVariablePattern && pat.type != null) {
          final t = pat.type!.type;
          if (t is! InterfaceType || isPrim(t) || t.element is EnumElement || ptrRepr(t)) return false;
          any = true;
        } else if (pat is WildcardPattern && pat.type != null) {
          final t = pat.type!.type;
          if (t is! InterfaceType || isPrim(t) || t.element is EnumElement || ptrRepr(t)) return false;
          any = true;
        } else {
          return false;
        }
      }
    }
    return any;
  }
}

class SwitchCase {
  final List<GuardedPattern> pats;
  final bool isDefault;
  final List<Statement> stmts;
  final Expression? expression;
  SwitchCase(this.pats, this.isDefault, this.stmts, this.expression);
}

/// Finds a break that leaves the statement it is run on.
class _BreakFinder extends RecursiveAstVisitor<void> {
  final void Function() onFound;
  int depth = 0;
  _BreakFinder(this.onFound);

  void nested(void Function() f) {
    depth++;
    f();
    depth--;
  }

  @override
  void visitBreakStatement(BreakStatement node) {
    if (node.label != null || depth == 0) onFound();
  }

  @override
  void visitForStatement(ForStatement node) => nested(() => super.visitForStatement(node));
  @override
  void visitWhileStatement(WhileStatement node) => nested(() => super.visitWhileStatement(node));
  @override
  void visitDoStatement(DoStatement node) => nested(() => super.visitDoStatement(node));
  @override
  void visitSwitchStatement(SwitchStatement node) => nested(() => super.visitSwitchStatement(node));
  @override
  void visitFunctionExpression(FunctionExpression node) {}
}
