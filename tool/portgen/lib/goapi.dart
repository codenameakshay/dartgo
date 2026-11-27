// What the Go packages the builder port calls into export, read from their source.
import 'dart:io';

class GoApi {
  // internal/ast: concrete node structs, category interfaces and constructors.
  final Set<String> astStructs = {};
  final Set<String> astInterfaces = {};
  final Map<String, List<String>> astCtors = {};

  // internal/parser: kind of each exported type.
  final Map<String, String> parserTypes = {};
  final Map<String, Set<String>> parserMethods = {};

  GoApi(String repo) {
    for (final f in Directory('$repo/internal/ast').listSync().whereType<File>()) {
      if (!f.path.endsWith('.go') || f.path.endsWith('_test.go')) continue;
      final text = f.readAsStringSync();
      for (final m in RegExp(r'^type (\w+) struct \{\n\tnodeBase', multiLine: true).allMatches(text)) {
        astStructs.add(m[1]!);
      }
      for (final m in RegExp(r'^type (\w+) interface', multiLine: true).allMatches(text)) {
        astInterfaces.add(m[1]!);
      }
      for (final m in RegExp(r'^func New(\w+)\(([^)]*)\) \*', multiLine: true).allMatches(text)) {
        astCtors[m[1]!] = [
          for (final p in m[2]!.split(',')) if (p.trim().isNotEmpty) p.trim().split(' ').first,
        ];
      }
    }
    for (final f in Directory('$repo/internal/parser').listSync().whereType<File>()) {
      if (!f.path.endsWith('.go') || f.path.endsWith('_test.go')) continue;
      final text = f.readAsStringSync();
      for (final m in RegExp(r'^type ([A-Z]\w*) (\w+)', multiLine: true).allMatches(text)) {
        parserTypes[m[1]!] = m[2]!;
      }
      for (final m in RegExp(r'^func \(\w+ \*?(\w+)\) (\w+)\(', multiLine: true).allMatches(text)) {
        (parserMethods[m[1]!] ??= {}).add(m[2]!);
      }
      for (final m in RegExp(r'^type ([A-Z]\w*) interface \{\n((?:\t[^\n]*\n)*)\}', multiLine: true).allMatches(text)) {
        for (final l in m[2]!.split('\n')) {
          final x = RegExp(r'^\t([A-Z]\w*)\(').firstMatch(l);
          if (x != null) (parserMethods[m[1]!] ??= {}).add(x[1]!);
        }
      }
    }
  }
}
