// Reference diagnostics. See lib/diags_dump.dart.
import 'dart:convert';
import 'dart:io';

import 'package:dartgo_oracle/analysis_common.dart';
import 'package:dartgo_oracle/diags_dump.dart';

Future<void> main(List<String> args) async {
  if (args.length != 1 || args.single != 'cache-lint-fixtures') {
    return runDiags(args);
  }
  var count = 0;
  await for (final line
      in stdin.transform(utf8.decoder).transform(const LineSplitter())) {
    final [fixture, rule, destination] = line.split('\t');
    // Reuse SDK summaries without retaining analysis data for the whole suite.
    if (count++ % 128 == 0) resetByteStore();
    final text = StringBuffer();
    final temporary = File('$destination.tmp');
    try {
      await runDiags(['dump', fixture, '--only=$rule'], output: text);
      await temporary.writeAsString(text.toString());
      await temporary.rename(destination);
    } catch (error, stack) {
      stderr.writeln('$fixture: $error\n$stack');
    }
  }
}
