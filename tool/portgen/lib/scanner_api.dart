// What the Go scanner package exports, read from its source.
import 'dart:io';

class ScannerApi {
  final Set<String> tokenFields = {};
  final Set<String> tokenMethods = {};
  final Set<String> typeFields = {};
  final Set<String> typeMethods = {};
  final Set<String> topLevel = {};

  ScannerApi(String dir) {
    for (final f in Directory(dir).listSync()) {
      if (f is! File || !f.path.endsWith('.go') || f.path.endsWith('_test.go')) continue;
      final text = f.readAsStringSync();
      for (final m in RegExp(r'^func \(\w+ \*Token\) (\w+)\(', multiLine: true).allMatches(text)) {
        tokenMethods.add(m[1]!);
      }
      for (final m in RegExp(r'^func \(\w+ \*TokenType\) (\w+)\(', multiLine: true).allMatches(text)) {
        typeMethods.add(m[1]!);
      }
      for (final m in RegExp(r'^func (\w+)\(', multiLine: true).allMatches(text)) {
        topLevel.add(m[1]!);
      }
      for (final m in RegExp(r'^(?:var|const|type) (\w+)', multiLine: true).allMatches(text)) {
        topLevel.add(m[1]!);
      }
      for (final m in RegExp(r'^\t(\w+)\s+=', multiLine: true).allMatches(text)) {
        topLevel.add(m[1]!);
      }
      final tok = RegExp(r'type Token struct \{([^}]*)\}', dotAll: true).firstMatch(text);
      if (tok != null) {
        for (final l in tok[1]!.split('\n')) {
          final m = RegExp(r'^\s*(\w+)\s').firstMatch(l);
          if (m != null) tokenFields.add(m[1]!);
        }
      }
      final tt = RegExp(r'type TokenType struct \{([^}]*)\}', dotAll: true).firstMatch(text);
      if (tt != null) {
        for (final l in tt[1]!.split('\n')) {
          final m = RegExp(r'^\s*(\w+)\s').firstMatch(l);
          if (m != null) typeFields.add(m[1]!);
        }
      }
    }
  }
}
