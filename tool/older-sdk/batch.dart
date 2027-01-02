// Dumps the diagnostics of many fixtures in one process, for tool/older-sdk/sweep.py.
// Each line of stdin is: fixture dir, rule to check alone or nothing, destination file.
import 'dart:convert';
import 'dart:io';
import 'package:dartgo_oracle/analysis_common.dart';
import 'package:dartgo_oracle/diags_dump.dart';

Future<void> main() async {
  var count = 0;
  await for (final line in stdin.transform(utf8.decoder).transform(const LineSplitter())) {
    final [fixture, rule, destination] = line.split('\t');
    if (count++ % 128 == 0) resetByteStore();
    final text = StringBuffer();
    try {
      await runDiags(['dump', fixture, if (rule.isNotEmpty) '--only=$rule'], output: text);
    } catch (error, stack) {
      text.writeln('ORACLE ERROR $error ${stack.toString().split('\n').take(3).join(' | ')}');
      exitCode = 0;
    }
    File(destination).writeAsStringSync(text.toString());
  }
}
