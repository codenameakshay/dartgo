// Declarations: classes, mixins, enums, extensions, extension types, functions, variables.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

import '../names.dart';
import 'all.dart';

class Sig {
  final String params;
  final String ret;
  final String prelude;
  Sig(this.params, this.ret, this.prelude);
}

extension SemDecl on Sem {
  // ------------------------------------------------------- canonical members

  bool _declares(InterfaceType st, ExecutableElement el) {
    final n = baseName(el);
    if (el is MethodElement) return st.getMethod(n) != null;
    if (el is GetterElement) return st.getGetter(n) != null;
    if (el is SetterElement) return st.getSetter(n) != null;
    return false;
  }

  String baseName(ExecutableElement el) => (el.name ?? '').replaceAll(RegExp(r'=$'), '');

  ExecutableElement? _lookup(InterfaceType st, ExecutableElement el) {
    final n = baseName(el);
    if (el is MethodElement) return st.getMethod(n);
    if (el is GetterElement) return st.getGetter(n);
    if (el is SetterElement) return st.getSetter(n);
    return null;
  }

  /// A supertype whose members fix the Go signature of their overrides: a translated class, or a class that a hand-written Go interface stands for.
  bool isCanonBase(InterfaceType st) => isOurs(st.element) || (!isCore(st.element) && mapped(st) != null);

  /// The member as declared by the topmost translated ancestor: Go has no covariant overrides.
  ExecutableElement canon(ExecutableElement el) {
    final owner = el.enclosingElement;
    if (owner is! InterfaceElement || el.isStatic || el is ConstructorElement) return el;
    final cands = <ExecutableElement>[];
    for (final st in owner.thisType.allSupertypes) {
      if (!isCanonBase(st)) continue;
      final m = _lookup(st, el);
      if (m != null && !m.isStatic) cands.add(m);
    }
    if (cands.isEmpty) return el;
    ExecutableElement pick = cands.last;
    for (final c in cands) {
      final co = c.enclosingElement as InterfaceElement;
      if (!co.thisType.allSupertypes.any((s) => isCanonBase(s) && _lookup(s, c) != null)) {
        pick = c;
        break;
      }
    }
    if (spec.erase.contains(pick.enclosingElement!.name)) return pick.baseElement;
    return pick;
  }

  // ------------------------------------------------------------- signatures

  /// Per root member, the declaration with the most parameters: overrides may add optional ones.
  String wideKey(ExecutableElement e) => '${e is GetterElement ? 'g' : e is SetterElement ? 's' : 'm'}:${keyOf(e.enclosingElement!)}.${baseName(e)}';

  String wideFind(String k) {
    var r = k;
    while (wideParent[r] != null && wideParent[r] != r) {
      r = wideParent[r]!;
    }
    return r;
  }

  void computeWide() {
    final owners = <String, List<ExecutableElement>>{};
    for (final el in oursEls.values) {
      if (el is! InterfaceElement) continue;
      final all = <ExecutableElement>[...el.methods, ...el.getters, ...el.setters];
      for (final m in all) {
        if (m.isStatic) continue;
        final root = canon(m);
        final k = wideKey(root);
        final cur = wideSigs[k] ?? root;
        if (m.formalParameters.length > cur.formalParameters.length) wideSigs[k] = m;
        wideSigs.putIfAbsent(k, () => root);
      }
    }
    // A class that inherits one member from several unrelated roots needs one signature for all of them.
    for (final el in oursEls.values) {
      if (el is! InterfaceElement) continue;
      final seen = <String, Set<String>>{};
      for (final st in [el.thisType, ...el.thisType.allSupertypes]) {
        if (!isOurs(st.element)) continue;
        for (final m in [...st.element.methods, ...st.element.getters, ...st.element.setters]) {
          if (m.isStatic) continue;
          final root = canon(m);
          seen.putIfAbsent('${root is GetterElement ? 'g' : root is SetterElement ? 's' : 'm'}:${baseName(root)}', () => {}).add(wideKey(root));
          owners.putIfAbsent(wideKey(root), () => []).add(root);
        }
      }
      for (final keys in seen.values) {
        if (keys.length < 2) continue;
        final first = wideFind(keys.first);
        for (final k in keys.skip(1)) {
          wideParent[wideFind(k)] = first;
        }
      }
    }
    for (final k in wideSigs.keys.toList()) {
      final r = wideFind(k);
      if (r == k) continue;
      final a = wideSigs[k]!, b = wideSigs[r]!;
      if (a.formalParameters.length > b.formalParameters.length) wideSigs[r] = a;
    }
  }

  /// The declaration of a member of an untranslated class, as its topmost supertype declares it: the hand-written stand-ins follow that API.
  ExecutableElement topmostAny(ExecutableElement el) {
    final owner = el.enclosingElement;
    if (owner is! InterfaceElement || el.isStatic || el is ConstructorElement) return el;
    ExecutableElement best = el;
    for (final st in owner.thisType.allSupertypes) {
      if (isCore(st.element)) continue;
      final m = _lookup(st, el);
      if (m != null && !m.isStatic) best = m;
    }
    return best;
  }

  ExecutableElement apiOf(ExecutableElement el) {
    final owner = el.enclosingElement;
    if (owner is InterfaceElement && isOurs(owner)) return sigOf(el);
    return topmostAny(el);
  }

  /// The signature every override of [el] has in Go.
  ExecutableElement sigOf(ExecutableElement el) {
    final root = canon(el);
    final w = wideSigs[wideFind(wideKey(root))];
    if (w != null && w.formalParameters.length > root.formalParameters.length) return w;
    return root;
  }

  Sig sig(ExecutableElement own, ExecutableElement cn) {
    final op = canonEl(own.formalParameters), cp = canonEl(cn.formalParameters);
    final ps = <String>[];
    final pre = StringBuffer();
    for (var i = 0; i < cp.length; i++) {
      final c = cp[i];
      FormalParameterElement? o;
      if (c.isNamed) {
        o = op.where((x) => x.isNamed && x.name == c.name).firstOrNull;
      } else if (i < op.length && !op[i].isNamed) {
        o = op[i];
      }
      if (o == null) {
        ps.add('_ ${goType(c.type)}');
        continue;
      }
      final name = paramName(o);
      final ot = goType(o.type);
      final ct = goType(c.type);
      if (byRef(c)) {
        ps.add('${name}_p *$ct');
        if (byRef(o)) {
          pre.write('var $name $ct\nif ${name}_p != nil { $name = *${name}_p }\ndefer func() { if ${name}_p != nil { *${name}_p = $name } }()\n');
        } else {
          pre.write('var $name $ct\nif ${name}_p != nil { $name = *${name}_p }\n_ = $name\n');
        }
      } else if (ct == ot) {
        ps.add('$name $ot');
      } else {
        ps.add('${name}_in $ct');
        pre.write('var $name $ot = ${adapt('${name}_in', c.type, o.type)}\n_ = $name\n');
      }
    }
    return Sig(ps.join(', '), retStr(cn.returnType), pre.toString());
  }

  String params(ExecutableElement e) =>
      [for (final p in canonEl(e.formalParameters)) byRef(p) ? '${paramName(p)}_p *${goType(p.type)}' : '${paramName(p)} ${goType(p.type)}'].join(', ');

  /// Copies the by-reference list parameters of [e] into locals and writes them back when the function returns.
  String refPrelude(ExecutableElement e) {
    final b = StringBuffer();
    for (final p in canonEl(e.formalParameters)) {
      if (!byRef(p)) continue;
      final n = paramName(p);
      b.write('var $n ${goType(p.type)}\nif ${n}_p != nil { $n = *${n}_p }\ndefer func() { if ${n}_p != nil { *${n}_p = $n } }()\n');
    }
    return b.toString();
  }

  // ------------------------------------------------------------------ class

  List<ClassMember> membersOf(Declaration d) {
    final b = (d as dynamic).body;
    if (b is BlockClassBody) return b.members;
    return const [];
  }

  List<Chunk> emitClass(Declaration d, InterfaceElement el) {
    final members = membersOf(d);
    final isMixin = el is MixinElement;
    final saved = [curClass, curExt, inMixin];
    curClass = el;
    curExt = null;
    inMixin = isMixin;
    final out = <Chunk>[];
    final iface = typeName(el.name!);
    final obj = objName(el.name!);
    final tps = el.typeParameters;
    final tpd = tpDecl(tps), tpu = tpUse(tps);
    final cls = el;

    // Interface.
    final sb = StringBuffer('type $iface$tpd interface {\n');
    final embedded = <String>[];
    void emb(InterfaceType? t) {
      if (t == null || isCore(t.element) || spec.skip.contains(t.element.name)) return;
      final g = goType(t);
      if (g == 'any') return;
      embedded.add(g);
    }

    emb(el.supertype);
    for (final m in el.mixins) {
      emb(m);
    }
    for (final i in el.interfaces) {
      emb(i);
    }
    if (el is MixinElement) {
      for (final c in el.superclassConstraints) {
        emb(c);
      }
    }
    for (final e in embedded.toSet()) {
      sb.write('\t$e\n');
    }
    final seen = <String>{};
    void line(String name, String sigText) {
      if (seen.add(name)) sb.write('\t$name$sigText\n');
    }

    bool skipped(String n) => spec.skip.contains('${el.name}.$n');
    for (final m in el.methods) {
      if (m.isStatic || m.name == 'noSuchMethod' || skipped(m.name!)) continue;
      if (!identical(canon(m), m)) continue;
      final gn = member(m.name!);
      final s = sig(m, sigOf(m));
      if (m.name == '==') {
        line('Equal', '(other any) bool');
        continue;
      }
      line(gn, '(${s.params}) ${s.ret}'.trimRight());
    }
    for (final g in el.getters) {
      if (g.isStatic || g.name == 'runtimeType' || skipped(g.name!)) continue;
      if (isTyped(g)) line('${member(g.name!)}Typed', '() ${goType(g.returnType)}');
      if (!identical(canon(g), g)) continue;
      line(member(g.name!), '() ${goType(g.returnType)}');
    }
    for (final s in el.setters) {
      if (s.isStatic || skipped(baseName(s))) continue;
      if (!identical(canon(s), s)) continue;
      final base = baseName(s);
      line(setter(base), '(v ${goType(s.formalParameters.first.type)})');
    }
    for (final f in el.fields) {
      if (f.isStatic || !declaredField(f) || skipped(f.name!)) continue;
      final gt = f.getter;
      final st = f.setter;
      if (gt != null && gt.isOriginVariable && identical(canon(gt), gt)) line(member(f.name!), '() ${goType(f.type)}');
      if (st != null && st.isOriginVariable && identical(canon(st), st)) line(setter(f.name!), '(v ${goType(f.type)})');
      if (st == null && f.isFinal && !f.isLate && isListType(f.type) && gt != null && identical(canon(gt), gt)) line(setter(f.name!), '(v ${goType(f.type)})');
    }
    if (hashedBases.contains(keyOf(el))) {
      line('Equal', '(other any) bool');
      line('Hash', '() int');
    }
    sb.write('\tis_$iface()\n');
    sb.write('}\n');
    out.add(Chunk('iface', iface, sb.toString(), true));

    // Struct.
    final st = StringBuffer('type $obj$tpd struct {\n');
    final sup = el.supertype;
    if (sup != null && isOurs(sup.element)) st.write('\t${objName(sup.element.name!)}${spec.erase.contains(sup.element.name) ? '' : typeArgs(sup.typeArguments)}\n');
    for (final m in el.mixins) {
      if (isOurs(m.element)) st.write('\t${objName(m.element.name!)}${spec.erase.contains(m.element.name) ? '' : typeArgs(m.typeArguments)}\n');
    }
    st.write('\tself $iface$tpu\n');
    for (final f in el.fields) {
      if (f.isStatic || !declaredField(f)) continue;
      if (f.isAbstract || skipped(f.name!)) continue;
      final type = goType(f.type);
      st.write('\t${field(f.name!)} ${atomicField(f) ? 'atomicSlot[$type]' : type}\n');
    }
    if (lazyOwners.contains(keyOf(el))) {
      st.write('\tlz_$iface rtLazyLock\n');
      for (final f in el.fields) {
        if (lazyFields.contains('${keyOf(el)}.${f.name}')) st.write('\tlzd_${field(f.name!).substring(2)} rtLazyDone\n');
      }
    }
    for (final x in spec.extraFields[el.name] ?? const <String>[]) {
      st.write('\t$x\n');
    }
    st.write('}\n');
    out.add(Chunk('struct', obj, st.toString(), true));

    final markers = <String>{iface, for (final st in el.allSupertypes) if (isOurs(st.element)) typeName(st.element.name!)};
    final foreign = <String>{for (final st in el.allSupertypes) if (!isOurs(st.element) && !isCore(st.element) && mapped(st) != null) typeName(st.element.name!)};
    out.add(Chunk('marker', iface, [for (final m in markers) 'func (this *$obj$tpu) is_$m() {}\n', for (final m in foreign) 'func (this *$obj$tpu) Is_$m() {}\n'].join(), true));

    // Accessors for fields.
    for (final f in el.fields) {
      if (f.isStatic || !declaredField(f) || f.isAbstract || skipped(f.name!)) continue;
      final gt = f.getter;
      if (gt != null && gt.isOriginVariable) {
        final cg = sigOf(gt);
        out.add(Chunk('accessor', f.name!, 'func (this *$obj$tpu) ${member(f.name!)}() ${retStr(cg.returnType)} { return ${adapt(fieldRead(f, 'this.${field(f.name!)}'), f.type, cg.returnType)} }\n', true));
      }
      final s = f.setter;
      final listSetter = f.setter == null && f.isFinal && !f.isLate && isListType(f.type);
      if (s != null && s.isOriginVariable || listSetter) {
        out.add(Chunk('accessor', 'set_${f.name}', 'func (this *$obj$tpu) ${setter(f.name!)}(v ${goType(f.type)}) { rtAssertMutable(this.self); ${lazyFields.contains('${keyOf(el)}.${f.name}') ? 'this.lzd_${field(f.name!).substring(2)}.Store(false); ' : ''}${fieldWrite(f, 'this.${field(f.name!)}', storeList(f, 'v'))} }\n', true));
      }
    }

    if (hashedBases.contains(keyOf(el)) && !declaresEquality(el)) {
      out.add(Chunk('equality', iface, 'func (this *$obj$tpu) Equal(other any) bool { return any(this.self) == other }\n\nfunc (this *$obj$tpu) Hash() int { return rtHash(any(this.self)) }\n\n', true));
    }

    // Constructors.
    final ctors = <ConstructorDeclaration>[];
    final fieldDecls = <FieldDeclaration>[];
    final methods = <MethodDeclaration>[];
    for (final m in members) {
      if (m is ConstructorDeclaration) ctors.add(m);
      if (m is FieldDeclaration) fieldDecls.add(m);
      if (m is MethodDeclaration) methods.add(m);
    }
    if (ctors.isEmpty) {
      out.add(defaultCtor(cls, fieldDecls, iface, obj, tpd, tpu));
    }
    for (final c in ctors) {
      for (final ch in constructor(c, cls, fieldDecls, iface, obj, tpd, tpu)) {
        out.add(ch);
      }
    }

    final suiteBase = spec.suiteBase;
    if (suiteBase != null && !(el is ClassElement && el.isAbstract) && ctors.isEmpty && [el, ...el.allSupertypes.map((s) => s.element)].any((e) => e.name == suiteBase) && methods.any((m) => m.name.lexeme.startsWith('test_'))) {
      final marks = <String>[];
      for (final m in methods) {
        for (final a in m.metadata) {
          final n = a.name.name;
          if (const {'failingTest', 'FailingTest', 'skippedTest', 'SkippedTest'}.contains(n)) marks.add('${quote(m.name.lexeme)}: ${quote(n.toLowerCase().replaceAll('test', ''))}');
        }
      }
      out.add(Chunk('suite', iface, 'func init() {\n\tRegisterSuite(${quote(curFile)}, ${quote(el.name!)}, func() $suiteBase { return New$iface() }, map[string]string{${marks.join(', ')}})\n}\n\n', true));
    }

    // Static fields.
    for (final f in fieldDecls) {
      if (!f.isStatic) continue;
      for (final v in f.fields.variables) {
        if (spec.skip.contains('${el.name}.${v.name.lexeme}')) continue;
        out.add(chunkOf('static', v.name.lexeme, () => staticField(cls, v))!);
      }
    }

    // Methods.
    for (final m in methods) {
      final c = chunkOf('method', '${el.name}.${m.name.lexeme}', () => method(m, cls, iface, obj, tpd, tpu));
      if (c != null) out.add(c);
    }

    // Methods that Go would see as ambiguous between embedded structs.
    final fwd = forwarders(cls, obj, tpu);
    if (fwd.isNotEmpty) out.add(Chunk('forward', '${el.name}.forward', fwd, true));
    curClass = saved[0] as InterfaceElement?;
    curExt = saved[1] as ExtensionElement?;
    inMixin = saved[2] as bool;
    return out;
  }

  /// A getter listed in the unit's `typed` set: its Go method has a `Typed` twin with the getter's own list type.
  bool isTyped(ExecutableElement g) {
    final o = g.enclosingElement;
    return g is GetterElement && o is InterfaceElement && !g.isStatic && spec.typed.contains('${o.name}.${g.name}') && !identical(canon(g), g);
  }

  bool declaredField(FieldElement f) => f.isOriginDeclaration || f.isOriginDeclaringFormalParameter;

  bool isListType(DartType? t) => t is InterfaceType && isCore(t.element) && (t.element.name == 'List' || t.element.name == 'Set' || t.element.name == 'Map') && !isNullable(t);

  Chunk? chunkOf(String kind, String name, String? Function() f) {
    usedLocals = {};
    declared.clear();
    renames.clear();
    curTodo = false;
    final body = f();
    if (body == null) return null;
    final txt = resolveUnused(body);
    return Chunk(kind, name, txt, !curTodo);
  }

  String forwarders(InterfaceElement el, String obj, String tpu) {
    final sb = StringBuffer();
    final own = <String>{for (final m in el.methods) m.name!, for (final g in el.getters) g.name!, for (final s in el.setters) baseName(s)};
    final embeddedEls = <InterfaceElement>[];
    final sup = el.supertype;
    if (sup != null && isOurs(sup.element)) embeddedEls.add(sup.element);
    for (final m in el.mixins) {
      if (isOurs(m.element)) embeddedEls.add(m.element);
    }
    if (el.mixins.isEmpty) return '';
    final byName = <String, List<InterfaceElement>>{};
    for (final e in embeddedEls) {
      final names = <String>{};
      void collect(InterfaceElement x) {
        for (final m in x.methods) {
          if (!m.isStatic && !m.isAbstract) names.add('m:${m.name}');
        }
        for (final g in x.getters) {
          if (!g.isStatic && !g.isAbstract) names.add('g:${g.name}');
        }
        for (final s in x.setters) {
          if (!s.isStatic && !s.isAbstract) names.add('s:${baseName(s)}');
        }
      }

      collect(e);
      final ch = <InterfaceElement>[];
      var cur = e.supertype;
      while (cur != null && isOurs(cur.element)) {
        collect(cur.element);
        cur = cur.element.supertype;
      }
      for (final m in e.mixins) {
        if (isOurs(m.element)) collect(m.element);
      }
      for (final n in names) {
        byName.putIfAbsent(n, () => []).add(e);
      }
      ch.clear();
    }
    for (final entry in byName.entries) {
      final k = entry.key;
      final n = k.substring(2);
      if (own.contains(n)) continue;
      final list = entry.value;
      if (list.length < 2) continue;
      final winner = list.last;
      final wobj = objName(winner.name!);
      final ex = switch (k[0]) {
        'm' => winner.thisType.getMethod(n),
        'g' => winner.thisType.getGetter(n),
        's' => winner.thisType.getSetter(n),
        _ => null,
      };
      ExecutableElement? e = ex;
      if (e == null) {
        // inherited deeper in the winner's chain
        for (final st in winner.thisType.allSupertypes) {
          e = k[0] == 'm' ? st.getMethod(n) : k[0] == 'g' ? st.getGetter(n) : st.getSetter(n);
          if (e != null) break;
        }
      }
      if (e == null) continue;
      final c = canon(e);
      final names = canonEl(c.formalParameters).map(paramName).toList();
      final ps = [for (final p in canonEl(c.formalParameters)) '${paramName(p)} ${goType(p.type)}'];
      final call = '${k[0] == 's' ? setter(n) : member(n)}(${names.join(', ')})';
      final gn = k[0] == 's' ? setter(n) : member(n);
      final ret = retStr(c.returnType);
      final isGetter = k[0] == 'g';
      sb.write('func (this *$obj$tpu) $gn(${ps.join(', ')}) $ret {\n${ret.isEmpty ? '' : 'return '}this.$wobj.${isGetter ? '$gn()' : call}\n}\n\n');
    }
    return sb.toString();
  }

  String? method(MethodDeclaration m, InterfaceElement owner, String iface, String obj, String tpd, String tpu) {
    final el = m.declaredFragment!.element;
    if (m.body is EmptyFunctionBody || m.isAbstract) return null;
    if (spec.skip.contains('${owner.name}.${m.name.lexeme}') || spec.hand.contains('${owner.name}.${m.name.lexeme}')) return null;
    final name = m.name.lexeme;
    if (m.isStatic) return staticMethod(m, owner, el);
    final cn = sigOf(el);
    final s = sig(el, cn);
    final gn = m.isSetter ? setter(name) : (name == '==' ? 'Equal' : member(name));
    final prev = [retType];
    thisName = 'this';
    final rt = m.isSetter ? null : cn.returnType;
    if (isTyped(el)) {
      final own = el.returnType;
      retType = own;
      final typed = funcBody(m.body, own, el.formalParameters);
      retType = prev[0];
      return 'func (this *$obj$tpu) ${gn}Typed() ${goType(own)} {\n$typed}\n\nfunc (this *$obj$tpu) $gn() ${s.ret} {\n\treturn ${adapt('this.self.${gn}Typed()', own, cn.returnType)}\n}\n\n';
    }
    final body = (m.isSetter ? 'rtAssertMutable(this.self)\n' : '') + funcBody(m.body, rt, el.formalParameters);
    retType = prev[0];
    final sp = el.typeParameters.isEmpty ? '' : '';
    return 'func (this *$obj$tpu) $gn(${s.params}) ${s.ret} {\n${s.prelude}$body}\n\n$sp'.replaceAll(RegExp(r'\) +\{\n'), ') {\n');
  }

  String staticMethod(MethodDeclaration m, InterfaceElement owner, ExecutableElement el) {
    final name = m.name.lexeme;
    final gn = m.isGetter ? staticName(owner, name) : (m.isSetter ? '${staticName(owner, name)}_set' : staticName(owner, name));
    final tps = tpDecl(el.typeParameters);
    final body = funcBody(m.body, m.isSetter ? null : el.returnType, el.formalParameters);
    final saved = curClass;
    curClass = null;
    curClass = saved;
    return 'func $gn$tps(${params(el)}) ${m.isSetter ? '' : retStr(el.returnType)} {\n${refPrelude(el)}$body}\n\n'.replaceAll(RegExp(r'\) +\{\n'), ') {\n');
  }

  String staticField(InterfaceElement owner, VariableDeclaration v) => staticVar(staticName(owner, v.name.lexeme), v);

  String staticVar(String name, VariableDeclaration v) {
    final fe = v.declaredFragment!.element;
    final init = v.initializer;
    final ty = goType(fe.type);
    if (init == null) return 'var $name $ty\n\n';
    if (lazyStatic(fe)) {
      imports.add('sync');
      return 'var $name = sync.OnceValue(func() $ty { return ${exprAs(init, fe.type)} })\n\n';
    }
    return 'var $name $ty = ${exprAs(init, fe.type)}\n\n';
  }

  // ------------------------------------------------------------ constructors

  Chunk defaultCtor(InterfaceElement el, List<FieldDeclaration> fields, String iface, String obj, String tpd, String tpu) {
    return chunkOf('ctor', '${el.name}.new', () {
      final b = StringBuffer();
      final init = initFnName(el, null);
      b.write('func $init$tpd(this *$obj$tpu, self $iface$tpu) {\nthis.self = self\n');
      b.write(extraInits(el));
      b.write(fieldInits(el, fields, late: false));
      b.write(superInitDefault(el));
      b.write(fieldInits(el, fields, late: true));
      b.write('}\n\n');
      final isAbs = el is ClassElement && el.isAbstract || el is MixinElement;
      if (!isAbs) {
        b.write('func ${newBase(el, null)}$tpd() $iface$tpu {\no := &$obj$tpu{}\n$init(o, o)\nreturn o\n}\n\n');
      }
      return b.toString();
    })!;
  }

  String extraInits(InterfaceElement el) => [for (final x in spec.extraInits[el.name] ?? const <String>[]) '$x\n'].join();

  String newBase(InterfaceElement el, String? ctor) {
    final b = typeName(el.name!);
    final priv = b.startsWith('_');
    final base = priv ? 'new_${b.substring(1)}' : 'New$b';
    final suffix = ctor == null || ctor == 'new' || ctor.isEmpty ? '' : '_${ctor.replaceAll(RegExp(r'^_'), '')}';
    return '$base$suffix';
  }

  String fieldInits(InterfaceElement el, List<FieldDeclaration> fields, {required bool late}) {
    final sb = StringBuffer();
    for (final f in fields) {
      if (f.isStatic) continue;
      for (final v in f.fields.variables) {
        final init = v.initializer;
        if (init == null) continue;
        final isLate = f.fields.isLate;
        if (isLate != late) continue;
        final fe = v.declaredFragment!.element;
        sb.write('${fieldWrite(fe, 'this.${field(v.name.lexeme)}', exprAs(init, fe.type))}\n');
      }
    }
    return sb.toString();
  }

  String superInitDefault(InterfaceElement el) {
    final sb = StringBuffer();
    final sup = el.supertype;
    if (sup != null && isOurs(sup.element)) {
      final c = unnamedCtor(sup.element);
      if (c != null || sup.element.constructors.isEmpty) {
        sb.write('${initFnName(sup.element, null)}(&this.${objName(sup.element.name!)}, self${defaultArgsFor(c)})\n');
      }
    }
    sb.write(mixinInits(el));
    return sb.toString();
  }

  String mixinInits(InterfaceElement el) {
    final sb = StringBuffer();
    for (final m in el.mixins) {
      if (isOurs(m.element)) sb.write('${initFnName(m.element, null)}(&this.${objName(m.element.name!)}, self)\n');
    }
    return sb.toString();
  }

  ConstructorElement? unnamedCtor(InterfaceElement el) {
    for (final c in el.constructors) {
      if (c.name == null || c.name == 'new' || c.name!.isEmpty) return c;
    }
    return null;
  }

  String defaultArgsFor(ConstructorElement? c) {
    if (c == null) return '';
    final ps = canonEl(c.formalParameters);
    if (ps.isEmpty) return '';
    return ', ${ps.map(defaultOf).join(', ')}';
  }

  List<Chunk> constructor(ConstructorDeclaration c, InterfaceElement el, List<FieldDeclaration> fields, String iface, String obj, String tpd, String tpu) {
    final ctorName = c.name?.lexeme;
    final ce = c.declaredFragment!.element;
    final name = '${el.name}.${ctorName ?? 'new'}';
    if (spec.hand.contains(name)) return [];
    if (c.factoryKeyword != null) {
      return [chunkOf('factory', name, () => factoryCtor(c, ce, el, iface, tpd, tpu))!];
    }
    return [
      chunkOf('ctor', name, () {
        final b = StringBuffer();
        final fps = canonParams<FormalParameter>(c.parameters.parameters, (p) => p.isNamed, (p) => p.name?.lexeme ?? '');
        final ps = <String>[];
        final assigns = StringBuffer();
        final superPos = <String>[];
        final superNamed = <String, String>{};
        for (final p in fps) {
          final pe = p.declaredFragment!.element;
          final n = paramName(pe);
          ps.add('$n ${goType(pe.type)}');
          if (p is FieldFormalParameter) {
            final f = (pe as FieldFormalParameterElement).field;
            assigns.write('${fieldWrite(f, 'this.${field(p.name.lexeme)}', storeList(f, n))}\n');
          } else if (p is SuperFormalParameter) {
            if (pe.isNamed) {
              superNamed[pe.name!] = n;
            } else {
              superPos.add(n);
            }
          }
        }
        final init = initFnName(el, ctorName);
        b.write('func $init$tpd(this *$obj$tpu, self $iface$tpu${ps.isEmpty ? '' : ', ${ps.join(', ')}'}) {\nthis.self = self\n');
        final isRedirecting = c.initializers.any((i) => i is RedirectingConstructorInvocation);
        if (!isRedirecting) b.write(extraInits(el));
        for (final p in fps) {
          usedLocals.add(p.declaredFragment!.element);
        }
        b.write(fieldInits(el, fields, late: false));
        b.write(assigns);
        var superCalled = false;
        var redirected = false;
        final post = StringBuffer();
        for (final i in c.initializers) {
          if (i is ConstructorFieldInitializer) {
            final fe = i.fieldName.element;
            final ft = fe is FieldElement ? fe.type : null;
            b.write('${fieldWrite(fe, 'this.${field(i.fieldName.name)}', storeList(fe, exprAs(i.expression, ft)))}\n');
          } else if (i is SuperConstructorInvocation) {
            superCalled = true;
            final sup = el.supertype!;
            final se = i.element;
            final a = superArgs(i.argumentList, se, superPos, superNamed);
            if (isOurs(sup.element)) {
              post.write('${initFnName(sup.element, i.constructorName?.name)}(&this.${objName(sup.element.name!)}, self${a.isEmpty ? '' : ', $a'})\n');
            }
          } else if (i is RedirectingConstructorInvocation) {
            redirected = true;
            final target = i.element;
            final a = args(i.argumentList, target?.formalParameters ?? const []);
            post.write('${initFnName(el, i.constructorName?.name)}(this, self${a.isEmpty ? '' : ', $a'})\n');
          } else if (i is AssertInitializer) {
          } else {
            todo('initializer', i.runtimeType.toString());
          }
        }
        if (!superCalled && !redirected) {
          final sup = el.supertype;
          if (sup != null && isOurs(sup.element)) {
            final sc = unnamedCtor(sup.element);
            final a = superFormalArgs(sc, superPos, superNamed);
            post.write('${initFnName(sup.element, null)}(&this.${objName(sup.element.name!)}, self${a.isEmpty ? '' : ', $a'})\n');
          }
        }
        b.write(post);
        if (!redirected) b.write(mixinInits(el));
        b.write(fieldInits(el, fields, late: true));
        final body = c.body;
        if (body is BlockFunctionBody) {
          final saved = retType;
          retType = null;
          b.write(blockInner(body.block));
          retType = saved;
        }
        b.write('}\n\n');
        final isAbs = el is ClassElement && el.isAbstract || el is MixinElement;
        if (!isAbs) {
          final names = fps.map((p) => paramName(p.declaredFragment!.element)).join(', ');
          b.write('func ${newBase(el, ctorName)}$tpd(${ps.join(', ')}) $iface$tpu {\no := &$obj$tpu{}\n$init(o, o${names.isEmpty ? '' : ', $names'})\nreturn o\n}\n\n');
        }
        return b.toString();
      })!,
    ];
  }

  String superArgs(ArgumentList list, ConstructorElement? se, List<String> superPos, Map<String, String> superNamed) {
    final params = se?.formalParameters ?? const <FormalParameterElement>[];
    final positional = <String>[...superPos];
    final named = <String, String>{...superNamed};
    final explicitPos = <Expression>[];
    final explicitNamed = <String, Expression>{};
    for (final a in list.arguments) {
      if (a is NamedArgument) {
        explicitNamed[a.name.lexeme] = a.argumentExpression;
      } else {
        explicitPos.add(a as Expression);
      }
    }
    final out = <String>[];
    var pi = 0;
    var ei = 0;
    for (final p in canonEl(params)) {
      if (p.isPositional) {
        if (ei < explicitPos.length) {
          out.add(argExpr(explicitPos[ei++], p));
        } else if (pi < positional.length) {
          out.add(positional[pi++]);
        } else {
          out.add(defaultOf(p));
        }
      } else {
        final v = explicitNamed[p.name];
        if (v != null) {
          out.add(argExpr(v, p));
        } else if (named.containsKey(p.name)) {
          out.add(named[p.name]!);
        } else {
          out.add(defaultOf(p));
        }
      }
    }
    return out.join(', ');
  }

  String superFormalArgs(ConstructorElement? sc, List<String> superPos, Map<String, String> superNamed) {
    if (sc == null) return '';
    final out = <String>[];
    var pi = 0;
    for (final p in canonEl(sc.formalParameters)) {
      if (p.isPositional) {
        out.add(pi < superPos.length ? superPos[pi++] : defaultOf(p));
      } else {
        out.add(superNamed[p.name] ?? defaultOf(p));
      }
    }
    return out.join(', ');
  }

  String factoryCtor(ConstructorDeclaration c, ConstructorElement ce, InterfaceElement el, String iface, String tpd, String tpu) {
    final ctorName = c.name?.lexeme;
    final fps = canonParams<FormalParameter>(c.parameters.parameters, (p) => p.isNamed, (p) => p.name?.lexeme ?? '');
    final ps = [for (final p in fps) '${paramName(p.declaredFragment!.element)} ${goType(p.declaredFragment!.element.type)}'];
    final nm = '${newBase(el, ctorName)}$tpd(${ps.join(', ')}) $iface$tpu';
    final redirect = ce.redirectedConstructor;
    if (c.redirectedConstructor != null && redirect != null) {
      final ty = c.redirectedConstructor!.type.type;
      final target = redirect.enclosingElement;
      final callArgs = redirectArgs(redirect, fps);
      final tn = ty is InterfaceType && isOurs(target) ? newName(target, redirect, ty) : 'New${target.name}';
      return 'func $nm {\nreturn $tn($callArgs)\n}\n\n';
    }
    final saved = retType;
    retType = ce.returnType;
    final body = funcBody(c.body, ce.returnType, ce.formalParameters);
    retType = saved;
    return 'func $nm {\n$body}\n\n';
  }

  String redirectArgs(ConstructorElement target, List<FormalParameter> fps) {
    final byName = {for (final p in fps) p.name!.lexeme: paramName(p.declaredFragment!.element)};
    final out = <String>[];
    var pi = 0;
    final pos = [for (final p in fps) if (!p.isNamed) paramName(p.declaredFragment!.element)];
    for (final p in canonEl(target.formalParameters)) {
      if (p.isPositional) {
        out.add(pi < pos.length ? pos[pi++] : defaultOf(p));
      } else {
        out.add(byName[p.name] ?? defaultOf(p));
      }
    }
    return out.join(', ');
  }

  // ----------------------------------------------------------------- enums

  List<Chunk> emitEnum(EnumDeclaration d, EnumElement el) {
    final name = typeName(el.name!);
    final body = d.body as BlockEnumBody;
    final consts = body.constants.map((c) => c.name.lexeme).toList();
    final out = <Chunk>[];
    final saved = [curClass, curExt];
    curClass = el;
    curExt = null;
    final b = StringBuffer('type $name int\n\nconst (\n');
    for (var i = 0; i < consts.length; i++) {
      b.write('\t${staticName(el, consts[i])}${i == 0 ? ' $name = iota' : ''}\n');
    }
    b.write(')\n\n');
    final names = lower(name.replaceAll(RegExp(r'^_'), ''));
    b.write('var ${staticName(el, 'values')} = []$name{${consts.map((c) => staticName(el, c)).join(', ')}}\n\n');
    b.write('var ${names}Names = [...]string{${consts.map(quote).join(', ')}}\n\n');
    b.write('func (this $name) Name() string { return ${names}Names[this] }\n\n');
    b.write('func (this $name) Index() int { return int(this) }\n\n');
    final hasToString = el.methods.any((m) => m.name == 'toString');
    if (!hasToString) b.write('func (this $name) String() string { return ${quote('${el.name}.')} + ${names}Names[this] }\n\n');
    out.add(Chunk('enum', name, b.toString(), true));

    final fieldEls = [for (final f in el.fields) if (!f.isStatic && declaredField(f)) f];
    if (fieldEls.isNotEmpty) {
      final data = '${names}Data';
      final sb = StringBuffer('type $data struct {\n');
      for (final f in fieldEls) {
        sb.write('\t${field(f.name!)} ${goType(f.type)}\n');
      }
      sb.write('}\n\n');
      out.add(Chunk('enum-data', data, sb.toString(), true));
      final ctors = <ConstructorDeclaration>[];
      for (final m in body.members) {
        if (m is ConstructorDeclaration) ctors.add(m);
      }
      final fieldDecls = [for (final m in body.members) if (m is FieldDeclaration) m];
      final newFns = <String, String>{};
      for (final c in ctors) {
        if (c.factoryKeyword != null) continue;
        final cn = c.name?.lexeme ?? 'new';
        final ch = chunkOf('enum-ctor', '${el.name}.$cn', () {
          final fps = canonParams<FormalParameter>(c.parameters.parameters, (p) => p.isNamed, (p) => p.name?.lexeme ?? '');
          final ps = [for (final p in fps) '${paramName(p.declaredFragment!.element)} ${goType(p.declaredFragment!.element.type)}'];
          final sb2 = StringBuffer('func ${names}New${cn == 'new' ? '' : '_$cn'}(${ps.join(', ')}) $data {\nvar this $data\n');
          for (final p in fps) {
            if (p is FieldFormalParameter) sb2.write('this.${field(p.name.lexeme)} = ${storeList((p.declaredFragment!.element as FieldFormalParameterElement).field, paramName(p.declaredFragment!.element))}\n');
          }
          sb2.write(fieldInitsEnum(fieldDecls));
          for (final i in c.initializers) {
            if (i is ConstructorFieldInitializer) {
              final fe = i.fieldName.element;
              sb2.write('this.${field(i.fieldName.name)} = ${exprAs(i.expression, fe is FieldElement ? fe.type : null)}\n');
            }
          }
          sb2.write('return this\n}\n\n');
          return sb2.toString();
        });
        if (ch != null) {
          out.add(ch);
          newFns[cn] = '${names}New${cn == 'new' ? '' : '_$cn'}';
        }
      }
      final rows = <String>[];
      for (final c in body.constants) {
        final al = c.arguments?.argumentList;
        final cn = c.arguments?.constructorSelector?.name.name ?? 'new';
        ConstructorElement ce = el.constructors.first;
        for (final x in el.constructors) {
          if ((x.name ?? 'new') == cn || (cn == 'new' && (x.name == null || x.name!.isEmpty))) ce = x;
        }
        final a = al == null ? '' : args(al, ce.formalParameters);
        rows.add('${newFns[cn] ?? '${names}New'}($a)');
      }
      final tableChunk = chunkOf('enum-table', '${el.name}.table', () => 'var ${names}Table = [...]$data{\n${rows.map((r) => '\t$r,\n').join()}}\n\n');
      out.add(tableChunk!);
      for (final f in fieldEls) {
        out.add(Chunk('accessor', f.name!, 'func (this $name) ${member(f.name!)}() ${goType(f.type)} { return ${names}Table[this].${field(f.name!)} }\n\n', true));
      }
    }
    for (final m in body.members) {
      if (m is ConstructorDeclaration && m.factoryKeyword != null) {
        final fc = chunkOf('factory', '${el.name}.${m.name?.lexeme ?? 'new'}', () {
          final ce = m.declaredFragment!.element;
          final fps = canonParams<FormalParameter>(m.parameters.parameters, (p) => p.isNamed, (p) => p.name?.lexeme ?? '');
          final ps = [for (final p in fps) '${paramName(p.declaredFragment!.element)} ${goType(p.declaredFragment!.element.type)}'];
          final saved = retType;
          retType = ce.returnType;
          final fb = funcBody(m.body, ce.returnType, ce.formalParameters);
          retType = saved;
          return 'func ${newBase(el, m.name?.lexeme)}(${ps.join(', ')}) $name {\n$fb}\n\n';
        });
        if (fc != null) out.add(fc);
      } else if (m is MethodDeclaration && m.body is! EmptyFunctionBody) {
        final c = chunkOf('method', '${el.name}.${m.name.lexeme}', () {
          final me = m.declaredFragment!.element;
          if (m.isStatic) return staticMethod(m, el, me);
          final gn = m.isSetter ? setter(m.name.lexeme) : member(m.name.lexeme);
          final fb = funcBody(m.body, m.isSetter ? null : me.returnType, me.formalParameters);
          return 'func (this $name) $gn(${params(me)}) ${m.isSetter ? '' : retStr(me.returnType)} {\n${refPrelude(me)}$fb}\n\n'.replaceAll(RegExp(r'\) +\{\n'), ') {\n');
        });
        if (c != null) out.add(c);
      } else if (m is FieldDeclaration && m.isStatic) {
        for (final v in m.fields.variables) {
          out.add(chunkOf('static', v.name.lexeme, () => staticField(el, v))!);
        }
      }
    }
    curClass = saved[0] as InterfaceElement?;
    curExt = saved[1] as ExtensionElement?;
    return out;
  }

  String fieldInitsEnum(List<FieldDeclaration> fields) {
    final sb = StringBuffer();
    for (final f in fields) {
      if (f.isStatic) continue;
      for (final v in f.fields.variables) {
        final init = v.initializer;
        if (init == null) continue;
        sb.write('this.${field(v.name.lexeme)} = ${exprAs(init, v.declaredFragment!.element.type)}\n');
      }
    }
    return sb.toString();
  }

  // ------------------------------------------------------------- extensions

  List<Chunk> emitExtension(ExtensionDeclaration d, ExtensionElement el) {
    final out = <Chunk>[];
    final saved = [curClass, curExt];
    curClass = null;
    curExt = el;
    final recvT = goType(el.extendedType);
    for (final m in membersOf(d)) {
      if (m is MethodDeclaration) {
        final me = m.declaredFragment!.element;
        if (m.body is EmptyFunctionBody || spec.skip.contains('${el.name}.${m.name.lexeme}')) continue;
        final c = chunkOf('ext-method', '${el.name}.${m.name.lexeme}', () {
          final nm = m.name.lexeme;
          final fnName = m.isSetter ? extFn(el, '$nm=') : extFn(el, nm);
          final tps = [...el.typeParameters, ...me.typeParameters];
          final body = funcBody(m.body, m.isSetter ? null : me.returnType, me.formalParameters);
          final ps = params(me);
          final first = m.isStatic ? '' : 'this $recvT';
          final all = [first, ps].where((x) => x.isNotEmpty).join(', ');
          return 'func $fnName${tpDecl(tps)}($all) ${m.isSetter ? '' : retStr(me.returnType)} {\n$body}\n\n'.replaceAll(RegExp(r'\) +\{\n'), ') {\n');
        });
        if (c != null) out.add(c);
      } else if (m is FieldDeclaration && m.isStatic) {
        for (final v in m.fields.variables) {
          out.add(chunkOf('static', v.name.lexeme, () => staticVar(extFn(el, v.name.lexeme), v))!);
        }
      }
    }
    curClass = saved[0] as InterfaceElement?;
    curExt = saved[1] as ExtensionElement?;
    return out;
  }

  List<Chunk> emitExtensionType(ExtensionTypeDeclaration d, ExtensionTypeElement el) {
    final out = <Chunk>[];
    final saved = [curClass, curExt];
    curClass = el;
    curExt = null;
    final name = typeName(el.name!);
    final tps = el.typeParameters;
    final rep = goType(el.representation.type);
    final body = extNeedsStruct(el) ? 'struct {\n\t${field(el.representation.name!)} $rep\n}' : rep;
    out.add(Chunk('exttype', name, 'type $name${tpDecl(tps)} $body\n\n', true));
    final recv = '(this $name${tpUse(tps)})';
    for (final m in membersOf(d)) {
      if (m is MethodDeclaration && (spec.skip.contains('${el.name}.${m.name.lexeme}') || spec.hand.contains('${el.name}.${m.name.lexeme}'))) continue;
      if (m is MethodDeclaration && m.body is! EmptyFunctionBody) {
        final me = m.declaredFragment!.element;
        final c = chunkOf('method', '${el.name}.${m.name.lexeme}', () {
          if (m.isStatic) return staticMethod(m, el, me);
          final gn = m.isSetter ? setter(m.name.lexeme) : member(m.name.lexeme);
          final fb = funcBody(m.body, m.isSetter ? null : me.returnType, me.formalParameters);
          return 'func $recv $gn(${params(me)}) ${m.isSetter ? '' : retStr(me.returnType)} {\n${refPrelude(me)}$fb}\n\n'.replaceAll(RegExp(r'\) +\{\n'), ') {\n');
        });
        if (c != null) out.add(c);
      } else if (m is ConstructorDeclaration) {
        final ce = m.declaredFragment!.element;
        final cn = m.name?.lexeme;
        final c = chunkOf('ctor', '${el.name}.${cn ?? 'new'}', () {
          final fps = canonParams<FormalParameter>(m.parameters.parameters, (p) => p.isNamed, (p) => p.name?.lexeme ?? '');
          final ps = [for (final p in fps) '${paramName(p.declaredFragment!.element)} ${goType(p.declaredFragment!.element.type)}'];
          final sb = StringBuffer('func ${newBase(el, cn)}${tpDecl(tps)}(${ps.join(', ')}) $name${tpUse(tps)} {\nvar this $name${tpUse(tps)}\n');
          for (final i in m.initializers) {
            if (i is ConstructorFieldInitializer) {
              final v = exprAs(i.expression, el.representation.type);
              sb.write(extNeedsStruct(el) ? 'this.${field(el.representation.name!)} = $v\n' : 'this = $name${tpUse(tps)}($v)\n');
            }
          }
          for (final p in fps) {
            if (p is FieldFormalParameter) {
              final n = paramName(p.declaredFragment!.element);
              sb.write(extNeedsStruct(el) ? 'this.${field(el.representation.name!)} = $n\n' : 'this = $name${tpUse(tps)}($n)\n');
            }
          }
          final bd = m.body;
          if (bd is BlockFunctionBody) sb.write(blockInner(bd.block));
          sb.write('return this\n}\n\n');
          ce.hashCode;
          return sb.toString();
        });
        if (c != null) out.add(c);
      }
    }
    curClass = saved[0] as InterfaceElement?;
    curExt = saved[1] as ExtensionElement?;
    return out;
  }

  // ------------------------------------------------------------ top-level

  Chunk? emitFunction(FunctionDeclaration d) {
    final el = d.declaredFragment!.element;
    final fe = d.functionExpression;
    if (fe.body is EmptyFunctionBody) return null;
    final key = d.name.lexeme;
    if (spec.skip.contains(key)) return null;
    return chunkOf('func', key, () {
      curClass = null;
      curExt = null;
      final name = d.isGetter ? topName(el) : (d.isSetter ? '${topName(el)}_set' : topName(el));
      final body = funcBody(fe.body, d.isSetter ? null : el.returnType, el.formalParameters);
      return 'func $name${tpDecl(el.typeParameters)}(${params(el)}) ${d.isSetter ? '' : retStr(el.returnType)} {\n${refPrelude(el)}$body}\n\n'.replaceAll(RegExp(r'\) +\{\n'), ') {\n');
    });
  }

  List<Chunk> emitTopVar(TopLevelVariableDeclaration d) {
    final out = <Chunk>[];
    for (final v in d.variables.variables) {
      if (spec.skip.contains(v.name.lexeme)) continue;
      final fe = v.declaredFragment!.element;
      out.add(chunkOf('var', v.name.lexeme, () {
        curClass = null;
        curExt = null;
        final init = v.initializer;
        final ty = goType(fe.type);
        final n = topName(fe);
        if (init == null) return 'var $n $ty\n\n';
        return 'var $n $ty = ${exprAs(init, fe.type)}\n\n';
      })!);
    }
    return out;
  }
}

