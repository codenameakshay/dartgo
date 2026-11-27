// Reference token output from the official Dart scanner.
//
//   dart run bin/tokens.dart hash <root>   one line per .dart file: path, token count, sha256
//   dart run bin/tokens.dart dump <file>   every token of one file
//
// The Go scanner must print byte-identical output for the same arguments.
//
// Token line: kind, offset, length, type name, flags, lexeme (JSON string), tab separated.
//   kind   T = token, C = comment attached before the next token
//   flags  s = synthetic, - = none
// An error token prints its error code name and the character, start and end
// it carries, in place of a lexeme. The last line is the line starts.
import 'dart:convert';
import 'dart:io';

import 'package:_fe_analyzer_shared/src/scanner/abstract_scanner.dart' show ScannerConfiguration;
import 'package:_fe_analyzer_shared/src/scanner/error_token.dart' show ErrorToken;
import 'package:_fe_analyzer_shared/src/scanner/scanner.dart' show scan;
import 'package:_fe_analyzer_shared/src/scanner/token.dart' show Token;
import 'package:crypto/crypto.dart' show sha256;

const config = ScannerConfiguration(enableTripleShift: true, enableAugmentations: false);

String line(String kind, Token t) {
  final flags = t.isSynthetic ? 's' : '-';
  final text = t is ErrorToken
      ? '${t.errorCode.name}\t${t.character}\t${t.start}\t${t.endOffset}'
      : jsonEncode(t.lexeme);
  return '$kind\t${t.offset}\t${t.length}\t${t.type.name}\t$flags\t$text\n';
}

(String, int) dump(String path) {
  final result = scan(File(path).readAsBytesSync(), configuration: config, includeComments: true, allowLazyStrings: false);
  final out = StringBuffer();
  var count = 0;
  for (Token? t = result.tokens; t != null; t = t.isEof ? null : t.next) {
    for (Token? c = t.precedingComments; c != null; c = c.next) {
      out.write(line('C', c));
      count++;
    }
    out.write(line('T', t));
    count++;
  }
  final starts = result.lineStarts;
  out.write('L\t${[for (var i = 0; i < starts.length; i++) starts[i]].join(',')}\n');
  return (out.toString(), count);
}

void main(List<String> args) {
  if (args.length != 2 || !const {'hash', 'dump'}.contains(args[0])) {
    stderr.writeln('usage: tokens.dart hash <root> | dump <file>');
    exit(64);
  }
  if (args[0] == 'dump') {
    stdout.write(dump(args[1]).$1);
    return;
  }
  final root = Directory(args[1]).absolute.path;
  final files = [
    for (final e in Directory(root).listSync(recursive: true, followLinks: false))
      if (e is File && e.path.endsWith('.dart')) e.path,
  ]..sort();
  final out = StringBuffer();
  for (final f in files) {
    final (text, count) = dump(f);
    out.write('${f.substring(root.length + 1)}\t$count\t${sha256.convert(utf8.encode(text))}\n');
  }
  stdout.write(out);
}
