// Reference formatter output from the official dart_style.
//
//   dart run bin/format.dart hash <root> [pageWidth]   one line per .dart file: path, line count, sha256
//   dart run bin/format.dart dump <file> [pageWidth]   the formatted text of one file
//   dart run bin/format.dart idem <root> [pageWidth]   one line per .dart file: path, then
//                                                      idem, bad (a second pass changes it)
//                                                      (also when it no longer formats) or
//                                                      error (it does not format at all)
//
// The page width defaults to 80. Files are formatted at the latest language version.
// If formatting throws (a syntax error, for instance), the output is the single
// line `// FORMAT ERROR`.
import 'dart:convert';
import 'dart:io';

import 'package:crypto/crypto.dart' show sha256;
import 'package:dart_style/dart_style.dart';

String formatText(String content, int width) => DartFormatter(
  languageVersion: DartFormatter.latestLanguageVersion,
  pageWidth: width,
).format(content);

String format(String path, int width) {
  final content = utf8.decode(File(path).readAsBytesSync(), allowMalformed: true);
  try {
    return formatText(content, width);
  } catch (e) {
    return '// FORMAT ERROR\n';
  }
}

String idempotence(String path, int width) {
  final content = utf8.decode(File(path).readAsBytesSync(), allowMalformed: true);
  final String once;
  try {
    once = formatText(content, width);
  } catch (e) {
    return 'error';
  }
  try {
    return formatText(once, width) == once ? 'idem' : 'bad';
  } catch (e) {
    return 'bad';
  }
}

void main(List<String> args) {
  final width = args.length == 3 ? int.tryParse(args[2]) : 80;
  if (args.length < 2 || args.length > 3 || width == null || !const {'hash', 'dump', 'idem'}.contains(args[0])) {
    stderr.writeln('usage: format.dart hash <root> [pageWidth] | dump <file> [pageWidth] | idem <root> [pageWidth]');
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
  if (args[0] == 'idem') {
    for (final f in files) {
      out.write('${f.substring(root.length + 1)}\t${idempotence(f, width)}\n');
    }
    stdout.write(out);
    return;
  }
  for (final f in files) {
    final text = format(f, width);
    out.write('${f.substring(root.length + 1)}\t${'\n'.allMatches(text).length}\t${sha256.convert(utf8.encode(text))}\n');
  }
  stdout.write(out);
}
