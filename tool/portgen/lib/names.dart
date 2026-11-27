// Naming helpers shared by the emitter.
import 'dart:io';

const goKeywords = {
  'break', 'case', 'chan', 'const', 'continue', 'default', 'defer', 'else', 'fallthrough', 'for', 'func',
  'go', 'goto', 'if', 'import', 'interface', 'map', 'package', 'range', 'return', 'select', 'struct',
  'switch', 'type', 'var',
  // predeclared identifiers the generated code uses
  'len', 'cap', 'new', 'make', 'copy', 'string', 'int', 'bool', 'nil', 'true', 'false', 'append', 'error',
  'any', 'iota', 'print', 'min', 'max', 'clear', 'panic', 'recover', 'delete', 'close', 'byte', 'rune',
  'float64', 'int64', 'uint8', 'strings', 'strconv', 'fmt', 'scanner', 'diag', 'this', 'self',
};

String capitalize(String s) => s.isEmpty ? s : s[0].toUpperCase() + s.substring(1);
String lower(String s) => s.isEmpty ? s : s[0].toLowerCase() + s.substring(1);

/// Local variable or parameter name.
String localName(String dart) {
  var n = dart.startsWith('_') ? dart.substring(1) : dart;
  if (n.isEmpty) n = 'unused';
  return goKeywords.contains(n) ? '${n}_' : n;
}

/// Exported for public Dart names, unexported for private ones.
String memberGoName(String dart) {
  if (dart.startsWith('_')) {
    final n = dart.substring(1);
    final l = lower(n);
    return goKeywords.contains(l) ? '${l}_' : l;
  }
  return capitalize(dart);
}

/// SCREAMING_SNAKE to CamelCase: IDENTIFIER -> Identifier, EQ_EQ -> EqEq.
String camelFromScreaming(String s) {
  return s.split('_').map((p) => p.isEmpty ? '' : p[0].toUpperCase() + p.substring(1).toLowerCase()).join();
}

String snake(String name) => name;

String goFileFor(String dartPath) {
  final base = dartPath.split('/').last.replaceAll('.dart', '');
  return '$base.go';
}

void writeFile(String path, String content) {
  File(path)
    ..createSync(recursive: true)
    ..writeAsStringSync(content);
}

/// Positional parameters in order, then named ones sorted by name: the order of
/// Dart's function types, which the Go signatures use.
List<T> canonParams<T>(Iterable<T> params, bool Function(T) isNamed, String Function(T) nameOf) {
  final all = params.toList();
  final pos = all.where((p) => !isNamed(p)).toList();
  final named = all.where(isNamed).toList()..sort((a, b) => nameOf(a).compareTo(nameOf(b)));
  return [...pos, ...named];
}
