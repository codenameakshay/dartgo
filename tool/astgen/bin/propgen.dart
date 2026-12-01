// Generates the node property lists of the `astprops` oracle mode and its Go counterpart.
//
//   dart run bin/propgen.dart <ast.dart> <oracle lib dir> <go ast dir>
//
// For every concrete node class the bool getters and fields that the builder
// determines are collected from the class and its supers (resolver state such as
// elements, types and constant evaluation is excluded by name). Getter bodies
// that are plain expressions over the node's own fields are translated to Go;
// the others are named in handBodies and live in internal/ast/props_hand.go.
import 'dart:io';
import 'v1.dart';

import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';

const skipClasses = {
  'ConstantContextForExpressionImpl', 'NodeListImpl', 'GenerateNodeImpl', 'AstNodeImpl',
  'RewrittenMethodInvocationImpl',
};

// Properties that exist only after resolution.
const resolverProps = {
  'mayCompleteNormally', 'canBeConst', 'isDeferred', 'isMap', 'isSet', 'wasFunctionTypeSupplied', 'hasConstantVerifierError',
};

// Extra data properties: class -> (name, Dart expression, kind, Go expression).
const specials = {
  'IntegerLiteralImpl': [('value', 'int?', 'n.value')],
  'DoubleLiteralImpl': [('value', 'bits', 'n.value')],
  'SimpleStringLiteralImpl': [('value', 'text', 'n.value')],
  'InterpolationStringImpl': [('value', 'text', 'n.value')],
  'FormalParameterImpl': [('kind', 'enum', 'n.kind')],
};

List<(String, String, String)> specialsFor(String c) => [
  for (final l in lookupOrder(c)) ...?specials[l],
];

const propRenames = {'functionTyped': 'functionTypedSuffix'};

const goKeywords = {
  'break', 'case', 'chan', 'const', 'continue', 'default', 'defer', 'else', 'fallthrough', 'for', 'func',
  'go', 'goto', 'if', 'import', 'interface', 'map', 'package', 'range', 'return', 'select', 'struct',
  'switch', 'type', 'var', 'len', 'cap', 'new', 'make', 'copy', 'string', 'int', 'bool', 'nil', 'true',
  'false', 'append', 'error', 'any', 'print', 'min', 'max', 'clear', 'panic', 'recover', 'delete', 'close',
};

String cap(String s) => s[0].toUpperCase() + s.substring(1);
String strip(String n) => n.endsWith('Impl') ? n.substring(0, n.length - 4) : n;
String goField(String s) => goKeywords.contains(s) ? '${s}_' : s;
String camel(String s) => s.toLowerCase().split('_').map(cap).join();

class Cls {
  final String name;
  final String? ext;
  final List<String> withs, impls, ons;
  final List<ClassMember> members;
  final bool isConcrete;
  Cls(this.name, this.ext, this.withs, this.impls, this.ons, this.members, this.isConcrete);
  Iterable<String> get supers => [if (ext != null) ext!, ...withs, ...impls, ...ons];
}

class Field {
  final String name, type;
  final bool nullable;
  Field(this.name, this.type, this.nullable);
}

final classes = <String, Cls>{};
final concrete = <String>[];
final needHand = <String>{};
final problems = <String>[];

String typeName(NamedType t) => t.name.lexeme;

final _isNodeMemo = <String, bool>{};
bool isNode(String name) => _isNodeMemo.putIfAbsent(name, () {
  if (name == 'AstNodeImpl') return true;
  final c = classes[name];
  return c != null && c.supers.any(isNode);
});

String? classFor(String name) {
  if (classes.containsKey('${strip(name)}Impl') && isNode('${strip(name)}Impl')) return '${strip(name)}Impl';
  if (classes.containsKey(name) && isNode(name)) return name;
  return null;
}

// The class, then its mixins from the last, then its superclass chain: where a member is looked up.
List<String> lookupOrder(String cname) {
  final c = classes[cname]!;
  return [
    cname,
    for (final w in c.withs.reversed) if (classes.containsKey(w)) ...lookupOrder(w),
    if (c.ext != null && classes.containsKey(c.ext)) ...lookupOrder(c.ext!),
  ];
}

Field? fieldOf(String cname, String name) {
  for (final l in lookupOrder(cname)) {
    for (final m in classes[l]!.members) {
      if (m is! FieldDeclaration || m.isStatic) continue;
      final t = m.fields.type;
      if (t is! NamedType) continue;
      for (final v in m.fields.variables) {
        final raw = v.name.lexeme;
        var n = raw.startsWith('_') ? raw.substring(1) : raw;
        n = propRenames[n] ?? n;
        if (n == name) return Field(n, typeName(t), t.question != null);
      }
    }
  }
  return null;
}

class Getter {
  final String definedIn, name;
  final MethodDeclaration? method;
  final Field? field;
  Getter(this.definedIn, this.name, this.method, this.field);
}

Getter? getterOf(String cname, String name) {
  for (final l in lookupOrder(cname)) {
    for (final m in classes[l]!.members) {
      if (m is MethodDeclaration && m.isGetter && !m.isStatic && m.name.lexeme == name && m.body is! EmptyFunctionBody) {
        return Getter(l, name, m, null);
      }
      if (m is FieldDeclaration && !m.isStatic) {
        final t = m.fields.type;
        if (t is! NamedType) continue;
        for (final v in m.fields.variables) {
          if (v.name.lexeme == name) return Getter(l, name, null, Field(name, typeName(t), t.question != null));
        }
      }
    }
  }
  return null;
}

class Ty {
  final String go, kind;
  Ty(this.go, this.kind);
}

class Untranslatable implements Exception {
  final String why;
  Untranslatable(this.why);
}

class Translator {
  final String cname;
  Translator(this.cname);

  Ty t(Expression e) {
    if (e is ParenthesizedExpression) {
      final r = t(e.expression);
      return Ty('(${r.go})', r.kind);
    }
    if (e is BooleanLiteral) return Ty('${e.value}', 'bool');
    if (e is NullLiteral) return Ty('nil', 'null');
    if (e is PrefixExpression && e.operator.lexeme == '!') {
      return Ty('!${t(e.operand).go}', 'bool');
    }
    if (e is PostfixExpression && e.operator.lexeme == '!') return t(e.operand);
    if (e is BinaryExpression) return binary(e);
    if (e is IsExpression) {
      final x = t(e.expression);
      if (x.kind != 'node') throw Untranslatable('is on ${x.kind}');
      final tn = typeName(e.type as NamedType);
      final c = classFor(tn);
      if (c == null) throw Untranslatable('is $tn');
      final base = strip(c);
      final goT = concrete.contains(c) ? '*$base' : base;
      return Ty('${e.notOperator != null ? '!' : ''}isType[$goT](${x.go})', 'bool');
    }
    if (e is SimpleIdentifier) return ident(e.name);
    if (e is PrefixedIdentifier) {
      final p = e.prefix.name;
      if (p == 'Keyword' || p == 'TokenType') {
        return Ty('scanner.${p == 'Keyword' ? 'Keyword' : 'TokenType'}${camel(e.identifier.name)}', 'tokentype');
      }
      return member(t(e.prefix), e.identifier.name);
    }
    if (e is PropertyAccess) {
      if (e.isNullAware) throw Untranslatable('null-aware access outside a comparison');
      final target = e.target!;
      if (target is ThisExpression) return ident(e.propertyName.name);
      return member(t(target), e.propertyName.name);
    }
    throw Untranslatable('${e.runtimeType}: ${e.toSource()}');
  }

  Ty ident(String raw) {
    var name = raw.startsWith('_') ? raw.substring(1) : raw;
    name = propRenames[name] ?? name;
    if (name == 'parent') return Ty('n.Parent()', 'node');
    final f = fieldOf(cname, name);
    if (f != null) return fieldTy(f);
    final g = getterOf(cname, name);
    if (g != null && g.method != null) {
      final rt = g.method!.returnType;
      if (rt is NamedType && typeName(rt) == 'bool') {
        needGetter(cname, name);
        return Ty('n.prop${cap(name)}()', 'bool');
      }
    }
    throw Untranslatable('identifier $name');
  }

  Ty fieldTy(Field f) {
    final go = 'n.${goField(f.name)}';
    switch (f.type) {
      case 'Token':
        return Ty(go, 'token');
      case 'bool':
        return Ty(go, 'bool');
      case 'ParameterKind':
        return Ty(go, 'kind');
      case 'NodeListImpl':
        return Ty('$go.elems', 'list');
    }
    if (classFor(f.type) != null) return Ty(go, 'node');
    throw Untranslatable('field type ${f.type}');
  }

  Ty member(Ty target, String name) {
    switch (target.kind) {
      case 'token':
        switch (name) {
          case 'type':
            return Ty('${target.go}.Type', 'tokentype');
          case 'lexeme':
            return Ty('${target.go}.Lexeme()', 'string');
          case 'keyword':
            return Ty('${target.go}.Keyword()', 'tokentype');
          case 'isSynthetic':
            return Ty('${target.go}.IsSynthetic()', 'bool');
        }
      case 'node':
        if (name == 'isSynthetic') return Ty('nodeIsSynthetic(${target.go})', 'bool');
      case 'kind':
        if (name.startsWith('is')) return Ty('${target.go}.${cap(name)}()', 'bool');
      case 'list':
        if (name == 'isEmpty') return Ty('len(${target.go}) == 0', 'bool');
        if (name == 'isNotEmpty') return Ty('len(${target.go}) != 0', 'bool');
      case 'tokentype':
        if (name == 'lexeme') return Ty('${target.go}.Lexeme', 'string');
    }
    throw Untranslatable('member $name of ${target.kind}');
  }

  Ty binary(BinaryExpression e) {
    final op = e.operator.lexeme;
    if (op == '&&' || op == '||') return Ty('${t(e.leftOperand).go} $op ${t(e.rightOperand).go}', 'bool');
    if (op != '==' && op != '!=') throw Untranslatable('operator $op');
    final l = e.leftOperand;
    if (l is PropertyAccess && l.isNullAware) {
      final target = t(l.target!);
      final access = member(target, l.propertyName.name);
      final r = t(e.rightOperand);
      if (target.kind != 'token' && target.kind != 'node') throw Untranslatable('?. on ${target.kind}');
      return op == '=='
          ? Ty('(${target.go} != nil && ${access.go} == ${r.go})', 'bool')
          : Ty('(${target.go} == nil || ${access.go} != ${r.go})', 'bool');
    }
    final a = t(l), b = t(e.rightOperand);
    return Ty('${a.go} $op ${b.go}', 'bool');
  }
}

// Getters whose translation was requested, per concrete class.
final wanted = <String, Set<String>>{};
String? currentClass;
void needGetter(String cname, String name) => wanted.putIfAbsent(cname, () => {}).add(name);

Expression? bodyExpression(MethodDeclaration m) {
  final b = m.body;
  if (b is ExpressionFunctionBody) return b.expression;
  if (b is BlockFunctionBody && b.block.statements.length == 1 && b.block.statements.first is ReturnStatement) {
    return (b.block.statements.first as ReturnStatement).expression;
  }
  return null;
}

bool isBoolGetter(Getter g) {
  if (g.method != null) {
    final rt = g.method!.returnType;
    return rt is NamedType && typeName(rt) == 'bool' && rt.question == null;
  }
  return g.field!.type == 'bool' && !g.field!.nullable;
}

void main(List<String> args) {
  final src = File(args[0]).readAsStringSync();
  final unit = parseString(content: src, throwIfDiagnostics: false).unit;
  for (final d in unit.declarations) {
    if (d is ClassDeclaration) {
      if (isV2(d)) continue;
      final name = d.namePart.typeName.lexeme;
      final isConcrete = d.finalKeyword != null && d.abstractKeyword == null && d.sealedKeyword == null && name.endsWith('Impl');
      classes[name] = Cls(
        name, d.extendsClause?.superclass.name.lexeme,
        [for (final w in d.withClause?.mixinTypes ?? <NamedType>[]) typeName(w)],
        [for (final w in d.implementsClause?.interfaces ?? <NamedType>[]) typeName(w)],
        const [], (d.body as BlockClassBody).members.where(v1Member).toList(), isConcrete,
      );
    } else if (d is MixinDeclaration) {
      final name = d.name.lexeme;
      classes[name] = Cls(
        name, null, const [],
        [for (final w in d.implementsClause?.interfaces ?? <NamedType>[]) typeName(w)],
        [for (final w in d.onClause?.superclassConstraints ?? <NamedType>[]) typeName(w)],
        (d.body as BlockClassBody).members.where(v1Member).toList(), false,
      );
    }
  }
  for (final c in classes.values) {
    if (c.isConcrete && !skipClasses.contains(c.name) && isNode(c.name)) concrete.add(c.name);
  }
  final names = concrete.map(strip).toList()..sort();
  concrete.sort((a, b) => strip(a).compareTo(strip(b)));

  // Properties of each class.
  final props = <String, List<String>>{};
  for (final c in concrete) {
    final seen = <String>{};
    for (final l in lookupOrder(c)) {
      for (final m in classes[l]!.members) {
        String? n;
        if (m is MethodDeclaration && m.isGetter && !m.isStatic) n = m.name.lexeme;
        if (m is FieldDeclaration && !m.isStatic) {
          for (final v in m.fields.variables) {
            final g = getterOf(c, v.name.lexeme);
            if (g != null && isBoolGetter(g) && !v.name.lexeme.startsWith('_') && !resolverProps.contains(v.name.lexeme)) seen.add(v.name.lexeme);
          }
        }
        if (n == null || n.startsWith('_') || resolverProps.contains(n)) continue;
        final g = getterOf(c, n);
        if (g != null && isBoolGetter(g)) seen.add(n);
      }
    }
    props[c] = seen.toList()..sort();
  }

  // Go: translate every printed getter and what they use.
  final goMethods = StringBuffer();
  final todo = <String>[];
  for (final c in concrete) {
    final base = strip(c);
    final done = <String>{};
    final queue = [...props[c]!];
    while (queue.isNotEmpty) {
      final name = queue.removeLast();
      if (!done.add(name)) continue;
      final g = getterOf(c, name)!;
      final sig = 'func (n *$base) prop${cap(name)}() bool';
      if (g.field != null) {
        if (fieldOf(c, name) == null) {
          problems.add('$base.$name: field has no Go counterpart');
          continue;
        }
        goMethods.write('$sig { return n.${goField(name)} }\n\n');
        continue;
      }
      if (name == 'inConstantContext') {
        goMethods.write('$sig { return handExpression_inConstantContext(n) }\n\n');
        continue;
      }
      final body = bodyExpression(g.method!);
      String? go;
      if (body != null) {
        wanted.remove(c);
        try {
          go = Translator(c).t(body).go;
        } on Untranslatable {
          go = null;
        }
        for (final w in wanted[c] ?? <String>{}) {
          queue.add(w);
        }
      }
      if (go != null) {
        goMethods.write('$sig { return $go }\n\n');
      } else {
        final hand = 'hand${strip(g.definedIn)}_$name';
        todo.add(hand);
        goMethods.write('$sig { return $hand(n) }\n\n');
      }
    }
  }

  // Dart.
  final dart = StringBuffer('''// Code generated by tool/astgen/bin/propgen.dart; DO NOT EDIT.
// The builder-determined bool properties of every concrete node class.

import 'dart:typed_data';

import 'package:analyzer/src/dart/ast/ast.dart';
import 'dart:convert';

void _p(StringBuffer out, String name, String value) => out.write('P\\t\$name\\t\$value\\n');

String _bits(double v) => (ByteData(8)..setFloat64(0, v)).getUint64(0).toRadixString(16);

void writeProps(StringBuffer out, AstNode n) {
''');
  for (final c in concrete) {
    final sp = specialsFor(c);
    final all = props[c]!;
    if (all.isEmpty && sp.isEmpty) continue;
    dart.write('  if (n is $c) {\n');
    final entries = <String, String>{};
    for (final p in all) {
      entries[p] = '_p(out, \'$p\', \'\${n.$p}\');';
    }
    for (final (name, kind, _) in sp) {
      entries[name] = switch (kind) {
        'int?' => '_p(out, \'$name\', \'\${n.$name}\');',
        'bits' => '_p(out, \'$name\', _bits(n.$name));',
        'text' => '_p(out, \'$name\', jsonEncode(n.$name));',
        'enum' => '_p(out, \'$name\', n.$name.name);',
        _ => throw 'kind $kind',
      };
    }
    for (final k in entries.keys.toList()..sort()) {
      dart.write('    ${entries[k]}\n');
    }
    dart.write('    return;\n  }\n');
  }
  dart.write('}\n');

  // Go dispatch.
  final go = StringBuffer('''// Code generated by tool/astgen/bin/propgen.dart; DO NOT EDIT.

package ast

import (
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// Props lists the builder-determined properties of a node, sorted by name.
func Props(node Node) []Prop {
	switch n := node.(type) {
''');
  for (final c in concrete) {
    final sp = specialsFor(c);
    final all = props[c]!;
    if (all.isEmpty && sp.isEmpty) continue;
    go.write('\tcase *${strip(c)}:\n\t\treturn []Prop{\n');
    final entries = <String, String>{};
    for (final p in all) {
      entries[p] = 'propBool("$p", n.prop${cap(p)}())';
    }
    for (final (name, kind, expr) in sp) {
      entries[name] = switch (kind) {
        'int?' => 'propInt("$name", $expr)',
        'bits' => 'propBits("$name", $expr)',
        'text' => 'propText("$name", $expr)',
        'enum' => 'propEnum("$name", $expr.Name())',
        _ => throw 'kind $kind',
      };
    }
    for (final k in entries.keys.toList()..sort()) {
      go.write('\t\t\t${entries[k]},\n');
    }
    go.write('\t\t}\n');
  }
  go.write('\t}\n\treturn nil\n}\n\n');
  go.write('var _ = scanner.KeywordNew\n\n');
  go.write(goMethods);

  if (problems.isNotEmpty) {
    stderr.writeln(problems.toSet().join('\n'));
    exit(1);
  }
  File('${args[1]}/props_g.dart').writeAsStringSync(dart.toString());
  File('${args[2]}/props_g.go').writeAsStringSync(go.toString());
  final hands = todo.toSet().toList()..sort();
  stderr.writeln('hand-written: ${hands.length}\n${hands.join('\n')}');
  stderr.writeln('${names.length} classes');
}
