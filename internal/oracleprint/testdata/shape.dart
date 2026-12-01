// Run from the repo root with Dart 3.14 and DARTGO_SDK set:
// internal/oracleprint/testdata/shape.sh
// Keep the same node-bearing fixtures as TestAstPrinterShape, but print their V1 view.
import 'dart:convert';
import 'dart:io';
import 'package:dartgo_oracle/analysis_common.dart';
import 'package:dartgo_oracle/elements_dump.dart';

Future<void> main() async {
  final root = Directory('testdata/fixtures/summary-elements');
  final dirs = root.listSync().whereType<Directory>().toList()
    ..sort((a, b) => a.path.compareTo(b.path));
  final header = RegExp(r'^ *(metadata|constantInitializers|(expression|initializer): expression_\d+)$');
  final result = <String, String>{};
  for (final dir in dirs) {
    final fixture = jsonDecode(File('${dir.path}/fixture.json').readAsStringSync());
    final old = fixture['elements']?['expected'] as String? ?? '';
    if (!old.split('\n').any(header.hasMatch)) continue;
    final buffer = StringBuffer();
    await runOracle('elements', ['dump', dir.absolute.path], dumpElements,
        cycleOrder: true, output: buffer);
    // Only syntax-node blocks are used by the shape test; omit the element model.
    final lines = buffer.toString().split('\n');
    final blocks = <String>[];
    for (var i = 0; i < lines.length; i++) {
      final line = lines[i];
      if (!header.hasMatch(line)) continue;
      final indent = line.length - line.trimLeft().length;
      blocks.add(line.substring(indent));
      while (i + 1 < lines.length && lines[i + 1].trim().isNotEmpty &&
          lines[i + 1].length - lines[i + 1].trimLeft().length > indent) {
        blocks.add(lines[++i].substring(indent));
      }
    }
    result[dir.uri.pathSegments.where((s) => s.isNotEmpty).last] = blocks.join('\n');
  }
  File('internal/oracleprint/testdata/shape_v1.json')
      .writeAsStringSync('${const JsonEncoder.withIndent(' ').convert(result)}\n');
  stdout.writeln('${result.length} node-bearing fixtures');
}
