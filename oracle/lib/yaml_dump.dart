// Canonical dump of what package:yaml's loadYamlNode returns, mirrored by
// internal/project/yaml_test.go.
import 'dart:io';

import 'package:yaml/yaml.dart';

/// One section per file: `=== <basename>` then the dump, or `error`.
String dumpYamlFiles(List<String> paths) {
  yamlWarningCallback = (message, [span]) {};
  final out = StringBuffer();
  for (final path in paths) {
    out.writeln('=== ${path.split('/').last}');
    try {
      final node = loadYamlNode(File(path).readAsStringSync());
      final b = StringBuffer();
      _dump(b, node, 0, '');
      out.write(b);
    } catch (_) {
      out.writeln('error');
    }
  }
  return out.toString();
}

void _dump(StringBuffer b, YamlNode n, int depth, String prefix) {
  b
    ..write('  ' * depth)
    ..write(prefix);
  if (n is YamlMap) {
    b.writeln('map ${n.nodes.length}');
    n.nodes.forEach((k, v) {
      _dump(b, k as YamlNode, depth + 1, '? ');
      _dump(b, v, depth + 1, ': ');
    });
  } else if (n is YamlList) {
    b.writeln('list ${n.nodes.length}');
    for (final e in n.nodes) {
      _dump(b, e, depth + 1, '- ');
    }
  } else {
    b.writeln(_scalar((n as YamlScalar).value));
  }
}

String _scalar(Object? v) => switch (v) {
      null => 'null',
      bool() => 'bool $v',
      int() => 'int $v',
      double() => 'double $v',
      String() => 'str ${_quote(v)}',
      _ => throw StateError('unexpected scalar ${v.runtimeType}'),
    };

String _quote(String s) {
  final b = StringBuffer('"');
  for (final c in s.codeUnits) {
    switch (c) {
      case 0x22:
        b.write(r'\"');
      case 0x5c:
        b.write(r'\\');
      case 0x0a:
        b.write(r'\n');
      case 0x09:
        b.write(r'\t');
      case 0x0d:
        b.write(r'\r');
      default:
        if (c >= 0x20 && c <= 0x7e) {
          b.writeCharCode(c);
        } else {
          b.write('\\u${c.toRadixString(16).padLeft(4, '0')}');
        }
    }
  }
  b.write('"');
  return b.toString();
}
