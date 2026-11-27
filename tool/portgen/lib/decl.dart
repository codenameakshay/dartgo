// Declaration emission: classes, enums, functions, variables.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

import 'emit.dart';
import 'model.dart';
import 'names.dart';
import 'stmt.dart';

/// Output of one Dart class: a list of named chunks so the caller can split files.
class Chunk {
  final String name;
  final String text;
  Chunk(this.name, this.text);
}

extension DeclEmit on Emitter {
  String resolveUnused(String body) {
    return body.replaceAllMapped(RegExp('\u0001(\\d+):([^\u0002]*)\u0002'), (m) {
      final el = declared[int.parse(m[1]!)];
      if (el != null && usedLocals.contains(el)) return '';
      return '_ = ${m[2]}\n';
    });
  }

  String paramList(FormalParameterList? list) {
    if (list == null) return '';
    final out = <String>[];
    for (final el in canonEl([for (final p in list.parameters) p.declaredFragment!.element])) {
      out.add('${localName(el.name ?? '_')} ${type(el.type)}');
    }
    return out.join(', ');
  }

  String paramListFromElement(ExecutableElement e) {
    return [for (final p in canonEl(e.formalParameters)) '${localName(p.name ?? '_')} ${type(p.type)}'].join(', ');
  }

  String generalName(ClassInfo ci) => ci.structName;

  // ----------------------------------------------------------------- enums

  List<Chunk> emitEnum(EnumDeclaration d) {
    final el = d.declaredFragment!.element;
    final name = ClassInfo.goTypeName(el.name!);
    final body = d.body as BlockEnumBody;
    final consts = body.constants.map((c) => c.name.lexeme).toList();
    final b = StringBuffer();
    b.write('type $name int\n\nconst (\n');
    for (var i = 0; i < consts.length; i++) {
      b.write('\t$name${capitalize(consts[i])}${i == 0 ? ' $name = iota' : ''}\n');
    }
    b.write(')\n\n');
    b.write('var ${lower(name)}Names = [...]string{${consts.map(quote).join(', ')}}\n\n');
    b.write('var ${name}Values = []$name{${consts.map((c) => '$name${capitalize(c)}').join(', ')}}\n\n');
    b.write('func (this $name) Name() string { return ${lower(name)}Names[this] }\n\n');
    b.write('func (this $name) Index() int { return int(this) }\n\n');
    b.write('func (this $name) String() string { return "$name." + ${lower(name)}Names[this] }\n\n');
    final saved = cls;
    cls = null;
    final fieldNames = <String>[];
    final fieldTypes = <String, DartType>{};
    final ctorParams = <String>[];
    for (final m in body.members) {
      if (m is FieldDeclaration && !m.isStatic) {
        for (final v in m.fields.variables) {
          fieldNames.add(v.name.lexeme);
          fieldTypes[v.name.lexeme] = v.declaredFragment!.element.type;
        }
      } else if (m is ConstructorDeclaration) {
        for (final p in m.parameters.parameters) {
          ctorParams.add(p.name!.lexeme);
        }
      }
    }
    for (final f in fieldNames) {
      final rows = <String>[];
      for (final c in body.constants) {
        final a = c.arguments?.argumentList.arguments ?? [];
        var val = 'nil';
        for (final x in a) {
          if (x is NamedArgument && x.name.lexeme == f) val = expr(x.argumentExpression);
        }
        if (a.isNotEmpty && a.first is! NamedArgument) {
          final i = ctorParams.indexOf(f);
          if (i >= 0 && i < a.length) val = expr(a[i] as Expression);
        }
        rows.add(val);
      }
      b.write('var ${lower(name)}${capitalize(f)} = [...]${type(fieldTypes[f])}{${rows.join(', ')}}\n\n');
      b.write('func (this $name) ${memberGoName(f)}() ${type(fieldTypes[f])} { return ${lower(name)}${capitalize(f)}[this] }\n\n');
    }
    for (final m in body.members) {
      if (m is MethodDeclaration) {
        b.write(enumMethod(m, name));
      } else if (m is FieldDeclaration || m is ConstructorDeclaration) {
      } else {
        todo('enum member ${m.runtimeType} in $name');
      }
    }
    cls = saved;
    return [Chunk(name, b.toString())];
  }

  String enumMethod(MethodDeclaration m, String enumName) {
    final el = m.declaredFragment!.element;
    final savedRecv = recv;
    recv = 'this';
    usedLocals = {};
    final name = m.isSetter ? 'Set${capitalize(m.name.lexeme)}' : memberGoName(m.name.lexeme);
    final ret = type(el.returnType);
    final savedRet = retType;
    retType = el.returnType;
    final body = funcBodyStr(m.body, el.returnType);
    retType = savedRet;
    recv = savedRecv;
    return 'func (this $enumName) $name(${paramList(m.parameters)}) $ret {\n${resolveUnused(body)}}\n\n';
  }

  // --------------------------------------------------------------- classes

  List<Chunk> emitClass(ClassDeclaration d, {Map<String, String> structOverride = const {}}) {
    final el = d.declaredFragment!.element;
    final ci = model.of(el)!;
    final members = (d.body as BlockClassBody).members;
    final saved = cls;
    cls = ci;
    final chunks = <Chunk>[];
    final nm = ci.typeName;
    final sname = structOverride[nm] ?? ci.structName;
    final pureInterface = ci.isAbstract && !ci.hasChildren && ci.implementers.isNotEmpty && !structOverride.containsKey(nm);

    // Collect fields and instance initializers.
    final fields = <FieldDeclaration>[];
    final ctors = <ConstructorDeclaration>[];
    final methods = <MethodDeclaration>[];
    for (final m in members) {
      if (m is FieldDeclaration) fields.add(m);
      if (m is ConstructorDeclaration) ctors.add(m);
      if (m is MethodDeclaration) methods.add(m);
    }

    if (!pureInterface) {
      final sb = StringBuffer();
      sb.write('type $sname struct {\n');
      if (ci.parent != null) sb.write('\t${ci.parent!.structName}\n');
      if (ci.parent == null && builderMode && el.supertype?.element.name == 'Listener') {
        imports.add('parser');
        sb.write('\tparser.NopListener\n');
      }
      if (ci.hasChildren) sb.write('\t${ci.selfField} $nm\n');
      for (final f in fields) {
        if (f.isStatic) continue;
        for (final v in f.fields.variables) {
          final fe = v.declaredFragment!.element;
          final fname = v.name.lexeme;
          final gname = ci.hierarchical && !fname.startsWith('_') ? lower(fname) : memberGoName(fname);
          sb.write('\t$gname ${type(fe.type)}\n');
        }
      }
      sb.write('}\n\n');
      chunks.add(Chunk('$nm.struct', sb.toString()));
    }

    // Interface for classes with children or implementers.
    if (ci.hasChildren || ci.implementers.isNotEmpty) {
      chunks.add(Chunk('$nm.iface', interfaceDecl(ci)));
    }

    if (!pureInterface) {
      // Constructors.
      if (ctors.isEmpty) {
        chunks.add(Chunk('$nm.ctor', defaultCtor(ci, sname, fields)));
      }
      for (final c in ctors) {
        chunks.add(Chunk('$nm.ctor', constructor(c, ci, sname, fields)));
      }
      // Accessors for public fields of hierarchy classes.
      if (ci.hierarchical || ci.implementers.isNotEmpty || ci.hasChildren) {
        for (final f in fields) {
          if (f.isStatic) continue;
          for (final v in f.fields.variables) {
            final fname = v.name.lexeme;
            if (fname.startsWith('_')) continue;
            final fe = v.declaredFragment!.element;
            final ty = type(fe.type);
            chunks.add(Chunk('$nm.accessor', 'func (this *$sname) ${capitalize(fname)}() $ty { return this.${lower(fname)} }\n\n'));
            if ((!f.fields.isFinal && !f.fields.isConst) || builderMode && fe.type is InterfaceType && const {'List', 'Set', 'Map'}.contains((fe.type as InterfaceType).element.name)) {
              chunks.add(Chunk('$nm.accessor', 'func (this *$sname) Set${capitalize(fname)}(v $ty) { this.${lower(fname)} = v }\n\n'));
            }
          }
        }
      }
    }

    // Static fields.
    for (final f in fields) {
      if (!f.isStatic) continue;
      for (final v in f.fields.variables) {
        chunks.add(Chunk('$nm.static', staticField(ci, v)));
      }
    }

    for (final m in methods) {
      final c = method(m, ci, sname, pureInterface);
      if (c != null) chunks.add(Chunk('${m.name.lexeme}', c));
    }
    cls = saved;
    return chunks;
  }

  String staticField(ClassInfo ci, VariableDeclaration v) {
    final fe = v.declaredFragment!.element;
    final name = staticName(ci, v.name.lexeme);
    usedLocals = {};
    recv = 'this';
    inStaticOrTop = true;
    final init = v.initializer;
    final ty = type(fe.type);
    if (init == null) return 'var $name $ty\n\n';
    return 'var $name $ty = ${valueFor(init, fe.type)}\n\n';
  }

  String interfaceDecl(ClassInfo ci) {
    final nm = ci.typeName;
    final sb = StringBuffer('type $nm interface {\n');
    final seen = <String>{};
    ClassInfo? c = ci;
    final chain = <ClassInfo>[];
    while (c != null) {
      chain.add(c);
      c = c.parent;
    }
    // Also the interfaces this class implements (declared methods only).
    for (final c in chain) {
      for (final line in ifaceMethods(c, seen)) {
        sb.write('\t$line\n');
      }
    }
    sb.write('}\n\n');
    return sb.toString();
  }

  List<String> ifaceMethods(ClassInfo c, Set<String> seen) {
    final out = <String>[];
    void add(String key, String sig) {
      if (seen.add(key)) out.add(sig);
    }

    for (final m in c.el.methods) {
      if (m.isStatic || skipMembers.contains('${c.name}.${m.name}')) continue;
      if (m.name == '==' || m.name!.startsWith('operator')) continue;
      final gn = methodGoName(m.name!);
      final ret = type(m.returnType);
      add(gn, '$gn(${paramListFromElement(m)}) $ret'.trimRight());
    }
    for (final g in c.el.getters) {
      if (g.isStatic) continue;
      if (g.isOriginVariable) {
        final fname = g.variable.name!;
        if (fname.startsWith('_')) continue;
        final gn = capitalize(fname);
        add(gn, '$gn() ${type(g.returnType)}');
        if (g.variable.setter != null && !g.variable.isFinal || builderMode && g.variable.isFinal && !g.variable.isStatic && g.returnType is InterfaceType && const {'List', 'Set', 'Map'}.contains((g.returnType as InterfaceType).element.name)) {
          add('Set$gn', 'Set$gn(v ${type(g.returnType)})');
        }
      } else {
        if (g.name == 'hashCode' || g.name == 'runtimeType') continue;
        final gn = memberGoName(g.name!);
        add(gn, '$gn() ${type(g.returnType)}');
      }
    }
    for (final s in c.el.setters) {
      if (s.isStatic || s.isOriginVariable) continue;
      final gn = 'Set${capitalize(memberGoName(s.name!.replaceAll('=', '')))}';
      add(gn, '$gn(v ${type(s.formalParameters.first.type)})');
    }
    return out;
  }

  // ---------------------------------------------------------- constructors

  String initName(ClassInfo ci, String? ctorName) {
    final base = ci.structName;
    return 'init${capitalize(base)}${ctorName == null ? '' : capitalize(ctorName)}';
  }

  String newName(ClassInfo ci, String? ctorName) =>
      'New${capitalize(ci.typeName)}${ctorName == null ? '' : capitalize(ctorName)}';

  String fieldInitializers(ClassInfo ci, List<FieldDeclaration> fields) {
    final sb = StringBuffer();
    for (final f in fields) {
      if (f.isStatic) continue;
      for (final v in f.fields.variables) {
        final init = v.initializer;
        if (init == null) continue;
        final fe = v.declaredFragment!.element;
        sb.write('this.${ci.hierarchical && !v.name.lexeme.startsWith('_') ? lower(v.name.lexeme) : memberGoName(v.name.lexeme)} = ${valueFor(init, fe.type)}\n');
      }
    }
    return sb.toString();
  }

  String defaultCtor(ClassInfo ci, String sname, List<FieldDeclaration> fields) {
    recv = 'this';
    usedLocals = {};
    final b = StringBuffer();
    b.write('func (this *$sname) ${initName(ci, null)}() {\n');
    if (ci.parent != null && model.hasUnnamedCtor(ci.parent!)) {
      b.write('this.${ci.parent!.structName}.${initName(ci.parent!, null)}(${implicitSuperArgs(ci, const [], const {})})\n');
    }
    b.write(resolveUnused(fieldInitializers(ci, fields)));
    b.write('}\n\n');
    if (!ci.isAbstract) {
      b.write(newFunc(ci, sname, null, '', ''));
    }
    return b.toString();
  }

  String newFunc(ClassInfo ci, String sname, String? ctorName, String paramDecl, String callArgs) {
    final ret = ci.hasChildren ? ci.typeName : '*${ci.typeName}';
    final b = StringBuffer('func ${newName(ci, ctorName)}($paramDecl) $ret {\n');
    b.write('this := &$sname{}\n');
    b.write('this.${initName(ci, ctorName)}($callArgs)\n');
    for (ClassInfo? c = ci; c != null; c = c.parent) {
      if (c.hasChildren) b.write('this.${c.selfField} = this\n');
    }
    b.write('return this\n}\n\n');
    return b.toString();
  }

  String constructor(ConstructorDeclaration c, ClassInfo ci, String sname, List<FieldDeclaration> fields) {
    final ctorName = c.name?.lexeme;
    final el = c.declaredFragment!.element;
    recv = 'this';
    usedLocals = {};
    final params = <String>[];
    final fieldParams = <String>[];
    final superPositional = <String>[];
    final superNamed = <String, String>{};
    final sortedParams = canonParams<FormalParameter>(c.parameters.parameters, (p) => p.isNamed, (p) => p.name?.lexeme ?? '');
    for (final p in sortedParams) {
      final pe = p.declaredFragment!.element;
      final n = localName(pe.name ?? '_');
      params.add('$n ${type(pe.type)}');
      if (p is FieldFormalParameter) {
        final fname = p.name.lexeme;
        final gname = ci.hierarchical && !fname.startsWith('_') ? lower(fname) : memberGoName(fname);
        fieldParams.add('this.$gname = $n');
      } else if (p is SuperFormalParameter) {
        if (pe.isNamed) {
          superNamed[pe.name!] = n;
        } else {
          superPositional.add(n);
        }
      }
    }
    final decl = params.join(', ');
    final callArgs = sortedParams.map((p) => localName(p.declaredFragment!.element.name ?? '_')).join(', ');

    if (c.factoryKeyword != null) {
      return factoryCtor(c, ci, ctorName, decl);
    }

    final b = StringBuffer('func (this *$sname) ${initName(ci, ctorName)}($decl) {\n');
    // Initializer list.
    var superCalled = false;
    final pre = StringBuffer();
    var redirected = false;
    for (final i in c.initializers) {
      if (i is ConstructorFieldInitializer) {
        final fe = i.fieldName.element;
        final fname = i.fieldName.name;
        final gname = ci.hierarchical && !fname.startsWith('_') ? lower(fname) : memberGoName(fname);
        final ft = fe is FieldElement ? fe.type : null;
        pre.write('this.$gname = ${ft == null ? expr(i.expression) : valueFor(i.expression, ft)}\n');
      } else if (i is SuperConstructorInvocation) {
        superCalled = true;
        final pci = ci.parent;
        final sup = i.element;
        final a = args(i.argumentList, sup?.formalParameters ?? [], extraPositional: superPositional, extraNamed: superNamed);
        if (pci != null) {
          pre.write('this.${pci.structName}.${initName(pci, i.constructorName?.name)}($a)\n');
        }
      } else if (i is RedirectingConstructorInvocation) {
        redirected = true;
        final tgt = i.element;
        final a = args(i.argumentList, tgt?.formalParameters ?? []);
        pre.write('this.${initName(ci, i.constructorName?.name)}($a)\n');
      } else if (i is AssertInitializer) {
        // dropped
      } else {
        todo('initializer ${i.runtimeType}');
      }
    }
    if (!redirected) {
      b.write(fieldInitializers(ci, fields));
      if (!superCalled && ci.parent != null && model.hasUnnamedCtor(ci.parent!)) {
        // implicit super(...) possibly with super formals
        final sup = ci.el.supertype?.element;
        final sargs = implicitSuperArgs(ci, superPositional, superNamed);
        b.write('this.${ci.parent!.structName}.${initName(ci.parent!, null)}($sargs)\n');
      }
      for (final f in fieldParams) {
        b.write('$f\n');
      }
    }
    b.write(pre.toString());
    final body = c.body;
    if (body is BlockFunctionBody) {
      retType = null;
      b.write(blockInner(body.block));
    }
    b.write('}\n\n');
    var text = resolveUnused(b.toString());
    if (!ci.isAbstract) {
      text += newFunc(ci, sname, ctorName, decl, callArgs);
    }
    return text;
  }

  String implicitSuperArgs(ClassInfo ci, List<String> superPositional, Map<String, String> superNamed) {
    final sup = ci.el.supertype?.element;
    final List<ConstructorElement> scs = sup?.constructors.cast<ConstructorElement>().toList() ?? [];
    final sc = scs.isEmpty ? null : scs.firstWhere((x) => x.name == 'new' || x.name == null || x.name!.isEmpty, orElse: () => scs.first);
    final outArgs = <String>[];
    var pi = 0;
    for (final p in canonEl(sc?.formalParameters ?? <FormalParameterElement>[])) {
      if (p.isPositional) {
        outArgs.add(pi < superPositional.length ? superPositional[pi++] : defaultOf(p));
      } else {
        outArgs.add(superNamed[p.name] ?? defaultOf(p));
      }
    }
    return outArgs.join(', ');
  }

  String factoryCtor(ConstructorDeclaration c, ClassInfo ci, String? ctorName, String decl) {
    final ret = ci.hasChildren ? ci.typeName : '*${ci.typeName}';
    final b = StringBuffer('func ${newName(ci, ctorName)}($decl) $ret {\n');
    final body = c.body;
    final rc = c.redirectedConstructor;
    if (rc != null) {
      final tel = rc.element;
      final callArgs = canonParams<FormalParameter>(c.parameters.parameters, (p) => p.isNamed, (p) => p.name?.lexeme ?? '').map((p) => localName(p.declaredFragment!.element.name ?? '_')).join(', ');
      final tci = model.of(tel?.enclosingElement);
      final tn = tci == null ? rc.type.name.lexeme : tci.typeName;
      b.write('return New${capitalize(tn)}${rc.name == null ? '' : capitalize(rc.name!.name)}($callArgs)\n');
    } else if (body is BlockFunctionBody) {
      retType = ci.el.thisType;
      b.write(blockInner(body.block));
      if (!terminates(body.block)) b.write('panic("unreachable")\n');
    } else if (body is ExpressionFunctionBody) {
      b.write('return ${expr(body.expression)}\n');
    }
    b.write('}\n\n');
    return resolveUnused(b.toString());
  }

  // --------------------------------------------------------------- methods

  String? method(MethodDeclaration m, ClassInfo ci, String sname, bool pureInterface) {
    if (m.isAbstract || m.externalKeyword != null) return null;
    if (skipMembers.contains('${ci.name}.${m.name.lexeme}')) return null;
    if (ci.name == 'ParserTestListener' && const {'createTrace', 'doPrint'}.contains(m.name.lexeme)) return null;
    if (pureInterface) return null;
    if (m.isOperator) {
      todo('operator ${m.name.lexeme} in ${ci.name}');
      return null;
    }
    final el = m.declaredFragment!.element;
    final name = m.name.lexeme;
    recv = 'this';
    usedLocals = {};
    curParams = {for (final p in m.parameters?.parameters ?? <FormalParameter>[]) if (p.name != null) localName(p.name!.lexeme)};
    final ret = type(el.returnType);
    final savedRet = retType;
    retType = el.returnType;
    final body = funcBodyStr(m.body, el.returnType);
    retType = savedRet;
    final text = resolveUnused(body);
    if (m.isStatic) {
      final fn = m.isGetter ? staticName(ci, name) : staticName(ci, name);
      return 'func $fn(${paramList(m.parameters)}) $ret {\n$text}\n\n';
    }
    if (builderMode && m.typeParameters != null && !m.isGetter && !m.isSetter) {
      final tps = m.typeParameters!.typeParameters.map((t) => '${t.name.lexeme} any').join(', ');
      final ps = paramList(m.parameters);
      return 'func ${methodGoName(name)}[$tps](this *$sname${ps.isEmpty ? '' : ', $ps'}) $ret {\n$text}\n\n';
    }
    if (m.isGetter) {
      return 'func (this *$sname) ${memberGoName(name)}() $ret {\n$text}\n\n';
    }
    if (m.isSetter) {
      return 'func (this *$sname) Set${capitalize(memberGoName(name))}(${paramList(m.parameters)}) {\n$text}\n\n';
    }
    return 'func (this *$sname) ${methodGoName(name)}(${paramList(m.parameters)}) $ret {\n$text}\n\n';
  }

  // ------------------------------------------------------------- top level

  String? topFunction(FunctionDeclaration d) {
    final el = d.declaredFragment!.element;
    final name = d.name.lexeme;
    recv = 'this';
    usedLocals = {};
    cls = null;
    final ret = type(el.returnType);
    final savedRet = retType;
    retType = el.returnType;
    final fe = d.functionExpression;
    final body = funcBodyStr(fe.body, el.returnType);
    retType = savedRet;
    final gn = topLevelName(name);
    if (d.isGetter) {
      return 'func $gn() $ret {\n${resolveUnused(body)}}\n\n';
    }
    return 'func $gn(${paramList(fe.parameters)}) $ret {\n${resolveUnused(body)}}\n\n';
  }

  String topVariable(TopLevelVariableDeclaration d) {
    final sb = StringBuffer();
    for (final v in d.variables.variables) {
      final fe = v.declaredFragment!.element;
      usedLocals = {};
      recv = 'this';
      cls = null;
      final gn = topLevelName(v.name.lexeme);
      final init = v.initializer;
      if (init == null) {
        sb.write('var $gn ${type(fe.type)}\n\n');
      } else if (currentPkg == 'diag' && fe.type is InterfaceType && (fe.type as InterfaceType).element.name == 'Template') {
        sb.write('var $gn ${type(fe.type)}\n\n');
        templateInits.add('$gn = ${valueFor(init, fe.type)}');
      } else {
        sb.write('var $gn ${type(fe.type)} = ${valueFor(init, fe.type)}\n\n');
      }
    }
    return sb.toString();
  }
}
