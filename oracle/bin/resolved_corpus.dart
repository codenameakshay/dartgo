// Dump each fixture independently, reusing the analyzer's in-memory byte store.
// Usage: dart run bin/resolved_corpus.dart <resolution-dir> <output-dir> <sdk>
import 'dart:io';

import 'package:dartgo_oracle/resolved_dump.dart';
import 'package:dartgo_oracle/analysis_common.dart';
import 'package:path/path.dart' as p;

Future<void> main(List<String> args) async {
  if (args.length != 3) {
    stderr.writeln('usage: resolved_corpus.dart <resolution-dir> <output-dir> <sdk>');
    exit(64);
  }
  final fixtures = Directory(args[0]).listSync().whereType<Directory>().toList()
    ..sort((a, b) => a.path.compareTo(b.path));
  Directory(args[1]).createSync(recursive: true);
  var errors = 0;
  for (final fixture in fixtures) {
    final name = p.basename(fixture.path);
    final output = StringBuffer();
    try {
      await runOracle('resolved', ['dump', fixture.path, '--sdk=${args[2]}'],
          dumpResolved, output: output);
      File(p.join(args[1], '$name.txt')).writeAsStringSync(output.toString());
      stdout.writeln('OK\t$name');
    } catch (error, stack) {
      errors++;
      File(p.join(args[1], '$name.err')).writeAsStringSync('$error\n$stack');
      stdout.writeln('ERR\t$name');
    }
  }
  stdout.writeln('${fixtures.length} fixtures, $errors errors');
  if (errors != 0) exitCode = 1;
}
