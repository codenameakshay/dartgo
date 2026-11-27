// Reference parser events from the official Dart parser.
//
//   dart run bin/parse.dart hash <root>     one line per .dart file: path, line count, sha256
//   dart run bin/parse.dart dump <file>     the event trace of one file
//   dart run bin/parse.dart expect <root>   compare dump against the SDK's .expect files
//   dart run bin/parse.dart stream-dump <file> [root]   the rewritten token stream
//   dart run bin/parse.dart stream-hash <root>         hashes of rewritten streams
//   dart run bin/parse.dart args-dump <file> [root]     events plus token identities
//   dart run bin/parse.dart args-hash <root>           hashes of those events
//
// The trace is what pkg/front_end/test/parser_suite.dart writes to a .expect file
// (ParserTestListener, non-trace mode), without the "Problems reported" header.
// If the parser throws, the trace so far is followed by the line `// PARSER THREW`.
// The Go parser must print byte-identical output for hash and dump.
import 'dart:convert';
import 'dart:io';

import 'package:_fe_analyzer_shared/src/experiments/flags.dart' show ExperimentalFlag;
import 'package:_fe_analyzer_shared/src/parser/experimental_features.dart';
import 'package:_fe_analyzer_shared/src/parser/parser.dart' show Parser;
import 'package:_fe_analyzer_shared/src/scanner/scanner.dart'
    show LanguageVersionToken, Scanner, Token, scan;
import 'package:_fe_analyzer_shared/src/scanner/token.dart' show ReplacementToken;
import 'package:crypto/crypto.dart' show sha256;
import 'package:dartgo_oracle/parser_test_listener.dart' show ParserTestListener;

import 'tokens.dart' show line;

const threw = '// PARSER THREW\n';

class Features implements ExperimentalFeatures {
  final Set<String> explicit;
  final bool useVersion;
  int? major, minor;

  Features({this.explicit = const {}, this.useVersion = false});

  @override
  bool isExperimentEnabled(ExperimentalFlag flag) {
    if (!useVersion) {
      if (flag == ExperimentalFlag.tripleShift) return true;
      if (flag == ExperimentalFlag.augmentations) return false;
      return flag.isEnabledByDefault;
    }
    if (!explicit.contains(flag.name) && !flag.isEnabledByDefault) return false;
    final v = flag.experimentEnabledVersion;
    return major == null || major! > v.major || (major == v.major && minor! >= v.minor);
  }

  void onLanguageVersionChanged(Scanner scanner, LanguageVersionToken version) {
    major = version.major;
    minor = version.minor;
    scanner.configuration = buildScannerConfiguration();
  }
}

class ArgumentListener extends ParserTestListener {
  final ids = Map<Token, int>.identity();
  final arguments = StringBuffer();

  ArgumentListener() : super(false);

  @override
  void seen(Token? token) {
    if (token == null) {
      arguments.writeln('null');
      return;
    }
    final id = ids.putIfAbsent(token, () => ids.length);
    arguments.writeln('$id\t${token.offset}\t${token.type.name}\t${token.isSynthetic}');
  }
}

String dump(String path, {Features? features, bool arguments = false}) {
  features ??= Features();
  final result = scan(
    File(path).readAsBytesSync(),
    configuration: features.buildScannerConfiguration(),
    includeComments: true,
    allowLazyStrings: false,
    languageVersionChanged: features.useVersion ? features.onLanguageVersionChanged : null,
  );
  final listener = arguments ? ArgumentListener() : ParserTestListener(false);
  final parser = Parser(listener, experimentalFeatures: features);
  try {
    parser.parseUnit(result.tokens);
  } catch (e) {
    listener.sb.write(threw);
  }
  if (listener is ArgumentListener) {
    listener.sb.write('// TOKEN ARGUMENTS\n${listener.arguments}');
  }
  return listener.sb.toString();
}

String postParseStream(String path, {Features? features}) {
  features ??= Features();
  final result = scan(
    File(path).readAsBytesSync(),
    configuration: features.buildScannerConfiguration(),
    includeComments: true,
    allowLazyStrings: false,
    languageVersionChanged: features.useVersion ? features.onLanguageVersionChanged : null,
  );
  final parser = Parser(ParserTestListener(false), experimentalFeatures: features);
  final out = StringBuffer();
  final head = result.tokens.previous;
  try {
    parser.parseUnit(result.tokens);
  } catch (_) {
    out.write(threw);
  }
  final tokens = <Token>[];
  final positions = Map<Token, int>.identity();
  for (Token? token = head == null ? result.tokens : head.next; token != null; token = token.next) {
    if (positions.containsKey(token)) {
      throw StateError('cycle before EOF in $path');
    }
    positions[token] = tokens.length;
    tokens.add(token);
    if (token.isEof) {
      if (!identical(token.next, token)) throw StateError('EOF does not point to itself in $path');
      break;
    }
  }
  if (tokens.isEmpty || !tokens.last.isEof) throw StateError('token stream ended before EOF in $path');
  Object position(Token? token) => token == null ? 'null' : positions[token] ?? -1;
  for (final token in tokens) {
    for (Token? comment = token.precedingComments; comment != null; comment = comment.next) {
      out.write(line('C', comment));
    }
    final prev = position(token.previous);
    final end = position(token.endGroup);
    final beforeSynthetic = position(token.beforeSynthetic);
    out.write('$prev\t$end\t$beforeSynthetic\t${line('T', token)}');
    if (token is ReplacementToken) out.write(line('R', token.replacedToken));
  }
  return out.toString();
}

List<String> dartFiles(String root) => [
  for (final e in Directory(root).listSync(recursive: true, followLinks: false))
    if (e is File && e.path.endsWith('.dart')) e.path,
]..sort();

Set<String> folderExperiments(String file, String root) {
  for (var d = File(file).parent; d.path.length >= root.length; d = d.parent) {
    final f = File('${d.path}/folder.options');
    if (f.existsSync()) {
      return {
        for (final l in f.readAsLinesSync())
          if (l.startsWith('--enable-experiment=')) ...l.substring(20).split(','),
      };
    }
  }
  return {};
}

String stripHeader(String expect) {
  final i = expect.startsWith('beginCompilationUnit(') ? 0 : expect.indexOf('\nbeginCompilationUnit(') + 1;
  return i < 0 ? expect : expect.substring(i);
}

void main(List<String> args) {
  const suiteModes = {'stream-dump', 'stream-hash', 'args-dump', 'args-hash'};
  if ((args.length != 2 && !(args.length == 3 && const {'stream-dump', 'args-dump'}.contains(args[0]))) ||
      !const {'hash', 'dump', 'expect', ...suiteModes}.contains(args[0])) {
    stderr.writeln('usage: parse.dart hash <root> | dump <file> | expect <root> | (stream|args)-dump <file> [root] | (stream|args)-hash <root>');
    exit(64);
  }
  if (suiteModes.contains(args[0])) {
    String suiteDump(String file, String? root) {
      final features = root == null
          ? null
          : Features(explicit: folderExperiments(file, root), useVersion: true);
      return args[0].startsWith('stream-')
          ? postParseStream(file, features: features)
          : dump(file, features: features, arguments: true);
    }
    if (args[0].endsWith('-dump')) {
      stdout.write(suiteDump(args[1], args.length == 3 ? args[2] : null));
      return;
    }
    final root = Directory(args[1]).absolute.path;
    final out = StringBuffer();
    for (final f in dartFiles(root)) {
      final stream = suiteDump(f, root);
      out.write('${f.substring(root.length + 1)}\t${'\n'.allMatches(stream).length}\t${sha256.convert(utf8.encode(stream))}\n');
    }
    stdout.write(out);
    return;
  }
  if (args[0] == 'dump') {
    stdout.write(dump(args[1]));
    return;
  }
  final root = Directory(args[1]).absolute.path;
  if (args[0] == 'expect') {
    var match = 0, total = 0;
    for (final f in dartFiles(root)) {
      final expectFile = File('$f.expect');
      if (!expectFile.existsSync()) continue;
      total++;
      final got = dump(f, features: Features(explicit: folderExperiments(f, root), useVersion: true));
      if (got == stripHeader(expectFile.readAsStringSync())) {
        match++;
      } else {
        print('DIFF ${f.substring(root.length + 1)}');
      }
    }
    print('match $match of $total');
    return;
  }
  final out = StringBuffer();
  for (final f in dartFiles(root)) {
    final text = dump(f);
    final lines = '\n'.allMatches(text).length;
    out.write('${f.substring(root.length + 1)}\t$lines\t${sha256.convert(utf8.encode(text))}\n');
  }
  stdout.write(out);
}
