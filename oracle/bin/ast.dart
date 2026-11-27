// Reference syntax trees from the official analyzer.
//
//   dart run bin/ast.dart hash <root>   one line per .dart file: path, line count, sha256
//   dart run bin/ast.dart dump <file>   the tree of one file
//
// The tree is printed by a generic preorder walk over childEntities.
//   N  depth, kind (runtime type without Impl), offset, end
//   T  depth, token type name, offset, flags (s = synthetic, - = none), lexeme (JSON)
// Offsets are UTF-16 code units, as in the analyzer.
// After the tree come the comment tokens of the token stream (C), the language
// version (V), the line starts (L) and every diagnostic in report order (E).
// A Comment node is followed by its code blocks (K), doc imports (I, then the
// import's subtree) and doc directives (R).
// If the analyzer throws, the output is the single line `// PARSER THREW`.
// The Go port must print byte-identical output for hash and dump.
import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/features.dart';
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/doc_comment.dart';
import 'package:analyzer/dart/ast/syntactic_entity.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:crypto/crypto.dart' show sha256;

const threw = '// PARSER THREW\n';

String text(String s) => jsonEncode(s);

void writeToken(StringBuffer out, int depth, Token t) {
  out.write('T\t$depth\t${t.type.name}\t${t.offset}\t${t.isSynthetic ? 's' : '-'}\t${text(t.lexeme)}\n');
}

void writeDirective(StringBuffer out, DocDirectiveTag t) {
  out.write('R\t${t.type.name}\t${t.offset}\t${t.end}\t${t.nameOffset}\t${t.nameEnd}');
  for (final a in t.positionalArguments) {
    out.write('\tp:${a.offset}:${a.end}:${text(a.value)}');
  }
  for (final a in t.namedArguments) {
    out.write('\tn:${a.offset}:${a.end}:${text(a.name)}:${text(a.value)}');
  }
  out.write('\n');
}

void walk(StringBuffer out, int depth, AstNode node) {
  var kind = node.runtimeType.toString();
  if (kind.endsWith('Impl')) kind = kind.substring(0, kind.length - 4);
  out.write('N\t$depth\t$kind\t${node.offset}\t${node.end}\n');
  if (node is Comment) {
    out.write('H\t${node.hasNodoc}\n');
    for (final b in node.codeBlocks) {
      out.write('K\t${b.type.name}\t${b.infoString == null ? 'null' : text(b.infoString!)}');
      for (final l in b.lines) {
        out.write('\t${l.offset}:${l.length}');
      }
      out.write('\n');
    }
    for (final d in node.docImports) {
      out.write('I\t${d.offset}\n');
      walk(out, depth + 1, d.import);
    }
    for (final d in node.docDirectives) {
      switch (d) {
        case SimpleDocDirective():
          writeDirective(out, d.tag);
        case BlockDocDirective():
          writeDirective(out, d.openingTag);
          if (d.closingTag != null) writeDirective(out, d.closingTag!);
      }
    }
  }
  for (final SyntacticEntity e in node.childEntities) {
    if (e is AstNode) {
      walk(out, depth + 1, e);
    } else if (e is Token) {
      writeToken(out, depth + 1, e);
    } else {
      throw StateError('unexpected entity ${e.runtimeType}');
    }
  }
}

String dump(String path) {
  final content = utf8.decode(File(path).readAsBytesSync(), allowMalformed: true);
  final out = StringBuffer();
  try {
    final result = parseString(
      content: content,
      featureSet: FeatureSet.latestLanguageVersion(),
      throwIfDiagnostics: false,
    );
    final unit = result.unit;
    walk(out, 0, unit);
    for (Token? t = unit.beginToken; t != null; t = t.isEof ? null : t.next) {
      for (Token? c = t.precedingComments; c != null; c = c.next) {
        out.write('C\t${c.type.name}\t${c.offset}\t${text(c.lexeme)}\n');
      }
    }
    final v = unit.languageVersion;
    final o = v.override;
    out.write('V\t${v.package.major}.${v.package.minor}\t${o == null ? 'null' : '${o.major}.${o.minor}'}\t${unit.languageVersionToken?.offset}\n');
    out.write('L\t${unit.lineInfo.lineStarts.join(',')}\n');
    for (final e in result.errors) {
      out.write('E\t${e.diagnosticCode.name}\t${e.offset}\t${e.length}\t${text(e.message)}\n');
    }
  } catch (e) {
    return threw;
  }
  return out.toString();
}

List<String> dartFiles(String root) => [
  for (final e in Directory(root).listSync(recursive: true, followLinks: false))
    if (e is File && e.path.endsWith('.dart')) e.path,
]..sort();

void main(List<String> args) {
  if (args.length != 2 || !const {'hash', 'dump'}.contains(args[0])) {
    stderr.writeln('usage: ast.dart hash <root> | dump <file>');
    exit(64);
  }
  if (args[0] == 'dump') {
    stdout.write(dump(args[1]));
    return;
  }
  final root = Directory(args[1]).absolute.path;
  final out = StringBuffer();
  for (final f in dartFiles(root)) {
    final text = dump(f);
    out.write('${f.substring(root.length + 1)}\t${'\n'.allMatches(text).length}\t${sha256.convert(utf8.encode(text))}\n');
  }
  stdout.write(out);
}
