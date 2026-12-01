// Semantic-mode translator state: names, Go types, records and the notes the
// driver reports. Expressions, statements, patterns and declarations live in
// the other files of this directory as extensions on Sem.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/nullability_suffix.dart';
import 'package:analyzer/dart/element/type.dart';

import '../names.dart';
import 'alias.dart' show AliasSite, AliasScan;
import 'unit.dart';
import 'package:analyzer/src/dart/element/type.dart' show TypeImpl;

class Chunk {
  final String kind;
  final String name;
  final String text;
  final bool clean;
  Chunk(this.kind, this.name, this.text, this.clean);
}

const opNames = {
  '[]': 'OpIndex', '[]=': 'OpIndexSet', '+': 'OpAdd', '-': 'OpSub', '*': 'OpMul', '/': 'OpDiv', '~/': 'OpIntDiv',
  '%': 'OpMod', '<': 'OpLt', '<=': 'OpLe', '>': 'OpGt', '>=': 'OpGe', '==': 'Equal', '~': 'OpBitNot',
  'unary-': 'OpNeg', '&': 'OpAnd', '|': 'OpOr', '^': 'OpXor', '<<': 'OpShl', '>>': 'OpShr', '>>>': 'OpUshr',
};

class TryCtx {
  final String name;
  final String? type;
  bool used = false;
  TryCtx(this.name, this.type);
}

class Sem {
  final caughtErrors = <String>[];
  final UnitSpec spec;
  Sem(this.spec);

  String curFile = '';
  bool curIsTest = false;
  final Set<String> testRecords = {};
  final Set<String> oursKeys = {};
  final Map<String, Element> oursEls = {};
  final Map<Element, Expression> defaults = {};
  final Map<String, FunctionBody> bodies = {};
  final Set<String> imports = {};
  final Map<String, String> recordNames = {};
  final Map<String, String> recordDecls = {};
  final Map<String, int> stats = {};
  final List<String> notes = [];
  final Map<String, String> missing = {};
  final Map<String, String> topNames = {};
  final Set<String> usedTop = {};
  final Map<String, ExecutableElement> wideSigs = {};
  final Map<String, String> wideParent = {};

  // Context of the declaration being emitted.
  InterfaceElement? curClass;
  ExtensionElement? curExt;
  String thisName = 'this';
  DartType? retType;
  Set<Element> usedLocals = {};
  final Map<int, Element> declared = {};
  final Map<Element, String> renames = {};
  int tmp = 0;
  bool inMixin = false;
  bool curTodo = false;
  bool generator = false;
  List<TryCtx> tryStack = [];
  String generatorVar = '_r';

  String fresh(String p) => '$p${tmp++}';

  // ------------------------------------------------------------------ notes

  void todo(String category, [String detail = '']) {
    stats[category] = (stats[category] ?? 0) + 1;
    notes.add('$category: $detail');
    curTodo = true;
  }

  String todoExpr(String msg, DartType? t) {
    todo('expr', msg);
    final ty = goType(t);
    return 'rtTodo[${ty.isEmpty ? 'struct{}' : ty}](${quote(msg)})';
  }

  // ------------------------------------------------------------- ownership

  String keyOf(Element e) {
    final b = e is PropertyAccessorElement ? e.variable : e;
    return '${e.library?.uri}#${b.name}';
  }

  bool isOurs(Element? e) {
    if (e == null) return false;
    if (e is InterfaceElement || e is ExtensionElement || e is TypeAliasElement) return oursKeys.contains(keyOf(e));
    return false;
  }

  // ------------------------------------------------------------------ names

  static const goReserved = {
    'break', 'case', 'chan', 'const', 'continue', 'default', 'defer', 'else', 'fallthrough', 'for', 'func', 'go', 'goto',
    'if', 'import', 'interface', 'map', 'package', 'range', 'return', 'select', 'struct', 'switch', 'type', 'var',
  };

  String esc(String n) => goReserved.contains(n) || goKeywords.contains(n) ? '${n}_' : n;

  /// Local variable or parameter.
  String local(String dart) {
    var n = dart.startsWith('_') && dart.length > 1 ? dart.substring(1) : dart;
    if (n == '_' || n.isEmpty) n = 'unused';
    if (RegExp(r'^\$\d+$').hasMatch(n)) n = 'p${n.substring(1)}';
    return esc(n.replaceAll(r'$', '_S'));
  }

  String _clean(String n) => n.replaceAll(r'$', '_S');

  /// Go name of a Dart type.
  String typeName(String dart) => _clean(dart);

  String objName(String dart) {
    final n = _clean(dart);
    final u = n.startsWith('_');
    final core = u ? n.substring(1) : n;
    return '${u ? '_' : ''}${lower(core)}Obj';
  }

  /// Method / accessor name on a class or interface.
  String member(String dart) {
    if (opNames.containsKey(dart)) return opNames[dart]!;
    if (dart == 'toString') return 'String';
    if (dart == 'hashCode') return 'Hash';
    final n = _clean(dart);
    if (n.startsWith('_')) return n;
    return capitalize(n);
  }

  String setter(String dart) {
    final n = _clean(dart);
    return n.startsWith('_') ? 'set$n' : 'Set${capitalize(n)}';
  }

  String field(String dart) => 'f_${_clean(dart)}';

  /// Package-level name of a top-level declaration or static member.
  String topName(Element el) {
    final k = keyOf(el);
    final n = topNames[k];
    if (n != null) return n;
    final c = _topCandidate(el);
    if (!isCore(el)) missing.putIfAbsent('fn:$c', () => el.library?.uri.toString() ?? '');
    return c;
  }

  String topNameFor(Element el) {
    var n = _topCandidate(el);
    while (usedTop.contains(n)) {
      n = '${n}_';
    }
    usedTop.add(n);
    return n;
  }

  String _topCandidate(Element el) {
    final n = el is PropertyAccessorElement ? el.variable.name! : el.name!;
    final c = _clean(n);
    return c.startsWith('_') ? c : capitalize(c);
  }

  String staticName(InterfaceElement owner, String name) {
    return '${typeName(owner.name!)}_${_clean(name)}';
  }

  String extFn(ExtensionElement ext, String name) {
    final en = ext.name ?? 'ext${extIndex(ext)}';
    var n = opNames[name] ?? name;
    if (n.endsWith('=') && !opNames.containsKey(name)) n = 'set_${n.substring(0, n.length - 1)}';
    final r = '${_clean(en)}_${_clean(n)}';
    if (!isOurs(ext)) missing.putIfAbsent('ext:$r', () => ext.library.uri.toString());
    return r;
  }

  final Map<ExtensionElement, int> _extIdx = {};
  int extIndex(ExtensionElement e) => _extIdx.putIfAbsent(e, () => _extIdx.length);

  // ------------------------------------------------------------------ types

  bool isNullable(DartType? t) => t != null && t.nullabilitySuffix == NullabilitySuffix.question;

  bool isCore(Element? e) {
    final u = e?.library?.uri.toString() ?? '';
    return u.startsWith('dart:') || u.startsWith('package:collection/');
  }

  bool isCoreNamed(DartType? t, String name) => t is InterfaceType && isCore(t.element) && t.element.name == name;

  bool isNullType(DartType? t) => t is InterfaceType && isCore(t.element) && t.element.name == 'Null';

  bool isObjectish(DartType? t) =>
      t == null || t is DynamicType || t is InvalidType || t is NeverType || isCoreNamed(t, 'Object') || isNullType(t) || t is VoidType;

  bool isPrim(DartType? t) =>
      t is InterfaceType && isCore(t.element) && const {'int', 'double', 'num', 'bool', 'String'}.contains(t.element.name);

  /// Go has no generic methods, so the type parameters of instance methods and of the classes in `erase` become `any`.
  bool isMethodTypeParam(TypeParameterElement tp) {
    final o = tp.enclosingElement;
    if (o is MethodElement) return o.enclosingElement is InterfaceElement && !o.isStatic;
    if (o is InterfaceElement) return spec.erase.contains(o.name);
    return false;
  }

  /// True when a nullable [t] is a Go pointer to a value type.
  bool ptrRepr(DartType? t) {
    if (t == null || !isNullable(t)) return false;
    if (t is InterfaceType) {
      final el = t.element;
      if (isPrim(t) || isCoreNamed(t, 'Uri')) return true;
      if (el is EnumElement && isOurs(el)) return true;
      if (el is ExtensionTypeElement && isOurs(el)) return true;
      final m = mapped(t);
      if (m != null) return m.value;
      return false;
    }
    if (t is RecordType) return true;
    return false;
  }

  MappedType? mapped(InterfaceType t) {
    final el = t.element;
    return spec.typeMap['${el.library?.uri}#${el.name}'] ?? spec.typeMap[el.name!];
  }

  /// Elements of the unit that declare `==`, and every translated supertype of one: their Go interfaces carry Equal and Hash.
  final Set<String> hashedBases = {};

  /// Classes that declare a field filled lazily with `??=`: their objects carry the lock of that cache.
  final Set<String> lazyOwners = {};

  /// `OwnerKey.field` of the fields filled with `??=`: each has a flag that is set once the value is published, so warm reads take no lock.
  final Set<String> lazyFields = {};

  /// `name.param` of the list parameters that their function grows or shrinks.
  final Set<String> mutatedParams = {};
  final List<AliasSite> aliasSites = [];
  final Set<String> reassignedParams = {};
  final Set<String> aliasFields = {};

  /// A list stored into a field that is later grown in place: the stored slice gets no spare capacity, so growing it never writes into the storer's backing array.
  String storeList(Element? f, String value) => f is FieldElement && aliasFields.contains(AliasScan.fieldKey(f)) ? 'rtClip($value)' : value;

  void computeHashed() {
    for (final el in oursEls.values) {
      if (el is! InterfaceElement) continue;
      if (el.getMethod('==') == null || el.getGetter('hashCode') == null) continue;
      for (final e in [el, ...el.allSupertypes.map((s) => s.element)]) {
        if (isOurs(e)) hashedBases.add(keyOf(e));
      }
    }
  }

  bool hasCustomEquality(DartType? t) {
    if (t is RecordType) return [...t.positionalFields, ...t.namedFields].any((f) => hashKey(f.type));
    if (t is! InterfaceType) return false;
    if (isCore(t.element)) return false;
    return hashedBases.contains(keyOf(t.element));
  }

  /// `String?`, `int?`, `bool?` and `double?` are Go pointers, which compare by address.
  bool isNullablePrim(DartType? t) =>
      t is InterfaceType && isNullable(t) && isCore(t.element) && const {'String', 'Symbol', 'int', 'double', 'num', 'bool'}.contains(t.element.name);

  bool declaresEquality(InterfaceElement el) {
    final chain = [el, ...el.allSupertypes.map((s) => s.element)].where(isOurs);
    return chain.any((e) => e.getMethod('==') != null && e is! MixinElement || e is MixinElement && e.getMethod('==') != null);
  }

  String typeArgs(List<DartType> args) => args.isEmpty ? '' : '[${args.map((a) => a is VoidType ? 'struct{}' : goType(a)).join(', ')}]';

  /// Go type of a function result: empty for void.
  String retStr(DartType? t) => t is VoidType ? '' : goType(t);

  String goType(DartType? t) {
    if (t == null) return 'any';
    if (t is VoidType) return 'struct{}';
    if (t is DynamicType || t is InvalidType || t is NeverType) return 'any';
    if (t is FunctionType) {
      if (t.typeParameters.isNotEmpty) return 'any';
      final ps = [for (final p in canonEl(t.formalParameters)) goType(p.type)];
      return 'func(${ps.join(', ')}) ${retStr(t.returnType)}'.trimRight();
    }
    if (t is TypeParameterType) {
      return isMethodTypeParam(t.element) ? 'any' : _clean(t.element.name!);
    }
    if (t is RecordType) return recordType(t);
    if (t is InterfaceType) return interfaceType(t);
    todo('type', '${t.runtimeType} $t');
    return 'any';
  }

  List<FormalParameterElement> canonEl(Iterable<FormalParameterElement> ps) =>
      canonParams<FormalParameterElement>(ps, (p) => p.isNamed, (p) => p.name ?? '');

  String interfaceType(InterfaceType t) {
    final el = t.element;
    final nullable = isNullable(t);
    final m = mapped(t);
    if (m != null) {
      if (m.import != null) imports.add(m.import!);
      final s = m.go.contains('%') ? _fillMapped(m.go, t) : m.go;
      return nullable && m.value ? '*$s' : s;
    }
    if (isCore(el)) return coreType(t);
    if (isOurs(el) || spec.erase.contains(el.name)) {
      final base = typeName(el.name!) + (spec.erase.contains(el.name) ? '' : typeArgs(t.typeArguments));
      final valueKind = el is EnumElement || el is ExtensionTypeElement;
      return nullable && valueKind ? '*$base' : base;
    }
    final uri = el.library?.uri.toString() ?? '';
    missing.putIfAbsent(el.name!, () => uri);
    return typeName(el.name!) + typeArgs(t.typeArguments);
  }

  String _fillMapped(String go, InterfaceType t) {
    var s = go;
    for (var i = 0; i < t.typeArguments.length; i++) {
      s = s.replaceAll('%${i + 1}', goType(t.typeArguments[i]));
    }
    return s;
  }

  /// Set and map keys whose type defines its own equality need the hash table type.
  bool hashKey(DartType? k) => hasCustomEquality(k) || isNullablePrim(k);

  /// Local variables whose map or set is only looked up, never iterated, copied or passed on (see order.dart): they stay plain Go maps.
  final Set<Element> plainVars = {};

  /// The initializers of [plainVars]: a plain Go map literal or `make`.
  final Set<Expression> plainNodes = {};

  /// Every map or set creation emitted, by node: 'plain', 'ordered' or 'hashed'.
  final Map<Expression, String> tableSites = {};

  String coreType(InterfaceType t) {
    final n = t.element.name!;
    final nullable = isNullable(t);
    String a(int i) => t.typeArguments.length > i ? goType(t.typeArguments[i]) : 'any';
    switch (n) {
      case 'int':
        return nullable ? '*int' : 'int';
      case 'double':
      case 'num':
        return nullable ? '*float64' : 'float64';
      case 'bool':
        return nullable ? '*bool' : 'bool';
      case 'String':
      case 'Symbol':
        return nullable ? '*string' : 'string';
      case 'Object':
      case 'Null':
      case 'Function':
      case 'Type':
      case 'Record':
      case 'StackTrace':
      case 'Error':
      case 'Exception':
      case 'StateError':
      case 'ArgumentError':
      case 'UnsupportedError':
      case 'UnimplementedError':
      case 'Comparable':
      case 'Invocation':
        return 'any';
      case 'Enum':
        return 'rtEnum';
      case 'List':
      case 'Iterable':
      case 'Queue':
      case 'ListQueue':
        return '[]${a(0)}';
      case 'Set':
      case 'LinkedHashSet':
      case 'HashSet':
        if (t.typeArguments.isNotEmpty && hashKey(t.typeArguments[0])) return '*rtHashSet[${a(0)}]';
        return n == 'HashSet' ? 'map[${a(0)}]struct{}' : '*rtOrderedSet[${a(0)}]';
      case 'Map':
      case 'LinkedHashMap':
      case 'HashMap':
        if (t.typeArguments.isNotEmpty && hashKey(t.typeArguments[0])) return '*rtHashMap[${a(0)}, ${a(1)}]';
        return n == 'HashMap' ? 'map[${a(0)}]${a(1)}' : '*rtOrderedMap[${a(0)}, ${a(1)}]';
      case 'MapEntry':
        return 'rtEntry[${a(0)}, ${a(1)}]';
      case 'Uri':
        return nullable ? '*string' : 'string';
      case 'StringBuffer':
        imports.add('strings');
        return '*strings.Builder';
      case 'Iterator':
        return 'rtIter[${a(0)}]';
      case 'Future':
      case 'FutureOr':
        return a(0);
      case 'Uint8List':
      case 'Uint16List':
      case 'Uint32List':
      case 'Int8List':
      case 'Int16List':
      case 'Int32List':
      case 'Int64List':
      case 'Uint64List':
        return '[]int';
      case 'Stopwatch':
        return 'any';
      case 'Expando':
        return '*rtExpando[${a(0)}]';
      case 'RegExp':
        imports.add('regexp');
        return '*regexp.Regexp';
    }
    todo('core-type', n);
    return 'any';
  }

  // ---------------------------------------------------------------- records

  String recordType(RecordType t) {
    final tps = <TypeParameterElement>[];
    void collect(DartType x) {
      if (x is TypeParameterType && !isMethodTypeParam(x.element)) {
        if (!tps.contains(x.element)) tps.add(x.element);
      } else if (x is InterfaceType) {
        x.typeArguments.forEach(collect);
      } else if (x is RecordType) {
        for (final f in x.positionalFields) {
          collect(f.type);
        }
        for (final f in x.namedFields) {
          collect(f.type);
        }
      } else if (x is FunctionType) {
        collect(x.returnType);
        for (final p in x.formalParameters) {
          collect(p.type);
        }
      }
    }

    collect(t);
    final fields = <String>[];
    for (var i = 0; i < t.positionalFields.length; i++) {
      fields.add('F$i ${goType(t.positionalFields[i].type)}');
    }
    for (final f in t.namedFields) {
      fields.add('${capitalize(_clean(f.name))} ${goType(f.type)}');
    }
    var shape = fields.join('; ');
    final nameShape = shape.replaceAll('*', 'P');
    for (var i = 0; i < tps.length; i++) {
      shape = shape.replaceAllMapped(RegExp('\\b${RegExp.escape(_clean(tps[i].name!))}\\b'), (_) => '\u0003$i');
    }
    var name = recordNames[shape];
    if (name == null) {
      var base = 'Rec_${nameShape.replaceAll(RegExp(r'[^A-Za-z0-9\u0003]+'), '_').replaceAll('\u0003', 'T').replaceAll(RegExp(r'_+$'), '')}';
      if (base.length > 64) base = '${base.substring(0, 40)}_${_hash(shape)}';
      var cand = base;
      var n = 1;
      while (recordDecls.containsKey(cand)) {
        cand = '${base}_${n++}';
      }
      name = cand;
      recordNames[shape] = name;
      if (curIsTest) testRecords.add(name);
      final tpDecl = tps.isEmpty ? '' : '[${[for (var i = 0; i < tps.length; i++) 'T$i any'].join(', ')}]';
      final body = shape.replaceAllMapped(RegExp('\u0003(\\d+)'), (m) => 'T${m[1]}');
      recordDecls[name] = 'type $name$tpDecl struct {\n${body.split('; ').where((x) => x.isNotEmpty).map((x) => '\t$x\n').join()}}\n';
    }
    final use = tps.isEmpty ? name : '$name[${tps.map((x) => _clean(x.name!)).join(', ')}]';
    return isNullable(t) ? '*$use' : use;
  }

  String _hash(String s) {
    var h = 0x811c9dc5;
    for (final c in s.codeUnits) {
      h = ((h ^ c) * 0x01000193) & 0xffffffff;
    }
    return h.toRadixString(16);
  }

  bool extNeedsStruct(ExtensionTypeElement el) {
    final r = el.representation.type;
    return !(isPrim(r) || r is InterfaceType && isCore(r.element) && const {'List', 'Set', 'Map', 'Iterable'}.contains(r.element.name) || r is FunctionType);
  }

  // --------------------------------------------------------------- literals

  String quote(String s) {
    final b = StringBuffer('"');
    for (final r in s.runes) {
      switch (r) {
        case 0x22:
          b.write('\\"');
        case 0x5c:
          b.write('\\\\');
        case 0x0a:
          b.write('\\n');
        case 0x0d:
          b.write('\\r');
        case 0x09:
          b.write('\\t');
        default:
          if (r < 0x20 || r == 0x7f) {
            b.write('\\x${r.toRadixString(16).padLeft(2, '0')}');
          } else {
            b.writeCharCode(r);
          }
      }
    }
    b.write('"');
    return b.toString();
  }

  /// Type parameter list of a declaration: `[T Bound, U any]`, and the use list `[T, U]`.
  String tpDecl(List<TypeParameterElement> tps0) {
    final tps = tps0.where((p) => !isMethodTypeParam(p)).toList();
    if (tps.isEmpty) return '';
    return '[${[for (final p in tps) '${_clean(p.name!)} ${tpBound(p)}'].join(', ')}]';
  }

  String tpUse(List<TypeParameterElement> tps0) {
    final tps = tps0.where((p) => !isMethodTypeParam(p)).toList();
    return tps.isEmpty ? '' : '[${tps.map((p) => _clean(p.name!)).join(', ')}]';
  }

  String tpBound(TypeParameterElement p) {
    final b = p.bound;
    if (b == null || isObjectish(b)) return 'any';
    if (b is InterfaceType && isCore(b.element) && const {'num', 'int', 'double'}.contains(b.element.name)) return 'rtNum';
    if (b is InterfaceType && !isCore(b.element)) {
      final s = goType(b);
      if (s.startsWith('*')) return 'any';
      return s;
    }
    return 'any';
  }
}
