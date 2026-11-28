// Reference formatter output from the official dart_style.
//
//   dart run bin/format.dart hash <root> [pageWidth]   one line per .dart file: path, line count, sha256
//   dart run bin/format.dart dump <file> [pageWidth]   the formatted text of one file
//
// The page width defaults to 80. Files are formatted at the latest language version.
// If formatting throws (a syntax error, for instance), the output is the single
// line `// FORMAT ERROR`.
import 'dart:convert';
import 'dart:io';

import 'package:crypto/crypto.dart' show sha256;
import 'package:dart_style/dart_style.dart';

String format(String path, int width) {
  final content = utf8.decode(File(path).readAsBytesSync(), allowMalformed: true);
  try {
    return DartFormatter(
      languageVersion: DartFormatter.latestLanguageVersion,
      pageWidth: width,
    ).format(content);
  } catch (e) {
    return '// FORMAT ERROR\n';
  }
}

void main(List<String> args) {
  final width = args.length == 3 ? int.tryParse(args[2]) : 80;
  if (args.length < 2 || args.length > 3 || width == null || !const {'hash', 'dump'}.contains(args[0])) {
    stderr.writeln('usage: format.dart hash <root> [pageWidth] | dump <file> [pageWidth]');
    exit(64);
  }
  if (args[0] == 'dump') {
    stdout.write(format(args[1], width));
    return;
  }
  final root = Directory(args[1]).absolute.path;
  final files = [
    for (final e in Directory(root).listSync(recursive: true, followLinks: false))
      if (e is File && e.path.endsWith('.dart')) e.path,
  ]..sort();
  final out = StringBuffer();
  for (final f in files) {
    final text = format(f, width);
    out.write('${f.substring(root.length + 1)}\t${'\n'.allMatches(text).length}\t${sha256.convert(utf8.encode(text))}\n');
  }
  stdout.write(out);
}
