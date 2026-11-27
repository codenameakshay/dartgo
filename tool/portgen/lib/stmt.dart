// Statement emission.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

import 'emit.dart';
import 'names.dart';

extension StmtEmit on Emitter {
  /// Statements of a block, without braces.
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
    if (s is ReturnStatement) return returnStmt(s);
    if (s is IfStatement) return ifStmt(s);
    if (s is ForStatement) return forStmt(s);
    if (s is WhileStatement) {
      return 'for ${cond(s.condition)} {\n${stmts(s.body)}}\n'.replaceFirst('for true {', 'for {');
    }
    if (s is DoStatement) {
      return 'for _first := true; _first || ${cond(s.condition)}; _first = false {\n${stmts(s.body)}}\n';
    }
    if (s is BreakStatement) return s.label == null ? 'break\n' : 'break ${s.label!.name}\n';
    if (s is ContinueStatement) return s.label == null ? 'continue\n' : 'continue ${s.label!.name}\n';
    if (s is SwitchStatement) return switchStmt(s);
    if (s is LabeledStatement) {
      final labels = s.labels.map((l) => l.name.lexeme).join(': ');
      return '$labels:\n${stmt(s.statement)}';
    }
    if (s is AssertStatement) return '';
    if (s is EmptyStatement) return '';
    if (s is FunctionDeclarationStatement) return localFunction(s.functionDeclaration);
    if (s is YieldStatement) {
      todo('yield');
      return '/*yield*/\n';
    }
    todo('stmt ${s.runtimeType}');
    return '/*${s.runtimeType}*/\n';
  }

  String cond(Expression e) => expr(e);

  String exprStatement(Expression e) {
    if (e is ParenthesizedExpression) return exprStatement(e.expression);
    if (e is AssignmentExpression) return assignmentStmt(e);
    if (e is PostfixExpression) {
      final op = e.operator.lexeme;
      if (op == '++' || op == '--') return '${lhsWrite(e.operand, e.readElement, e.writeElement)}$op';
      if (op == '!') return exprStatement(e.operand);
    }
    if (e is PrefixExpression) {
      final op = e.operator.lexeme;
      if (op == '++' || op == '--') return '${lhsWrite(e.operand, e.readElement, e.writeElement)}$op';
    }
    if (e is BinaryExpression && const {'==', '!=', '<', '>', '<=', '>='}.contains(e.operator.lexeme)) return '_ = ${expr(e)}';
    if (e is ThrowExpression) return throwStmt(e);
    if (e is CascadeExpression) {
      final saved = recv;
      final b = StringBuffer('{\n_c := ${expr(e.target)}\n');
      for (final s in e.cascadeSections) {
        b.write('${stripStmt(cascadeSection(s, '_c'))}\n');
      }
      b.write('_ = _c\n}');
      recv = saved;
      return b.toString();
    }
    final s = expr(e);
    return stripStmt(s);
  }

  String stripStmt(String s) => s.startsWith('/*stmt*/ ') ? s.substring(9) : s;

  String returnStmt(ReturnStatement s) {
    final e = s.expression;
    if (e == null) return 'return\n';
    if (e is ThrowExpression) return '${throwStmt(e)}\n';
    final rt = retType;
    var v = exprAs(e, rt);
    if (rt is InterfaceType && isNullable(rt) && origin(rt.element) == Origin.core) {
      final n = rt.element.name;
      final st = e.staticType;
      if ((n == 'String' || n == 'int' || n == 'bool') && e is! NullLiteral && !(st is InterfaceType && isNullable(st))) {
        v = 'ptr($v)';
      }
    }
    return 'return $v\n';
  }

  String varDecls(VariableDeclarationList list) {
    final sb = StringBuffer();
    for (final v in list.variables) {
      final el = v.declaredFragment!.element;
      final ty = type(el.type);
      var name = localName(v.name.lexeme);
      if (builderMode && curParams.contains(name)) {
        name = '${name}_local';
        renames[el] = name;
      }
      final init = v.initializer;
      if (init == null) {
        sb.write('var $name $ty\n');
      } else if (init is ThrowExpression) {
        sb.write('var $name $ty\n${throwStmt(init)}\n');
      } else {
        sb.write('var $name $ty = ${valueFor(init, el.type)}\n');
      }
      sb.write('\u0001${identityHashCode(el)}:$name\u0002');
      declared[identityHashCode(el)] = el;
    }
    return sb.toString();
  }

  /// Expression converted for assignment to a variable of Dart type [target].
  String valueFor(Expression init, DartType target) => wrapFor(exprAs(init, target), init.staticType, target);

  String wrapFor(String s, DartType? from, DartType target) {
    final st = from;
    final init = null;
    if (target is InterfaceType && isNullable(target) && origin(target.element) == Origin.core) {
      final n = target.element.name;
      if ((n == 'String' || n == 'int' || n == 'bool') && s != 'nil' && st != null && !(st is InterfaceType && (isNullable(st) || st.element.name == 'Null'))) {
        return 'ptr($s)';
      }
    }
    return s;
  }

  String ifStmt(IfStatement s) {
    final b = StringBuffer();
    final cc = s.caseClause;
    final pat = cc?.guardedPattern.pattern;
    if (cc != null && pat is NullCheckPattern && pat.pattern is DeclaredVariablePattern && cc.guardedPattern.whenClause == null) {
      final v = pat.pattern as DeclaredVariablePattern;
      final name = localName(v.name.lexeme);
      final el = v.declaredFragment!.element;
      declared[identityHashCode(el)] = el;
      b.write('if $name := ${expr(s.expression)}; $name != nil {\n\u0001${identityHashCode(el)}:$name\u0002');
    } else if (cc != null) {
      todo('if-case ${s}');
      b.write('/* if-case */ if true {\n');
    } else {
      b.write('if ${cond(s.expression)} {\n');
    }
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

  String forStmt(ForStatement s) {
    final parts = s.forLoopParts;
    if (parts is ForPartsWithDeclarations) {
      final vars = parts.variables.variables;
      final names = vars.map((v) => localName(v.name.lexeme)).join(', ');
      final inits = vars.map((v) => valueFor(v.initializer!, v.declaredFragment!.element.type)).join(', ');
      final c = parts.condition == null ? '' : cond(parts.condition!);
      final u = parts.updaters.map((e) => exprStatement(e)).join('; ');
      final marks = vars.map((v) => '\u0001${identityHashCode(v.declaredFragment!.element)}:${localName(v.name.lexeme)}\u0002').join();
      for (final v in vars) {
        declared[identityHashCode(v.declaredFragment!.element)] = v.declaredFragment!.element;
      }
      return 'for $names := $inits; $c; $u {\n$marks${stmts(s.body)}}\n';
    }
    if (parts is ForPartsWithExpression) {
      final i = parts.initialization == null ? '' : exprStatement(parts.initialization!);
      final c = parts.condition == null ? '' : cond(parts.condition!);
      final u = parts.updaters.map((e) => exprStatement(e)).join('; ');
      return 'for $i; $c; $u {\n${stmts(s.body)}}\n';
    }
    if (parts is ForEachPartsWithDeclaration) {
      final el = parts.loopVariable.declaredFragment!.element;
      final n = localName(parts.loopVariable.name.lexeme);
      declared[identityHashCode(el)] = el;
      final it = parts.iterable;
      final its = type(it.staticType);
      final mark = '\u0001${identityHashCode(el)}:$n\u0002';
      if (its.startsWith('map[')) {
        return 'for $n := range ${expr(it)} {\n$mark${stmts(s.body)}}\n';
      }
      if (its.startsWith('*ast.NodeList')) {
        return 'for _, $n := range ${expr(it)}.Slice() {\n$mark${stmts(s.body)}}\n';
      }
      return 'for _, $n := range ${expr(it)} {\n$mark${stmts(s.body)}}\n';
    }
    todo('for ${parts.runtimeType}');
    return '/*for*/\n';
  }

  String switchStmt(SwitchStatement s) {
    if (builderMode && s.members.any((m) => m is SwitchPatternCase && (m.guardedPattern.pattern is ObjectPattern || m.guardedPattern.pattern is DeclaredVariablePattern))) {
      final b = StringBuffer('switch tsv := any(${expr(s.expression)}).(type) {\n');
      for (final m in s.members) {
        final binds = <String>[];
        if (m is SwitchPatternCase) {
          final pat = m.guardedPattern.pattern;
          if (pat is ObjectPattern) {
            b.write('case ${type(pat.type.type)}:\n');
            for (final f in pat.fields) {
              final p = f.pattern;
              if (p is DeclaredVariablePattern) {
                final String fname = f.name?.name?.lexeme ?? p.name.lexeme;
                final owner = pat.type.type is InterfaceType ? model.of((pat.type.type as InterfaceType).element) : null;
                final access = owner != null ? fieldAccess(owner, fname, 'tsv') : 'tsv.${capitalize(fname)}';
                binds.add('${localName(p.name.lexeme)} := $access\n_ = ${localName(p.name.lexeme)}\n');
              } else {
                todo('object pattern field ${p.runtimeType}');
              }
            }
          } else if (pat is DeclaredVariablePattern) {
            b.write('case ${type(pat.type?.type ?? pat.declaredFragment?.element.type)}:\n');
            binds.add('${localName(pat.name.lexeme)} := tsv\n_ = ${localName(pat.name.lexeme)}\n');
          } else {
            todo('type switch pattern ${pat.runtimeType}');
            b.write('case nil:\n');
          }
        } else {
          b.write('default:\n');
        }
        b.write('_ = tsv\n');
        for (final x in binds) {
          b.write(x);
        }
        for (final st in m.statements) {
          b.write(stmt(st));
        }
      }
      b.write('}\n');
      return b.toString();
    }
    final b = StringBuffer('switch ${expr(s.expression)} {\n');
    final members = s.members;
    var pending = <String>[];
    var hasDefault = false;
    for (var i = 0; i < members.length; i++) {
      final m = members[i];
      final labels = m.labels.map((l) => l.name.lexeme).toList();
      if (labels.isNotEmpty) todo('switch label ${labels}');
      if (m is SwitchPatternCase) {
        pending.addAll(patternCases(m.guardedPattern));
      } else if (m is SwitchDefault) {
        hasDefault = true;
        pending.add('default');
      } else {
        todo('switch member ${m.runtimeType}');
      }
      if (m.statements.isEmpty && i < members.length - 1) continue;
      final head = pending.contains('default') ? 'default' : 'case ${pending.join(', ')}';
      b.write('$head:\n');
      for (final st in m.statements) {
        b.write(stmt(st));
      }
      pending = [];
    }
    b.write('}\n');
    return b.toString();
  }

  List<String> patternCases(GuardedPattern gp) {
    return patternValues(gp.pattern);
  }

  List<String> patternValues(DartPattern p) {
    if (p is ConstantPattern) return [expr(p.expression)];
    if (p is LogicalOrPattern) return [...patternValues(p.leftOperand), ...patternValues(p.rightOperand)];
    if (p is ParenthesizedPattern) return patternValues(p.pattern);
    todo('pattern ${p.runtimeType}');
    return ['/*pattern*/nil'];
  }

  String localFunction(FunctionDeclaration d) {
    final name = localName(d.name.lexeme);
    final fe = d.functionExpression;
    final el = d.declaredFragment!.element;
    final ps = [for (final p in canonParams<FormalParameter>(fe.parameters?.parameters ?? <FormalParameter>[], (p) => p.isNamed, (p) => p.name?.lexeme ?? '')) '${localName(p.name?.lexeme ?? '_')} ${type(p.declaredFragment?.element.type)}'];
    final ret = type(el.returnType);
    final savedRet = retType;
    retType = el.returnType;
    final body = funcBodyStr(fe.body, el.returnType);
    retType = savedRet;
    return 'var $name func(${ps.join(', ')}) $ret\n$name = func(${ps.join(', ')}) $ret {\n$body}\n_ = $name\n';
  }

  /// Body of a function: statements plus a trailing panic when Go cannot see termination.
  String funcBodyStr(FunctionBody body, DartType? returnType) {
    final nonVoid = returnType != null && returnType is! VoidType;
    final sb = StringBuffer();
    if (body is BlockFunctionBody) {
      sb.write(blockInner(body.block));
      if (nonVoid && !terminates(body.block)) sb.write('panic("unreachable")\n');
    } else if (body is ExpressionFunctionBody) {
      final e = body.expression;
      if (!nonVoid) {
        sb.write('${exprStatement(e)}\n');
      } else if (e is ThrowExpression) {
        sb.write('${throwStmt(e)}\n');
      } else {
        final rt = returnType;
        var v = exprAs(e, rt);
        if (rt is InterfaceType && isNullable(rt) && origin(rt.element) == Origin.core) {
          final n = rt.element.name;
          final st = e.staticType;
          if ((n == 'String' || n == 'int' || n == 'bool') && e is! NullLiteral && !(st is InterfaceType && isNullable(st))) {
            v = 'ptr($v)';
          }
        }
        sb.write('return $v\n');
      }
    }
    return sb.toString();
  }

  /// Mirrors Go's terminating statement rule on the Dart statement.
  bool terminates(Statement s) {
    if (s is Block) return s.statements.isNotEmpty && terminates(s.statements.last);
    if (s is ReturnStatement) return true;
    if (s is ExpressionStatement && s.expression is ThrowExpression) return true;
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
        if (m is SwitchDefault) hasDefault = true;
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
}

/// Finds a break that leaves the statement it is run on: an unlabeled break
/// outside nested loops and switches, or any labeled break.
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
